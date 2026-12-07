package ui

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/agore-dev/agore-skill/internal/config"
	"github.com/agore-dev/agore-skill/internal/inspect"
	"github.com/agore-dev/agore-skill/internal/lint"
)

type errWriter struct{}

func (errWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func sampleReport() inspect.Report {
	return inspect.Report{
		SkillName:     "demo-skill",
		SkillDir:      "skills/demo-skill",
		L1Tokens:      20,
		L2Tokens:      80,
		L2Lines:       12,
		L3TotalTokens: 300,
		Files: []inspect.FileStat{
			{RelPath: "references/guide.md", Category: "references", Tokens: 100, Exists: true, Referenced: true},
			{RelPath: "references/orphan.md", Category: "references", Tokens: 50, Exists: true, Referenced: false},
			{RelPath: "references/missing.md", Category: "references", Exists: false, Referenced: true},
			{RelPath: "scripts/run.sh", Category: "scripts", Tokens: 30, Exists: true, Referenced: true, Executable: true},
			{RelPath: "assets/logo.png", Category: "assets", Tokens: 120, Exists: true, Referenced: true},
			{RelPath: "notes.txt", Category: "other", Tokens: 10, Exists: true},
		},
		BrokenRefs:  []string{"references/missing.md"},
		OrphanFiles: []string{"references/orphan.md"},
	}
}

func TestRenderReports(t *testing.T) {
	var buf bytes.Buffer
	budgets := config.Default().Skill.Lint.Budgets
	if err := RenderReports(&buf, []inspect.Report{sampleReport()}, budgets); err != nil {
		t.Fatalf("RenderReports: %v", err)
	}
	out := buf.String()
	for _, want := range []string{
		"demo-skill", "skills/demo-skill",
		"L1 Metadata", "20 / 120 tokens",
		"L2 Body", "80 / 2500 tokens (12 / 300 lines)",
		"L3 Progressive Disclosure", "300 tokens",
		"guide.md (100 tokens)", "[ORPHAN]", "orphan.md", "[MISSING]", "missing.md",
		"run.sh (30 tokens)", "[exec]", "logo.png (120 tokens)",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "notes.txt") {
		t.Errorf("other category should not be in the L3 tree:\n%s", out)
	}
}

func TestRenderReportsMultipleAndEmpty(t *testing.T) {
	var buf bytes.Buffer
	report := sampleReport()
	report.SkillName = "second"
	if err := RenderReports(&buf, []inspect.Report{sampleReport(), report}, config.BudgetConfig{}); err != nil {
		t.Fatal(err)
	}
	if strings.Count(buf.String(), "L1 Metadata") != 2 {
		t.Errorf("expected two panels:\n%s", buf.String())
	}

	buf.Reset()
	if err := RenderReports(&buf, nil, config.BudgetConfig{}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "No skills found.") {
		t.Errorf("output = %q", buf.String())
	}
}

func TestRenderReportsNoAttachedFiles(t *testing.T) {
	report := sampleReport()
	report.Files = nil
	var buf bytes.Buffer
	if err := RenderReports(&buf, []inspect.Report{report}, config.Default().Skill.Lint.Budgets); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "No attached references") {
		t.Errorf("output = %q", buf.String())
	}
}

func TestRenderBarClamps(t *testing.T) {
	if got := renderBar(-1, 100); got == "" {
		t.Error("negative bar empty")
	}
	if got := renderBar(200, 100); got == "" {
		t.Error("over-budget bar empty")
	}
	if got := renderBar(10, 0); got == "" {
		t.Error("zero max bar empty")
	}
}

func TestRenderLintClean(t *testing.T) {
	var buf bytes.Buffer
	if err := RenderLint(&buf, nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "No lint issues") {
		t.Errorf("output = %q", buf.String())
	}
}

func TestRenderLintDiagnostics(t *testing.T) {
	diagnostics := []lint.Diagnostic{
		{RuleID: "SPEC-001", Severity: lint.SeverityError, Skill: "demo", File: "SKILL.md", Message: "bad frontmatter"},
		{RuleID: "TRIG-001", Severity: lint.SeverityWarning, Skill: "demo", File: "SKILL.md", Message: "short description"},
		{RuleID: "UNKNOWN", Severity: "Info", Skill: "demo", Message: "other"},
	}
	var buf bytes.Buffer
	if err := RenderLint(&buf, diagnostics); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{"SPEC-001", "TRIG-001", "bad frontmatter", "short description", "1 error(s)", "1 warning(s)"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
}

func TestRenderEvalHintAndRelativeDisplay(t *testing.T) {
	if got := RenderEvalHint(); !strings.Contains(got, EvalHint) {
		t.Errorf("hint = %q", got)
	}
	if got := RelativeDisplay("skills/demo/SKILL.md"); got != "skills/demo/SKILL.md" {
		t.Errorf("RelativeDisplay = %q", got)
	}
}

func TestRenderWriteErrors(t *testing.T) {
	if err := RenderReports(errWriter{}, []inspect.Report{sampleReport()}, config.Default().Skill.Lint.Budgets); err == nil {
		t.Error("expected render reports write error")
	}
	if err := RenderReports(errWriter{}, nil, config.BudgetConfig{}); err == nil {
		t.Error("expected empty render write error")
	}
	if err := RenderLint(errWriter{}, nil); err == nil {
		t.Error("expected clean lint write error")
	}
	if err := RenderLint(errWriter{}, []lint.Diagnostic{{RuleID: "X", Severity: lint.SeverityError}}); err == nil {
		t.Error("expected lint table write error")
	}
}

func TestRenderVersionBadges(t *testing.T) {
	cases := []struct {
		version    string
		unreleased int
		want       string
	}{
		{"", 0, "[unreleased]"},
		{"v1.2.0", 0, "[v1.2.0]"},
		{"v1.2.0", 3, "[v1.2.0 · +3 unreleased]"},
	}
	for _, tc := range cases {
		report := sampleReport()
		report.LatestVersion = tc.version
		report.UnreleasedCommits = tc.unreleased
		var buf bytes.Buffer
		if err := RenderReports(&buf, []inspect.Report{report}, config.Default().Skill.Lint.Budgets); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(buf.String(), tc.want) {
			t.Errorf("output missing %q:\n%s", tc.want, buf.String())
		}
	}
}

func TestRenderBinaryLeaf(t *testing.T) {
	got := renderTreeLeaf(inspect.FileStat{RelPath: "references/blob.bin", Exists: true, Bytes: 2048, Binary: true})
	if !strings.Contains(got, "blob.bin (2048 B, binary)") {
		t.Errorf("leaf = %q", got)
	}
	if strings.Contains(got, "tokens") {
		t.Errorf("binary leaf rendered tokens: %q", got)
	}
}

func TestCategoryOrderAndLeaf(t *testing.T) {
	if categoryOrder("references") != 0 || categoryOrder("scripts") != 1 || categoryOrder("assets") != 2 || categoryOrder("other") != 3 {
		t.Error("category order mismatch")
	}
	if got := renderTreeLeaf(inspect.FileStat{RelPath: "assets/logo.png", Exists: true, Tokens: 5}); !strings.Contains(got, "logo.png (5 tokens)") {
		t.Errorf("leaf = %q", got)
	}
}
