package release

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"io"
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
		{"diataxis/v1.2.0", names, ParsedTag{"diataxis", "v1.2.0"}, false},
		{"alpha/v0.0.0", nil, ParsedTag{"alpha", "v0.0.0"}, false},
		{"alpha/v1.2.3-rc.1+build.5", names, ParsedTag{"alpha", "v1.2.3-rc.1+build.5"}, false},
		{"diataxis/v1.2.3-rc.1", names, ParsedTag{"diataxis", "v1.2.3-rc.1"}, false},
		{"v1.2.3-rc.1", []string{"alpha"}, ParsedTag{"alpha", "v1.2.3-rc.1"}, false},
		{"v2.3.4", []string{"alpha"}, ParsedTag{"alpha", "v2.3.4"}, false},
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
				t.Errorf("ParseReleaseTag(%q) expected error", tc.tag)
			}
			continue
		}
		if err != nil || got != tc.want {
			t.Errorf("ParseReleaseTag(%q) = %#v, %v want %#v", tc.tag, got, err, tc.want)
		}
	}
	if !IsSemver("v1.0.0-rc.1") || !IsSemver("v1.2.3-rc.1+build.5") || !IsSemver("v1.2.3") || IsSemver("1.2.3") {
		t.Error("IsSemver mismatch")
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
	if RepoSlug("", "fallback/name") != "fallback/name" || RepoSlug("  ", "") != "" {
		t.Error("RepoSlug fallback mismatch")
	}
}

func TestMatchExclude(t *testing.T) {
	patterns := []string{"evals/**", "tests/**", "**/*_test.*", "*.tmp", "assets/[ab].png", "docs/?.md"}
	cases := map[string]bool{
		"evals/case.yaml": true, "evals/nested/deep.yaml": true, "tests/foo_test.go": true, "foo_test.go": true,
		"deep/dir/foo_test.go": true, "scripts/run.sh": false, "notes.tmp": true, "sub/notes.tmp": false,
		"assets/a.png": true, "assets/c.png": false, "docs/x.md": true, "docs/xy.md": false, "references/guide.md": false,
	}
	for path, want := range cases {
		if got := MatchExclude(path, patterns); got != want {
			t.Errorf("MatchExclude(%q) = %v, want %v", path, got, want)
		}
	}
	if MatchExclude("x", []string{"["}) || !MatchExclude("a.md", []string{"**/*.md"}) {
		t.Error("MatchExclude edge mismatch")
	}
}

