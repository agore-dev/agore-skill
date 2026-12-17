package cli

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestGitHubActionMetadata(t *testing.T) {
	root := filepath.Join("..", "..")
	data, err := os.ReadFile(filepath.Join(root, "action.yml"))
	if err != nil {
		t.Fatal(err)
	}
	var meta struct {
		Name        string `yaml:"name"`
		Description string `yaml:"description"`
		Inputs      map[string]struct {
			Description string `yaml:"description"`
			Required    bool   `yaml:"required"`
			Default     string `yaml:"default"`
		} `yaml:"inputs"`
		Outputs map[string]struct {
			Description string `yaml:"description"`
			Value       string `yaml:"value"`
		} `yaml:"outputs"`
		Runs struct {
			Using string `yaml:"using"`
			Steps []struct {
				Name  string            `yaml:"name"`
				Shell string            `yaml:"shell"`
				Run   string            `yaml:"run"`
				Env   map[string]string `yaml:"env"`
			} `yaml:"steps"`
		} `yaml:"runs"`
	}
	if err := yaml.Unmarshal(data, &meta); err != nil {
		t.Fatalf("parse action.yml: %v", err)
	}
	if meta.Name != "agore-skill" || meta.Description == "" {
		t.Errorf("name = %q, description = %q", meta.Name, meta.Description)
	}
	if meta.Runs.Using != "composite" {
		t.Errorf("runs.using = %q, want composite", meta.Runs.Using)
	}
	wantDefaults := map[string]string{"args": "lint", "version": "latest", "working-directory": "."}
	for name, want := range wantDefaults {
		input, ok := meta.Inputs[name]
		if !ok {
			t.Errorf("missing input %q", name)
			continue
		}
		if input.Description == "" || input.Default != want {
			t.Errorf("input %q = %+v, want default %q and a description", name, input, want)
		}
	}
	output, ok := meta.Outputs["version"]
	if !ok || output.Description == "" || !strings.Contains(output.Value, "steps.agore_skill.outputs.version") {
		t.Errorf("output version = %+v, ok = %v", output, ok)
	}
	if len(meta.Runs.Steps) != 1 {
		t.Fatalf("composite steps = %d, want 1", len(meta.Runs.Steps))
	}
	step := meta.Runs.Steps[0]
	if step.Shell != "bash" || !strings.Contains(step.Run, "scripts/github-action.sh") {
		t.Errorf("step = %+v", step)
	}
	for _, key := range []string{"AGORE_SKILL_ACTION_PATH", "AGORE_SKILL_ARGS", "AGORE_SKILL_VERSION", "AGORE_SKILL_WORKDIR"} {
		if step.Env[key] == "" {
			t.Errorf("step env %s is empty", key)
		}
	}
	info, err := os.Stat(filepath.Join(root, "scripts", "github-action.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0o111 == 0 {
		t.Errorf("scripts/github-action.sh is not executable: %v", info.Mode())
	}
}

func TestGitHubActionScript(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("shell script test runs on POSIX runners")
	}
	if runtime.GOARCH != "amd64" && runtime.GOARCH != "arm64" {
		t.Skipf("unsupported GOARCH %s", runtime.GOARCH)
	}
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(root, "scripts", "github-action.sh")
	archive, checksum, assetName := fakeActionRelease(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/releases/latest":
			http.Redirect(w, r, "/releases/tag/v1.2.3", http.StatusFound)
		case "/releases/tag/v1.2.3":
			_, _ = fmt.Fprintln(w, "release page")
		case "/releases/download/v1.2.3/checksums.txt":
			_, _ = fmt.Fprintf(w, "%s  %s\n", checksum, assetName)
		case "/releases/download/v1.2.3/" + assetName:
			_, _ = w.Write(archive)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	fixtureDir := t.TempDir()
	run := func(t *testing.T, env map[string]string) (string, error) {
		t.Helper()
		cmd := exec.Command("bash", script)
		base := make([]string, 0, len(os.Environ())+len(env)+2)
		for _, entry := range os.Environ() {
			name, _, _ := strings.Cut(entry, "=")
			if strings.HasPrefix(name, "AGORE_SKILL_") || name == "GITHUB_OUTPUT" {
				continue
			}
			base = append(base, entry)
		}
		for key, value := range env {
			base = append(base, key+"="+value)
		}
		cmd.Env = base
		out, err := cmd.CombinedOutput()
		return string(out), err
	}

	t.Run("latest version and default args", func(t *testing.T) {
		outputFile := filepath.Join(t.TempDir(), "github-output")
		out, err := run(t, map[string]string{
			"AGORE_SKILL_REPO_URL": server.URL,
			"AGORE_SKILL_WORKDIR":  fixtureDir,
			"GITHUB_OUTPUT":        outputFile,
		})
		if err != nil {
			t.Fatalf("script failed: %v\n%s", err, out)
		}
		for _, want := range []string{
			"Running agore-skill lint",
			"cwd=" + fixtureDir,
			"args=lint",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("output missing %q:\n%s", want, out)
			}
		}
		output, err := os.ReadFile(outputFile)
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.TrimSpace(string(output)); got != "version=agore-skill version 1.2.3" {
			t.Errorf("GITHUB_OUTPUT = %q", got)
		}
	})

	t.Run("pinned version and explicit args", func(t *testing.T) {
		out, err := run(t, map[string]string{
			"AGORE_SKILL_REPO_URL": server.URL,
			"AGORE_SKILL_VERSION":  "1.2.3",
			"AGORE_SKILL_ARGS":     "inspect --strict --changed",
			"AGORE_SKILL_WORKDIR":  fixtureDir,
		})
		if err != nil {
			t.Fatalf("script failed: %v\n%s", err, out)
		}
		if !strings.Contains(out, "running agore-skill inspect --strict --changed") &&
			!strings.Contains(out, "Running agore-skill inspect --strict --changed") {
			t.Errorf("output does not report the requested command:\n%s", out)
		}
		if !strings.Contains(out, "args=inspect --strict --changed") {
			t.Errorf("output missing forwarded args:\n%s", out)
		}
	})

	t.Run("validates command before downloading", func(t *testing.T) {
		out, err := run(t, map[string]string{
			"AGORE_SKILL_REPO_URL": "http://127.0.0.1:1",
			"AGORE_SKILL_ARGS":     "frobnicate",
			"AGORE_SKILL_WORKDIR":  fixtureDir,
		})
		if err == nil || !strings.Contains(out, "unsupported agore-skill command") {
			t.Fatalf("err = %v, out = %s", err, out)
		}
		if strings.Contains(out, "could not resolve") || strings.Contains(out, "failed to download") {
			t.Errorf("command validation should fail before network access:\n%s", out)
		}
	})

	t.Run("rejects invalid version", func(t *testing.T) {
		out, err := run(t, map[string]string{
			"AGORE_SKILL_REPO_URL": server.URL,
			"AGORE_SKILL_VERSION":  "main",
			"AGORE_SKILL_WORKDIR":  fixtureDir,
		})
		if err == nil || !strings.Contains(out, "invalid agore-skill version") {
			t.Fatalf("err = %v, out = %s", err, out)
		}
	})

	t.Run("rejects missing working directory", func(t *testing.T) {
		out, err := run(t, map[string]string{
			"AGORE_SKILL_REPO_URL": server.URL,
			"AGORE_SKILL_WORKDIR":  filepath.Join(fixtureDir, "missing"),
		})
		if err == nil || !strings.Contains(out, "does not exist") {
			t.Fatalf("err = %v, out = %s", err, out)
		}
	})

	t.Run("rejects empty args", func(t *testing.T) {
		out, err := run(t, map[string]string{
			"AGORE_SKILL_REPO_URL": server.URL,
			"AGORE_SKILL_ARGS":     "   ",
			"AGORE_SKILL_WORKDIR":  fixtureDir,
		})
		if err == nil || !strings.Contains(out, "must not be empty") {
			t.Fatalf("err = %v, out = %s", err, out)
		}
	})

	t.Run("propagates command failure", func(t *testing.T) {
		out, err := run(t, map[string]string{
			"AGORE_SKILL_REPO_URL": server.URL,
			"AGORE_SKILL_ARGS":     "release",
			"AGORE_SKILL_WORKDIR":  fixtureDir,
		})
		if err == nil {
			t.Fatalf("expected release command to fail:\n%s", out)
		}
	})
}

