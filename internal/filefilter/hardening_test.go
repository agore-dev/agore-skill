package filefilter

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCompileGlobErrorsAndValidation(t *testing.T) {
	for _, bad := range []string{"[", "[z-a]", "[abc", `abc\`} {
		if _, err := CompileGlob(bad); err == nil {
			t.Errorf("CompileGlob(%q) should fail", bad)
		}
		if ValidatePattern(bad) == nil {
			t.Errorf("ValidatePattern(%q) should fail", bad)
		}
	}
	if ValidatePattern("") == nil || ValidatePattern("   ") == nil {
		t.Error("empty pattern should fail validation")
	}
	if err := ValidatePattern("evals/**"); err != nil {
		t.Errorf("valid pattern rejected: %v", err)
	}
	if got, err := CompileGlob(""); err != nil || got != nil {
		t.Errorf("empty glob = %v, %v", got, err)
	}
	if !MatchAny("evals", []string{"evals/**"}) || !MatchAny("evals/a.yaml", []string{"evals/**"}) {
		t.Error("directory glob should match the directory itself and descendants")
	}
}

func TestFilterPrunesIgnoredDirectoryAndNestedGitignore(t *testing.T) {
	root := t.TempDir()
	skillDir := filepath.Join(root, "skills", "demo")
	write(t, root, ".gitignore", "*.log\n!keep.log\n")
	write(t, filepath.Join(skillDir, "nested"), ".gitignore", "*.tmp\n!important.tmp\n")
	write(t, skillDir, "nested/important.tmp", "keep")
	filter := New(root, skillDir, []string{"evals/**", "tests/**"})
	if !filter.Skip("evals", true) || !filter.Skip("tests", true) {
		t.Error("dir/** should prune the directory itself")
	}
	filter.LoadNestedIgnore("nested")
	// Because load happened after creation, evaluate with a fresh filter walk
	// style and verify negation handling.
	fresh := New(root, skillDir, []string{"evals/**"})
	fresh.LoadNestedIgnore("nested")
	if !fresh.Skip("nested/drop.tmp", false) {
		t.Error("nested .gitignore rule did not apply")
	}
	if fresh.Skip("nested/important.tmp", false) {
		t.Error("nested negation rule did not override ignore")
	}
	if !filter.Skip("debug.log", false) || !fresh.Skip("debug.log", false) {
		t.Error("root ignore mismatch")
	}
	if fresh.Skip("keep.log", false) {
		t.Error("root negation rule did not override ignore")
	}
}

func TestCacheReusesRootRules(t *testing.T) {
	root := t.TempDir()
	write(t, root, ".gitignore", "*.log\n")
	cache := NewCache(root)

	skillDir := filepath.Join(root, "skills", "demo")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatal(err)
	}
	filter := NewWithRules(root, skillDir, nil, cache)
	if !filter.Skip("x.log", false) {
		t.Error("cached root rules not applied")
	}
	otherRoot := t.TempDir()
	write(t, otherRoot, ".gitignore", "*.tmp\n")
	other := NewWithRules(otherRoot, skillDir, nil, cache)
	if !other.Skip("y.tmp", false) {
		t.Error("mismatched cache root should still load rules")
	}
}

func TestCompileGlobWrapper(t *testing.T) {
	if compileGlob("*.md") == nil || compileGlob("[") != nil || compileGlob("") != nil {
		t.Error("compileGlob wrapper mismatch")
	}
}
