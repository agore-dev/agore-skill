package ui

import (
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"strings"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
	"github.com/charmbracelet/lipgloss/tree"

	"github.com/agore-dev/agore-skill/internal/config"
	"github.com/agore-dev/agore-skill/internal/inspect"
	"github.com/agore-dev/agore-skill/internal/lint"
)

// EvalHint is the message shown when the separate agore-eval engine is absent.
const EvalHint = "agore-eval binary not found in PATH. The evaluation engine is distributed separately and will be linked in a future release."

var barModel = progress.New(
	progress.WithWidth(24),
	progress.WithoutPercentage(),
	progress.WithDefaultGradient(),
)

// RenderReports writes one lipgloss panel per inspect report.
func RenderReports(w io.Writer, reports []inspect.Report, budgets config.BudgetConfig) error {
	if len(reports) == 0 {
		_, err := fmt.Fprintln(w, MutedStyle.Render("No skills found."))
		return err
	}
	for i, report := range reports {
		if i > 0 {
			if _, err := fmt.Fprintln(w); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintln(w, renderReport(report, budgets)); err != nil {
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

	badge := ""
	switch {
	case report.LatestVersion == "":
		badge = MutedStyle.Render("  [unreleased]")
	case report.UnreleasedCommits == 0:
		badge = SuccessStyle.Render("  [" + report.LatestVersion + "]")
	default:
		badge = WarningStyle.Render(fmt.Sprintf("  [%s · +%d unreleased]", report.LatestVersion, report.UnreleasedCommits))
	}
	title := TitleStyle.Render(report.SkillName) + "  " + MutedStyle.Render(report.SkillDir) + badge
	l1 := fmt.Sprintf("L1 Metadata: %s / %d tokens",
		AccentStyle.Render(fmt.Sprintf("%d", report.L1Tokens)), budgets.DescriptionMaxTokens)
	l2 := fmt.Sprintf("L2 Body: %s / %d tokens (%d / %d lines)",
		AccentStyle.Render(fmt.Sprintf("%d", report.L2Tokens)), budgets.BodyMaxTokens,
		report.L2Lines, budgets.BodyMaxLines)

	lines := []string{
		title,
		l1,
		renderBar(report.L1Tokens, budgets.DescriptionMaxTokens),
		l2,
		renderBar(report.L2Tokens, budgets.BodyMaxTokens),
		"",
		TitleStyle.Render("L3 Progressive Disclosure") + "  " + MutedStyle.Render(fmt.Sprintf("%d tokens", report.L3TotalTokens)),
		renderTree(report),
	}
	return PanelStyle.Render(strings.Join(lines, "\n"))
}

func renderBar(value, limit int) string {
	ratio := 0.0
	if limit > 0 {
		ratio = float64(value) / float64(limit)
	}
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 1 {
		ratio = 1
	}
	return "  " + barModel.ViewAs(ratio)
}

func renderTree(report inspect.Report) string {
	files := make([]inspect.FileStat, 0, len(report.Files))
	// Preserve deterministic category grouping regardless of scan order.
	for _, file := range report.Files {
		switch file.Category {
		case "references", "scripts", "assets":
			files = append(files, file)
		}
	}
	if len(files) == 0 {
		return MutedStyle.Render("No attached references, scripts, or assets.")
	}
	sort.SliceStable(files, func(i, j int) bool {
		if files[i].Category != files[j].Category {
			return categoryOrder(files[i].Category) < categoryOrder(files[j].Category)
		}
		return files[i].RelPath < files[j].RelPath
	})

	root := tree.New().
		Root("SKILL.md").
		Enumerator(tree.RoundedEnumerator).
		EnumeratorStyle(MutedStyle).
		ItemStyle(lipgloss.NewStyle())
	for _, category := range []string{"references", "scripts", "assets"} {
		var children []any
		for _, file := range files {
			if file.Category != category {
				continue
			}
			children = append(children, renderTreeLeaf(file))
		}
		if len(children) > 0 {
			root.Child(tree.New().Root(category + "/").Child(children...))
		}
	}
	return root.String()
}

func categoryOrder(category string) int {
	switch category {
	case "references":
		return 0
	case "scripts":
		return 1
	case "assets":
		return 2
	default:
		return 3
	}
}

func renderTreeLeaf(file inspect.FileStat) string {
	name := file.RelPath
	if idx := strings.IndexByte(name, '/'); idx >= 0 {
		name = name[idx+1:]
	}
	label := name
	if !file.Exists {
		label = ErrorStyle.Render("[MISSING] ") + label
	} else {
		if file.Binary {
			label = fmt.Sprintf("%s (%d B, binary)", label, file.Bytes)
		} else {
			label = fmt.Sprintf("%s (%d tokens)", label, file.Tokens)
		}
		if !file.Referenced {
			label = WarningStyle.Render("[ORPHAN] ") + label
		}
	}
	if file.Executable {
		label += MutedStyle.Render(" [exec]")
	}
	return label
}

// RenderLint writes the diagnostics table or a clean summary.
func RenderLint(w io.Writer, diagnostics []lint.Diagnostic) error {
	if len(diagnostics) == 0 {
		_, err := fmt.Fprintln(w, SuccessStyle.Render("✓ No lint issues found."))
		return err
	}
	t := table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(MutedStyle).
		Headers("Skill", "Rule", "Severity", "File", "Message")
	for _, diagnostic := range diagnostics {
		severity := diagnostic.Severity
		switch diagnostic.Severity {
		case lint.SeverityError:
			severity = ErrorBadge.Render(diagnostic.Severity)
		case lint.SeverityWarning:
			severity = WarningBadge.Render(diagnostic.Severity)
		}
		t.Row(diagnostic.Skill, diagnostic.RuleID, severity, diagnostic.File, diagnostic.Message)
	}
	if _, err := fmt.Fprintln(w, t.Render()); err != nil {
		return err
	}
	errors, warnings := 0, 0
	for _, diagnostic := range diagnostics {
		switch diagnostic.Severity {
		case lint.SeverityError:
			errors++
		case lint.SeverityWarning:
			warnings++
		}
	}
	_, err := fmt.Fprintln(w, MutedStyle.Render(fmt.Sprintf("%d error(s), %d warning(s)", errors, warnings)))
	return err
}

// RenderEvalHint returns the styled standalone evaluation message.
func RenderEvalHint() string {
	return WarningStyle.Render(EvalHint)
}

// RelativeDisplay returns a slash path for display.
func RelativeDisplay(path string) string {
	return filepath.ToSlash(path)
}
