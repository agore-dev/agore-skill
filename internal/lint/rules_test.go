package lint

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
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
			if len(got) == 0 {
				t.Errorf("name=%q got=%#v", tc.name, got)
				continue
			}
			combined := ""
			for _, d := range got {
				combined += d.Message + "\n"
			}
			if !strings.Contains(combined, tc.name) {
				t.Errorf("name=%q got=%#v", tc.name, got)
			}
		}
	})
	t.Run("SPEC-003 bounds use runes", func(t *testing.T) {
		s := baseSkill(t)
		s.Frontmatter.Description = "   "
		got := findRule(Lint(s, baseReport(t, s), defaultLintConfig()), "SPEC-003")
		if len(got) != 1 || got[0].Message != "description must not be empty" {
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
	if entryFileName(&skill.Skill{FileName: skill.LowercaseFileName}) != skill.LowercaseFileName {
		t.Error("entryFileName FileName precedence mismatch")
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
	s = baseSkill(t)
	report = baseReport(t, s)
	report.Files = append(report.Files, inspect.FileStat{RelPath: "references/gone.md", Category: "references", Exists: true})
	got = findRule(Lint(s, report, defaultLintConfig()), "SEC-001")
	if len(got) != 0 {
		t.Fatalf("missing attached file should be skipped: %#v", got)
	}
}

func lintNameFixture(t *testing.T, dirName, name string) []Diagnostic {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "skills", dirName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	content := "---\nname: " + strconv.Quote(name) + "\ndescription: " + strconv.Quote(validDescription) + "\n---\n\n# Demo\n"
	if err := os.WriteFile(filepath.Join(dir, skill.FileName), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	s := skill.ParseContent([]byte(content))
	s.Dir = dir
	s.RelPath = "skills/" + dirName
	return Lint(s, nil, defaultLintConfig())
}

func lintDescriptionFixture(t *testing.T, description, compatibility string) []Diagnostic {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "skills", "demo-skill")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	content := "---\nname: demo-skill\ndescription: " + strconv.Quote(description)
	if compatibility != "" {
		content += "\ncompatibility: " + strconv.Quote(compatibility)
	}
	content += "\n---\n\n# Demo\n"
	if err := os.WriteFile(filepath.Join(dir, skill.FileName), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	s := skill.ParseContent([]byte(content))
	s.Dir = dir
	s.RelPath = "skills/demo-skill"
	return Lint(s, nil, defaultLintConfig())
}

func TestSpec002UnicodeAndNormalization(t *testing.T) {
	cases := []struct {
		label     string
		dirName   string
		name      string
		want      []string
		wantValid bool
	}{
		{label: "ascii kebab", dirName: "demo-skill", name: "demo-skill", wantValid: true},
		{label: "trimmed name", dirName: "spaced-name", name: "  spaced-name  ", wantValid: true},
		{label: "chinese rejected", dirName: "技能", name: "技能", want: []string{"ASCII"}},
		{label: "russian rejected", dirName: "мой-навык", name: "мой-навык", want: []string{"ASCII"}},
		{label: "accented rejected", dirName: "café", name: "café", want: []string{"ASCII"}},
		{label: "64 chars", dirName: strings.Repeat("a", 64), name: strings.Repeat("a", 64), wantValid: true},
		{label: "65 chars", dirName: strings.Repeat("a", 65), name: strings.Repeat("a", 65), want: []string{"at most 64 characters"}},
		{label: "uppercase", dirName: "MySkill", name: "MySkill", want: []string{"must be lowercase"}},
		{label: "consecutive hyphens", dirName: "my--skill", name: "my--skill", want: []string{"consecutive hyphens"}},
		{label: "leading hyphen", dirName: "-leading", name: "-leading", want: []string{"start or end with a hyphen"}},
		{label: "underscore", dirName: "my_skill", name: "my_skill", want: []string{"ASCII letters"}},
		{label: "directory mismatch", dirName: "demo-skill", name: "other-name", want: []string{"must match directory name"}},
		{label: "missing", dirName: "demo-skill", name: "", want: []string{"name is required"}},
	}
	for _, tc := range cases {
		t.Run(tc.label, func(t *testing.T) {
			got := findRule(lintNameFixture(t, tc.dirName, tc.name), "SPEC-002")
			if tc.wantValid {
				if len(got) != 0 {
					t.Fatalf("SPEC-002 = %#v, want none", got)
				}
				return
			}
			if len(got) == 0 {
				t.Fatalf("SPEC-002 = %#v, want diagnostics", got)
			}
			combined := ""
			for _, d := range got {
				combined += d.Message + "\n"
			}
			for _, want := range tc.want {
				if !strings.Contains(combined, want) {
					t.Fatalf("SPEC-002 = %q, want message containing %q", combined, want)
				}
			}
		})
	}
	// Every naming error is reported at once instead of early returning.
	multi := lintNameFixture(t, "Bad--Name", "Bad--Name")
	got := findRule(multi, "SPEC-002")
	if len(got) < 3 {
		t.Fatalf("expected all naming errors, got %#v", got)
	}
}

func TestSpec003CountsRunes(t *testing.T) {
	cases := []struct {
		label         string
		description   string
		compatibility string
		want          []string
	}{
		{label: "1024 cjk description", description: strings.Repeat("测", 1024)},
		{label: "1025 cjk description", description: strings.Repeat("测", 1025), want: []string{"description must be at most 1024 characters (got 1025)"}},
		{label: "500 cjk compatibility", description: validDescription, compatibility: strings.Repeat("兼", 500)},
		{label: "501 cjk compatibility", description: validDescription, compatibility: strings.Repeat("兼", 501), want: []string{"compatibility must be at most 500 characters (got 501)"}},
		{
			label:         "empty description and oversized compatibility",
			description:   "",
			compatibility: strings.Repeat("兼", 501),
			want: []string{
				"description must not be empty",
				"compatibility must be at most 500 characters (got 501)",
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.label, func(t *testing.T) {
			got := findRule(lintDescriptionFixture(t, tc.description, tc.compatibility), "SPEC-003")
			if len(got) != len(tc.want) {
				t.Fatalf("SPEC-003 = %#v, want %d message(s)", got, len(tc.want))
			}
			for i, want := range tc.want {
				if got[i].Message != want {
					t.Fatalf("SPEC-003[%d] = %q, want %q", i, got[i].Message, want)
				}
			}
		})
	}
}

func TestParseFailuresReportOnlySpec001(t *testing.T) {
	cases := []struct {
		label   string
		content string
	}{
		{label: "no frontmatter", content: "# no frontmatter\n"},
		{label: "unclosed", content: "---\nname: demo-skill\ndescription: broken\n"},
		{label: "invalid yaml", content: "---\nname: [\ndescription: broken\n---\n"},
		{label: "non mapping", content: "---\n- name\n---\n"},
	}
	for _, tc := range cases {
		t.Run(tc.label, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "demo-skill")
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, skill.FileName), []byte(tc.content), 0o644); err != nil {
				t.Fatal(err)
			}
			s := skill.ParseContent([]byte(tc.content))
			s.Dir = dir
			s.RelPath = "skills/demo-skill"
			diagnostics := Lint(s, nil, defaultLintConfig())
			if len(diagnostics) != 1 || diagnostics[0].RuleID != "SPEC-001" {
				t.Fatalf("diagnostics = %#v, want SPEC-001 only", diagnostics)
			}
		})
	}
	t.Run("missing entry file", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "demo-skill")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		s, err := skill.Load(dir)
		if !errors.Is(err, skill.ErrEntryFileNotFound) {
			t.Fatalf("Load error = %v", err)
		}
		diagnostics := Lint(s, nil, defaultLintConfig())
		if len(diagnostics) != 1 || diagnostics[0].RuleID != "SPEC-001" {
			t.Fatalf("diagnostics = %#v, want SPEC-001 only", diagnostics)
		}
		if !strings.Contains(diagnostics[0].Message, "SKILL.md not found in skill directory") {
			t.Fatalf("message = %q", diagnostics[0].Message)
		}
	})
}

