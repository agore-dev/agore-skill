package release

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"testing"

	"github.com/agore-dev/agore-skill/internal/config"
)

const goodDescription = "Use when testing release tags, bundles, checksums, and changelogs."

func TestParseReleaseTag(t *testing.T) {
	names := []string{"alpha", "diataxis"}
	cases := []struct {
		tag   string
		names []string
		want  ParsedTag
		err   bool
	}{
		{"diataxis/v1.2.0", names, ParsedTag{SkillName: "diataxis", Version: "v1.2.0"}, false},
		{"alpha/v0.0.0", nil, ParsedTag{SkillName: "alpha", Version: "v0.0.0"}, false},
		{"alpha/v1.2.3-rc.1+build.5", names, ParsedTag{SkillName: "alpha", Version: "v1.2.3-rc.1+build.5"}, false},
		{"v2.3.4", []string{"alpha"}, ParsedTag{SkillName: "alpha", Version: "v2.3.4"}, false},
		{"v2.3.4", names, ParsedTag{}, true},
		{"v2.3.4", nil, ParsedTag{}, true},
		{"other/v1.0.0", names, ParsedTag{}, true},
		{"Bad_Name/v1.0.0", names, ParsedTag{}, true},
		{"alpha/1.0.0", names, ParsedTag{}, true},
		{"alpha/v01.0.0", names, ParsedTag{}, true},
		{"", names, ParsedTag{}, true},
		{"not-a-tag", names, ParsedTag{}, true},
	}
	for _, tc := range cases {
		got, err := ParseReleaseTag(tc.tag, tc.names)
		if tc.err {
			if err == nil {
				t.Errorf("ParseReleaseTag(%q) expected error, got %#v", tc.tag, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("ParseReleaseTag(%q): %v", tc.tag, err)
			continue
		}
		if got != tc.want {
			t.Errorf("ParseReleaseTag(%q) = %#v, want %#v", tc.tag, got, tc.want)
		}
	}
}

func TestIsSemver(t *testing.T) {
	valid := []string{"v0.0.0", "v1.2.3", "v10.20.30", "v1.2.3-rc.1", "v1.2.3+build.1", "v1.2.3-alpha.1+build.2"}
	invalid := []string{"1.2.3", "v1.2", "v1.2.3.4", "v01.2.3", "v1.02.3", "v1.2.03", "v1.2.3-", "v1.2.3+", "v", ""}
	for _, value := range valid {
		if !IsSemver(value) {
			t.Errorf("IsSemver(%q) = false", value)
		}
	}
	for _, value := range invalid {
		if IsSemver(value) {
			t.Errorf("IsSemver(%q) = true", value)
		}
	}
}

func TestRepoSlug(t *testing.T) {
	cases := map[string]string{
		"https://github.com/agore-dev/agore-skill":     "agore-dev/agore-skill",
		"https://github.com/agore-dev/agore-skill.git": "agore-dev/agore-skill",
		"http://github.com/owner/repo":                 "owner/repo",
		"git@github.com:owner/repo.git":                "owner/repo",
		"ssh://git@github.com/owner/repo.git":          "owner/repo",
		"owner/repo":                                   "owner/repo",
	}
	for input, want := range cases {
		if got := RepoSlug(input, "fallback/name"); got != want {
			t.Errorf("RepoSlug(%q) = %q, want %q", input, got, want)
		}
	}
	if got := RepoSlug("", "fallback/name"); got != "fallback/name" {
		t.Errorf("fallback = %q", got)
	}
	if got := RepoSlug("  ", ""); got != "" {
		t.Errorf("empty = %q", got)
	}
}

func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func TestPreviousTagAndChangelogCommits(t *testing.T) {
	root := t.TempDir()
	runGit(t, root, "init", "-b", "main")
	dir := filepath.Join(root, "skills", "demo-skill")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	skillPath := filepath.Join(dir, "SKILL.md")
	if err := os.WriteFile(skillPath, []byte("---\nname: demo-skill\ndescription: "+goodDescription+"\n---\n\nbody\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, root, "add", ".")
	runGit(t, root, "commit", "-m", "initial skill")
	runGit(t, root, "tag", "demo-skill/v1.0.0")

	if err := os.WriteFile(filepath.Join(dir, "extra.md"), []byte("extra\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, root, "add", ".")
	runGit(t, root, "commit", "-m", "update demo skill")
	runGit(t, root, "tag", "demo-skill/v1.1.0")

	prev, err := PreviousTag(root, "demo-skill", "demo-skill/v1.1.0")
	if err != nil {
		t.Fatal(err)
	}
	if prev != "demo-skill/v1.0.0" {
		t.Errorf("previous = %q", prev)
	}

	commits, err := ChangelogCommits(root, "skills/demo-skill", prev, "demo-skill/v1.1.0")
	if err != nil {
		t.Fatal(err)
	}
	if len(commits) != 1 || !strings.Contains(commits[0], "update demo skill") {
		t.Errorf("commits = %#v", commits)
	}

	all, err := ChangelogCommits(root, "skills/demo-skill", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 {
		t.Errorf("all commits = %#v", all)
	}

	if _, err := ChangelogCommits(t.TempDir(), ".", "", ""); err == nil {
		t.Fatal("expected git log error outside a repository")
	}

	missing, err := PreviousTag(t.TempDir(), "demo-skill", "")
	if err != nil || missing != "" {
		t.Errorf("PreviousTag outside repo = %q, %v", missing, err)
	}
	if missing, _ := PreviousTag(root, "missing", ""); missing != "" {
		t.Errorf("missing skill tag = %q", missing)
	}
}

func TestMatchExclude(t *testing.T) {
	patterns := []string{"evals/**", "tests/**", "**/*_test.*", "*.tmp", "assets/[ab].png", "docs/?.md"}
	cases := map[string]bool{
		"evals/case.yaml":        true,
		"evals/nested/deep.yaml": true,
		"tests/foo_test.go":      true,
		"foo_test.go":            true,
		"deep/dir/foo_test.go":   true,
		"scripts/run.sh":         false,
		"notes.tmp":              true,
		"sub/notes.tmp":          false,
		"assets/a.png":           true,
		"assets/c.png":           false,
		"docs/x.md":              true,
		"docs/xy.md":             false,
		"references/guide.md":    false,
	}
	for path, want := range cases {
		if got := MatchExclude(path, patterns); got != want {
			t.Errorf("MatchExclude(%q) = %v, want %v", path, got, want)
		}
	}
	if MatchExclude("x", []string{"["}) {
		t.Error("invalid pattern should not match")
	}
	if !MatchExclude("a.md", []string{"**/*.md"}) {
		t.Error("**/*.md should match a root file")
	}
}

func writeFixtureSkill(t *testing.T) (root, skillDir string) {
	t.Helper()
	root = t.TempDir()
	skillDir = filepath.Join(root, "skills", "demo-skill")
	for _, dir := range []string{
		filepath.Join(skillDir, "references"),
		filepath.Join(skillDir, "scripts"),
		filepath.Join(skillDir, "evals"),
		filepath.Join(skillDir, "tests"),
	} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	content := "---\nname: demo-skill\ndescription: " + goodDescription + "\n---\n\n# Demo\n\nRead [guide](references/guide.md) and `scripts/run.sh`.\n"
	files := map[string]struct {
		content string
		mode    os.FileMode
	}{
		"SKILL.md":               {content, 0o644},
		"references/guide.md":    {"guide\n", 0o644},
		"scripts/run.sh":         {"#!/usr/bin/env sh\necho hi\n", 0o755},
		"evals/case.yaml":        {"case: 1\n", 0o644},
		"tests/behavior_test.go": {"package tests\n", 0o644},
		"unit_test.go":           {"package unit\n", 0o644},
		"notes.txt":              {"notes\n", 0o644},
	}
	for rel, file := range files {
		path := filepath.Join(skillDir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(file.content), file.mode); err != nil {
			t.Fatal(err)
		}
	}
	return root, skillDir
}

func zipNames(t *testing.T, path string) []string {
	t.Helper()
	reader, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = reader.Close() }()
	var names []string
	for _, file := range reader.File {
		names = append(names, file.Name)
	}
	sort.Strings(names)
	return names
}

func tarNames(t *testing.T, path string) []string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	gz, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = gz.Close() }()
	reader := tar.NewReader(gz)
	var names []string
	for {
		header, err := reader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		names = append(names, header.Name)
	}
	sort.Strings(names)
	return names
}

func TestBuildBundle(t *testing.T) {
	root, skillDir := writeFixtureSkill(t)
	before, err := os.ReadFile(filepath.Join(skillDir, "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}

	bundle, err := BuildBundle(BuildOptions{
		Root:       root,
		SkillDir:   skillDir,
		SkillName:  "demo-skill",
		RelPath:    "skills/demo-skill",
		Version:    "v0.0.0-snapshot",
		Tag:        "v0.0.0-snapshot",
		Snapshot:   true,
		DistDir:    filepath.Join(root, "dist"),
		Exclude:    []string{"evals/**", "tests/**", "**/*_test.*"},
		LintConfig: testLintConfig(),
		Project:    "demo",
	})
	if err != nil {
		t.Fatalf("BuildBundle: %v", err)
	}
	if bundle.ZipPath != filepath.Join(root, "dist", "demo-skill_v0.0.0-snapshot.zip") {
		t.Errorf("ZipPath = %q", bundle.ZipPath)
	}

	want := []string{
		"demo-skill/SKILL.md",
		"demo-skill/notes.txt",
		"demo-skill/references/guide.md",
		"demo-skill/scripts/run.sh",
	}
	if got := zipNames(t, bundle.ZipPath); !reflect.DeepEqual(got, want) {
		t.Errorf("zip names = %#v, want %#v", got, want)
	}
	if got := tarNames(t, bundle.TarPath); !reflect.DeepEqual(got, want) {
		t.Errorf("tar names = %#v, want %#v", got, want)
	}
	for _, name := range append(zipNames(t, bundle.ZipPath), tarNames(t, bundle.TarPath)...) {
		if strings.Contains(name, "evals/") || strings.Contains(name, "tests/") || strings.HasSuffix(name, "_test.go") {
			t.Errorf("excluded file archived: %s", name)
		}
		if !strings.HasPrefix(name, "demo-skill/") {
			t.Errorf("missing top-level directory: %s", name)
		}
	}

	// Checksums must match the archives byte for byte.
	checksums, err := os.ReadFile(bundle.ChecksumsPath)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(checksums)), "\n")
	if len(lines) != 2 {
		t.Fatalf("checksums = %q", checksums)
	}
	for _, archive := range []string{bundle.ZipPath, bundle.TarPath} {
		data, err := os.ReadFile(archive)
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(data)
		wantLine := hex.EncodeToString(sum[:]) + "  " + filepath.Base(archive)
		found := false
		for _, line := range lines {
			if line == wantLine {
				found = true
			}
		}
		if !found {
			t.Errorf("checksum for %s missing: %q", archive, checksums)
		}
	}

	changelog, err := os.ReadFile(bundle.ChangelogPath)
	if err != nil {
		t.Fatal(err)
	}
	changelogText := string(changelog)
	for _, wantText := range []string{
		"## Install via skills.sh",
		"npx skills add demo@v0.0.0-snapshot --skill demo-skill",
		"## Changes",
	} {
		if !strings.Contains(changelogText, wantText) {
			t.Errorf("changelog missing %q:\n%s", wantText, changelogText)
		}
	}

	// Release must not touch SKILL.md.
	after, err := os.ReadFile(filepath.Join(skillDir, "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Error("SKILL.md changed during bundling")
	}

	// Script mode must survive into the archives. Windows has no POSIX execute
	// bit, so the archive cannot carry one there.
	if runtime.GOOS != "windows" {
		zipReader, err := zip.OpenReader(bundle.ZipPath)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = zipReader.Close() }()
		for _, file := range zipReader.File {
			if file.Name == "demo-skill/scripts/run.sh" && file.Mode().Perm()&0o111 == 0 {
				t.Errorf("script mode lost: %o", file.Mode())
			}
		}
	}
}

func testLintConfig() config.LintConfig {
	return config.Default().Skill.Lint
}

func TestBuildBundleLintGate(t *testing.T) {
	root := t.TempDir()
	skillDir := filepath.Join(root, "skills", "broken-skill")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatal(err)
	}
	content := "---\nname: broken-skill\ndescription: " + goodDescription + "\n---\n\nRead [missing](references/missing.md).\n"
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := BuildBundle(BuildOptions{
		Root:       root,
		SkillDir:   skillDir,
		SkillName:  "broken-skill",
		RelPath:    "skills/broken-skill",
		Version:    "v1.0.0",
		DistDir:    filepath.Join(root, "dist"),
		LintConfig: testLintConfig(),
	})
	if err == nil || !strings.Contains(err.Error(), "lint gate failed") || !strings.Contains(err.Error(), "CTX-002") {
		t.Fatalf("error = %v", err)
	}
}

func TestBuildBundleInvalidInputs(t *testing.T) {
	root, skillDir := writeFixtureSkill(t)
	base := BuildOptions{
		Root:       root,
		SkillDir:   skillDir,
		SkillName:  "demo-skill",
		RelPath:    "skills/demo-skill",
		Version:    "v1.0.0",
		DistDir:    filepath.Join(root, "dist"),
		LintConfig: testLintConfig(),
	}

	t.Run("empty skill dir", func(t *testing.T) {
		opts := base
		opts.SkillDir = ""
		if _, err := BuildBundle(opts); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("slash in name", func(t *testing.T) {
		opts := base
		opts.SkillName = "bad/name"
		if _, err := BuildBundle(opts); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("missing version", func(t *testing.T) {
		opts := base
		opts.Version = ""
		if _, err := BuildBundle(opts); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("missing skill", func(t *testing.T) {
		opts := base
		opts.SkillDir = filepath.Join(root, "missing")
		if _, err := BuildBundle(opts); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("exclude everything", func(t *testing.T) {
		opts := base
		opts.Exclude = []string{"**"}
		opts.Version = "v2.0.0"
		if _, err := BuildBundle(opts); err == nil || !strings.Contains(err.Error(), "no files") {
			t.Fatalf("error = %v", err)
		}
	})

	t.Run("default dist and name", func(t *testing.T) {
		opts := base
		opts.SkillName = ""
		opts.DistDir = ""
		opts.Version = "v3.0.0"
		bundle, err := BuildBundle(opts)
		if err != nil {
			t.Fatalf("BuildBundle: %v", err)
		}
		if bundle.SkillName != "demo-skill" || bundle.DistDir != filepath.Join(root, "dist") {
			t.Errorf("bundle = %#v", bundle)
		}
	})
}

func TestBuildBundleRootSkillSkipsGitAndDist(t *testing.T) {
	root := t.TempDir()
	skillDir := filepath.Join(root, "demo-skill")
	if err := os.MkdirAll(filepath.Join(skillDir, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(skillDir, "dist"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, ".git", "config"), []byte("gitdir\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "dist", "old.zip"), []byte("old\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	content := "---\nname: demo-skill\ndescription: " + goodDescription + "\n---\n\n# Demo\n"
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	bundle, err := BuildBundle(BuildOptions{
		Root:       skillDir,
		SkillDir:   skillDir,
		SkillName:  "demo-skill",
		RelPath:    ".",
		Version:    "v1.0.0",
		DistDir:    filepath.Join(skillDir, "dist"),
		LintConfig: testLintConfig(),
		Tag:        "demo-skill/v1.0.0",
	})
	if err != nil {
		t.Fatalf("BuildBundle: %v", err)
	}
	names := zipNames(t, bundle.ZipPath)
	if !reflect.DeepEqual(names, []string{"demo-skill/SKILL.md"}) {
		t.Errorf("names = %#v", names)
	}
}

func TestBundleWriteErrors(t *testing.T) {
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "out.zip")
	missing := filepath.Join(dir, "missing.txt")
	if err := writeZip(zipPath, "demo", []bundleEntry{{RelPath: "missing.txt", AbsPath: missing, Mode: 0o644}}); err == nil {
		t.Error("expected zip copy error")
	}
	tarPath := filepath.Join(dir, "out.tar.gz")
	if err := writeTarGz(tarPath, "demo", []bundleEntry{{RelPath: "missing.txt", AbsPath: missing, Mode: 0o644}}); err == nil {
		t.Error("expected tar stat error")
	}
	if err := writeChecksums(filepath.Join(dir, "sums.txt"), missing); err == nil {
		t.Error("expected checksum open error")
	}
	blocker := filepath.Join(dir, "blocker-dir")
	if err := os.MkdirAll(blocker, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := writeZip(blocker, "demo", nil); err == nil {
		t.Error("expected zip create error")
	}
	if err := writeTarGz(blocker, "demo", nil); err == nil {
		t.Error("expected tar create error")
	}
	if err := writeChangelog(blocker, BuildOptions{SkillName: "demo", Version: "v1.0.0"}); err == nil {
		t.Error("expected changelog write error")
	}
	if _, err := collectBundleFiles(missing, filepath.Join(dir, "dist"), nil); err == nil {
		t.Error("expected collect walk error")
	}
}

func TestBuildBundleDistCreateError(t *testing.T) {
	root, skillDir := writeFixtureSkill(t)
	blocker := filepath.Join(root, "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := BuildBundle(BuildOptions{
		Root:       root,
		SkillDir:   skillDir,
		SkillName:  "demo-skill",
		RelPath:    "skills/demo-skill",
		Version:    "v1.0.0",
		DistDir:    filepath.Join(blocker, "dist"),
		LintConfig: testLintConfig(),
	})
	if err == nil {
		t.Fatal("expected dist directory error")
	}
}

func TestUploadAssetInvalidURL(t *testing.T) {
	p := &GitHubPublisher{Token: "t"}
	err := p.uploadAsset(context.Background(), http.DefaultClient, "://bad-url", filepath.Join(t.TempDir(), "missing"))
	if err == nil {
		t.Fatal("expected error")
	}
}
