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
	s := skill.ParseContent([]byte(content))
	s.Dir = dir
	s.RelPath = "skills/demo-skill"
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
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

func findRule(diagnostics []Diagnostic, id string) []Diagnostic {
	var found []Diagnostic
	for _, diagnostic := range diagnostics {
		if diagnostic.RuleID == id {
			found = append(found, diagnostic)
		}
	}
	return found
}

func defaultLintConfig() config.LintConfig {
	return config.Default().Skill.Lint
}

func TestCleanSkillHasNoDiagnostics(t *testing.T) {
	s := baseSkill(t)
	report := baseReport(t, s)
	diagnostics := Lint(s, report, defaultLintConfig())
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %#v", diagnostics)
	}
}

func TestRuleDiagnostics(t *testing.T) {
	t.Run("SPEC-001 missing frontmatter", func(t *testing.T) {
		s := baseSkill(t)
		s.HasFrontmatter = false
		report := baseReport(t, s)
		got := findRule(Lint(s, report, defaultLintConfig()), "SPEC-001")
		if len(got) != 1 || got[0].Severity != SeverityError {
			t.Fatalf("got = %#v", got)
		}
		if got[0].Message != "SKILL.md must start with a valid YAML frontmatter block delimited by ---" {
			t.Errorf("message = %q", got[0].Message)
		}
	})

	t.Run("SPEC-001 nil skill", func(t *testing.T) {
		got := findRule(Lint(nil, nil, defaultLintConfig()), "SPEC-001")
		if len(got) != 1 {
			t.Fatalf("got = %#v", got)
		}
	})

	t.Run("SPEC-002 invalid name", func(t *testing.T) {
		s := baseSkill(t)
		s.Frontmatter.Name = "Bad_Name"
		report := baseReport(t, s)
		got := findRule(Lint(s, report, defaultLintConfig()), "SPEC-002")
		if len(got) != 1 || !strings.Contains(got[0].Message, "Bad_Name") {
			t.Fatalf("got = %#v", got)
		}
	})

	t.Run("SPEC-002 name mismatch", func(t *testing.T) {
		s := baseSkill(t)
		s.Frontmatter.Name = "other-name"
		report := baseReport(t, s)
		got := findRule(Lint(s, report, defaultLintConfig()), "SPEC-002")
		if len(got) != 1 {
			t.Fatalf("got = %#v", got)
		}
	})

	t.Run("SPEC-002 too long", func(t *testing.T) {
		s := baseSkill(t)
		s.Frontmatter.Name = strings.Repeat("a", 65)
		report := baseReport(t, s)
		got := findRule(Lint(s, report, defaultLintConfig()), "SPEC-002")
		if len(got) != 1 {
			t.Fatalf("got = %#v", got)
		}
	})

	t.Run("SPEC-003 empty description", func(t *testing.T) {
		s := baseSkill(t)
		s.Frontmatter.Description = "   "
		report := baseReport(t, s)
		got := findRule(Lint(s, report, defaultLintConfig()), "SPEC-003")
		if len(got) != 1 || !strings.Contains(got[0].Message, "got 0") {
			t.Fatalf("got = %#v", got)
		}
	})

	t.Run("SPEC-003 long compatibility", func(t *testing.T) {
		s := baseSkill(t)
		s.Frontmatter.Compatibility = strings.Repeat("x", 501)
		report := baseReport(t, s)
		got := findRule(Lint(s, report, defaultLintConfig()), "SPEC-003")
		if len(got) != 1 {
			t.Fatalf("got = %#v", got)
		}
	})

	t.Run("SPEC-003 long description", func(t *testing.T) {
		s := baseSkill(t)
		s.Frontmatter.Description = strings.Repeat("x", 1025)
		report := baseReport(t, s)
		got := findRule(Lint(s, report, defaultLintConfig()), "SPEC-003")
		if len(got) != 1 {
			t.Fatalf("got = %#v", got)
		}
	})

	t.Run("LAYOUT-001 too deep", func(t *testing.T) {
		s := baseSkill(t)
		s.RelPath = "skills/team/demo-skill"
		report := baseReport(t, s)
		got := findRule(Lint(s, report, defaultLintConfig()), "LAYOUT-001")
		if len(got) != 1 || !strings.Contains(got[0].Message, "skills/team/demo-skill") {
			t.Fatalf("got = %#v", got)
		}
	})

	t.Run("LAYOUT-001 root", func(t *testing.T) {
		s := baseSkill(t)
		s.RelPath = "."
		report := baseReport(t, s)
		got := findRule(Lint(s, report, defaultLintConfig()), "LAYOUT-001")
		if len(got) != 0 {
			t.Fatalf("got = %#v", got)
		}
	})

	t.Run("TRIG-001 short", func(t *testing.T) {
		s := baseSkill(t)
		s.Frontmatter.Description = "Use when short."
		report := baseReport(t, s)
		got := findRule(Lint(s, report, defaultLintConfig()), "TRIG-001")
		if len(got) != 1 || got[0].Severity != SeverityWarning {
			t.Fatalf("got = %#v", got)
		}
	})

	t.Run("TRIG-001 no trigger phrase", func(t *testing.T) {
		s := baseSkill(t)
		s.Frontmatter.Description = strings.Repeat("A descriptive sentence without the magic word. ", 2)
		report := baseReport(t, s)
		got := findRule(Lint(s, report, defaultLintConfig()), "TRIG-001")
		if len(got) != 1 {
			t.Fatalf("got = %#v", got)
		}
	})

	t.Run("TRIG-001 chinese trigger", func(t *testing.T) {
		s := baseSkill(t)
		s.Frontmatter.Description = "适用于处理所有与技能生命周期相关的测试工作以及验证任务。"
		report := baseReport(t, s)
		if got := findRule(Lint(s, report, defaultLintConfig()), "TRIG-001"); len(got) != 0 {
			t.Fatalf("got = %#v", got)
		}
	})

	t.Run("CTX-001 over budget", func(t *testing.T) {
		s := baseSkill(t)
		report := baseReport(t, s)
		report.L1Tokens = 500
		cfg := defaultLintConfig()
		cfg.Budgets.DescriptionMaxTokens = 10
		got := findRule(Lint(s, report, cfg), "CTX-001")
		if len(got) != 1 || !strings.Contains(got[0].Message, "L1=500/10") {
			t.Fatalf("got = %#v", got)
		}
	})

	t.Run("CTX-001 zero budgets use defaults", func(t *testing.T) {
		s := baseSkill(t)
		report := baseReport(t, s)
		cfg := config.LintConfig{}
		if got := findRule(Lint(s, report, cfg), "CTX-001"); len(got) != 0 {
			t.Fatalf("got = %#v", got)
		}
	})

	t.Run("CTX-002 broken refs", func(t *testing.T) {
		s := baseSkill(t)
		report := baseReport(t, s)
		report.BrokenRefs = []string{"references/a.md", "references/b.md"}
		got := findRule(Lint(s, report, defaultLintConfig()), "CTX-002")
		if len(got) != 2 || got[0].File != "references/a.md" {
			t.Fatalf("got = %#v", got)
		}
	})

	t.Run("CTX-003 orphans", func(t *testing.T) {
		s := baseSkill(t)
		report := baseReport(t, s)
		report.OrphanFiles = []string{"scripts/one.sh"}
		got := findRule(Lint(s, report, defaultLintConfig()), "CTX-003")
		if len(got) != 1 || got[0].Severity != SeverityWarning {
			t.Fatalf("got = %#v", got)
		}
	})

	t.Run("SEC-001 secret in SKILL.md", func(t *testing.T) {
		s := baseSkill(t)
		s.Raw = append(s.Raw, []byte("\nkey sk-abcdefghijklmnopqrstuvwx\n")...)
		s.Body += "\nkey sk-abcdefghijklmnopqrstuvwx\n"
		report := baseReport(t, s)
		got := findRule(Lint(s, report, defaultLintConfig()), "SEC-001")
		if len(got) != 1 || !strings.Contains(got[0].Message, "sk-") {
			t.Fatalf("got = %#v", got)
		}
	})

	t.Run("SEC-001 local path in attached file", func(t *testing.T) {
		s := baseSkill(t)
		if err := os.MkdirAll(filepath.Join(s.Dir, "references"), 0o755); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(s.Dir, "references", "guide.md")
		if err := os.WriteFile(path, []byte("home: /Users/someone/project\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		s.References = []string{"references/guide.md"}
		report := baseReport(t, s)
		got := findRule(Lint(s, report, defaultLintConfig()), "SEC-001")
		if len(got) != 1 || got[0].File != "references/guide.md" {
			t.Fatalf("got = %#v", got)
		}
	})

	t.Run("SEC-001 duplicate matches deduplicated", func(t *testing.T) {
		s := baseSkill(t)
		s.Raw = append(s.Raw, []byte("\n/Users/a /Users/b /Users/a\n")...)
		report := baseReport(t, s)
		got := findRule(Lint(s, report, defaultLintConfig()), "SEC-001")
		if len(got) != 2 {
			t.Fatalf("got = %#v", got)
		}
	})

	t.Run("SEC-002 script without exec or shebang", func(t *testing.T) {
		s := baseSkill(t)
		if err := os.MkdirAll(filepath.Join(s.Dir, "scripts"), 0o755); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(s.Dir, "scripts", "run.sh")
		if err := os.WriteFile(path, []byte("echo hi\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		s.References = []string{"scripts/run.sh"}
		report := baseReport(t, s)
		got := findRule(Lint(s, report, defaultLintConfig()), "SEC-002")
		if len(got) != 1 || got[0].Severity != SeverityWarning {
			t.Fatalf("got = %#v", got)
		}
	})
}

func TestUnknownFrontmatterFieldIsSpec001(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "demo-skill")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	content := "---\nname: demo-skill\ndescription: " + validDescription + "\nallowed_tools: bash\n---\n\n# Demo\n"
	s := skill.ParseContent([]byte(content))
	s.Dir = dir
	s.RelPath = "skills/demo-skill"
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	report := baseReport(t, s)
	got := findRule(Lint(s, report, defaultLintConfig()), "SPEC-001")
	if len(got) != 1 || got[0].Severity != SeverityError {
		t.Fatalf("got = %#v", got)
	}
	want := "unknown frontmatter field(s) allowed_tools (allowed: name, description, license, compatibility, allowed-tools, metadata)"
	if got[0].Message != want {
		t.Errorf("message = %q, want %q", got[0].Message, want)
	}
}

func TestSec001SkipsBinaryFiles(t *testing.T) {
	s := baseSkill(t)
	if err := os.MkdirAll(filepath.Join(s.Dir, "references"), 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(s.Dir, "references", "blob.bin")
	if err := os.WriteFile(path, []byte("key sk-abcdefghijklmnopqrstuvwx\x00binary"), 0o644); err != nil {
		t.Fatal(err)
	}
	s.References = []string{"references/blob.bin"}
	report := baseReport(t, s)
	if len(report.Files) != 1 || !report.Files[0].Binary {
		t.Fatalf("files = %#v", report.Files)
	}
	if got := findRule(Lint(s, report, defaultLintConfig()), "SEC-001"); len(got) != 0 {
		t.Fatalf("SEC-001 ran on a binary file: %#v", got)
	}
}

func TestIgnoreRules(t *testing.T) {
	s := baseSkill(t)
	s.Frontmatter.Description = "Use when short."
	report := baseReport(t, s)
	cfg := defaultLintConfig()
	cfg.Ignore = []string{"TRIG-001", "SPEC-002"}
	diagnostics := Lint(s, report, cfg)
	if got := findRule(diagnostics, "TRIG-001"); len(got) != 0 {
		t.Fatalf("TRIG-001 was not ignored: %#v", got)
	}
	if got := findRule(diagnostics, "SPEC-002"); len(got) != 0 {
		t.Fatalf("SPEC-002 was not ignored: %#v", got)
	}
}

func TestRunAndHelpers(t *testing.T) {
	s := baseSkill(t)
	s.Frontmatter.Description = "Use when short."
	report := baseReport(t, s)
	result := Run(s, report, defaultLintConfig())
	if result.Errors != 0 {
		t.Errorf("Errors = %d", result.Errors)
	}
	if result.Warnings != 1 {
		t.Errorf("Warnings = %d", result.Warnings)
	}
	if result.SkillName != "demo-skill" || result.SkillDir != "skills/demo-skill" {
		t.Errorf("identity = %#v", result)
	}
	if !HasWarning(result.Diagnostics) || HasError(result.Diagnostics) {
		t.Errorf("helpers mismatch: %#v", result.Diagnostics)
	}

	s.HasFrontmatter = false
	result = Run(s, report, defaultLintConfig())
	if !HasError(result.Diagnostics) || result.Errors == 0 {
		t.Errorf("expected errors: %#v", result)
	}
}

func TestRunNilSkill(t *testing.T) {
	result := Run(nil, nil, defaultLintConfig())
	if len(result.Diagnostics) == 0 {
		t.Fatal("expected SPEC-001 diagnostic")
	}
	if result.SkillName != "" || result.SkillDir != "" {
		t.Errorf("identity = %#v", result)
	}
}

func TestRenderedTemplatesLintClean(t *testing.T) {
	for _, templateName := range skill.TemplateNames() {
		templateName := templateName
		t.Run(templateName, func(t *testing.T) {
			root := t.TempDir()
			dir := filepath.Join(root, "demo-skill")
			rendered, err := skill.RenderTemplate(templateName, "demo-skill", "Use when testing every built-in agore-skill template through the real create path.")
			if err != nil {
				t.Fatal(err)
			}
			if err := skill.WriteTemplate(dir, rendered); err != nil {
				t.Fatal(err)
			}
			s, err := skill.Load(dir)
			if err != nil {
				t.Fatal(err)
			}
			s.RelPath = "skills/demo-skill"
			report, err := inspect.Analyze(s)
			if err != nil {
				t.Fatal(err)
			}
			diagnostics := Lint(s, report, defaultLintConfig())
			if len(diagnostics) != 0 {
				t.Fatalf("template %s is not clean: %#v", templateName, diagnostics)
			}
		})
	}
}

func TestHasWarningAndRunCleanResult(t *testing.T) {
	if HasWarning(nil) {
		t.Error("HasWarning(nil) = true")
	}
	s := baseSkill(t)
	report := baseReport(t, s)
	result := Run(s, report, defaultLintConfig())
	if result.Warnings != 0 || result.Errors != 0 || result.Diagnostics == nil {
		t.Errorf("result = %#v", result)
	}
}

func TestSec001RawReadFallbacks(t *testing.T) {
	s := baseSkill(t)
	secret := "\nkey /Users/someone/file\n"
	path := filepath.Join(s.Dir, "SKILL.md")
	if err := os.WriteFile(path, []byte("---\nname: demo-skill\ndescription: "+validDescription+"\n---\n"+secret), 0o644); err != nil {
		t.Fatal(err)
	}
	s.Raw = nil
	s.Path = path
	report := baseReport(t, s)
	got := findRule(Lint(s, report, defaultLintConfig()), "SEC-001")
	if len(got) == 0 {
		t.Fatal("expected secret from SKILL.md read fallback")
	}

	s.Path = filepath.Join(s.Dir, "missing.md")
	s.Raw = nil
	if got := findRule(Lint(s, nil, defaultLintConfig()), "SEC-001"); len(got) != 0 {
		t.Fatalf("missing SKILL.md should be skipped: %#v", got)
	}

	// A report entry that no longer exists on disk is skipped.
	s = baseSkill(t)
	report = baseReport(t, s)
	report.Files = append(report.Files, inspect.FileStat{RelPath: "references/gone.md", Category: "references", Exists: true})
	got = findRule(Lint(s, report, defaultLintConfig()), "SEC-001")
	if len(got) != 0 {
		t.Fatalf("missing attached file should be skipped: %#v", got)
	}
}
