package inspect

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/agore-dev/agore-skill/internal/config"
	"github.com/agore-dev/agore-skill/internal/skill"
)

func TestEstimateTokens(t *testing.T) {
	cases := map[string]int{"": 0, "a": 1, "abcd": 1, "abcde": 2, "abcdefgh": 2, "你好": 3, "你好 world": 5}
	for text, want := range cases {
		if got := EstimateTokens(text); got != want {
			t.Errorf("EstimateTokens(%q) = %d, want %d", text, got, want)
		}
	}
}

func makeSkillDir(t *testing.T) (string, *skill.Skill) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "demo-skill")
	for _, sub := range []string{"references", "scripts", "assets"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	content := "---\nname: demo-skill\ndescription: Use when testing the inspect analyzer against a fixture skill.\n---\n# Demo\n\nRead [guide](references/guide.md) and [logo](assets/logo.png).\nRun `scripts/run.sh`.\nMissing [dead](references/missing.md).\n"
	files := map[string]struct {
		content string
		mode    os.FileMode
	}{
		"SKILL.md":            {content, 0o644},
		"references/guide.md": {"guide body\n", 0o644},
		"scripts/run.sh":      {"#!/usr/bin/env sh\necho hi\n", 0o755},
		"scripts/orphan.sh":   {"echo orphan\n", 0o644},
		"assets/logo.png":     {"not really a png\n", 0o644},
		"notes.txt":           {"plain notes\n", 0o644},
	}
	for rel, file := range files {
		path := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.WriteFile(path, []byte(file.content), file.mode); err != nil {
			t.Fatal(err)
		}
	}
	s, err := skill.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	s.RelPath = "skills/demo-skill"
	return dir, s
}

func TestAnalyze(t *testing.T) {
	_, s := makeSkillDir(t)
	report, err := Analyze(s)
	if err != nil {
		t.Fatal(err)
	}
	if report.SkillName != "demo-skill" || report.SkillDir != "skills/demo-skill" {
		t.Errorf("identity = %#v", report)
	}
	if report.L1Tokens <= 0 || report.L2Tokens <= 0 || report.L2Lines <= 0 || report.L3TotalTokens <= 0 {
		t.Errorf("context = %#v", report)
	}
	if !reflect.DeepEqual(report.BrokenRefs, []string{"references/missing.md"}) {
		t.Errorf("broken = %#v", report.BrokenRefs)
	}
	if !reflect.DeepEqual(report.OrphanFiles, []string{"scripts/orphan.sh"}) {
		t.Errorf("orphans = %#v", report.OrphanFiles)
	}
	byPath := map[string]FileStat{}
	for _, f := range report.Files {
		byPath[f.RelPath] = f
	}
	if len(byPath) != 6 {
		t.Fatalf("files = %#v", report.Files)
	}
	if g := byPath["references/guide.md"]; g.Category != "references" || !g.Referenced || !g.Exists || g.Tokens == 0 || string(g.Content) != "guide body\n" {
		t.Errorf("guide = %#v", g)
	}
	if sc := byPath["scripts/run.sh"]; sc.Category != "scripts" || !sc.Executable || !sc.HasShebang || !sc.Referenced {
		t.Errorf("script = %#v", sc)
	}
	if o := byPath["scripts/orphan.sh"]; o.Executable || o.HasShebang || o.Referenced {
		t.Errorf("orphan = %#v", o)
	}
	if n := byPath["notes.txt"]; n.Category != "other" || n.Referenced {
		t.Errorf("notes = %#v", n)
	}
	if b := byPath["references/missing.md"]; b.Exists || !b.Referenced || b.Tokens != 0 {
		t.Errorf("broken = %#v", b)
	}
}