func TestGitHubActionChecksumMismatch(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("shell script test runs on POSIX runners")
	}
	if runtime.GOARCH != "amd64" && runtime.GOARCH != "arm64" {
		t.Skipf("unsupported GOARCH %s", runtime.GOARCH)
	}
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(root, "scripts", "github-action.sh")
	archive, _, assetName := fakeActionRelease(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/releases/download/v1.2.3/checksums.txt":
			_, _ = fmt.Fprintf(w, "%s  %s\n", strings.Repeat("0", 64), assetName)
		case "/releases/download/v1.2.3/" + assetName:
			_, _ = w.Write(archive)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	cmd := exec.Command("bash", script)
	cmd.Env = append(os.Environ(),
		"AGORE_SKILL_REPO_URL="+server.URL,
		"AGORE_SKILL_VERSION=v1.2.3",
		"AGORE_SKILL_ARGS=lint",
		"AGORE_SKILL_WORKDIR="+t.TempDir(),
	)
	out, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "checksum mismatch") {
		t.Fatalf("err = %v, out = %s", err, out)
	}
}

func fakeActionRelease(t *testing.T) (archive []byte, checksum, assetName string) {
	t.Helper()
	osName := runtime.GOOS
	fakeBinary := `#!/usr/bin/env bash
if [[ "${1:-}" == "--version" ]]; then
  printf 'agore-skill version 1.2.3\n'
  exit 0
fi
if [[ "${1:-}" == "release" ]]; then
  printf 'release failed intentionally\n' >&2
  exit 9
fi
printf 'cwd=%s\n' "$PWD"
printf 'args=%s\n' "$*"
`
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	header := &tar.Header{
		Name:     "agore-skill",
		Mode:     0o755,
		Size:     int64(len(fakeBinary)),
		Typeflag: tar.TypeReg,
	}
	if err := tw.WriteHeader(header); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write([]byte(fakeBinary)); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(buf.Bytes())
	return buf.Bytes(), hex.EncodeToString(sum[:]), fmt.Sprintf("agore-skill_1.2.3_%s_%s.tar.gz", osName, runtime.GOARCH)
}
