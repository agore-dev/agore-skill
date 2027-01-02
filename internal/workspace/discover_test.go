package workspace

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/agore-dev/agore-skill/internal/skill"
)

func writeSkill(t *testing.T, dir, name string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	content := "---\nname: " + name + "\ndescription: Use when testing workspace discovery for this fixture.\n---\n\n# " + name + "\n"
	if err := os.WriteFile(filepath.Join(dir, SkillFile), []byte(content), 0o644); err != nil {
		t.Fatal(err)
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

func TestDiscoverLayouts(t *testing.T) {
	root := t.TempDir()
	writeSkill(t, root, "root-skill")
	writeSkill(t, filepath.Join(root, "skills", "zeta"), "zeta")
	writeSkill(t, filepath.Join(root, "skills", "alpha"), "alpha")
	writeSkill(t, filepath.Join(root, "skills", "alpha", "nested"), "nested")
	if err := os.MkdirAll(filepath.Join(root, "skills", "empty"), 0o755); err != nil {
		t.Fatal(err)
	}
	targets, err := Discover(root, []string{"skills/zeta", "skills/*", "."})
	if err != nil {
		t.Fatal(err)
	}
	var rels []string
	for _, target := range targets {
		rels = append(rels, target.RelPath)
		if !filepath.IsAbs(target.Dir) {
			t.Errorf("Dir not absolute: %q", target.Dir)
		}
	}
	want := []string{".", "skills/alpha", "skills/zeta"}
	if !reflect.DeepEqual(rels, want) {
		t.Errorf("rels = %#v, want %#v", rels, want)
	}
	if targets[0].Name != filepath.Base(root) {
		t.Errorf("root name = %q", targets[0].Name)
	}
}

func TestDiscoverErrorsAndEdgeCases(t *testing.T) {
	root := t.TempDir()
	if _, err := Discover(root, []string{"["}); err == nil {
		t.Fatal("expected invalid pattern error")
	}
	if _, err := Discover(root, []string{"~/skills"}); err == nil || !strings.Contains(err.Error(), "home-relative") {
		t.Fatalf("home error = %v", err)
	}
	if targets, err := Discover(root, []string{""}); err != nil || len(targets) != 0 {
		t.Fatalf("empty pattern = %#v, %v", targets, err)
	}
	other := t.TempDir()
	writeSkill(t, filepath.Join(other, "outside"), "outside")
	if _, err := Discover(root, []string{filepath.Join(other, "*")}); err == nil || !strings.Contains(err.Error(), "relative") {
		t.Fatalf("absolute pattern error = %v", err)
	}
	if _, err := Discover(root, []string{"../" + filepath.Base(other) + "/*"}); err == nil || !strings.Contains(err.Error(), "..") {
		t.Fatalf("traversal pattern error = %v", err)
	}
	if err := os.Symlink(other, filepath.Join(root, "linked")); err == nil {
		if targets, err := Discover(root, []string{"linked"}); err != nil || len(targets) != 0 {
			t.Fatalf("symlink target = %#v, %v", targets, err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "plain.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "missing"), filepath.Join(root, "broken")); err == nil {
		if targets, err := Discover(root, []string{"*"}); err != nil || len(targets) != 0 {
			t.Fatalf("broken/non-dir matched = %#v, %v", targets, err)
		}
	}
	if targets, err := Discover(root, nil); err != nil || len(targets) != 0 {
		t.Fatalf("default patterns = %#v, %v", targets, err)
	}
}

func TestSelect(t *testing.T) {
	root := t.TempDir()
	writeSkill(t, filepath.Join(root, "skills", "alpha"), "alpha")
	writeSkill(t, filepath.Join(root, "skills", "beta"), "beta")
	writeSkill(t, filepath.Join(root, "extra", "gamma"), "gamma")
	patterns := []string{"skills/*"}
	all, err := Select(root, patterns, nil)
	if err != nil || len(all) != 2 {
		t.Fatalf("all = %#v, %v", all, err)
	}
	for _, targets := range [][]string{{"beta"}, {"skills/alpha"}, {filepath.Join("extra", "gamma", SkillFile)}, {filepath.Join(root, "skills", "alpha")}, {"alpha", "skills/alpha", ""}} {
		selected, err := Select(root, patterns, targets)
		if err != nil || len(selected) != 1 {
			t.Errorf("Select(%#v) = %#v, %v", targets, selected, err)
		}
	}
	if _, err := Select(root, patterns, []string{"missing"}); err == nil {
		t.Fatal("expected missing target error")
	}
	empty := filepath.Join(root, "not-a-skill")
	if err := os.MkdirAll(empty, 0o755); err != nil {
		t.Fatal(err)
	}
	explicitEmpty, err := Select(root, patterns, []string{"not-a-skill"})
	if err != nil || len(explicitEmpty) != 1 || explicitEmpty[0].Name != "not-a-skill" {
		t.Fatalf("explicit directory without entry = %#v, %v", explicitEmpty, err)
	}
}

func TestFilterChanged(t *testing.T) {
	targets := []Target{{Name: "root", RelPath: "."}, {Name: "alpha", RelPath: "skills/alpha"}, {Name: "beta", RelPath: "skills/beta"}}
	filtered := FilterChanged(targets, []string{"skills/alpha/references/guide.md"})
	if len(filtered) != 2 || filtered[0].Name != "root" || filtered[1].Name != "alpha" {
		t.Fatalf("filtered = %#v", filtered)
	}
	if got := FilterChanged(targets, nil); len(got) != 0 {
		t.Errorf("nil files = %#v", got)
	}
	for _, file := range []string{".github/workflows/ci.yml", "README.md", "README.zh-CN.md", "README.zh.md", "agore.yaml"} {
		if got := FilterChanged(targets[:1], []string{file}); len(got) != 0 {
			t.Errorf("root skill matched non-skill change %q: %#v", file, got)
		}
	}
	if got := FilterChanged(targets[:1], []string{"SKILL.md"}); len(got) != 1 {
		t.Errorf("root skill did not match SKILL.md: %#v", got)
	}
}

func TestChangedFilesAndFilter(t *testing.T) {
	root := t.TempDir()
	gitRun(t, root, "init", "-b", "main")
	writeSkill(t, filepath.Join(root, "skills", "alpha"), "alpha")
	writeSkill(t, filepath.Join(root, "skills", "beta"), "beta")
	gitRun(t, root, "add", ".")
	gitRun(t, root, "commit", "-m", "base")
	gitRun(t, root, "checkout", "-b", "feature")
	if err := os.WriteFile(filepath.Join(root, "skills", "alpha", "extra.md"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitRun(t, root, "add", ".")
	gitRun(t, root, "commit", "-m", "change alpha")
	files, err := ChangedFiles(root, "main")
	if err != nil || !reflect.DeepEqual(files, []string{"skills/alpha/extra.md"}) {
		t.Fatalf("files = %#v, %v", files, err)
	}
	targets, _ := Discover(root, []string{"skills/*"})
	if filtered := FilterChanged(targets, files); len(filtered) != 1 || filtered[0].Name != "alpha" {
		t.Fatalf("filtered = %#v", filtered)
	}
	if _, err := ChangedFiles(root, "missing-base"); err == nil {
		t.Fatal("expected missing base error")
	}
	if _, err := ChangedFiles(t.TempDir(), "main"); err == nil {
		t.Fatal("expected error outside a git repository")
	}
}

func TestDiscoverSkipsBrokenAndNonSkillMatches(t *testing.T) {
	root := t.TempDir()
	broken := filepath.Join(root, "broken")
	if err := os.Symlink(filepath.Join(root, "does-not-exist"), broken); err != nil {
		t.Skipf("symlink unsupported: %v", err)
	}
	plain := filepath.Join(root, "plain")
	if err := os.MkdirAll(plain, 0o755); err != nil {
		t.Fatal(err)
	}
	targets, err := Discover(root, []string{"*"})
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if len(targets) != 0 {
		t.Errorf("targets = %#v", targets)
	}
}

func TestDiscoverMatchesRegularFilesAndSkipsThem(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "plain.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	targets, err := Discover(root, []string{"*"})
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if len(targets) != 0 {
		t.Errorf("targets = %#v", targets)
	}
}

func TestDiscoverRootAndSkillsSorting(t *testing.T) {
	root := t.TempDir()
	writeSkill(t, root, "root")
	writeSkill(t, filepath.Join(root, "skills", "alpha"), "alpha")
	writeSkill(t, filepath.Join(root, "skills", "beta"), "beta")
	// Reversed input order must still put the root skill first and siblings in
	// lexicographic order.
	targets, err := Discover(root, []string{"skills/beta", "skills/alpha", "."})
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	var rels []string
	for _, target := range targets {
		rels = append(rels, target.RelPath)
	}
	want := []string{".", "skills/alpha", "skills/beta"}
	if !reflect.DeepEqual(rels, want) {
		t.Fatalf("rels = %#v, want %#v", rels, want)
	}
}

func writeEntry(t *testing.T, dir, fileName, name string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	content := "---\nname: " + name + "\ndescription: Use when testing entry file discovery for this fixture.\n---\n\n# " + name + "\n"
	if err := os.WriteFile(filepath.Join(dir, fileName), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func caseSensitiveDir(t *testing.T) bool {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "case-probe"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := os.Stat(filepath.Join(dir, "CASE-PROBE"))
	return os.IsNotExist(err)
}

func TestDiscoverAcceptsLowercaseEntry(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "skills", "lowercase-only")
	writeEntry(t, dir, skill.LowercaseFileName, "lowercase-only")
	targets, err := Discover(root, []string{"skills/*"})
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if len(targets) != 1 || targets[0].RelPath != "skills/lowercase-only" {
		t.Fatalf("targets = %#v", targets)
	}
	loaded, err := skill.Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if loaded.Frontmatter.Name != "lowercase-only" {
		t.Errorf("name = %q", loaded.Frontmatter.Name)
	}
	if caseSensitiveDir(t) && loaded.FileName != skill.LowercaseFileName {
		t.Errorf("FileName = %q, want %q", loaded.FileName, skill.LowercaseFileName)
	}

	byFile, err := Select(root, []string{"skills/*"}, []string{filepath.Join("skills", "lowercase-only", skill.LowercaseFileName)})
	if err != nil || len(byFile) != 1 || byFile[0].Name != "lowercase-only" {
		t.Fatalf("Select by lowercase file = %#v, %v", byFile, err)
	}
}

func TestDiscoverPrefersUppercaseEntry(t *testing.T) {
	if !caseSensitiveDir(t) {
		t.Skip("filesystem is case-insensitive; SKILL.md and skill.md cannot coexist")
	}
	root := t.TempDir()
	dir := filepath.Join(root, "skills", "both")
	writeEntry(t, dir, skill.FileName, "both")
	writeEntry(t, dir, skill.LowercaseFileName, "other")
	loaded, err := skill.Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if loaded.FileName != skill.FileName || loaded.Frontmatter.Name != "both" {
		t.Fatalf("loaded = %#v", loaded)
	}
}

func TestDiscoverSkipsButExplicitlySelectsMissingEntry(t *testing.T) {
	root := t.TempDir()
	orphan := filepath.Join(root, "skills", "orphan")
	if err := os.MkdirAll(orphan, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(orphan, "README.md"), []byte("not a skill\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	targets, err := Discover(root, []string{"skills/*"})
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if len(targets) != 0 {
		t.Fatalf("default discovery should skip missing entries: %#v", targets)
	}
	selected, err := Select(root, []string{"skills/*"}, []string{"skills/orphan"})
	if err != nil || len(selected) != 1 || selected[0].RelPath != "skills/orphan" {
		t.Fatalf("explicit selection = %#v, %v", selected, err)
	}
}

func TestChangedFilesWithoutGitBinary(t *testing.T) {
	// Force exec.Command to fail before starting git, exercising the fallback
	// error-detail branch.
	t.Setenv("PATH", "")
	if _, err := ChangedFiles(t.TempDir(), "main"); err == nil {
		t.Fatal("expected error when git is not on PATH")
	}
}

func TestResolveWithinRootRejectsEscapesAndSymlinks(t *testing.T) {
	root := t.TempDir()
	if _, err := resolveWithinRoot(root, root); err != nil {
		t.Errorf("root rejected: %v", err)
	}
	outside := t.TempDir()
	if _, err := resolveWithinRoot(root, outside); err == nil {
		t.Error("outside path accepted")
	}
	symlink := filepath.Join(root, "link")
	if err := os.Symlink(outside, symlink); err == nil {
		if _, err := resolveWithinRoot(root, symlink); err == nil {
			t.Error("symlink path accepted")
		}
	}
	if _, err := resolveWithinRoot(root, filepath.Join(root, "missing")); err == nil {
		t.Error("missing path accepted")
	}
}
