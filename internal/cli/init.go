package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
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
	NoCI  bool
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
	cmd.Flags().BoolVar(&opts.Force, "force", false, "overwrite an existing agore.yaml and generated workflow")
	cmd.Flags().BoolVar(&opts.NoCI, "no-ci", false, "skip generating the GitHub Actions workflow")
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
	cfg.Skill.Paths = detectSkillPaths(workdir)
	if err := config.Save(path, cfg); err != nil {
		return err
	}
	if err := ensureGitignore(workdir); err != nil {
		return err
	}
	if !opts.NoCI {
		if err := ensureWorkflow(workdir, opts.Force); err != nil {
			return err
		}
	}
	app.debug("wrote config %s", path)
	if _, err := fmt.Fprintln(app.out(), ui.SuccessStyle.Render("✓ Created ")+path); err != nil {
		return err
	}
	return nil
}

// detectSkillPaths picks the narrowest skill.paths default that matches the
// repository layout.
func detectSkillPaths(workdir string) []string {
	rootSkill := isFile(filepath.Join(workdir, "SKILL.md"))
	skillsDir := isDir(filepath.Join(workdir, "skills"))
	switch {
	case !rootSkill && skillsDir:
		return []string{"skills/*"}
	case rootSkill && !skillsDir:
		return []string{"."}
	default:
		return []string{".", "skills/*"}
	}
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func ensureGitignore(workdir string) error {
	path := filepath.Join(workdir, ".gitignore")
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return os.WriteFile(path, []byte("dist/\n.DS_Store\n"), 0o644)
		}
		return fmt.Errorf("read %s: %w", path, err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		switch strings.TrimSpace(strings.TrimSuffix(line, "\r")) {
		case "dist", "dist/":
			return nil
		}
	}
	content := string(data)
	if content != "" && !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	content += "dist/\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

func ensureWorkflow(workdir string, force bool) error {
	path := filepath.Join(workdir, ".github", "workflows", "agore-skill.yml")
	if info, err := os.Stat(path); err == nil {
		if !force || info.IsDir() {
			return nil
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("stat %s: %w", path, err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create workflow directory: %w", err)
	}
	if err := os.WriteFile(path, []byte(skillWorkflow), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

const skillWorkflow = `name: Skill Lifecycle

on:
  pull_request:
  push:
    branches: [main]
    tags:
      - "*/v*"
      - "v*"

permissions:
  contents: write

jobs:
  verify:
    if: ${{ !startsWith(github.ref, 'refs/tags/') }}
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0
      - uses: actions/setup-go@v5
        with:
          go-version: stable
      - name: Install agore-skill
        run: go install github.com/agore-dev/agore-skill/cmd/agore-skill@latest
      - name: Inspect changed skills
        run: agore-skill inspect --changed
      - name: Lint changed skills
        run: agore-skill lint --changed --strict
      - name: Evaluate skills
        run: agore-skill eval

  release:
    if: startsWith(github.ref, 'refs/tags/')
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0
      - uses: actions/setup-go@v5
        with:
          go-version: stable
      - name: Install agore-skill
        run: go install github.com/agore-dev/agore-skill/cmd/agore-skill@latest
      - name: Release skill
        env:
          GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
        run: agore-skill release --clean --tag "${GITHUB_REF_NAME}"
`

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
	).WithTheme(ui.FormTheme())
	if err := form.Run(); err != nil {
		return InitValues{}, err
	}
	return values, nil
}
