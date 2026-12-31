package cli

import (
	"encoding/json"
	"fmt"
	"github.com/agore-dev/agore-skill/internal/config"
	"github.com/agore-dev/agore-skill/internal/filefilter"
	"github.com/agore-dev/agore-skill/internal/inspect"
	"github.com/agore-dev/agore-skill/internal/skill"
	"github.com/agore-dev/agore-skill/internal/workspace"
	"github.com/spf13/cobra"
)

type inspectOptions struct {
	Changed bool
	Format  string
}

func newInspectCmd(app *App) *cobra.Command {
	opts := &inspectOptions{}
	cmd := &cobra.Command{Use: "inspect [target...]", Short: "Show the context footprint of one or more skills", Args: cobra.ArbitraryArgs, RunE: func(cmd *cobra.Command, args []string) error { return runInspect(cmd, app, opts, args) }}
	cmd.Flags().BoolVar(&opts.Changed, "changed", false, "only inspect skills changed against workspace.base")
	cmd.Flags().StringVar(&opts.Format, "format", "text", "output format: text or json")
	return cmd
}

func validateOutputFormat(format, command string, allowed ...string) error {
	for _, candidate := range allowed {
		if format == candidate {
			return nil
		}
	}
	return fmt.Errorf("invalid --format %q for %s (allowed: %s)", format, command, joinWords(allowed))
}

func joinWords(values []string) string {
	if len(values) == 2 {
		return values[0] + " or " + values[1]
	}
	result := ""
	for i, v := range values {
		if i > 0 {
			result += ", "
		}
		result += v
	}
	return result
}

func runInspect(cmd *cobra.Command, app *App, opts *inspectOptions, explicit []string) error {
	if err := validateOutputFormat(opts.Format, "inspect", "text", "json"); err != nil {
		return err
	}
	configPath, err := app.configPath(cmd)
	if err != nil {
		return err
	}
	app.debug("loading config %s", configPath)
	cfg, err := config.Load(configPath)
	if err != nil {
		return err
	}
	root, targets, err := selectedTargets(app, cfg, explicit)
	if err != nil {
		return err
	}
	app.debug("discovered %d skill target(s) under %s", len(targets), root)
	if opts.Changed {
		if targets, err = filterChangedTargets(app, root, cfg.Workspace.Base, targets); err != nil {
			return err
		}
		app.debug("filtered to %d changed skill(s)", len(targets))
	}
	cache := filefilter.NewCache(root)
	reports := make([]inspect.Report, 0, len(targets))
	for _, target := range targets {
		app.debug("inspecting %s", target.Dir)
		_, report, err := analyzeTargetFilteredWithOptions(root, target, inspect.Options{
			Root: root, Exclude: cfg.Skill.Exclude, Git: app.Git, RulesCache: cache,
		})
		if err != nil {
			return err
		}
		reports = append(reports, *report)
	}
	if opts.Format == "json" {
		data, err := json.MarshalIndent(reports, "", "  ")
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(app.Out, string(data))
		return err
	}
	if len(reports) == 0 {
		if opts.Changed {
			_, err := fmt.Fprintln(app.Out, app.UI.Muted("No changed skills."))
			return err
		}
		return app.UI.RenderReports(app.Out, nil, cfg.Skill.Lint.Budgets)
	}
	resolve := func(report inspect.Report) config.BudgetConfig {
		return cfg.Skill.Lint.ForSkill(report.SkillName, report.SkillDir).Budgets
	}
	return app.UI.RenderReportsWithBudgets(app.Out, reports, resolve)
}

func analyzeTargetFiltered(root string, target workspace.Target, exclude []string) (*skill.Skill, *inspect.Report, error) {
	return analyzeTargetFilteredWithOptions(root, target, inspect.Options{Root: root, Exclude: exclude})
}

func analyzeTargetFilteredWithOptions(root string, target workspace.Target, opts inspect.Options) (*skill.Skill, *inspect.Report, error) {
	s, err := skill.Load(target.Dir)
	if err != nil {
		return nil, nil, fmt.Errorf("load skill %s: %w", target.Name, err)
	}
	s.Root, s.RelPath = root, target.RelPath
	report, err := inspect.AnalyzeWithOptions(s, opts)
	if err != nil {
		return s, nil, fmt.Errorf("analyze skill %s: %w", target.Name, err)
	}
	return s, report, nil
}
