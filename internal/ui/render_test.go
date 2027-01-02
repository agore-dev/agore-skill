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
		SkillName: "demo-skill", SkillDir: "skills/demo-skill", L1Tokens: 20, L2Tokens: 80, L2Lines: 12, L3TotalTokens: 300,
		Files: []inspect.FileStat{
			{RelPath: "references/guide.md", Category: "references", Tokens: 100, Exists: true, Referenced: true},
			{RelPath: "references/orphan.md", Category: "references", Tokens: 50, Exists: true, Referenced: false},
			{RelPath: "references/missing.md", Category: "references", Exists: false, Referenced: true},
			{RelPath: "scripts/run.sh", Category: "scripts", Tokens: 30, Exists: true, Referenced: true, Executable: true},
			{RelPath: "assets/logo.png", Category: "assets", Tokens: 120, Exists: true, Referenced: true},
			{RelPath: "assets/blob.bin", Category: "assets", Bytes: 2048, Exists: true, Referenced: true, Binary: true},
			{RelPath: "notes.txt", Category: "other", Tokens: 10, Exists: true},
		},
		BrokenRefs: []string{"references/missing.md"}, OrphanFiles: []string{"references/orphan.md"},
	}
}

func TestRenderReports(t *testing.T) {
	r := NewRenderer()
	r.SetNoColor(true)
	var buf bytes.Buffer
	budgets := config.Default().Skill.Lint.Budgets
	if err := r.RenderReports(&buf, []inspect.Report{sampleReport()}, budgets); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{"demo-skill", "skills/demo-skill", "L1 Metadata", "20 / 120 tokens", "L2 Body", "80 / 2500 tokens (12 / 300 lines)", "L3 Progressive Disclosure", "300 tokens", "guide.md (100 tokens)", "[ORPHAN]", "[MISSING]", "[exec]", "blob.bin (2048 B, binary)"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "notes.txt") || strings.Contains(out, "\x1b[") {
		t.Errorf("unexpected other/no-color output:\n%s", out)
	}
}

func TestRenderReportsVariants(t *testing.T) {
	r := NewRenderer()
	r.SetNoColor(true)
	var buf bytes.Buffer
	second := sampleReport()
	second.SkillName = "second"
	if err := r.RenderReports(&buf, []inspect.Report{sampleReport(), second}, config.BudgetConfig{}); err != nil {
		t.Fatal(err)
	}
	if strings.Count(buf.String(), "L1 Metadata") != 2 {
		t.Errorf("expected two panels:\n%s", buf.String())
	}
	for _, tc := range []struct {
		version    string
		unreleased int
		want       string
	}{{"", 0, "[unreleased]"}, {"v1.2.0", 0, "[v1.2.0]"}, {"v1.2.0", 3, "[v1.2.0 · +3 unreleased]"}} {
		report := sampleReport()
		report.LatestVersion, report.UnreleasedCommits = tc.version, tc.unreleased
		buf.Reset()
		if err := r.RenderReports(&buf, []inspect.Report{report}, config.Default().Skill.Lint.Budgets); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(buf.String(), tc.want) {
			t.Errorf("missing badge %q:\n%s", tc.want, buf.String())
		}
	}
	buf.Reset()
	if err := r.RenderReports(&buf, nil, config.BudgetConfig{}); err != nil || !strings.Contains(buf.String(), "No skills found.") {
		t.Errorf("empty = %q, %v", buf.String(), err)
	}
	report := sampleReport()
	report.Files = nil
	buf.Reset()
	if err := r.RenderReports(&buf, []inspect.Report{report}, config.Default().Skill.Lint.Budgets); err != nil || !strings.Contains(buf.String(), "No attached references") {
		t.Errorf("no files = %q, %v", buf.String(), err)
	}
}

func TestRenderLintAndColor(t *testing.T) {
	r := NewRenderer()
	r.SetNoColor(true)
	var buf bytes.Buffer
	if err := r.RenderLint(&buf, nil); err != nil || !strings.Contains(buf.String(), "No lint issues") {
		t.Errorf("clean lint = %q, %v", buf.String(), err)
	}
	diagnostics := []lint.Diagnostic{
		{RuleID: "SPEC-001", Severity: lint.SeverityError, Skill: "demo", File: "SKILL.md", Message: "bad frontmatter"},
		{RuleID: "TRIG-001", Severity: lint.SeverityWarning, Skill: "demo", File: "SKILL.md", Message: "short description"},
		{RuleID: "UNKNOWN", Severity: "Info", Skill: "demo", Message: "other"},
	}
	buf.Reset()
	if err := r.RenderLint(&buf, diagnostics); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{"SPEC-001", "TRIG-001", "bad frontmatter", "short description", "1 error(s)", "1 warning(s)"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "\x1b[") {
		t.Errorf("ANSI leaked in no-color mode: %q", out)
	}
	if got := r.Title("x"); got != "x" || r.StripANSI("\x1b[31mred\x1b[0m") != "red" {
		t.Errorf("no-color helpers = %q %q", got, r.StripANSI("\x1b[31mred\x1b[0m"))
	}
	if r.FormTheme() == nil || RelativeDisplay("skills/demo/SKILL.md") != "skills/demo/SKILL.md" {
		t.Error("theme/relative display failed")
	}
	colored := NewRenderer()
	if got := colored.Title("x"); got == "x" || !strings.Contains(colored.StripANSI(colored.Title("x")), "x") {
		t.Errorf("colored title = %q", got)
	}
	if got := SanitizeText("a\x1b[31mb\x1b]0;title\x07c\x00d\te\nf"); got != "abcd\te\nf" {
		t.Errorf("SanitizeText = %q", got)
	}
}

func TestRenderWriteErrors(t *testing.T) {
	r := NewRenderer()
	if err := r.RenderReports(errWriter{}, []inspect.Report{sampleReport()}, config.Default().Skill.Lint.Budgets); err == nil {
		t.Error("expected reports write error")
	}
	if err := r.RenderReports(errWriter{}, nil, config.BudgetConfig{}); err == nil {
		t.Error("expected empty reports write error")
	}
	if err := r.RenderLint(errWriter{}, nil); err == nil {
		t.Error("expected clean lint write error")
	}
	if err := r.RenderLint(errWriter{}, []lint.Diagnostic{{RuleID: "X", Severity: lint.SeverityError}}); err == nil {
		t.Error("expected lint write error")
	}
}
