package cli

import (
	"encoding/json"
	"fmt"
	"github.com/agore-dev/agore-skill/internal/config"
	"github.com/agore-dev/agore-skill/internal/inspect"
	"github.com/agore-dev/agore-skill/internal/skill"
	"github.com/agore-dev/agore-skill/internal/ui"
	"github.com/agore-dev/agore-skill/internal/workspace"
	"github.com/spf13/cobra"
)

type inspectOptions struct{ Changed, JSON bool }

func newInspectCmd(app *App) *cobra.Command {
	opts := &inspectOptions{}
	cmd := &cobra.Command{Use: "inspect [target...]", Short: "Show the context footprint of one or more skills", Args: cobra.ArbitraryArgs, RunE: func(cmd *cobra.Command, args []string) error { return runInspect(cmd, app, opts, args) }}
	cmd.Flags().BoolVar(&opts.Changed, "changed", false, "only inspect skills changed against workspace.base")
	cmd.Flags().BoolVar(&opts.JSON, "json", false, "print a JSON array of inspect reports")
	return cmd
}
func runInspect(cmd *cobra.Command, app *App, opts *inspectOptions, explicit []string) error {
	configPath, err := app.configPath(cmd)
	if err != nil {
		return err
	}
	cfg, err := config.Load(configPath)
	if err != nil {
		return err
	}
	root, targets, err := selectedTargets(app, cfg, explicit)
	if err != nil {
		return err
	}
	if opts.Changed {
		if targets, err = filterChangedTargets(app, root, cfg.Workspace.Base, targets); err != nil {
			return err
		}
	}
	reports := make([]inspect.Report, 0, len(targets))
	for _, target := range targets {
		_, report, err := analyzeTargetFiltered(root, target, cfg.Skill.Exclude)
		if err != nil {
			return err
		}
		reports = append(reports, *report)
	}
	if opts.JSON {
		data, err := json.MarshalIndent(reports, "", "  ")
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(app.Out, string(data))
		return err
	}
	if len(reports) == 0 {
		if opts.Changed {
			_, err := fmt.Fprintln(app.Out, ui.Muted("No changed skills."))
			return err
		}
		return ui.RenderReports(app.Out, nil, cfg.Skill.Lint.Budgets)
	}
	app.debug("inspecting %d skill(s)", len(reports))
	return ui.RenderReports(app.Out, reports, cfg.Skill.Lint.Budgets)
}
func analyzeTargetFiltered(root string, target workspace.Target, exclude []string) (*skill.Skill, *inspect.Report, error) {
	s, err := skill.Load(target.Dir)
	if err != nil {
		return nil, nil, fmt.Errorf("load skill %s: %w", target.Name, err)
	}
	s.Root, s.RelPath = root, target.RelPath
	report, err := inspect.AnalyzeWithOptions(s, inspect.Options{Root: root, Exclude: exclude})
	if err != nil {
		return s, nil, fmt.Errorf("analyze skill %s: %w", target.Name, err)
	}
	return s, report, nil
}
