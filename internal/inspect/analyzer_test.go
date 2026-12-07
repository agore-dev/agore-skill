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

func TestAnalyzeMultiHopReferences(t *testing.T) {
	dir := t.TempDir()
	for _, sub := range []string{"references"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
			t.Fatal(err)
		}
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
	s, err := skill.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	s.RelPath = "."
	report, err := AnalyzeWithOptions(s, Options{Root: dir, Exclude: config.Default().Skill.Exclude})
	if err != nil {
		t.Fatal(err)
	}
	if len(report.OrphanFiles) != 0 {
		t.Errorf("OrphanFiles = %#v, want none", report.OrphanFiles)
	}
	if len(report.BrokenRefs) != 0 {
		t.Errorf("BrokenRefs = %#v, want none", report.BrokenRefs)
	}
	for _, file := range report.Files {
		if file.Category == "references" && !file.Referenced {
			t.Errorf("reference %q was not marked referenced", file.RelPath)
		}
	}
}

func TestAnalyzeWithOptionsExcludesSystemAndGitignorePaths(t *testing.T) {
	dir := t.TempDir()
	for _, sub := range []string{"references", "dist", "evals"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	content := "---\nname: demo-skill\ndescription: Use when testing the exclusion funnel.\n---\n\nRead [keep](references/keep.md).\n"
	files := map[string]string{
		"SKILL.md":             content,
		"references/keep.md":   "keep\n",
		"debug.log":            "log\n",
		".DS_Store":            "junk\n",
		".env":                 "SECRET=1\n",
		"dist/old.zip":         "old\n",
		"agore.yaml":           "version: 1\n",
		"evals/case.yaml":      "case: 1\n",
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
	s, err := skill.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	s.RelPath = "."
	report, err := AnalyzeWithOptions(s, Options{Root: dir, Exclude: config.Default().Skill.Exclude})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, file := range report.Files {
		got = append(got, file.RelPath)
	}
	if !reflect.DeepEqual(got, []string{"references/keep.md"}) {
		t.Errorf("files = %#v, want only references/keep.md", got)
	}
}

func TestAnalyzeBinaryFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "references"), 0o755); err != nil {
		t.Fatal(err)
	}
	content := "---\nname: demo-skill\ndescription: Use when testing binary detection.\n---\n\nRead [blob](references/blob.bin).\n"
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "references", "blob.bin"), []byte("header\x00binary payload"), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := skill.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	s.RelPath = "."
	report, err := AnalyzeWithOptions(s, Options{Root: dir, Exclude: config.Default().Skill.Exclude})
	if err != nil {
		t.Fatal(err)
	}
	var blob FileStat
	for _, file := range report.Files {
		if file.RelPath == "references/blob.bin" {
			blob = file
		}
	}
	if !blob.Binary || !blob.Exists || blob.Tokens != 0 || blob.Lines != 0 {
		t.Fatalf("blob = %#v", blob)
	}
	if report.L3TotalTokens != 0 {
		t.Errorf("L3TotalTokens = %d, want 0 for a binary-only skill", report.L3TotalTokens)
	}
}

