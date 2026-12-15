package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/agore-dev/agore-skill/internal/config"
	"github.com/agore-dev/agore-skill/internal/inspect"
	"github.com/agore-dev/agore-skill/internal/lint"
	"github.com/agore-dev/agore-skill/internal/skill"
	"github.com/agore-dev/agore-skill/internal/ui"
	"github.com/agore-dev/agore-skill/internal/workspace"
)

// ErrLintFailed is returned when lint finds blocking diagnostics. The CLI maps
// it to exit code 1 without hard-exiting inside library code.
var ErrLintFailed = errors.New("lint found blocking diagnostics")

type lintOptions struct {
	Changed   bool
	Strict    bool
	JSON      bool
	SARIF     bool
	Fix       bool
	FixDryRun bool
}

func newLintCmd(app *App) *cobra.Command {
	opts := &lintOptions{}
	cmd := &cobra.Command{
		Use:   "lint [target...]",
		Short: "Run deterministic static checks on one or more skills",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runLint(cmd, app, opts, args)
		},
	}
	cmd.Flags().BoolVar(&opts.Changed, "changed", false, "only lint skills changed against workspace.base")
	cmd.Flags().BoolVar(&opts.Strict, "strict", false, "treat warnings as failures")
	cmd.Flags().BoolVar(&opts.JSON, "json", false, "print diagnostics as JSON")
	cmd.Flags().BoolVar(&opts.SARIF, "sarif", false, "print diagnostics as a SARIF 2.1.0 log (for github/codeql-action/upload-sarif)")
	cmd.Flags().BoolVar(&opts.Fix, "fix", false, "apply safe fixes, then lint again")
	cmd.Flags().BoolVar(&opts.FixDryRun, "fix-dry-run", false, "compute safe fixes and print a unified diff without writing")
	cmd.MarkFlagsMutuallyExclusive("fix", "fix-dry-run")
	return cmd
}

func runLint(cmd *cobra.Command, app *App, opts *lintOptions, explicit []string) error {
	if opts.JSON && opts.SARIF {
		return errors.New("--json and --sarif are mutually exclusive")
	}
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
	if len(targets) == 0 {
		if opts.JSON {
			if _, err := fmt.Fprintln(app.out(), "[]"); err != nil {
				return err
			}
		} else if opts.SARIF {
			if err := printSARIF(app, lint.ToSARIF(nil, nil)); err != nil {
				return err
			}
		} else if opts.Changed {
			if _, err := fmt.Fprintln(app.out(), ui.MutedStyle.Render("No changed skills.")); err != nil {
				return err
			}
		} else {
			if _, err := fmt.Fprintln(app.out(), ui.MutedStyle.Render("No skills found.")); err != nil {
				return err
			}
		}
		return nil
	}

	diagnostics := make([]lint.Diagnostic, 0)
	skillDirs := make(map[string]string)
	exclude := cfg.Skill.EffectiveExclude()
	if opts.Fix || opts.FixDryRun {
		return runLintFix(app, opts, root, targets, cfg, exclude)
	}
	for _, target := range targets {
		found := lintTargetWithExclude(root, target, cfg.Skill.Lint, exclude)
		for _, diagnostic := range found {
			if _, ok := skillDirs[diagnostic.Skill]; !ok {
				skillDirs[diagnostic.Skill] = filepath.ToSlash(target.RelPath)
			}
		}
		diagnostics = append(diagnostics, found...)
	}

	if opts.JSON {
		data, err := json.MarshalIndent(diagnostics, "", "  ")
		if err != nil {
			return fmt.Errorf("encode lint JSON: %w", err)
		}
		if _, err := fmt.Fprintln(app.out(), string(data)); err != nil {
			return err
		}
	} else if opts.SARIF {
		if err := printSARIF(app, lint.ToSARIF(diagnostics, skillDirs)); err != nil {
			return err
		}
	} else if err := ui.RenderLint(app.out(), diagnostics); err != nil {
		return err
	}

	strict := opts.Strict || cfg.Skill.Lint.Strict
	if lint.HasError(diagnostics) || (strict && lint.HasWarning(diagnostics)) {
		return ErrLintFailed
	}
	return nil
}

func printSARIF(app *App, log lint.SarifLog) error {
	data, err := json.MarshalIndent(log, "", "  ")
	if err != nil {
		return fmt.Errorf("encode lint SARIF: %w", err)
	}
	if _, err := fmt.Fprintln(app.out(), string(data)); err != nil {
		return err
	}
	return nil
}

func lintTarget(root string, target workspace.Target, lintConfig config.LintConfig) []lint.Diagnostic {
	return lintTargetWithExclude(root, target, lintConfig, config.Default().Skill.Exclude)
}

func lintTargetWithExclude(root string, target workspace.Target, lintConfig config.LintConfig, exclude []string) []lint.Diagnostic {
	_, _, diagnostics := loadLintTarget(root, target, lintConfig, exclude)
	return diagnostics
}

func loadLintTarget(root string, target workspace.Target, lintConfig config.LintConfig, exclude []string) (*skill.Skill, *inspect.Report, []lint.Diagnostic) {
	s, err := skill.Load(target.Dir)
	report := &inspect.Report{
		SkillName:   target.Name,
		SkillDir:    target.RelPath,
		Files:       []inspect.FileStat{},
		BrokenRefs:  []string{},
		OrphanFiles: []string{},
	}
	if err != nil {
		if s == nil {
			s = skill.ParseFile(filepath.Join(target.Dir, skill.FileName))
		}
		s.Dir = target.Dir
	} else {
		s.Root = root
		s.RelPath = target.RelPath
		if analyzed, analyzeErr := inspect.AnalyzeWithOptions(s, inspect.Options{Root: root, Exclude: exclude}); analyzeErr == nil {
			report = analyzed
		}
	}
	s.RelPath = target.RelPath
	return s, report, lint.Lint(s, report, lintConfig)
}
