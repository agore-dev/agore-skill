package ui

import (
	"bytes"
	"strings"
	"testing"

	"github.com/agore-dev/agore-skill/internal/config"
	"github.com/agore-dev/agore-skill/internal/inspect"
)

func TestRendererPerSkillBudgetsAndFormTheme(t *testing.T) {
	r := NewRenderer()
	if r.NoColor() {
		t.Error("default renderer should allow color")
	}
	r.SetNoColor(true)
	if !r.NoColor() {
		t.Error("NoColor not set")
	}
	report := sampleReport()
	report.SkillName = "budgeted"
	var buf bytes.Buffer
	err := r.RenderReportsWithBudgets(&buf, []inspect.Report{report}, func(inspect.Report) config.BudgetConfig {
		return config.BudgetConfig{DescriptionMaxTokens: 999, BodyMaxTokens: 888, BodyMaxLines: 777}
	})
	if err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{"/ 999 tokens", "/ 888 tokens (12 / 777 lines)"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %q", want, out)
		}
	}
	if r.FormTheme() == nil {
		t.Error("no-color form theme nil")
	}
	if NewRenderer().FormTheme() == nil {
		t.Error("color form theme nil")
	}
	var zero Renderer
	if zero.NoColor() {
		t.Error("zero renderer reported noColor")
	}
}

func TestSanitizeTextEscapes(t *testing.T) {
	cases := map[string]string{
		"plain":                     "plain",
		"a\x1b[2Jb":                 "ab",
		"a\x1b]8;;https://x\x1b\\b": "ab",
		"a\x1bPdcs\x1b\\b":          "ab",
		"a\x1b_apc\x1b\\b":          "ab",
		"line1\r\nline2\x7f\x01":    "line1\nline2",
		"tab\tkept":                 "tab\tkept",
		"unterminated\x1b[31":       "unterminated[31",
	}
	for input, want := range cases {
		if got := SanitizeText(input); got != want {
			t.Errorf("SanitizeText(%q) = %q, want %q", input, got, want)
		}
	}
	// Display sanitizer strips control characters from reported skill fields.
	r := NewRenderer()
	r.SetNoColor(true)
	evil := sampleReport()
	evil.SkillName = "bad\x1b[31mname"
	evil.Files[0].RelPath = "references/\x1b]0;x\x07guide.md"
	var buf bytes.Buffer
	if err := r.RenderReports(&buf, []inspect.Report{evil}, config.Default().Skill.Lint.Budgets); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(buf.String(), "\x1b") || strings.Contains(buf.String(), "\x07") {
		t.Errorf("escape leaked:\n%q", buf.String())
	}
}
