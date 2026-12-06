package cli

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/agore-dev/agore-skill/internal/config"
	"github.com/agore-dev/agore-skill/internal/inspect"
	"github.com/agore-dev/agore-skill/internal/skill"
	"github.com/agore-dev/agore-skill/internal/ui"
	"github.com/agore-dev/agore-skill/internal/workspace"
)

type inspectOptions struct {
	Changed bool
	JSON    bool
}

func newInspectCmd(app *App) *cobra.Command {
	opts := &inspectOptions{}
	cmd := &cobra.Command{
		Use:   "inspect [target...]",
		Short: "Show the context footprint of one or more skills",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runInspect(cmd, app, opts, args)
		},
	}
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
		targets, err = filterChangedTargets(app, root, cfg.Workspace.Base, targets)
		if err != nil {
			return err
		}
	}

	reports := make([]inspect.Report, 0, len(targets))
	exclude := cfg.Skill.EffectiveExclude()
	for _, target := range targets {
		s, report, err := analyzeTargetFiltered(root, target, exclude)
		if err != nil {
			return err
		}
		_ = s
		reports = append(reports, *report)
	}
	if opts.JSON {
		data, err := json.MarshalIndent(reports, "", "  ")
		if err != nil {
			return fmt.Errorf("encode inspect JSON: %w", err)
		}
		if _, err := fmt.Fprintln(app.out(), string(data)); err != nil {
			return err
		}
		return nil
	}
	if len(reports) == 0 {
		if opts.Changed {
			_, err := fmt.Fprintln(app.out(), ui.MutedStyle.Render("No changed skills."))
			return err
		}
		return ui.RenderReports(app.out(), nil, cfg.Skill.Lint.Budgets)
	}
	app.debug("inspecting %d skill(s)", len(reports))
	return ui.RenderReports(app.out(), reports, cfg.Skill.Lint.Budgets)
}

func analyzeTarget(root string, target workspace.Target) (*skill.Skill, *inspect.Report, error) {
	return analyzeTargetFiltered(root, target, config.Default().Skill.Exclude)
}

func analyzeTargetFiltered(root string, target workspace.Target, exclude []string) (*skill.Skill, *inspect.Report, error) {
	s, err := skill.Load(target.Dir)
	if err != nil {
		return nil, nil, fmt.Errorf("load skill %s: %w", target.Name, err)
	}
	s.Root = root
	s.RelPath = target.RelPath
	report, err := inspect.AnalyzeWithOptions(s, inspect.Options{Root: root, Exclude: exclude})
	if err != nil {
		return nil, nil, fmt.Errorf("analyze skill %s: %w", target.Name, err)
	}
	return s, report, nil
}
