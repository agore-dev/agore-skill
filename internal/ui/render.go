// Package ui provides the CLI implementation.
package ui

import (
	"charm.land/bubbles/v2/progress"
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
	"charm.land/lipgloss/v2/tree"
	"fmt"
	"github.com/agore-dev/agore-skill/internal/config"
	"github.com/agore-dev/agore-skill/internal/inspect"
	"github.com/agore-dev/agore-skill/internal/lint"
	"io"
	"path/filepath"
	"strings"
)

var barModel = progress.New(progress.WithWidth(24), progress.WithoutPercentage(), progress.WithDefaultBlend())

// RenderReports is part of the public package API.
func RenderReports(w io.Writer, reports []inspect.Report, budgets config.BudgetConfig) error {
	if len(reports) == 0 {
		_, err := fmt.Fprintln(w, Muted("No skills found."))
		return err
	}
	for i, report := range reports {
		if i > 0 {
			if _, err := fmt.Fprintln(w); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintln(w, StripANSI(renderReport(report, budgets))); err != nil {
			return err
		}
	}
	return nil
}
func renderReport(report inspect.Report, budgets config.BudgetConfig) string {
	defaults := config.Default().Skill.Lint.Budgets
	if budgets.DescriptionMaxTokens <= 0 {
		budgets.DescriptionMaxTokens = defaults.DescriptionMaxTokens
	}
	if budgets.BodyMaxTokens <= 0 {
		budgets.BodyMaxTokens = defaults.BodyMaxTokens
	}
	if budgets.BodyMaxLines <= 0 {
		budgets.BodyMaxLines = defaults.BodyMaxLines
	}
	badge := Muted("  [unreleased]")
	if report.LatestVersion != "" && report.UnreleasedCommits == 0 {
		badge = Success("  [" + report.LatestVersion + "]")
	} else if report.LatestVersion != "" {
		badge = Warning(fmt.Sprintf("  [%s · +%d unreleased]", report.LatestVersion, report.UnreleasedCommits))
	}
	lines := []string{
		Title(report.SkillName) + "  " + Muted(report.SkillDir) + badge,
		fmt.Sprintf("L1 Metadata: %s / %d tokens", Accent(fmt.Sprintf("%d", report.L1Tokens)), budgets.DescriptionMaxTokens),
		renderBar(report.L1Tokens, budgets.DescriptionMaxTokens),
		fmt.Sprintf("L2 Body: %s / %d tokens (%d / %d lines)", Accent(fmt.Sprintf("%d", report.L2Tokens)), budgets.BodyMaxTokens, report.L2Lines, budgets.BodyMaxLines),
		renderBar(report.L2Tokens, budgets.BodyMaxTokens), "",
		Title("L3 Progressive Disclosure") + "  " + Muted(fmt.Sprintf("%d tokens", report.L3TotalTokens)),
		renderTree(report),
	}
	return PanelStyle.Render(strings.Join(lines, "\n"))
}
func renderBar(value, limit int) string {
	ratio := min(1.0, max(0.0, float64(value)/float64(max(1, limit))))
	return " " + barModel.ViewAs(ratio)
}
func renderTree(report inspect.Report) string {
	files := make([]inspect.FileStat, 0, len(report.Files))
	for _, file := range report.Files {
		if file.Category == "references" || file.Category == "scripts" || file.Category == "assets" {
			files = append(files, file)
		}
	}
	if len(files) == 0 {
		return Muted("No attached references, scripts, or assets.")
	}
	root := tree.New().Root("SKILL.md").Enumerator(tree.RoundedEnumerator).EnumeratorStyle(MutedStyle).ItemStyle(lipgloss.NewStyle())
	for _, category := range []string{"references", "scripts", "assets"} {
		var children []any
		for _, file := range files {
			if file.Category == category {
				children = append(children, renderTreeLeaf(file))
			}
		}
		if len(children) > 0 {
			root.Child(tree.New().Root(category + "/").Child(children...))
		}
	}
	return root.String()
}
func renderTreeLeaf(file inspect.FileStat) string {
	name := file.RelPath
	if idx := strings.IndexByte(name, '/'); idx >= 0 {
		name = name[idx+1:]
	}
	label := name
	if !file.Exists {
		label = Error("[MISSING] ") + label
	} else {
		if file.Binary {
			label = fmt.Sprintf("%s (%d B, binary)", label, file.Bytes)
		} else {
			label = fmt.Sprintf("%s (%d tokens)", label, file.Tokens)
		}
		if !file.Referenced {
			label = Warning("[ORPHAN] ") + label
		}
	}
	if file.Executable {
		label += Muted(" [exec]")
	}
	return label
}
// RenderLint is part of the public package API.
func RenderLint(w io.Writer, diagnostics []lint.Diagnostic) error {
	if len(diagnostics) == 0 {
		_, err := fmt.Fprintln(w, Success("✓ No lint issues found."))
		return err
	}
	t := table.New().Border(lipgloss.RoundedBorder()).BorderStyle(MutedStyle).Headers("Skill", "Rule", "Severity", "File", "Message")
	errs, warnings := 0, 0
	for _, d := range diagnostics {
		severity := d.Severity
		switch d.Severity {
		case lint.SeverityError:
			severity = ErrorBadge.Render(d.Severity)
			errs++
		case lint.SeverityWarning:
			severity = WarningBadge.Render(d.Severity)
			warnings++
		}
		t.Row(d.Skill, d.RuleID, severity, d.File, d.Message)
	}
	if _, err := fmt.Fprintln(w, StripANSI(t.Render())); err != nil {
		return err
	}
	_, err := fmt.Fprintln(w, StripANSI(Muted(fmt.Sprintf("%d error(s), %d warning(s)", errs, warnings))))
	return err
}
// RelativeDisplay is part of the public package API.
func RelativeDisplay(path string) string { return filepath.ToSlash(path) }