func TestDiagnosticsUseActualEntryFileName(t *testing.T) {
	s := skill.ParseContent([]byte("# no frontmatter\n"))
	s.Dir = t.TempDir()
	s.FileName = skill.LowercaseFileName
	got := findRule(Lint(s, nil, defaultLintConfig()), "SPEC-001")
	if len(got) != 1 || got[0].File != skill.LowercaseFileName {
		t.Fatalf("SPEC-001 = %#v", got)
	}
	if !strings.Contains(got[0].Message, skill.LowercaseFileName) {
		t.Fatalf("message = %q", got[0].Message)
	}
}

func TestLintOverridesPerSkill(t *testing.T) {
	diataxis := baseSkill(t)
	diataxis.RelPath = "skills/diataxis"
	diataxis.Frontmatter.Name = "diataxis"
	other := baseSkill(t)
	other.RelPath = "skills/other-skill"
	other.Frontmatter.Name = "other-skill"

	diataxisReport := baseReport(t, diataxis)
	diataxisReport.L1Tokens = 130
	otherReport := baseReport(t, other)
	otherReport.L1Tokens = 130

	cfg := defaultLintConfig()
	diataxisMax := 140
	cfg.Overrides = map[string]config.LintOverride{
		"diataxis": {Budgets: config.BudgetOverride{DescriptionMaxTokens: &diataxisMax}},
	}
	if got := findRule(Lint(diataxis, diataxisReport, cfg), "CTX-001"); len(got) != 0 {
		t.Fatalf("diataxis override should allow 130 tokens: %#v", got)
	}
	if got := findRule(Lint(other, otherReport, cfg), "CTX-001"); len(got) != 1 || !strings.Contains(got[0].Message, "L1=130/120") {
		t.Fatalf("other skill should still use default budget: %#v", got)
	}
	// A path-keyed override applies too, and omitted budget fields inherit defaults.
	pathCfg := defaultLintConfig()
	bodyLines := 100
	pathCfg.Overrides = map[string]config.LintOverride{
		"skills/other-skill": {Budgets: config.BudgetOverride{BodyMaxLines: &bodyLines}, Ignore: []string{"CTX-001"}},
	}
	if got := findRule(Lint(other, otherReport, pathCfg), "CTX-001"); len(got) != 0 {
		t.Fatalf("path override ignore was not applied: %#v", got)
	}
	if resolved := pathCfg.ForSkill("other-skill", other.RelPath); resolved.Budgets.DescriptionMaxTokens != 120 || resolved.Budgets.BodyMaxLines != 100 {
		t.Fatalf("partial override budgets = %#v", resolved.Budgets)
	}
	// Overrides do not leak into other skills and the original config is untouched.
	if len(cfg.Overrides) != 1 {
		t.Fatalf("base overrides mutated: %#v", cfg.Overrides)
	}
}