func gitRun(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com", "GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func writeFixtureSkill(t *testing.T) (string, string) {
	t.Helper()
	root := t.TempDir()
	skillDir := filepath.Join(root, "skills", "demo-skill")
	for _, dir := range []string{"references", "scripts", "evals", "tests"} {
		if err := os.MkdirAll(filepath.Join(skillDir, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	content := "---\nname: demo-skill\ndescription: " + goodDescription + "\n---\n\n# Demo\n\nRead [guide](references/guide.md) and `scripts/run.sh`.\n"
	files := map[string]struct {
		content string
		mode    os.FileMode
	}{
		"SKILL.md": {content, 0o644}, "references/guide.md": {"guide\n", 0o644},
		"scripts/run.sh": {"#!/usr/bin/env sh\necho hi\n", 0o755}, "evals/case.yaml": {"case: 1\n", 0o644},
		"tests/behavior_test.go": {"package tests\n", 0o644}, "unit_test.go": {"package unit\n", 0o644},
		"notes.txt": {"notes\n", 0o644},
	}
	for rel, file := range files {
		path := filepath.Join(skillDir, filepath.FromSlash(rel))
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

func testLintConfig() config.LintConfig { return config.Default().Skill.Lint }

func TestBuildBundle(t *testing.T) {
	root, skillDir := writeFixtureSkill(t)
	before, _ := os.ReadFile(filepath.Join(skillDir, "SKILL.md"))
	bundle, err := BuildBundle(BuildOptions{
		Root: root, SkillDir: skillDir, SkillName: "demo-skill", RelPath: "skills/demo-skill",
		Version: "v0.0.0-snapshot", Tag: "v0.0.0-snapshot", Snapshot: true,
		DistDir: filepath.Join(root, "dist"), Exclude: []string{"evals/**", "tests/**", "**/*_test.*"},
		LintConfig: testLintConfig(), Project: "demo",
	})
	if err != nil {
		t.Fatal(err)
	}
	if bundle.ZipPath != filepath.Join(root, "dist", "demo-skill_v0.0.0-snapshot.zip") {
		t.Errorf("ZipPath = %q", bundle.ZipPath)
	}
	want := []string{"demo-skill/SKILL.md", "demo-skill/notes.txt", "demo-skill/references/guide.md", "demo-skill/scripts/run.sh"}
	if got := zipNames(t, bundle.ZipPath); !reflect.DeepEqual(got, want) {
		t.Errorf("zip = %#v", got)
	}
	if got := tarNames(t, bundle.TarPath); !reflect.DeepEqual(got, want) {
		t.Errorf("tar = %#v", got)
	}
	checksums, _ := os.ReadFile(bundle.ChecksumsPath)
	for _, archive := range []string{bundle.ZipPath, bundle.TarPath, bundle.ChangelogPath} {
		data, _ := os.ReadFile(archive)
		sum := sha256.Sum256(data)
		wantLine := hex.EncodeToString(sum[:]) + "  " + filepath.Base(archive)
		if !strings.Contains(string(checksums), wantLine) {
			t.Errorf("checksum missing %q in %q", wantLine, checksums)
		}
	}
	// Checksums are computed while streaming, so re-reading archives is not
	// required and the changelog participates in the manifest.
	if !strings.Contains(string(checksums), filepath.Base(bundle.ChangelogPath)) {
		t.Errorf("changelog not checksummed: %q", checksums)
	}
	changelog, _ := os.ReadFile(bundle.ChangelogPath)
	for _, text := range []string{"## Install via skills.sh", "npx skills add owner/repo@v0.0.0-snapshot --skill demo-skill", "## Changes"} {
		if !strings.Contains(string(changelog), text) {
			t.Errorf("changelog missing %q:\n%s", text, changelog)
		}
	}
	after, _ := os.ReadFile(filepath.Join(skillDir, "SKILL.md"))
	if string(before) != string(after) {
		t.Error("SKILL.md changed during bundling")
	}
	if runtime.GOOS != "windows" {
		reader, err := zip.OpenReader(bundle.ZipPath)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = reader.Close() }()
		for _, file := range reader.File {
			if file.Name == "demo-skill/scripts/run.sh" && file.Mode().Perm()&0o111 == 0 {
				t.Errorf("script mode lost: %o", file.Mode())
			}
		}
	}
}

func TestBuildBundleLintGateAndCleanTiming(t *testing.T) {
	root := t.TempDir()
	skillDir := filepath.Join(root, "skills", "broken-skill")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatal(err)
	}
	content := "---\nname: broken-skill\ndescription: " + goodDescription + "\n---\n\nRead [missing](references/missing.md).\n"
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	dist := filepath.Join(root, "dist")
	if err := os.MkdirAll(dist, 0o755); err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(dist, "old.txt")
	if err := os.WriteFile(old, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := BuildBundle(BuildOptions{
		Root: root, SkillDir: skillDir, SkillName: "broken-skill", RelPath: "skills/broken-skill",
		Version: "v1.0.0", DistDir: dist, Clean: true, LintConfig: testLintConfig(),
	})
	if err == nil || !strings.Contains(err.Error(), "lint gate failed") || !strings.Contains(err.Error(), "CTX-002") {
		t.Fatalf("lint gate error = %v", err)
	}
	if _, statErr := os.Stat(old); statErr != nil {
		t.Fatalf("S5 --clean removed dist before lint gate: %v", statErr)
	}
	// Strict warning blocks release (S6).
	root2, skillDir2 := writeFixtureSkill(t)
	strict := testLintConfig()
	strict.Strict = true
	shortRoot := filepath.Join(root2, "skills", "warn-skill")
	if err := os.MkdirAll(shortRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(shortRoot, "SKILL.md"), []byte("---\nname: warn-skill\ndescription: Use when short.\n---\nbody\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = BuildBundle(BuildOptions{Root: root2, SkillDir: shortRoot, SkillName: "warn-skill", RelPath: "skills/warn-skill", Version: "v1.0.0", LintConfig: strict})
	if err == nil || !strings.Contains(err.Error(), "TRIG-001") {
		t.Fatalf("strict lint gate error = %v", err)
	}
	_ = skillDir2
}

func TestBuildBundleInvalidInputsAndRootSkill(t *testing.T) {
	root, skillDir := writeFixtureSkill(t)
	base := BuildOptions{Root: root, SkillDir: skillDir, SkillName: "demo-skill", RelPath: "skills/demo-skill", Version: "v1.0.0", DistDir: filepath.Join(root, "dist"), LintConfig: testLintConfig(), Exclude: []string{"evals/**", "tests/**", "**/*_test.*"}}
	cases := []struct {
		name string
		mod  func(*BuildOptions)
		want string
	}{
		{"empty dir", func(o *BuildOptions) { o.SkillDir = "" }, "skill directory"},
		{"slash name", func(o *BuildOptions) { o.SkillName = "bad/name" }, "invalid skill name"},
		{"missing version", func(o *BuildOptions) { o.Version = "" }, "version is required"},
		{"missing skill", func(o *BuildOptions) { o.SkillDir = filepath.Join(root, "missing") }, "skill directory"},
		{"exclude all", func(o *BuildOptions) { o.Exclude = []string{"**"}; o.Version = "v2.0.0" }, "no files"},
	}
	for _, tc := range cases {
		opts := base
		tc.mod(&opts)
		if _, err := BuildBundle(opts); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: err=%v", tc.name, err)
		}
	}
	opts := base
	opts.SkillName, opts.DistDir, opts.Version = "", "", "v3.0.0"
	bundle, err := BuildBundle(opts)
	if err != nil || bundle.SkillName != "demo-skill" || bundle.DistDir != filepath.Join(root, "dist") {
		t.Fatalf("defaults = %#v, %v", bundle, err)
	}
	// Root skill skips .git and dist.
	rootSkill := filepath.Join(t.TempDir(), "root-skill")
	_ = os.MkdirAll(filepath.Join(rootSkill, ".git"), 0o755)
	_ = os.MkdirAll(filepath.Join(rootSkill, "dist"), 0o755)
	_ = os.WriteFile(filepath.Join(rootSkill, ".git", "config"), []byte("gitdir\n"), 0o644)
	_ = os.WriteFile(filepath.Join(rootSkill, "dist", "old.zip"), []byte("old\n"), 0o644)
	content := "---\nname: root-skill\ndescription: " + goodDescription + "\n---\n\n# Demo\n"
	if err := os.WriteFile(filepath.Join(rootSkill, "SKILL.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	bundle, err = BuildBundle(BuildOptions{Root: rootSkill, SkillDir: rootSkill, SkillName: "root-skill", RelPath: ".", Version: "v1.0.0", DistDir: filepath.Join(rootSkill, "dist"), LintConfig: testLintConfig()})
	if err != nil {
		t.Fatal(err)
	}
	if names := zipNames(t, bundle.ZipPath); !reflect.DeepEqual(names, []string{"root-skill/SKILL.md"}) {
		t.Errorf("root names = %#v", names)
	}
	// Symlinks are skipped.
	root3, skill3 := writeFixtureSkill(t)
	if err := os.Symlink(filepath.Join(skill3, "notes.txt"), filepath.Join(skill3, "link.md")); err == nil {
		opts := base
		opts.Root, opts.SkillDir, opts.DistDir = root3, skill3, filepath.Join(root3, "dist")
		if bundle, err := BuildBundle(opts); err != nil {
			t.Fatal(err)
		} else if strings.Contains(strings.Join(zipNames(t, bundle.ZipPath), ","), "link") {
			t.Error("symlink archived")
		}
	}
}

func TestBuildBundleChangelogPlainTagsAndErrors(t *testing.T) {
	root := filepath.Join(t.TempDir(), "root-skill")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	gitRun(t, root, "init", "-b", "main")
	if err := os.WriteFile(filepath.Join(root, "SKILL.md"), []byte("---\nname: root-skill\ndescription: "+goodDescription+"\n---\n\nbody\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitRun(t, root, "add", ".")
	gitRun(t, root, "commit", "-m", "first commit")
	gitRun(t, root, "tag", "v1.0.0")
	if err := os.WriteFile(filepath.Join(root, "guide.md"), []byte("guide\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitRun(t, root, "add", ".")
	gitRun(t, root, "commit", "-m", "second commit")
	gitRun(t, root, "tag", "v1.1.0")
	bundle, err := BuildBundle(BuildOptions{Root: root, SkillDir: root, SkillName: "root-skill", RelPath: ".", Version: "v1.1.0", Tag: "v1.1.0", DistDir: filepath.Join(root, "dist"), LintConfig: testLintConfig(), Repository: "owner/repo"})
	if err != nil {
		t.Fatal(err)
	}
	content, _ := os.ReadFile(bundle.ChangelogPath)
	if !strings.Contains(string(content), "second commit") || strings.Contains(string(content), "first commit") {
		t.Errorf("S7 plain tag changelog wrong:\n%s", content)
	}
}

func TestBundleWriteErrors(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file.txt")
	if err := os.WriteFile(file, []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := writeArchives(filepath.Join(dir, "blocker", "x"), filepath.Join(dir, "out.tar.gz"), "demo", nil); err == nil {
		t.Error("expected zip create error")
	}
	blocker := filepath.Join(dir, "blocker")
	if err := os.MkdirAll(blocker, 0o755); err != nil {
		t.Fatal(err)
	}
	// Zip temp is created in the parent dir; make tar target directory
	// unavailable via a missing parent path.
	if _, _, err := writeArchives(filepath.Join(dir, "out.zip"), filepath.Join(dir, "missing-dir", "out.tar.gz"), "demo", nil); err == nil {
		t.Error("expected tar create error")
	}
	if _, _, err := writeArchives(filepath.Join(dir, "out.zip"), filepath.Join(dir, "out.tar.gz"), "demo", []bundleEntry{{RelPath: "missing", AbsPath: filepath.Join(dir, "missing"), Mode: 0o644}}); err == nil {
		t.Error("expected open error")
	}
	tempsBefore, _ := filepath.Glob(filepath.Join(dir, ".agore-*"))
	if len(tempsBefore) != 0 {
		t.Errorf("temporary archives leaked: %#v", tempsBefore)
	}
	if err := writeChecksums(blocker, []checksumEntry{{name: "x", sum: "00"}}); err == nil {
		t.Error("expected checksum error")
	}
	// A tag that is not on HEAD must fail non-snapshot builds.
	rootTag, skillTagDir := writeFixtureSkill(t)
	if _, _, err := writeArchives(filepath.Join(rootTag, "a.zip"), filepath.Join(rootTag, "a.tar.gz"), "demo", nil); err != nil {
		t.Fatal(err)
	}
	_, err := BuildBundle(BuildOptions{Root: rootTag, SkillDir: skillTagDir, SkillName: "demo-skill", RelPath: "skills/demo-skill", Version: "v1.0.0", Tag: "demo-skill/v1.0.0", LintConfig: testLintConfig()})
	if err == nil || !strings.Contains(err.Error(), "verify tag") {
		t.Errorf("non-head tag error = %v", err)
	}
	if err := writeChangelog(blocker, BuildOptions{SkillName: "demo", Version: "v1.0.0"}); err == nil {
		t.Error("expected changelog write error")
	}
}