func TestAnalyzeErrorsAndFallbacks(t *testing.T) {
	if _, err := Analyze(nil); err == nil {
		t.Fatal("expected nil skill error")
	}
	if _, err := Analyze(&skill.Skill{Dir: filepath.Join(t.TempDir(), "absent")}); err == nil {
		t.Fatal("expected missing dir error")
	}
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
	s, _ := skill.Load(dir)
	s.Dir = dir
	s.RelPath = ""
	report, err := AnalyzeWithOptions(s, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if report.SkillName != filepath.Base(dir) || report.SkillDir != filepath.Base(dir) {
		t.Errorf("fallbacks = %#v", report)
	}
	for _, f := range report.Files {
		if f.RelPath == ".git/config" {
			t.Errorf(".git scanned: %#v", f)
		}
	}
	if _, err := AnalyzeWithOptions(s, Options{Root: dir, Exclude: config.Default().Skill.Exclude}); err != nil {
		t.Fatal(err)
	}
}

func TestAnalyzeMultiHopReferences(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "references"), 0o755); err != nil {
		t.Fatal(err)
	}
	content := "---\nname: demo-skill\ndescription: Use when testing multi hop references.\n---\n\nRead [a](references/a.md).\n"
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"references/a.md": "Next [b](b.md) and [c](./references/c.md).\n",
		"references/b.md": "Leaf; back to [a](a.md).\n",
		"references/c.md": "Third level.\n",
	}
	for rel, body := range files {
		if err := os.WriteFile(filepath.Join(dir, rel), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s, _ := skill.Load(dir)
	s.RelPath = "."
	report, err := AnalyzeWithOptions(s, Options{Root: dir, Exclude: config.Default().Skill.Exclude})
	if err != nil {
		t.Fatal(err)
	}
	if len(report.OrphanFiles) != 0 || len(report.BrokenRefs) != 0 {
		t.Errorf("report = %#v", report)
	}
	for _, f := range report.Files {
		if f.Category == "references" && !f.Referenced {
			t.Errorf("reference %s orphaned", f.RelPath)
		}
	}
}

func TestAnalyzeExcludesAndBinary(t *testing.T) {
	dir := t.TempDir()
	for _, sub := range []string{"references", "dist", "evals"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	files := map[string]string{
		"SKILL.md":             "---\nname: demo-skill\ndescription: Use when testing exclusion and binary detection.\n---\n\nRead [keep](references/keep.md) and [blob](references/blob.bin).\n",
		"references/keep.md":   "keep\n",
		"debug.log":            "log\n",
		".DS_Store":            "junk\n",
		"dist/old.zip":         "old\n",
		"agore.yaml":           "version: 1\n",
		"evals/case.yaml":      "case: 1\n",
		"references/blob.bin":  "header\x00binary payload",
		"references/debug.log": "nested log\n",
	}
	for rel, body := range files {
		if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(rel)), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("*.log\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s, _ := skill.Load(dir)
	s.RelPath = "."
	report, err := AnalyzeWithOptions(s, Options{Root: dir, Exclude: config.Default().Skill.Exclude})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	var blob FileStat
	for _, f := range report.Files {
		got = append(got, f.RelPath)
		if f.RelPath == "references/blob.bin" {
			blob = f
		}
	}
	if !reflect.DeepEqual(got, []string{"references/blob.bin", "references/keep.md"}) {
		t.Errorf("files = %#v", got)
	}
	if !blob.Binary || blob.Tokens != 0 || blob.Lines != 0 || blob.Content != nil {
		t.Errorf("blob = %#v", blob)
	}
	// Binary detection only inspects the first 512 bytes, so a NUL byte after
	// the sample window is treated as text.
	lateDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(lateDir, "late.bin"), []byte(strings.Repeat("a", 600)+"\x00"), 0o644); err != nil {
		t.Fatal(err)
	}
	var total int64
	lateData, lateBinary, _, err := readSkillFile(filepath.Join(lateDir, "late.bin"), &total)
	if err != nil || lateBinary || len(lateData) == 0 {
		t.Errorf("late binary classification = %v, %v, %v", lateData, lateBinary, err)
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

func TestAnalyzeVersionTags(t *testing.T) {
	root := t.TempDir()
	gitRun(t, root, "init", "-b", "main")
	content := "---\nname: demo-skill\ndescription: Use when testing version observability.\n---\n\nFirst body.\n"
	if err := os.WriteFile(filepath.Join(root, "SKILL.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	gitRun(t, root, "add", ".")
	gitRun(t, root, "commit", "-m", "initial")
	gitRun(t, root, "tag", "demo-skill/v1.0.0")
	if err := os.WriteFile(filepath.Join(root, "SKILL.md"), []byte(strings.Replace(content, "First", "Second", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	gitRun(t, root, "add", ".")
	gitRun(t, root, "commit", "-m", "unreleased")
	s, _ := skill.Load(root)
	s.RelPath = "."
	report, err := AnalyzeWithOptions(s, Options{Root: root, Exclude: config.Default().Skill.Exclude})
	if err != nil {
		t.Fatal(err)
	}
	if report.LatestVersion != "v1.0.0" || report.UnreleasedCommits != 1 {
		t.Errorf("version = %q unreleased=%d", report.LatestVersion, report.UnreleasedCommits)
	}
	plain := t.TempDir()
	gitRun(t, plain, "init", "-b", "main")
	if err := os.WriteFile(filepath.Join(plain, "SKILL.md"), []byte("---\nname: root-skill\ndescription: Use when testing the plain tag fallback.\n---\n\nBody.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitRun(t, plain, "add", ".")
	gitRun(t, plain, "commit", "-m", "initial")
	gitRun(t, plain, "tag", "v1.2.3")
	s, _ = skill.Load(plain)
	s.RelPath = "."
	report, err = AnalyzeWithOptions(s, Options{Root: plain, Exclude: config.Default().Skill.Exclude})
	if err != nil || report.LatestVersion != "v1.2.3" || report.UnreleasedCommits != 0 {
		t.Fatalf("plain version = %#v, %v", report, err)
	}
}

func TestCategoryAndCountLines(t *testing.T) {
	for path, want := range map[string]string{"references/a.md": "references", "scripts/a.sh": "scripts", "assets/a.png": "assets", "evals/a.yaml": "other", "references": "other", "SKILL-extra.md": "other"} {
		if got := category(path); got != want {
			t.Errorf("category(%q) = %q, want %q", path, got, want)
		}
	}
	if countLines("") != 0 || countLines("a\n") != 1 || countLines("a\nb") != 2 {
		t.Error("countLines mismatch")
	}
}
