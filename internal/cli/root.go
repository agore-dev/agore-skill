// Package cli assembles the six agore-skill subcommands.
package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"

	"github.com/charmbracelet/log"
	"github.com/spf13/cobra"

	"github.com/agore-dev/agore-skill/internal/config"
	"github.com/agore-dev/agore-skill/internal/release"
	"github.com/agore-dev/agore-skill/internal/workspace"
)

// App carries the process dependencies so every command can be tested without
// touching the real terminal, filesystem working directory or subprocesses.
type App struct {
	Out     io.Writer
	Err     io.Writer
	In      io.Reader
	WorkDir string
	IsTTY   bool
	Verbose bool

	Getenv   func(string) string
	LookPath func(string) (string, error)

	RunCommand func(ctx context.Context, path string, args []string, stdin io.Reader, stdout, stderr io.Writer) error

	ChangedFiles     func(root, base string) ([]string, error)
	DescribeTag      func(root string) (string, error)
	WorkingTreeClean func(root string) (bool, error)
	RemoteURL        func(root string) (string, error)

	PromptInit   func(InitDefaults) (InitValues, error)
	PromptCreate func(CreateDefaults) (CreateValues, error)

	PublishGitHub  func(ctx context.Context, req release.GitHubRequest) error
	PublishClawhub func(ctx context.Context, req release.ClawhubRequest) error
}

// NewApp returns an App connected to the real process environment.
func NewApp() *App {
	return &App{
		Out:      os.Stdout,
		Err:      os.Stderr,
		In:       os.Stdin,
		IsTTY:    stdinIsTTY(),
		Getenv:   os.Getenv,
		LookPath: exec.LookPath,
		RunCommand: func(ctx context.Context, path string, args []string, stdin io.Reader, stdout, stderr io.Writer) error {
			cmd := exec.CommandContext(ctx, path, args...)
			cmd.Stdin = stdin
			cmd.Stdout = stdout
			cmd.Stderr = stderr
			return cmd.Run()
		},
		ChangedFiles:     workspace.ChangedFiles,
		DescribeTag:      gitDescribeTag,
		WorkingTreeClean: gitWorkingTreeClean,
		RemoteURL:        gitRemoteURL,
		PromptInit:       promptInitHuh,
		PromptCreate:     promptCreateHuh,
	}
}

