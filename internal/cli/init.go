package cli

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"

	"github.com/agore-dev/agore-skill/internal/config"
	"github.com/agore-dev/agore-skill/internal/ui"
)

// InitDefaults are the detected defaults shown in the interactive form.
type InitDefaults struct {
	Name       string
	Repository string
	Base       string
}

// InitValues are the values written to agore.yaml.
type InitValues struct {
	Name       string
	Repository string
	Base       string
}

type initOptions struct {
	Yes   bool
	Force bool
}

func newInitCmd(app *App) *cobra.Command {
	opts := &initOptions{}
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Create an agore.yaml for this repository",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runInit(cmd, app, opts)
		},
	}
	cmd.Flags().BoolVarP(&opts.Yes, "yes", "y", false, "skip the interactive form and use detected defaults")
	cmd.Flags().BoolVar(&opts.Force, "force", false, "overwrite an existing agore.yaml")
	return cmd
}

func runInit(cmd *cobra.Command, app *App, opts *initOptions) error {
	workdir, err := app.workdir()
	if err != nil {
		return err
	}
	path, err := app.configPath(cmd)
	if err != nil {
		return err
	}
	if config.Exists(path) && !opts.Force {
		return fmt.Errorf("%s already exists (use --force to overwrite)", filepath.Base(path))
	}

	repository := ""
	if remote, err := app.remoteURL(workdir); err == nil {
		repository = remote
	}
	defaults := InitDefaults{
		Name:       filepath.Base(workdir),
		Repository: repository,
		Base:       "main",
	}
	values := InitValues(defaults)
	if !opts.Yes && app.IsTTY {
		prompt := app.PromptInit
		if prompt == nil {
			prompt = promptInitHuh
		}
		values, err = prompt(defaults)
		if err != nil {
			return fmt.Errorf("init cancelled: %w", err)
		}
	}
	values.Name = strings.TrimSpace(values.Name)
	values.Repository = strings.TrimSpace(values.Repository)
	values.Base = strings.TrimSpace(values.Base)
	if values.Name == "" {
		return fmt.Errorf("project name is required")
	}
	if values.Base == "" {
		values.Base = "main"
	}

	cfg := config.Default()
	cfg.Project.Name = values.Name
	cfg.Project.Repository = values.Repository
	cfg.Workspace.Base = values.Base
	if err := config.Save(path, cfg); err != nil {
		return err
	}
	app.debug("wrote config %s", path)
	if _, err := fmt.Fprintln(app.out(), ui.SuccessStyle.Render("✓ Created ")+path); err != nil {
		return err
	}
	return nil
}

func promptInitHuh(defaults InitDefaults) (InitValues, error) {
	values := InitValues(defaults)
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Project name").
				Value(&values.Name).
				Validate(func(value string) error {
					if strings.TrimSpace(value) == "" {
						return fmt.Errorf("project name is required")
					}
					return nil
				}),
			huh.NewInput().
				Title("Repository URL").
				Description("Optional; for example https://github.com/owner/repo").
				Value(&values.Repository),
			huh.NewInput().
				Title("Base branch").
				Value(&values.Base).
				Validate(func(value string) error {
					if strings.TrimSpace(value) == "" {
						return fmt.Errorf("base branch is required")
					}
					return nil
				}),
		),
	)
	if err := form.Run(); err != nil {
		return InitValues{}, err
	}
	return values, nil
}