func TestSec001ModernKeysAndPlaceholders(t *testing.T) {
	s := baseSkill(t)
	s.Raw = append(s.Raw, []byte("\nopenai sk-proj-abcdefghijklmnopqrstuvwxyz0123456789\nanthropic sk-ant-api03-abcdefghijklmnopqrstuvwxyz0123456789\ngithub github_pat_abcdefghijklmnopqrstuvwxyz0123456789\n")...)
	got := findRule(Lint(s, baseReport(t, s), defaultLintConfig()), "SEC-001")
	if len(got) != 3 {
		t.Fatalf("modern keys = %#v", got)
	}
	for i, want := range []string{"sk-proj-", "sk-ant-", "github_pat_"} {
		if !strings.Contains(got[i].Message, want) {
			t.Errorf("diagnostic %d = %q, want %q", i, got[i].Message, want)
		}
	}
	placeholder := baseSkill(t)
	placeholder.Raw = append(placeholder.Raw, []byte("\nsk-proj-your-api-key-here-1234567890\nsk-ant-example12345678901234567890\ngithub_pat_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx\nsk-xxxxxxxxxxxxxxxxxxxxxxxxxx\nAKIAIOSFODNN7EXAMPLE\n")...)
	if got := findRule(Lint(placeholder, baseReport(t, placeholder), defaultLintConfig()), "SEC-001"); len(got) != 0 {
		t.Fatalf("placeholders reported as secrets: %#v", got)
	}
}
