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

func TestDiscoverSingleRepoRoot(t *testing.T) {
	root := t.TempDir()
	writeSkill(t, root, "root-skill")
	targets, err := Discover(root, []string{".", "skills/*"})
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if len(targets) != 1 {
		t.Fatalf("targets = %#v", targets)
	}
	if targets[0].RelPath != "." || targets[0].Name != filepath.Base(root) {
		t.Errorf("target = %#v", targets[0])
	}
	if !filepath.IsAbs(targets[0].Dir) {
		t.Errorf("Dir not absolute: %q", targets[0].Dir)
	}
}

func TestDiscoverMultiSkillDeterministicAndDeduplicated(t *testing.T) {
	root := t.TempDir()
	writeSkill(t, filepath.Join(root, "skills", "zeta"), "zeta")
	writeSkill(t, filepath.Join(root, "skills", "alpha"), "alpha")
	writeSkill(t, filepath.Join(root, "skills", "alpha", "nested"), "nested")
	// A directory without SKILL.md must be ignored.
	if err := os.MkdirAll(filepath.Join(root, "skills", "empty"), 0o755); err != nil {
		t.Fatal(err)
	}
	targets, err := Discover(root, []string{"skills/*", "skills/alpha", "."})
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	var rels []string
	for _, target := range targets {
		rels = append(rels, target.RelPath)
	}
	want := []string{"skills/alpha", "skills/zeta"}
	if !reflect.DeepEqual(rels, want) {
		t.Errorf("rels = %#v, want %#v", rels, want)
	}
}

func TestDiscoverEmptyAndInvalidPatterns(t *testing.T) {
	root := t.TempDir()
	targets, err := Discover(root, []string{"skills/*"})
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if len(targets) != 0 {
		t.Errorf("targets = %#v", targets)
	}
	if _, err := Discover(root, []string{"["}); err == nil {
		t.Fatal("expected invalid pattern error")
	}
	if _, err := Discover(root, []string{"~/skills"}); err == nil || !strings.Contains(err.Error(), "home-relative") {
		t.Fatalf("error = %v", err)
	}
	// Empty patterns fall back to defaults.
	writeSkill(t, root, "root")
	targets, err = Discover(root, nil)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if len(targets) != 1 || targets[0].RelPath != "." {
		t.Errorf("targets = %#v", targets)
	}
}

