package cli

import (
	"charm.land/huh/v2"
	_ "embed"
	"errors"
	"fmt"
	"github.com/agore-dev/agore-skill/internal/atomicfile"
	"github.com/agore-dev/agore-skill/internal/config"
	"github.com/agore-dev/agore-skill/internal/git"
	"github.com/agore-dev/agore-skill/internal/ui"
	"github.com/spf13/cobra"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// InitDefaults is part of the public package API.
type InitDefaults struct{ Name, Repository, Base string }

// InitValues is part of the public package API.
type InitValues struct{ Name, Repository, Base string }

type initOptions struct{ Yes, Force, NoCI bool }

func newInitCmd(app *App) *cobra.Command {
	opts := &initOptions{}
	cmd := &cobra.Command{Use: "init", Short: "Create an agore.yaml for this repository", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error { return runInit(cmd, app, opts) }}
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
	if remote, remoteErr := app.Git.RemoteURL(workdir); remoteErr == nil {
		repository = git.StripCredentials(remote)
	}
	defaults := InitDefaults{Name: filepath.Base(workdir), Repository: repository, Base: "main"}
	values := InitValues(defaults)
	if !opts.Yes && app.IsTTY {
		if values, err = app.PromptInit(defaults); err != nil {
			return fmt.Errorf("init cancelled: %w", err)
		}
	}
	values.Name, values.Repository, values.Base = strings.TrimSpace(values.Name), strings.TrimSpace(values.Repository), strings.TrimSpace(values.Base)
	if values.Repository != "" {
		values.Repository = git.StripCredentials(values.Repository)
	}
	if values.Name == "" {
		return fmt.Errorf("project name is required")
	}
	if values.Base == "" {
		values.Base = "main"
	}
	if err := config.ValidateBranchName(values.Base); err != nil {
		return err
	}
	cfg := config.Default()
	cfg.Project.Name, cfg.Project.Repository, cfg.Workspace.Base = values.Name, values.Repository, values.Base
	cfg.Skill.Paths = detectSkillPaths(workdir)
	if err := config.Save(path, cfg); err != nil {
		return err
	}
	if err := ensureGitignore(workdir); err != nil {
		return err
	}
	if !opts.NoCI {
		if err := ensureWorkflow(workdir, values.Base, opts.Force); err != nil {
			return err
		}
	}
	app.debug("wrote config %s", path)
	_, err = fmt.Fprintln(app.Out, app.UI.Success("✓ Created ")+path)
	return err
}

func detectSkillPaths(workdir string) []string {
	rootSkill, skillsDir := isFile(filepath.Join(workdir, "SKILL.md")), isDir(filepath.Join(workdir, "skills"))
	switch {
	case !rootSkill && skillsDir:
		return []string{"skills/*"}
	case rootSkill && !skillsDir:
		return []string{"."}
	default:
		return []string{".", "skills/*"}
	}
}

func isFile(path string) bool { info, err := os.Stat(path); return err == nil && !info.IsDir() }
func isDir(path string) bool  { info, err := os.Stat(path); return err == nil && info.IsDir() }

func ensureGitignore(workdir string) error {
	path := filepath.Join(workdir, ".gitignore")
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return atomicfile.WriteFile(path, []byte("dist/\n.DS_Store\n"), 0o644)
		}
		return fmt.Errorf("read %s: %w", path, err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		if v := strings.TrimSpace(strings.TrimSuffix(line, "\r")); v == "dist" || v == "dist/" {
			return nil
		}
	}
	content := string(data)
	if content != "" && !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	return atomicfile.WriteFile(path, []byte(content+"dist/\n"), 0o644)
}

func ensureWorkflow(workdir, base string, force bool) error {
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
	return atomicfile.WriteFile(path, []byte(skillWorkflow(base)), 0o644)
}

//go:embed workflow.yml
var skillWorkflowTemplate string

func skillWorkflow(base string) string {
	return strings.ReplaceAll(skillWorkflowTemplate, "__BASE__", base)
}

func promptInitHuh(defaults InitDefaults, renderer *ui.Renderer) (InitValues, error) {
	values := InitValues(defaults)
	form := huh.NewForm(huh.NewGroup(
		huh.NewInput().Title("Project name").Value(&values.Name),
		huh.NewInput().Title("Repository URL").Description("Optional; for example https://github.com/owner/repo").Value(&values.Repository),
		huh.NewInput().Title("Base branch").Value(&values.Base),
	)).WithTheme(renderer.FormTheme())
	if err := form.Run(); err != nil {
		return InitValues{}, err
	}
	return values, nil
}
