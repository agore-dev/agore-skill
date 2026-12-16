package lint

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/agore-dev/agore-skill/internal/config"
	"github.com/agore-dev/agore-skill/internal/inspect"
	"github.com/agore-dev/agore-skill/internal/skill"
)

const validDescription = "Use when testing the lint rules for agore-skill fixtures."

func baseSkill(t *testing.T) *skill.Skill {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "demo-skill")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	content := "---\nname: demo-skill\ndescription: " + validDescription + "\n---\n\n# Demo\n\nShort body.\n"
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	s, _ := skill.Load(dir)
	s.RelPath = "skills/demo-skill"
	return s
}

func baseReport(t *testing.T, s *skill.Skill) *inspect.Report {
	t.Helper()
	report, err := inspect.Analyze(s)
	if err != nil {
		t.Fatal(err)
	}
	return report
}

func defaultLintConfig() config.LintConfig { return config.Default().Skill.Lint }

func findRule(diagnostics []Diagnostic, id string) []Diagnostic {
	var found []Diagnostic
	for _, d := range diagnostics {
		if d.RuleID == id {
			found = append(found, d)
		}
	}
	return found
}

func TestCleanSkillHasNoDiagnostics(t *testing.T) {
	s := baseSkill(t)
	if diagnostics := Lint(s, baseReport(t, s), defaultLintConfig()); len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %#v", diagnostics)
	}
}

