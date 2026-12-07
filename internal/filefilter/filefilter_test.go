package filefilter

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMatchAny(t *testing.T) {
	patterns := []string{"evals/**", "tests/**", "**/*_test.*", "*.tmp", "assets/[ab].png", "docs/?.md", "./scripts/*.sh", `file\*.md`}
	cases := map[string]bool{
		"evals/case.yaml":        true,
		"evals/nested/deep.yaml": true,
		"tests/foo_test.go":      true,
		"foo_test.go":            true,
		"deep/dir/foo_test.go":   true,
		"scripts/run.sh":         true,
		"scripts/nested/run.sh":  false,
		"notes.tmp":              true,
		"sub/notes.tmp":          false,
		"assets/a.png":           true,
		"assets/c.png":           false,
		"docs/x.md":              true,
		"docs/xy.md":             false,
		"file*.md":               true,
		"references/guide.md":    false,
	}
	for path, want := range cases {
		if got := MatchAny(path, patterns); got != want {
			t.Errorf("MatchAny(%q) = %v, want %v", path, got, want)
		}
	}
	if MatchAny("x", []string{"["}) {
		t.Error("invalid pattern should not match")
	}
	if MatchAny("x", []string{""}) {
		t.Error("empty pattern should not match")
	}
}

func TestFilterSkipRootLevel(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, ".gitignore", "# comment\n!keep.log\n*.log\nnodes/\nbuild/out.txt\n/rootonly.txt\ndocs/?.md\n")
	filter := New(dir, dir, []string{"evals/**"})

	cases := map[string]bool{
		".":                  false,
		".git":               true,
		".DS_Store":          true,
		".env":               true,
		"agore.yaml":         true,
		"dist":               true,
		"dist/old.zip":       true,
		"debug.log":          true,
		"sub/debug.log":      true,
		"keep.log":           true,
		"nodes/x":            true,
		"sub/nodes/x":        true,
		"build/out.txt":      true,
		"rootonly.txt":       true,
		"sub/rootonly.txt":   false,
		"docs/a.md":          true,
		"docs/ab.md":         false,
		"evals/case.yaml":    true,
		"references/keep.md": false,
	}
	for rel, want := range cases {
		if got := filter.Skip(rel, false); got != want {
			t.Errorf("Skip(%q) = %v, want %v", rel, got, want)
		}
	}
	if !filter.Skip("nodes", true) {
		t.Error("directory-only rule did not match the directory")
	}
	if filter.Skip("nodes", false) {
		t.Error("directory-only rule matched a regular file with the same name")
	}
}

func TestFilterNestedSkillAndEmptyRoot(t *testing.T) {
	root := t.TempDir()
	skillDir := filepath.Join(root, "skills", "demo")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, root, ".gitignore", "*.log\n")
	write(t, skillDir, ".gitignore", "tmp/\n")

	filter := New(root, skillDir, nil)
	for rel, want := range map[string]bool{
		"tmp/x":              true,
		"nested/tmp/x":       true,
		"debug.log":          true,
		"references/keep.md": false,
	} {
		if got := filter.Skip(rel, false); got != want {
			t.Errorf("Skip(%q) = %v, want %v", rel, got, want)
		}
	}

	cleanSkill := t.TempDir()
	emptyRoot := New("", cleanSkill, nil)
	if emptyRoot.skillRel != "." {
		t.Errorf("skillRel = %q, want .", emptyRoot.skillRel)
	}
	if emptyRoot.Skip("tmp/x", false) {
		t.Error("without a skill .gitignore, tmp/x should pass")
	}
}

func TestFilterTabAndBackslashPaths(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, ".gitignore", "cache/\n")
	filter := New(dir, dir, []string{"**/*_test.*"})
	if !filter.Skip(filepath.Join("cache", "file.bin"), false) {
		t.Error("backslash-separated path was not cleaned")
	}
	if !filter.Skip("./cache/file.bin", false) {
		t.Error("dot-prefixed path was not cleaned")
	}
	if !filter.Skip("x/y_test.go", false) {
		t.Error("exclude glob did not match")
	}
	if filter.Skip("", false) {
		t.Error("empty path should not be skipped")
	}
}

func TestReadIgnoreMissingAndEmptyPatterns(t *testing.T) {
	if rules := readIgnore(filepath.Join(t.TempDir(), "missing")); len(rules) != 0 {
		t.Errorf("rules = %#v", rules)
	}
	dir := t.TempDir()
	write(t, dir, ".gitignore", "\n  \n# c\n/\n")
	if rules := readIgnore(filepath.Join(dir, ".gitignore")); len(rules) != 0 {
		t.Errorf("rules = %#v", rules)
	}
}

func write(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