func gitRun(t *testing.T, dir string, args ...string) {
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

func TestAnalyzeVersionAndUnreleasedCommits(t *testing.T) {
	root := t.TempDir()
	gitRun(t, root, "init", "-b", "main")
	content := "---\nname: demo-skill\ndescription: Use when testing version observability.\n---\n\nFirst body.\n"
	if err := os.WriteFile(filepath.Join(root, "SKILL.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	gitRun(t, root, "add", ".")
	gitRun(t, root, "commit", "-m", "initial")
	gitRun(t, root, "tag", "demo-skill/v1.0.0")

	updated := strings.Replace(content, "First body.", "Second body.", 1)
	if err := os.WriteFile(filepath.Join(root, "SKILL.md"), []byte(updated), 0o644); err != nil {
		t.Fatal(err)
	}
	gitRun(t, root, "add", ".")
	gitRun(t, root, "commit", "-m", "unreleased change")

	s, err := skill.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	s.Root = root
	s.RelPath = "."
	report, err := AnalyzeWithOptions(s, Options{Root: root, Exclude: config.Default().Skill.Exclude})
	if err != nil {
		t.Fatal(err)
	}
	if report.LatestVersion != "v1.0.0" {
		t.Errorf("LatestVersion = %q, want v1.0.0", report.LatestVersion)
	}
	if report.UnreleasedCommits != 1 {
		t.Errorf("UnreleasedCommits = %d, want 1", report.UnreleasedCommits)
	}
}

func TestAnalyzePlainTagFallback(t *testing.T) {
	root := t.TempDir()
	gitRun(t, root, "init", "-b", "main")
	content := "---\nname: root-skill\ndescription: Use when testing the plain tag fallback.\n---\n\nBody.\n"
	if err := os.WriteFile(filepath.Join(root, "SKILL.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	gitRun(t, root, "add", ".")
	gitRun(t, root, "commit", "-m", "initial")
	gitRun(t, root, "tag", "v1.2.3")

	s, err := skill.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	s.Root = root
	s.RelPath = "."
	report, err := AnalyzeWithOptions(s, Options{Root: root, Exclude: config.Default().Skill.Exclude})
	if err != nil {
		t.Fatal(err)
	}
	if report.LatestVersion != "v1.2.3" || report.UnreleasedCommits != 0 {
		t.Errorf("version = %q, unreleased = %d", report.LatestVersion, report.UnreleasedCommits)
	}
}

func TestReferenceHelpers(t *testing.T) {
	for input, want := range map[string]string{
		"references/guide.md.": "references/guide.md",
		"./scripts/run.sh":     "scripts/run.sh",
		"`assets/logo.png`":    "assets/logo.png",
		"https://example.com":  "",
		"mailto:a@b.c":         "",
		"#anchor":              "",
		"/etc/passwd":          "",
		"../secret":            "",
		"":                     "",
	} {
		if got := normalizeReference(input); got != want {
			t.Errorf("normalizeReference(%q) = %q, want %q", input, got, want)
		}
	}
	if got := resolveReference("references/a.md", "b.md"); got != "references/b.md" {
		t.Errorf("resolveReference relative = %q", got)
	}
	if got := resolveReference("references/a.md", "references/c.md"); got != "references/c.md" {
		t.Errorf("resolveReference rooted = %q", got)
	}
	if got := resolveReference("references/a.md", "../../outside.md"); got != "" {
		t.Errorf("resolveReference escape = %q", got)
	}
	if got := resolveReference("references/a.md", "../.."); got != "" {
		t.Errorf("resolveReference dot = %q", got)
	}
	if got := orDefault("", "."); got != "." {
		t.Errorf("orDefault empty = %q", got)
	}
	if got := orDefault("skills/a", "."); got != "skills/a" {
		t.Errorf("orDefault value = %q", got)
	}
}

func TestSubReferencesFiltersExternalTargets(t *testing.T) {
	body := "See [a](./references/a.md), [sibling](b.md), [up](../scripts/run.sh), [web](https://example.com/x), [mail](mailto:a@b.c), [abs](/etc/passwd), and `scripts/run.sh`.\n"
	refs := subReferences("references/guide.md", body)
	want := []string{"references/a.md", "references/b.md", "scripts/run.sh"}
	if !reflect.DeepEqual(refs, want) {
		t.Fatalf("subReferences = %#v, want %#v", refs, want)
	}
}

func TestBinaryDetectionWindow(t *testing.T) {
	if isBinaryData(nil) {
		t.Error("nil data reported binary")
	}
	if isBinaryData([]byte("plain text")) {
		t.Error("plain text reported binary")
	}
	if !isBinaryData([]byte("head\x00tail")) {
		t.Error("NUL byte not detected")
	}
	long := []byte(strings.Repeat("a", 600) + "\x00")
	if isBinaryData(long) {
		t.Error("NUL after the first 512 bytes should be ignored")
	}
}

func TestFirstSemverTagFiltersInvalidTags(t *testing.T) {
	root := t.TempDir()
	gitRun(t, root, "init", "-b", "main")
	gitRun(t, root, "commit", "--allow-empty", "-m", "initial")
	for _, tag := range []string{"not-semver", "demo-skill/nope", "v1.0", "demo-skill/v0.1.0", "demo-skill/v1.0.0"} {
		gitRun(t, root, "tag", tag)
	}
	if got := firstSemverTag(root, "demo-skill/v*", "demo-skill/"); got != "demo-skill/v1.0.0" {
		t.Errorf("skill tag = %q", got)
	}
	if got := firstSemverTag(root, "v*", ""); got != "" {
		t.Errorf("plain tag = %q, want none", got)
	}
	if got := firstSemverTag(filepath.Join(root, "missing"), "v*", ""); got != "" {
		t.Errorf("missing repo tag = %q", got)
	}
}

func TestAnalyzeWithOptionsNilSkill(t *testing.T) {
	if _, err := AnalyzeWithOptions(nil, Options{}); err == nil {
		t.Fatal("expected nil skill error")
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