func TestRuleDiagnostics(t *testing.T) {
	t.Run("SPEC-001 missing frontmatter", func(t *testing.T) {
		s := baseSkill(t)
		content := "# no frontmatter\n"
		if err := os.WriteFile(filepath.Join(s.Dir, "SKILL.md"), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		bad, _ := skill.Load(s.Dir)
		bad.RelPath = s.RelPath
		got := findRule(Lint(bad, baseReport(t, bad), defaultLintConfig()), "SPEC-001")
		if len(got) != 1 || got[0].Severity != SeverityError || got[0].Line < 1 {
			t.Fatalf("got = %#v", got)
		}
	})
	t.Run("SPEC-001 nil skill", func(t *testing.T) {
		got := findRule(Lint(nil, nil, defaultLintConfig()), "SPEC-001")
		if len(got) != 1 {
			t.Fatalf("got = %#v", got)
		}
	})
	t.Run("SPEC-001 unknown field", func(t *testing.T) {
		s := baseSkill(t)
		content := "---\nname: demo-skill\ndescription: " + validDescription + "\nallowed_tools: bash\n---\nbody\n"
		parsed := skill.ParseContent([]byte(content))
		parsed.Dir, parsed.Path, parsed.RelPath = s.Dir, s.Path, s.RelPath
		got := findRule(Lint(parsed, baseReport(t, parsed), defaultLintConfig()), "SPEC-001")
		want := "unknown frontmatter field(s) allowed_tools (allowed: name, description, license, compatibility, allowed-tools, metadata)"
		if len(got) != 1 || got[0].Message != want || got[0].SkillDir != "skills/demo-skill" {
			t.Fatalf("got = %#v", got)
		}
	})
	t.Run("SPEC-002 variants", func(t *testing.T) {
		for _, tc := range []struct{ name, dir, want string }{
			{"Bad_Name", "demo-skill", "Bad_Name"},
			{"other-name", "demo-skill", "other-name"},
			{strings.Repeat("a", 65), strings.Repeat("a", 65), "aaa"},
		} {
			s := baseSkill(t)
			s.Frontmatter.Name = tc.name
			got := findRule(Lint(s, baseReport(t, s), defaultLintConfig()), "SPEC-002")
			if len(got) != 1 || !strings.Contains(got[0].Message, tc.name) {
				t.Errorf("name=%q got=%#v", tc.name, got)
			}
		}
	})
	t.Run("SPEC-003 bounds use runes", func(t *testing.T) {
		s := baseSkill(t)
		s.Frontmatter.Description = "   "
		got := findRule(Lint(s, baseReport(t, s), defaultLintConfig()), "SPEC-003")
		if len(got) != 1 || !strings.Contains(got[0].Message, "got 0") {
			t.Fatalf("empty = %#v", got)
		}
		s = baseSkill(t)
		s.Frontmatter.Compatibility = strings.Repeat("中", 501)
		got = findRule(Lint(s, baseReport(t, s), defaultLintConfig()), "SPEC-003")
		if len(got) != 1 || !strings.Contains(got[0].Message, "compatibility") || !strings.Contains(got[0].Message, "got 501") {
			t.Fatalf("compat = %#v", got)
		}
		s = baseSkill(t)
		s.Frontmatter.Description = strings.Repeat("中", 1025)
		got = findRule(Lint(s, baseReport(t, s), defaultLintConfig()), "SPEC-003")
		if len(got) != 1 || !strings.Contains(got[0].Message, "description") || !strings.Contains(got[0].Message, "got 1025") {
			t.Fatalf("desc = %#v", got)
		}
		s = baseSkill(t)
		s.Frontmatter.Description = strings.Repeat("中", 900)
		if got := findRule(Lint(s, baseReport(t, s), defaultLintConfig()), "SPEC-003"); len(got) != 0 {
			t.Fatalf("Chinese rune count over-penalized: %#v", got)
		}
	})
	t.Run("LAYOUT-001 depth", func(t *testing.T) {
		for _, rel := range []string{".", "my-skill", "skills/my-skill"} {
			s := baseSkill(t)
			s.RelPath = rel
			if got := findRule(Lint(s, baseReport(t, s), defaultLintConfig()), "LAYOUT-001"); len(got) != 0 {
				t.Errorf("rel %q rejected: %#v", rel, got)
			}
		}
		s := baseSkill(t)
		s.RelPath = "skills/team/demo-skill"
		got := findRule(Lint(s, baseReport(t, s), defaultLintConfig()), "LAYOUT-001")
		if len(got) != 1 || !strings.Contains(got[0].Message, "skills/team/demo-skill") {
			t.Fatalf("deep = %#v", got)
		}
	})
	t.Run("TRIG-001 word boundaries and runes", func(t *testing.T) {
		s := baseSkill(t)
		s.Frontmatter.Description = "Use when short."
		if got := findRule(Lint(s, baseReport(t, s), defaultLintConfig()), "TRIG-001"); len(got) != 1 || got[0].Severity != SeverityWarning {
			t.Fatalf("short = %#v", got)
		}
		s = baseSkill(t)
		s.Frontmatter.Description = "A long descriptive sentence about before and platform behavior only."
		if got := findRule(Lint(s, baseReport(t, s), defaultLintConfig()), "TRIG-001"); len(got) != 1 {
			t.Fatalf("substring false positive: %#v", got)
		}
		s = baseSkill(t)
		s.Frontmatter.Description = "适用于处理所有与技能生命周期相关的测试工作以及验证任务，确保每个环节都符合项目要求。"
		if got := findRule(Lint(s, baseReport(t, s), defaultLintConfig()), "TRIG-001"); len(got) != 0 {
			t.Fatalf("Chinese trigger rejected: %#v", got)
		}
	})
	t.Run("CTX-001 budget", func(t *testing.T) {
		s := baseSkill(t)
		report := baseReport(t, s)
		report.L1Tokens = 500
		cfg := defaultLintConfig()
		cfg.Budgets.DescriptionMaxTokens = 10
		if got := findRule(Lint(s, report, cfg), "CTX-001"); len(got) != 1 || !strings.Contains(got[0].Message, "L1=500/10") {
			t.Fatalf("over = %#v", got)
		}
		cfg = config.LintConfig{}
		if got := findRule(Lint(s, baseReport(t, s), cfg), "CTX-001"); len(got) != 0 {
			t.Fatalf("defaults = %#v", got)
		}
	})
	t.Run("CTX-002 and CTX-003", func(t *testing.T) {
		s := baseSkill(t)
		report := baseReport(t, s)
		report.BrokenRefs = []string{"references/a.md", "references/b.md"}
		report.OrphanFiles = []string{"scripts/one.sh"}
		if got := findRule(Lint(s, report, defaultLintConfig()), "CTX-002"); len(got) != 2 || got[0].File != "references/a.md" {
			t.Fatalf("CTX-002 = %#v", got)
		}
		if got := findRule(Lint(nil, report, defaultLintConfig()), "CTX-002"); len(got) != 0 {
			t.Fatalf("nil skill CTX-002 = %#v", got)
		}
		if got := findRule(Lint(s, report, defaultLintConfig()), "CTX-003"); len(got) != 1 || got[0].Severity != SeverityWarning {
			t.Fatalf("CTX-003 = %#v", got)
		}
	})
	t.Run("SEC-001 secrets and paths", func(t *testing.T) {
		s := baseSkill(t)
		s.Raw = append(s.Raw, []byte("\nkey sk-abcdefghijklmnopqrstuvwx /Users/a /Users/a\n")...)
		report := baseReport(t, s)
		got := findRule(Lint(s, report, defaultLintConfig()), "SEC-001")
		if len(got) != 2 || !strings.Contains(got[0].Message, "sk-") {
			t.Fatalf("secrets = %#v", got)
		}
		s2 := baseSkill(t)
		dir := filepath.Join(s2.Dir, "references")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "guide.md"), []byte("home: /Users/someone/project\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		s2.References = []string{"references/guide.md"}
		got = findRule(Lint(s2, baseReport(t, s2), defaultLintConfig()), "SEC-001")
		if len(got) == 0 {
			t.Fatal("expected path secret in attached file")
		}
		report = baseReport(t, s2)
		report.Files = append(report.Files, inspect.FileStat{RelPath: "references/gone.md", Category: "references", Exists: true})
		report.Files = append(report.Files, inspect.FileStat{RelPath: "references/blob.bin", Category: "references", Exists: true, Binary: true, Content: []byte("sk-abcdefghijklmnopqrstuvwx")})
		if got := findRule(Lint(s2, report, defaultLintConfig()), "SEC-001"); len(got) == 0 {
			// cached content is still checked; binary entries are skipped by rule.
			t.Fatal("expected cached attached file check")
		}
		s2.Raw = nil
		s2.Path = filepath.Join(t.TempDir(), "missing.md")
		if got := findRule(Lint(s2, nil, defaultLintConfig()), "SEC-001"); len(got) != 0 {
			t.Fatalf("missing raw skip = %#v", got)
		}
	})
	t.Run("real diagnostic lines", func(t *testing.T) {
		s := baseSkill(t)
		s.Frontmatter.Description = "Use when short."
		if got := findRule(Lint(s, baseReport(t, s), defaultLintConfig()), "TRIG-001"); len(got) != 1 || got[0].Line != 3 || got[0].Column != 1 {
			t.Fatalf("TRIG-001 line = %#v", got)
		}
		unknown := skill.ParseContent([]byte("---\nname: demo-skill\nallowed_tools: bash\n---\n"))
		if got := findRule(Lint(unknown, nil, defaultLintConfig()), "SPEC-001"); len(got) != 1 || got[0].Line != 3 {
			t.Fatalf("SPEC-001 line = %#v", got)
		}
		secret := skill.ParseContent([]byte("---\nname: demo-skill\ndescription: " + validDescription + "\n---\nkey sk-abcdefghijklmnopqrstuvwx\n"))
		if got := findRule(Lint(secret, nil, defaultLintConfig()), "SEC-001"); len(got) != 1 || got[0].Line != 5 || got[0].Column != 1 {
			t.Fatalf("SEC-001 line = %#v", got)
		}
		layout := baseSkill(t)
		layout.RelPath = "skills/team/demo-skill"
		if got := findRule(Lint(layout, baseReport(t, layout), defaultLintConfig()), "LAYOUT-001"); len(got) != 1 || got[0].Line != 0 || got[0].Column != 0 {
			t.Fatalf("LAYOUT-001 line = %#v", got)
		}
	})
	t.Run("SEC-002 scripts", func(t *testing.T) {
		s := baseSkill(t)
		s.References = []string{"scripts/run.sh"}
		_ = os.MkdirAll(filepath.Join(s.Dir, "scripts"), 0o755)
		if err := os.WriteFile(filepath.Join(s.Dir, "scripts", "run.sh"), []byte("echo hi\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		got := findRule(Lint(s, baseReport(t, s), defaultLintConfig()), "SEC-002")
		if len(got) != 1 || got[0].Severity != SeverityWarning || got[0].SkillDir != s.RelPath {
			t.Fatalf("SEC-002 = %#v", got)
		}
		if got := findRule(Lint(s, nil, defaultLintConfig()), "SEC-002"); len(got) != 0 {
			t.Fatalf("nil report = %#v", got)
		}
	})
}

func TestIgnoreAndHelpers(t *testing.T) {
	s := baseSkill(t)
	s.Frontmatter.Description = "Use when short."
	report := baseReport(t, s)
	cfg := defaultLintConfig()
	cfg.Ignore = []string{"TRIG-001"}
	if got := findRule(Lint(s, report, cfg), "TRIG-001"); len(got) != 0 {
		t.Fatalf("ignored rule ran: %#v", got)
	}
	diagnostics := Lint(s, report, cfg)
	if HasError(diagnostics) || HasWarning(diagnostics) || HasWarning(nil) || HasError(nil) {
		t.Error("severity helper mismatch")
	}
	if !HasWarning(Lint(s, report, defaultLintConfig())) {
		t.Error("warning helper did not detect warning")
	}
	if entryFileName(nil) != skill.FileName || entryFileName(&skill.Skill{Path: "/a/custom.md"}) != "custom.md" {
		t.Error("entryFileName mismatch")
	}
}

func TestRenderedTemplatesLintClean(t *testing.T) {
	for _, name := range skill.TemplateNames() {
		root := t.TempDir()
		dir := filepath.Join(root, "demo-skill")
		rendered, err := skill.RenderTemplate(name, "demo-skill", "Use when testing every built-in agore-skill template through the real create path.")
		if err != nil {
			t.Fatal(err)
		}
		if err := skill.WriteTemplate(dir, rendered); err != nil {
			t.Fatal(err)
		}
		s, _ := skill.Load(dir)
		s.RelPath = "skills/demo-skill"
		if diagnostics := Lint(s, baseReport(t, s), defaultLintConfig()); len(diagnostics) != 0 {
			t.Errorf("template %s not clean: %#v", name, diagnostics)
		}
	}
}
