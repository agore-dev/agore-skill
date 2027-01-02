package cli

import (
	"context"
	"fmt"
	"github.com/agore-dev/agore-skill/internal/config"
	"github.com/agore-dev/agore-skill/internal/git"
	"github.com/agore-dev/agore-skill/internal/release"
	"github.com/agore-dev/agore-skill/internal/ui"
	"github.com/agore-dev/agore-skill/internal/workspace"
	"github.com/spf13/cobra"
	"io"
	"os"
	"path/filepath"
)

// GitOps is part of the public package API.
type GitOps interface {
	ChangedFiles(root, base string) ([]string, error)
	DescribeTag(root string) (string, error)
	WorkingTreeClean(root string) (bool, error)
	RemoteURL(root string) (string, error)
	SkillTagPointsAt(root, skill string) (string, error)
	LatestTag(root, skill string, rootSkill bool) string
	PreviousTag(root, skill, relPath, current string) string
	ChangelogCommits(root, skillRelPath, previousTag, currentTag string) ([]string, error)
	TagMatchesHEAD(root, tag string) (bool, error)
}

type defaultGit struct{}

func (defaultGit) ChangedFiles(root, base string) ([]string, error) {
	return git.ChangedFiles(root, base)
}
func (defaultGit) DescribeTag(root string) (string, error)    { return git.DescribeTag(root) }
func (defaultGit) WorkingTreeClean(root string) (bool, error) { return git.IsCleanTree(root) }
func (defaultGit) RemoteURL(root string) (string, error)      { return git.RemoteURL(root) }
func (defaultGit) SkillTagPointsAt(root, skill string) (string, error) {
	return git.SkillTagPointsAt(root, skill)
}
func (defaultGit) LatestTag(root, skill string, rootSkill bool) string {
	return git.LatestTag(root, skill, rootSkill)
}
func (defaultGit) PreviousTag(root, skill, relPath, current string) string {
	return git.PreviousTag(root, skill, relPath, current)
}
func (defaultGit) ChangelogCommits(root, skillRelPath, previousTag, currentTag string) ([]string, error) {
	return git.ChangelogCommits(root, skillRelPath, previousTag, currentTag)
}
func (defaultGit) TagMatchesHEAD(root, tag string) (bool, error) {
	tagCommit, err := git.TagCommit(root, tag)
	if err != nil {
		return false, err
	}
	head, err := git.HeadCommit(root)
	if err != nil {
		return false, err
	}
	return tagCommit == head, nil
}

// App is part of the public package API.
type App struct {
	Out, Err       io.Writer
	WorkDir        string
	IsTTY, Verbose bool
	Version        string
	LookupEnv      func(string) string
	UI             *ui.Renderer
	Git            GitOps
	PromptInit     func(InitDefaults) (InitValues, error)
	PromptCreate   func(CreateDefaults) (CreateValues, error)
	PublishGitHub  func(context.Context, release.GitHubRequest) error
	PublishClawhub func(context.Context, release.ClawhubRequest) error
}

// NewApp is part of the public package API.
func NewApp() *App {
	app := &App{Out: os.Stdout, Err: os.Stderr, IsTTY: stdinIsTTY(), Version: "dev",
		LookupEnv: os.Getenv, UI: ui.NewRenderer(), Git: defaultGit{}}
	app.PromptInit = func(defaults InitDefaults) (InitValues, error) { return promptInitHuh(defaults, app.UI) }
	app.PromptCreate = func(defaults CreateDefaults) (CreateValues, error) { return promptCreateHuh(defaults, app.UI) }
	app.PublishGitHub = func(ctx context.Context, req release.GitHubRequest) error {
		return release.NewGitHubPublisher(app.LookupEnv("GITHUB_TOKEN")).Publish(ctx, req)
	}
	app.PublishClawhub = func(ctx context.Context, req release.ClawhubRequest) error {
		return release.NewClawhubPublisher(app.LookupEnv("CLAWHUB_TOKEN")).Publish(ctx, req)
	}
	return app
}

// NewRootCmd is part of the public package API.
func NewRootCmd(app *App) *cobra.Command {
	if app == nil {
		app = NewApp()
	}
	if app.UI == nil {
		app.UI = ui.NewRenderer()
	}
	if app.LookupEnv == nil {
		app.LookupEnv = os.Getenv
	}
	if app.Out == nil {
		app.Out = os.Stdout
	}
	if app.Err == nil {
		app.Err = os.Stderr
	}
	root := &cobra.Command{
		Use:          "agore-skill",
		Short:        "Agent Skill lifecycle manager for the Agore ecosystem",
		Long:         "agore-skill initializes, scaffolds, inspects, lints, fixes and releases Agent Skills. Versions come from git tags; release never rewrites SKILL.md, while lint --fix repairs common issues atomically.",
		SilenceUsage: true, SilenceErrors: true,
		RunE: func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
		PersistentPreRun: func(cmd *cobra.Command, _ []string) {
			app.Verbose, _ = cmd.Root().PersistentFlags().GetBool("verbose")
			noColor, _ := cmd.Root().PersistentFlags().GetBool("no-color")
			noColor = noColor || app.LookupEnv("NO_COLOR") != "" || !writerIsTTY(app.Out)
			app.UI.SetNoColor(noColor)
		},
	}
	root.PersistentFlags().String("config", config.DefaultFileName, "path to agore.yaml")
	root.PersistentFlags().Bool("verbose", false, "enable verbose diagnostics")
	root.PersistentFlags().Bool("no-color", false, "disable color output")
	root.CompletionOptions.DisableDefaultCmd = true
	root.SetHelpCommand(&cobra.Command{Use: "help [command]", Hidden: true, Run: func(cmd *cobra.Command, args []string) {
		target := cmd.Root()
		if len(args) > 0 {
			if child, _, err := target.Find(args); err == nil {
				target = child
			}
		}
		_ = target.Help()
	}})
	root.AddCommand(newInitCmd(app), newCreateCmd(app), newInspectCmd(app), newLintCmd(app), newReleaseCmd(app))
	root.SetOut(app.Out)
	root.SetErr(app.Err)
	return root
}

func writerIsTTY(w io.Writer) bool {
	file, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func stdinIsTTY() bool { return writerIsTTY(os.Stdin) }

func (a *App) workdir() (string, error) {
	dir := a.WorkDir
	if dir == "" {
		var err error
		if dir, err = os.Getwd(); err != nil {
			return "", err
		}
	}
	return filepath.Abs(dir)
}

func (a *App) configPath(cmd *cobra.Command) (string, error) {
	workdir, err := a.workdir()
	if err != nil {
		return "", err
	}
	name := config.DefaultFileName
	if flag := cmd.Root().PersistentFlags().Lookup("config"); flag != nil && flag.Value.String() != "" {
		name = flag.Value.String()
	}
	if !filepath.IsAbs(name) {
		name = filepath.Join(workdir, name)
	}
	return name, nil
}

func (a *App) debug(format string, args ...any) {
	if a.Verbose {
		_, _ = fmt.Fprintf(a.Err, "debug: "+format+"\n", args...)
	}
}

func selectedTargets(app *App, cfg config.Config, explicit []string) (string, []workspace.Target, error) {
	root, err := app.workdir()
	if err != nil {
		return "", nil, err
	}
	targets, err := workspace.Select(root, cfg.Skill.Paths, explicit)
	return root, targets, err
}

func filterChangedTargets(app *App, root, base string, targets []workspace.Target) ([]workspace.Target, error) {
	files, err := app.Git.ChangedFiles(root, base)
	if err != nil {
		return nil, err
	}
	return workspace.FilterChanged(targets, files), nil
}
