package release

import (
	"archive/zip"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeBundleZip(t *testing.T, entries map[string]string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "demo-skill_v1.2.0.zip")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for name, content := range entries {
		writer, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := writer.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

func clawhubLookPathFound(string) (string, error) { return "/usr/local/bin/clawhub", nil }

func TestClawhubPublisherCommandConstruction(t *testing.T) {
	zipPath := writeBundleZip(t, map[string]string{
		"demo-skill/SKILL.md":            "---\nname: demo-skill\n---\n",
		"demo-skill/references/guide.md": "# Guide\n",
		"demo-skill/scripts/run.sh":      "#!/bin/sh\n",
	})
	var gotArgs []string
	publisher := &ClawhubPublisher{
		LookPath: func(name string) (string, error) {
			if name != "clawhub" {
				t.Errorf("LookPath(%q)", name)
			}
			return clawhubLookPathFound(name)
		},
		RunClawhub: func(ctx context.Context, args []string, stdout, stderr io.Writer) error {
			gotArgs = append([]string(nil), args...)
			// The published directory is the extracted bundle content, not
			// the skill source; it exists for the duration of the call.
			skillDir := args[2]
			content, err := os.ReadFile(filepath.Join(skillDir, "SKILL.md"))
			if err != nil {
				t.Errorf("read extracted SKILL.md: %v", err)
			} else if !strings.Contains(string(content), "demo-skill") {
				t.Errorf("SKILL.md = %q", content)
			}
			if _, err := os.Stat(filepath.Join(skillDir, "references", "guide.md")); err != nil {
				t.Errorf("extracted references/guide.md: %v", err)
			}
			info, err := os.Stat(filepath.Join(skillDir, "scripts", "run.sh"))
			if err != nil {
				t.Errorf("extracted scripts/run.sh: %v", err)
			} else if info.Mode().Perm() != 0o644 {
				t.Errorf("run.sh mode = %v", info.Mode().Perm())
			}
			return nil
		},
	}
	req := ClawhubRequest{ZipPath: zipPath, Version: "v1.2.0"}
	if err := publisher.Publish(context.Background(), req); err != nil {
		t.Fatalf("Publish: %v", err)
	}
	if len(gotArgs) != 5 {
		t.Fatalf("args = %#v", gotArgs)
	}
	if gotArgs[0] != "skill" || gotArgs[1] != "publish" || gotArgs[3] != "--version" {
		t.Errorf("args = %#v", gotArgs)
	}
	if gotArgs[4] != "1.2.0" {
		t.Errorf("version = %q, want bare semver without leading v", gotArgs[4])
	}
	if _, err := os.Stat(gotArgs[2]); !os.IsNotExist(err) {
		t.Errorf("temp skill dir should be removed after publish: %v", err)
	}
}

func TestClawhubPublisherSlugFlag(t *testing.T) {
	zipPath := writeBundleZip(t, map[string]string{"demo-skill/SKILL.md": "x"})
	var gotArgs []string
	publisher := &ClawhubPublisher{
		LookPath: clawhubLookPathFound,
		RunClawhub: func(ctx context.Context, args []string, stdout, stderr io.Writer) error {
			gotArgs = append([]string(nil), args...)
			return nil
		},
	}
	req := ClawhubRequest{ZipPath: zipPath, Version: "v2.0.0", Slug: "acme-skill"}
	if err := publisher.Publish(context.Background(), req); err != nil {
		t.Fatalf("Publish: %v", err)
	}
	want := "--version 2.0.0 --slug acme-skill"
	if !strings.HasSuffix(strings.Join(gotArgs, " "), want) {
		t.Errorf("args = %#v, want suffix %q", gotArgs, want)
	}
}

func TestClawhubPublisherMissingCLIAndToken(t *testing.T) {
	zipPath := writeBundleZip(t, map[string]string{"demo-skill/SKILL.md": "x"})
	publisher := &ClawhubPublisher{
		LookPath: func(string) (string, error) { return "", errors.New("not found") },
		RunClawhub: func(context.Context, []string, io.Writer, io.Writer) error {
			t.Error("RunClawhub must not run when the CLI is missing")
			return nil
		},
	}
	err := publisher.Publish(context.Background(), ClawhubRequest{ZipPath: zipPath, Version: "v1.0.0"})
	if err == nil {
		t.Fatal("expected error")
	}
	for _, want := range []string{"CLAWHUB_TOKEN", "npm i -g clawhub", "clawhub login"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q should mention %q", err, want)
		}
	}
}

func TestClawhubPublisherChangelogFlag(t *testing.T) {
	zipPath := writeBundleZip(t, map[string]string{"demo-skill/SKILL.md": "x"})
	changelog := filepath.Join(t.TempDir(), "CHANGELOG.md")
	if err := os.WriteFile(changelog, []byte("# demo-skill v1.0.0\n\n- initial\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var gotArgs []string
	publisher := &ClawhubPublisher{
		LookPath: clawhubLookPathFound,
		RunClawhub: func(ctx context.Context, args []string, stdout, stderr io.Writer) error {
			gotArgs = append([]string(nil), args...)
			return nil
		},
	}
	req := ClawhubRequest{ZipPath: zipPath, Version: "v1.0.0", ChangelogPath: changelog}
	if err := publisher.Publish(context.Background(), req); err != nil {
		t.Fatalf("Publish: %v", err)
	}
	if !strings.HasSuffix(strings.Join(gotArgs, " "), "--changelog # demo-skill v1.0.0\n\n- initial\n") {
		t.Errorf("args = %#v", gotArgs)
	}
}

func TestClawhubPublisherMissingChangelog(t *testing.T) {
	zipPath := writeBundleZip(t, map[string]string{"demo-skill/SKILL.md": "x"})
	publisher := &ClawhubPublisher{LookPath: clawhubLookPathFound}
	req := ClawhubRequest{
		ZipPath:       zipPath,
		Version:       "v1.0.0",
		ChangelogPath: filepath.Join(t.TempDir(), "absent.md"),
	}
	err := publisher.Publish(context.Background(), req)
	if err == nil || !strings.Contains(err.Error(), "read changelog") {
		t.Fatalf("error = %v", err)
	}
}

func TestClawhubPublisherRunFailure(t *testing.T) {
	zipPath := writeBundleZip(t, map[string]string{"demo-skill/SKILL.md": "x"})
	publisher := &ClawhubPublisher{
		LookPath: clawhubLookPathFound,
		RunClawhub: func(context.Context, []string, io.Writer, io.Writer) error {
			return errors.New("exit status 1")
		},
	}
	err := publisher.Publish(context.Background(), ClawhubRequest{ZipPath: zipPath, Version: "v1.0.0"})
	if err == nil || !strings.Contains(err.Error(), "clawhub skill publish 1.0.0") || !strings.Contains(err.Error(), "exit status 1") {
		t.Fatalf("error = %v", err)
	}
}

func TestClawhubPublisherValidation(t *testing.T) {
	publisher := &ClawhubPublisher{}
	if err := publisher.Publish(context.Background(), ClawhubRequest{Version: "v1.0.0"}); err == nil {
		t.Fatal("expected zip path error")
	}
	if err := publisher.Publish(context.Background(), ClawhubRequest{ZipPath: "/tmp/a.zip"}); err == nil {
		t.Fatal("expected version error")
	}

	publisher = &ClawhubPublisher{LookPath: clawhubLookPathFound}
	err := publisher.Publish(context.Background(), ClawhubRequest{
		ZipPath: filepath.Join(t.TempDir(), "missing.zip"),
		Version: "v1.0.0",
	})
	if err == nil || !strings.Contains(err.Error(), "extract") {
		t.Fatalf("error = %v", err)
	}
}

func TestClawhubPublisherRejectsMalformedZip(t *testing.T) {
	empty := writeBundleZip(t, map[string]string{})
	publisher := &ClawhubPublisher{LookPath: clawhubLookPathFound}
	err := publisher.Publish(context.Background(), ClawhubRequest{ZipPath: empty, Version: "v1.0.0"})
	if err == nil || !strings.Contains(err.Error(), "empty") {
		t.Fatalf("error = %v", err)
	}

	multi := writeBundleZip(t, map[string]string{
		"one/SKILL.md": "x",
		"two/SKILL.md": "x",
	})
	err = publisher.Publish(context.Background(), ClawhubRequest{ZipPath: multi, Version: "v1.0.0"})
	if err == nil || !strings.Contains(err.Error(), "multiple top-level") {
		t.Fatalf("error = %v", err)
	}
}

func TestExtractZipEntryRejectsTraversal(t *testing.T) {
	zipPath := writeBundleZip(t, map[string]string{"../evil.txt": "x"})
	publisher := &ClawhubPublisher{LookPath: clawhubLookPathFound}
	err := publisher.Publish(context.Background(), ClawhubRequest{ZipPath: zipPath, Version: "v1.0.0"})
	if err == nil || !strings.Contains(err.Error(), "escapes") {
		t.Fatalf("error = %v", err)
	}
}

func TestNewClawhubPublisher(t *testing.T) {
	p := NewClawhubPublisher("token", io.Discard, io.Discard)
	if p == nil || p.LookPath == nil || p.RunClawhub == nil || p.Client == nil || p.APIBase == "" || p.Token != "token" {
		t.Fatalf("publisher = %#v", p)
	}
	if _, err := p.LookPath("definitely-not-a-real-binary"); err == nil {
		t.Error("expected LookPath error")
	}
}