func stdinIsTTY() bool {
	info, err := os.Stdin.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// NewRootCmd creates the fang/cobra command tree with the real environment.
func NewRootCmd() *cobra.Command {
	return NewRootCmdWithApp(NewApp())
}

// NewRootCmdWithApp creates the command tree bound to app.
func NewRootCmdWithApp(app *App) *cobra.Command {
	root := &cobra.Command{
		Use:           "agore-skill",
		Short:         "Agent Skill lifecycle manager for the Agore ecosystem",
		Long:          "agore-skill initializes, scaffolds, inspects, lints, evaluates and releases Agent Skills. Versioning is driven by independent git tags; SKILL.md is never modified.",
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
		PersistentPreRun: func(cmd *cobra.Command, _ []string) {
			if flag := cmd.Root().PersistentFlags().Lookup("verbose"); flag != nil {
				app.Verbose = flag.Value.String() == "true"
			}
		},
	}
	root.PersistentFlags().String("config", config.DefaultFileName, "path to agore.yaml")
	root.PersistentFlags().Bool("verbose", false, "enable verbose diagnostics")
	root.AddCommand(
		newInitCmd(app),
		newCreateCmd(app),
		newInspectCmd(app),
		newLintCmd(app),
		newEvalCmd(app),
		newReleaseCmd(app),
	)
	return root
}

func (a *App) out() io.Writer {
	if a.Out == nil {
		return io.Discard
	}
	return a.Out
}

func (a *App) errOut() io.Writer {
	if a.Err == nil {
		return io.Discard
	}
	return a.Err
}

func (a *App) workdir() (string, error) {
	dir := a.WorkDir
	if dir == "" {
		var err error
		dir, err = os.Getwd()
		if err != nil {
			return "", fmt.Errorf("resolve working directory: %w", err)
		}
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", fmt.Errorf("resolve working directory: %w", err)
	}
	return abs, nil
}

func (a *App) configPath(cmd *cobra.Command) (string, error) {
	workdir, err := a.workdir()
	if err != nil {
		return "", err
	}
	name := config.DefaultFileName
	if flag := cmd.Flags().Lookup("config"); flag != nil {
		name = flag.Value.String()
	} else if flag := cmd.Root().PersistentFlags().Lookup("config"); flag != nil {
		name = flag.Value.String()
	}
	if name == "" {
		name = config.DefaultFileName
	}
	if !filepath.IsAbs(name) {
		name = filepath.Join(workdir, name)
	}
	return name, nil
}

func (a *App) changedFiles(root, base string) ([]string, error) {
	if a.ChangedFiles != nil {
		return a.ChangedFiles(root, base)
	}
	return workspace.ChangedFiles(root, base)
}

func (a *App) describeTag(root string) (string, error) {
	if a.DescribeTag != nil {
		return a.DescribeTag(root)
	}
	return gitDescribeTag(root)
}

// usesDefaultDescribeTag reports whether DescribeTag still points at the real
// git implementation. Tests replace it with a fake; in that case release must
// honor the fake instead of probing git directly for --skill.
func (a *App) usesDefaultDescribeTag() bool {
	if a.DescribeTag == nil {
		return true
	}
	return reflect.ValueOf(a.DescribeTag).Pointer() == reflect.ValueOf(gitDescribeTag).Pointer()
}

func (a *App) workingTreeClean(root string) (bool, error) {
	if a.WorkingTreeClean != nil {
		return a.WorkingTreeClean(root)
	}
	return gitWorkingTreeClean(root)
}

func (a *App) remoteURL(root string) (string, error) {
	if a.RemoteURL != nil {
		return a.RemoteURL(root)
	}
	return gitRemoteURL(root)
}

func (a *App) lookPath(name string) (string, error) {
	if a.LookPath != nil {
		return a.LookPath(name)
	}
	return exec.LookPath(name)
}

func (a *App) getenv(name string) string {
	if a.Getenv != nil {
		return a.Getenv(name)
	}
	return os.Getenv(name)
}

func (a *App) debug(format string, args ...any) {
	if !a.Verbose {
		return
	}
	logger := log.New(a.errOut())
	logger.SetLevel(log.DebugLevel)
	logger.Debugf(format, args...)
}

// selectedTargets resolves the configured workspace and optional explicit names.
func selectedTargets(app *App, cfg config.Config, explicit []string) (string, []workspace.Target, error) {
	root, err := app.workdir()
	if err != nil {
		return "", nil, err
	}
	targets, err := workspace.Select(root, cfg.Skill.Paths, explicit)
	if err != nil {
		return root, nil, err
	}
	return root, targets, nil
}

func filterChangedTargets(app *App, root, base string, targets []workspace.Target) ([]workspace.Target, error) {
	files, err := app.changedFiles(root, base)
	if err != nil {
		return nil, err
	}
	return workspace.FilterChanged(targets, files), nil
}

func gitDescribeTag(root string) (string, error) {
	if tags, err := gitTagsPointingAt(root); err == nil {
		var candidates []string
		for _, tag := range tags {
			if isReleaseTag(tag) {
				candidates = append(candidates, tag)
			}
		}
		if len(candidates) > 0 {
			sort.Strings(candidates)
			return candidates[0], nil
		}
	}

	cmd := exec.Command("git", "-C", root, "describe", "--tags", "--exact-match", "HEAD")
	out, err := cmd.Output()
	if err != nil {
		detail := strings.TrimSpace(err.Error())
		var exitErr *exec.ExitError
		if ok := asExitError(err, &exitErr); ok && len(exitErr.Stderr) > 0 {
			detail = strings.TrimSpace(string(exitErr.Stderr))
		}
		return "", fmt.Errorf("no exact tag on HEAD (use --tag or --snapshot): %s", detail)
	}
	tag := strings.TrimSpace(string(out))
	if tag == "" {
		return "", fmt.Errorf("no exact tag on HEAD (use --tag or --snapshot)")
	}
	return tag, nil
}

func gitTagsPointingAt(root string) ([]string, error) {
	cmd := exec.Command("git", "-C", root, "tag", "--points-at", "HEAD")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	var tags []string
	for _, line := range strings.Split(string(out), "\n") {
		if tag := strings.TrimSpace(line); tag != "" {
			tags = append(tags, tag)
		}
	}
	return tags, nil
}

func isReleaseTag(tag string) bool {
	if idx := strings.LastIndex(tag, "/"); idx >= 0 {
		name := tag[:idx]
		_, err := release.ParseReleaseTag(tag, []string{name})
		return err == nil
	}
	return release.IsSemver(tag)
}

// gitSkillTagPointsAt returns the lexicographically first release tag for one
// skill that points at HEAD, or an empty string.
func gitSkillTagPointsAt(root, skill string) (string, error) {
	tags, err := gitTagsPointingAt(root)
	if err != nil {
		return "", err
	}
	prefix := skill + "/"
	var candidates []string
	for _, tag := range tags {
		if strings.HasPrefix(tag, prefix) && release.IsSemver(strings.TrimPrefix(tag, prefix)) {
			candidates = append(candidates, tag)
		}
	}
	if len(candidates) == 0 {
		return "", nil
	}
	sort.Strings(candidates)
	return candidates[0], nil
}

func asExitError(err error, target **exec.ExitError) bool {
	for err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			*target = exitErr
			return true
		}
		unwrapper, ok := err.(interface{ Unwrap() error })
		if !ok {
			return false
		}
		err = unwrapper.Unwrap()
	}
	return false
}

func gitWorkingTreeClean(root string) (bool, error) {
	cmd := exec.Command("git", "-C", root, "status", "--porcelain")
	out, err := cmd.Output()
	if err != nil {
		return false, fmt.Errorf("check git working tree: %w", err)
	}
	return strings.TrimSpace(string(out)) == "", nil
}

func gitRemoteURL(root string) (string, error) {
	cmd := exec.Command("git", "-C", root, "remote", "get-url", "origin")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("read git remote origin: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}