func TestDiscoverAbsolutePattern(t *testing.T) {
	root := t.TempDir()
	other := t.TempDir()
	writeSkill(t, filepath.Join(other, "outside"), "outside")
	targets, err := Discover(root, []string{filepath.Join(other, "*")})
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if len(targets) != 1 || targets[0].Name != "outside" {
		t.Fatalf("targets = %#v", targets)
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
		t.Fatalf("Select all = %#v, %v", all, err)
	}

	byName, err := Select(root, patterns, []string{"beta"})
	if err != nil || len(byName) != 1 || byName[0].Name != "beta" {
		t.Fatalf("by name = %#v, %v", byName, err)
	}

	byPath, err := Select(root, patterns, []string{"skills/alpha"})
	if err != nil || len(byPath) != 1 || byPath[0].Name != "alpha" {
		t.Fatalf("by path = %#v, %v", byPath, err)
	}

	byFile, err := Select(root, patterns, []string{filepath.Join("extra", "gamma", SkillFile)})
	if err != nil || len(byFile) != 1 || byFile[0].Name != "gamma" {
		t.Fatalf("by SKILL.md = %#v, %v", byFile, err)
	}

	absolute, err := Select(root, patterns, []string{filepath.Join(root, "skills", "alpha")})
	if err != nil || len(absolute) != 1 {
		t.Fatalf("absolute = %#v, %v", absolute, err)
	}

	dedup, err := Select(root, patterns, []string{"alpha", "skills/alpha", ""})
	if err != nil || len(dedup) != 1 {
		t.Fatalf("dedup = %#v, %v", dedup, err)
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
	targets := []Target{
		{Name: "root", Dir: "/r", RelPath: "."},
		{Name: "alpha", Dir: "/r/skills/alpha", RelPath: "skills/alpha"},
		{Name: "beta", Dir: "/r/skills/beta", RelPath: "skills/beta"},
	}
	filtered := FilterChanged(targets, []string{"docs/readme.md", "skills/alpha/references/guide.md"})
	if len(filtered) != 2 || filtered[0].Name != "root" || filtered[1].Name != "alpha" {
		t.Fatalf("filtered = %#v", filtered)
	}
	if got := FilterChanged(targets, nil); len(got) != 0 {
		t.Errorf("nil files = %#v", got)
	}
	if got := FilterChanged([]Target{{Name: "beta", RelPath: "skills/beta"}}, []string{"skills/beta/SKILL.md"}); len(got) != 1 {
		t.Errorf("direct target = %#v", got)
	}
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com",
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func TestChangedFilesAndFilter(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init", "-b", "main")
	writeSkill(t, filepath.Join(root, "skills", "alpha"), "alpha")
	writeSkill(t, filepath.Join(root, "skills", "beta"), "beta")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")

	git(t, root, "checkout", "-b", "feature")
	if err := os.WriteFile(filepath.Join(root, "skills", "alpha", "extra.md"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "change alpha")

	files, err := ChangedFiles(root, "main")
	if err != nil {
		t.Fatalf("ChangedFiles: %v", err)
	}
	if !reflect.DeepEqual(files, []string{"skills/alpha/extra.md"}) {
		t.Fatalf("files = %#v", files)
	}

	targets, err := Discover(root, []string{"skills/*"})
	if err != nil {
		t.Fatal(err)
	}
	filtered := FilterChanged(targets, files)
	if len(filtered) != 1 || filtered[0].Name != "alpha" {
		t.Fatalf("filtered = %#v", filtered)
	}
}

func TestChangedFilesIncludesWorkingTree(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init", "-b", "main")
	writeSkill(t, filepath.Join(root, "skills", "alpha"), "alpha")
	writeSkill(t, filepath.Join(root, "skills", "beta"), "beta")
	if err := os.WriteFile(filepath.Join(root, "skills", "beta", "old.md"), []byte("old\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "base")

	// Unstaged edit and untracked file.
	if err := os.WriteFile(filepath.Join(root, "skills", "alpha", "SKILL.md"), []byte("---\nname: alpha\ndescription: Use when testing working tree changes.\n---\n\nEdited.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "skills", "alpha", "untracked.md"), []byte("new\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Staged addition and rename.
	if err := os.WriteFile(filepath.Join(root, "skills", "beta", "staged.md"), []byte("staged\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, root, "add", "skills/beta/staged.md")
	git(t, root, "mv", "skills/beta/old.md", "skills/beta/new.md")

	files, err := ChangedFiles(root, "main")
	if err != nil {
		t.Fatalf("ChangedFiles: %v", err)
	}
	want := []string{
		"skills/alpha/SKILL.md",
		"skills/alpha/untracked.md",
		"skills/beta/staged.md",
		"skills/beta/new.md",
	}
	for _, path := range want {
		found := false
		for _, file := range files {
			if file == path {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("files = %#v, missing %q", files, path)
		}
	}
	if len(files) != len(want) {
		t.Errorf("files = %#v, want %d entries", files, len(want))
	}
}

func TestPorcelainChangedPaths(t *testing.T) {
	out := strings.Join([]string{
		" M skills/a/SKILL.md",
		"?? skills/a/new.md",
		"A  skills/a/staged.md",
		"R  skills/a/old.md -> skills/a/renamed.md",
		`?? "skills/a/quoted name.md"`,
		"M",
		"",
	}, "\n")
	got := porcelainChangedPaths(out)
	want := []string{
		"skills/a/SKILL.md",
		"skills/a/new.md",
		"skills/a/staged.md",
		"skills/a/renamed.md",
		"skills/a/quoted name.md",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("paths = %#v, want %#v", got, want)
	}
}

func TestChangedFilesErrorsGracefully(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init", "-b", "main")
	if _, err := ChangedFiles(root, "main"); err == nil {
		t.Fatal("expected error in repository without commits")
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
