package inspect

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/agore-dev/agore-skill/internal/skill"
)

func TestEstimateTokens(t *testing.T) {
	cases := []struct {
		text string
		want int
	}{
		{"", 0},
		{"a", 1},
		{"abcd", 1},
		{"abcde", 2},
		{"abcdefgh", 2},
		{"你好", 3},
		{"你好 world", 5},
	}
	for _, tc := range cases {
		if got := EstimateTokens(tc.text); got != tc.want {
			t.Errorf("EstimateTokens(%q) = %d, want %d", tc.text, got, tc.want)
		}
	}
}

func makeSkillDir(t *testing.T) (string, *skill.Skill) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "demo-skill")
	if err := os.MkdirAll(filepath.Join(dir, "references"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "scripts"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	content := `---
name: demo-skill
description: Use when testing the inspect analyzer against a fixture skill.
---
# Demo

Read [guide](references/guide.md) and [logo](assets/logo.png).
Run ` + "`scripts/run.sh`" + `.
Missing [dead](references/missing.md).
`
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "references", "guide.md"), []byte("guide body\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "scripts", "run.sh"), []byte("#!/usr/bin/env sh\necho hi\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "scripts", "orphan.sh"), []byte("echo orphan\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "assets", "logo.png"), []byte("not really a png\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("plain notes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := skill.Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	s.RelPath = "skills/demo-skill"
	return dir, s
}

func TestAnalyze(t *testing.T) {
	_, s := makeSkillDir(t)
	report, err := Analyze(s)
	if err != nil {
		t.Fatalf("Analyze: %v", err)
	}
	if report.SkillName != "demo-skill" || report.SkillDir != "skills/demo-skill" {
		t.Errorf("identity = %#v", report)
	}
	if report.L1Tokens <= 0 || report.L2Tokens <= 0 || report.L2Lines <= 0 {
		t.Errorf("context = %#v", report)
	}
	if !reflect.DeepEqual(report.BrokenRefs, []string{"references/missing.md"}) {
		t.Errorf("BrokenRefs = %#v", report.BrokenRefs)
	}
	if !reflect.DeepEqual(report.OrphanFiles, []string{"scripts/orphan.sh"}) {
		t.Errorf("OrphanFiles = %#v", report.OrphanFiles)
	}

	byPath := make(map[string]FileStat)
	for _, file := range report.Files {
		byPath[file.RelPath] = file
	}
	if len(byPath) != 6 {
		t.Fatalf("files = %#v", report.Files)
	}
	guide := byPath["references/guide.md"]
	if guide.Category != "references" || !guide.Referenced || !guide.Exists || guide.Tokens == 0 {
		t.Errorf("guide = %#v", guide)
	}
	script := byPath["scripts/run.sh"]
	if script.Category != "scripts" || !script.Executable || !script.HasShebang || !script.Referenced {
		t.Errorf("script = %#v", script)
	}
	orphan := byPath["scripts/orphan.sh"]
	if orphan.Executable || orphan.HasShebang {
		t.Errorf("orphan = %#v", orphan)
	}
	logo := byPath["assets/logo.png"]
	if logo.Category != "assets" || !logo.Referenced {
		t.Errorf("logo = %#v", logo)
	}
	notes := byPath["notes.txt"]
	if notes.Category != "other" || notes.Referenced {
		t.Errorf("notes = %#v", notes)
	}
	broken := byPath["references/missing.md"]
	if broken.Exists || !broken.Referenced || broken.Tokens != 0 {
		t.Errorf("broken = %#v", broken)
	}
	if report.L3TotalTokens <= 0 {
		t.Errorf("L3TotalTokens = %d", report.L3TotalTokens)
	}
}

func TestAnalyzeMissingDir(t *testing.T) {
	s := &skill.Skill{Dir: filepath.Join(t.TempDir(), "absent")}
	if _, err := Analyze(s); err == nil {
		t.Fatal("expected error")
	}
	if _, err := Analyze(nil); err == nil {
		t.Fatal("expected nil skill error")
	}
}

func TestAnalyzeSkipsGitDirAndUsesFallbacks(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, ".git", "objects"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".git", "config"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("# no frontmatter\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := skill.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	s.Dir = dir
	s.RelPath = ""
	report, err := Analyze(s)
	if err != nil {
		t.Fatal(err)
	}
	if report.SkillName != filepath.Base(dir) || report.SkillDir != filepath.Base(dir) {
		t.Errorf("fallbacks = %#v", report)
	}
	for _, file := range report.Files {
		if file.RelPath == ".git/config" {
			t.Errorf(".git file was scanned: %#v", file)
		}
	}
}

func TestCategoryAndCountLines(t *testing.T) {
	cases := map[string]string{
		"references/a.md":    "references",
		"scripts/a.sh":       "scripts",
		"assets/a.png":       "assets",
		"evals/a.yaml":       "other",
		"SKILL-extra.md":     "other",
		"references":         "other",
		"references/a/b.md":  "references",
		"assets/logo/icon.p": "assets",
	}
	for path, want := range cases {
		if got := category(path); got != want {
			t.Errorf("category(%q) = %q, want %q", path, got, want)
		}
	}
	if countLines("") != 0 || countLines("a\n") != 1 || countLines("a\nb") != 2 {
		t.Error("countLines mismatch")
	}
}
