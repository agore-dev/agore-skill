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

type progressModel = progress.Model

func newProgressModel() progressModel {
	return progress.New(progress.WithWidth(24), progress.WithoutPercentage(), progress.WithDefaultBlend())
}

// RenderReports is part of the public package API.
func (r *Renderer) RenderReports(w io.Writer, reports []inspect.Report, budgets config.BudgetConfig) error {
	return r.RenderReportsWithBudgets(w, reports, func(inspect.Report) config.BudgetConfig { return budgets })
}

// RenderReportsWithBudgets renders reports using a per-report budget resolver.
func (r *Renderer) RenderReportsWithBudgets(w io.Writer, reports []inspect.Report, resolve func(inspect.Report) config.BudgetConfig) error {
	if len(reports) == 0 {
		_, err := fmt.Fprintln(w, r.Muted("No skills found."))
		return err
	}
	for i, report := range reports {
		if i > 0 {
			if _, err := fmt.Fprintln(w); err != nil {
				return err
			}
		}
		budgets := config.Default().Skill.Lint.Budgets
		if resolve != nil {
			budgets = resolve(report)
		}
		if _, err := fmt.Fprintln(w, r.StripANSI(r.renderReport(report, budgets))); err != nil {
			return err
		}
	}
	return nil
}

func (r *Renderer) renderReport(report inspect.Report, budgets config.BudgetConfig) string {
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
	badge := r.Muted("  [unreleased]")
	if report.LatestVersion != "" && report.UnreleasedCommits == 0 {
		badge = r.Success("  [" + SanitizeText(report.LatestVersion) + "]")
	} else if report.LatestVersion != "" {
		badge = r.Warning(fmt.Sprintf("  [%s · +%d unreleased]", SanitizeText(report.LatestVersion), report.UnreleasedCommits))
	}
	lines := []string{
		r.Title(SanitizeText(report.SkillName)) + "  " + r.Muted(SanitizeText(report.SkillDir)) + badge,
		fmt.Sprintf("L1 Metadata: %s / %d tokens", r.Accent(fmt.Sprintf("%d", report.L1Tokens)), budgets.DescriptionMaxTokens),
		r.renderBar(report.L1Tokens, budgets.DescriptionMaxTokens),
		fmt.Sprintf("L2 Body: %s / %d tokens (%d / %d lines)", r.Accent(fmt.Sprintf("%d", report.L2Tokens)), budgets.BodyMaxTokens, report.L2Lines, budgets.BodyMaxLines),
		r.renderBar(report.L2Tokens, budgets.BodyMaxTokens), "",
		r.Title("L3 Progressive Disclosure") + "  " + r.Muted(fmt.Sprintf("%d tokens", report.L3TotalTokens)),
		r.renderTree(report),
	}
	return PanelStyle.Render(strings.Join(lines, "\n"))
}

func (r *Renderer) renderBar(value, limit int) string {
	ratio := min(1.0, max(0.0, float64(value)/float64(max(1, limit))))
	return " " + r.bar.ViewAs(ratio)
}

func (r *Renderer) renderTree(report inspect.Report) string {
	files := make([]inspect.FileStat, 0, len(report.Files))
	for _, file := range report.Files {
		if file.Category == "references" || file.Category == "scripts" || file.Category == "assets" {
			files = append(files, file)
		}
	}
	if len(files) == 0 {
		return r.Muted("No attached references, scripts, or assets.")
	}
	root := tree.New().Root("SKILL.md").Enumerator(tree.RoundedEnumerator).EnumeratorStyle(MutedStyle).ItemStyle(lipgloss.NewStyle())
	for _, category := range []string{"references", "scripts", "assets"} {
		var children []any
		for _, file := range files {
			if file.Category == category {
				children = append(children, r.renderTreeLeaf(file))
			}
		}
		if len(children) > 0 {
			root.Child(tree.New().Root(category + "/").Child(children...))
		}
	}
	return root.String()
}

func (r *Renderer) renderTreeLeaf(file inspect.FileStat) string {
	name := file.RelPath
	if idx := strings.IndexByte(name, '/'); idx >= 0 {
		name = name[idx+1:]
	}
	name = SanitizeText(name)
	label := name
	if !file.Exists {
		label = r.Error("[MISSING] ") + label
	} else {
		if file.Binary {
			label = fmt.Sprintf("%s (%d B, binary)", label, file.Bytes)
		} else {
			label = fmt.Sprintf("%s (%d tokens)", label, file.Tokens)
		}
		if !file.Referenced {
			label = r.Warning("[ORPHAN] ") + label
		}
	}
	if file.Executable {
		label += r.Muted(" [exec]")
	}
	return label
}

// RenderLint is part of the public package API.
func (r *Renderer) RenderLint(w io.Writer, diagnostics []lint.Diagnostic) error {
	if len(diagnostics) == 0 {
		_, err := fmt.Fprintln(w, r.Success("✓ No lint issues found."))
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
		t.Row(SanitizeText(d.Skill), SanitizeText(d.RuleID), severity, SanitizeText(d.File), SanitizeText(d.Message))
	}
	if _, err := fmt.Fprintln(w, r.StripANSI(t.Render())); err != nil {
		return err
	}
	_, err := fmt.Fprintln(w, r.StripANSI(r.Muted(fmt.Sprintf("%d error(s), %d warning(s)", errs, warnings))))
	return err
}

// RelativeDisplay is part of the public package API.
func RelativeDisplay(path string) string { return filepath.ToSlash(path) }
