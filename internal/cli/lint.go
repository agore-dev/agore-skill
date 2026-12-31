package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/agore-dev/agore-skill/internal/config"
	"github.com/agore-dev/agore-skill/internal/filefilter"
	"github.com/agore-dev/agore-skill/internal/inspect"
	"github.com/agore-dev/agore-skill/internal/lint"
	"github.com/agore-dev/agore-skill/internal/skill"
	"github.com/agore-dev/agore-skill/internal/workspace"
	"github.com/spf13/cobra"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ErrLintFailed is part of the public package API.
var ErrLintFailed = errors.New("lint found blocking diagnostics")

// ErrFixDiff is part of the public package API.
var ErrFixDiff = errors.New("fix dry-run found pending changes")

type lintOptions struct {
	Changed, Strict, Fix, FixDryRun bool
	Format                          string
}

func newLintCmd(app *App) *cobra.Command {
	opts := &lintOptions{}
	cmd := &cobra.Command{Use: "lint [target...]", Short: "Run deterministic static checks on one or more skills", Args: cobra.ArbitraryArgs, RunE: func(cmd *cobra.Command, args []string) error { return runLint(cmd, app, opts, args) }}
	cmd.Flags().BoolVar(&opts.Changed, "changed", false, "only lint skills changed against workspace.base")
	cmd.Flags().BoolVar(&opts.Strict, "strict", false, "treat warnings as failures")
	cmd.Flags().StringVar(&opts.Format, "format", "text", "output format: text, json, or sarif")
	cmd.Flags().BoolVar(&opts.Fix, "fix", false, "apply safe fixes atomically, then lint again")
	cmd.Flags().BoolVar(&opts.FixDryRun, "fix-dry-run", false, "print a concise unified diff without writing")
	cmd.MarkFlagsMutuallyExclusive("fix", "fix-dry-run")
	return cmd
}

func strictOverride(cmd *cobra.Command, opts *lintOptions) *bool {
	if cmd.Flags().Changed("strict") {
		v := opts.Strict
		return &v
	}
	return nil
}

func runLint(cmd *cobra.Command, app *App, opts *lintOptions, explicit []string) error {
	if err := validateOutputFormat(opts.Format, "lint", "text", "json", "sarif"); err != nil {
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
	override := strictOverride(cmd, opts)
	if len(targets) == 0 {
		return emptyLint(app, opts)
	}
	if opts.Fix || opts.FixDryRun {
		return runLintFix(app, opts, root, targets, cfg, override)
	}
	cache := filefilter.NewCache(root)
	diagnostics, failed, err := collectDiagnostics(app, root, targets, cfg.Skill.Lint, cfg.Skill.Exclude, override, cache)
	if err != nil {
		return err
	}
	if err := writeDiagnostics(app, opts.Format, diagnostics); err != nil {
		return err
	}
	if failed {
		return ErrLintFailed
	}
	return nil
}

func blocking(d []lint.Diagnostic, strict bool) bool {
	return lint.HasError(d) || (strict && lint.HasWarning(d))
}

func resolveLintConfig(cfg config.LintConfig, s *skill.Skill, target workspace.Target) config.LintConfig {
	name := target.Name
	if s != nil && strings.TrimSpace(s.Frontmatter.Name) != "" {
		name = strings.TrimSpace(s.Frontmatter.Name)
	}
	rel := target.RelPath
	if s != nil && s.RelPath != "" {
		rel = s.RelPath
	}
	return cfg.ForSkill(name, rel)
}

func effectiveStrict(override *bool, resolved config.LintConfig) bool {
	if override != nil {
		return *override
	}
	return resolved.Strict
}

func displaySkill(t workspace.Target) string {
	if t.RelPath == "" || t.RelPath == "." {
		return t.Name
	}
	return filepath.ToSlash(t.RelPath)
}

func writeJSON(app *App, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(app.Out, string(data))
	return err
}

func emptyLint(app *App, opts *lintOptions) error {
	switch opts.Format {
	case "json":
		_, err := fmt.Fprintln(app.Out, "[]")
		return err
	case "sarif":
		return writeJSON(app, lint.ToSARIF(nil, app.Version))
	}
	msg := "No skills found."
	if opts.Changed {
		msg = "No changed skills."
	}
	_, err := fmt.Fprintln(app.Out, app.UI.Muted(msg))
	return err
}

func writeDiagnostics(app *App, format string, diagnostics []lint.Diagnostic) error {
	switch format {
	case "json":
		return writeJSON(app, diagnostics)
	case "sarif":
		return writeJSON(app, lint.ToSARIF(diagnostics, app.Version))
	default:
		return app.UI.RenderLint(app.Out, diagnostics)
	}
}

func collectDiagnostics(app *App, root string, targets []workspace.Target, cfg config.LintConfig, exclude []string, override *bool, cache *filefilter.Cache) ([]lint.Diagnostic, bool, error) {
	diagnostics := []lint.Diagnostic{}
	failed := false
	for _, target := range targets {
		s, _, found, err := loadLintTarget(app, root, target, cfg, exclude, cache)
		if err != nil {
			return nil, false, err
		}
		diagnostics = append(diagnostics, found...)
		if blocking(found, effectiveStrict(override, resolveLintConfig(cfg, s, target))) {
			failed = true
		}
	}
	return diagnostics, failed, nil
}

func loadLintTarget(app *App, root string, target workspace.Target, lintConfig config.LintConfig, exclude []string, cache *filefilter.Cache) (*skill.Skill, *inspect.Report, []lint.Diagnostic, error) {
	s, err := skill.Load(target.Dir)
	report := &inspect.Report{SkillName: target.Name, SkillDir: target.RelPath, Files: []inspect.FileStat{}, BrokenRefs: []string{}, OrphanFiles: []string{}}
	if err != nil {
		if s == nil {
			s = skill.ParseFile(filepath.Join(target.Dir, skill.FileName))
		}
		s.Dir = target.Dir
		s.RelPath = target.RelPath
		return s, report, lint.Lint(s, report, lintConfig), nil
	}
	s.Root, s.RelPath = root, target.RelPath
	analyzed, analyzeErr := inspect.AnalyzeWithOptions(s, inspect.Options{Root: root, Exclude: exclude, SkipVersion: true, Git: app.Git, RulesCache: cache})
	if analyzeErr != nil {
		return nil, nil, nil, fmt.Errorf("analyze skill %s: %w", target.Name, analyzeErr)
	}
	report = analyzed
	return s, report, lint.Lint(s, report, lintConfig), nil
}

type patchPlan struct {
	target workspace.Target
	patch  lint.FilePatch
	rel    string
	old    []byte
	mode   fs.FileMode
}

type targetDiagnostics struct {
	target workspace.Target
	diags  []lint.Diagnostic
}

func runLintFix(app *App, opts *lintOptions, root string, targets []workspace.Target, cfg config.Config, override *bool) error {
	original := []lint.Diagnostic{}
	originalFailed := false
	var plans []patchPlan
	perTarget := make([]targetDiagnostics, 0, len(targets))
	cache := filefilter.NewCache(root)
	for _, target := range targets {
		app.debug("linting %s for fixes", target.Dir)
		s, _, diagnostics, err := loadLintTarget(app, root, target, cfg.Skill.Lint, cfg.Skill.Exclude, cache)
		if err != nil {
			return err
		}
		perTarget = append(perTarget, targetDiagnostics{target: target, diags: diagnostics})
		original = append(original, diagnostics...)
		if blocking(diagnostics, effectiveStrict(override, resolveLintConfig(cfg.Skill.Lint, s, target))) {
			originalFailed = true
		}
		patches, err := lint.ApplyFixes(s, diagnostics)
		if err != nil {
			return fmt.Errorf("plan fixes for %s: %w", displaySkill(target), err)
		}
		for _, patch := range patches {
			abs, rel, err := lint.SafeSkillPath(target.Dir, patch.File)
			if err != nil {
				return fmt.Errorf("refuse to fix %s: %w", patch.File, err)
			}
			data, err := os.ReadFile(abs)
			if err != nil {
				return err
			}
			info, err := os.Lstat(abs)
			if err != nil {
				return err
			}
			plans = append(plans, patchPlan{target: target, patch: patch, rel: rel, old: data, mode: info.Mode().Perm()})
		}
	}
	if opts.FixDryRun {
		var diffs []string
		for _, plan := range plans {
			if diff := lint.RenderPatchDiff(plan.target.RelPath, plan.rel, plan.old, plan.mode, plan.patch); diff != "" {
				diffs = append(diffs, diff)
			}
		}
		out := app.Out
		if opts.Format != "text" && len(diffs) > 0 {
			if err := writeDiagnostics(app, opts.Format, original); err != nil {
				return err
			}
			out = app.Err
		}
		if len(diffs) > 0 {
			sort.Strings(diffs)
			_, _ = fmt.Fprint(out, strings.Join(diffs, ""))
			return ErrFixDiff
		}
		if err := writeDiagnostics(app, opts.Format, original); err != nil {
			return err
		}
		if originalFailed {
			return ErrLintFailed
		}
		return nil
	}
	fixes := 0
	modified := map[string]bool{}
	for _, plan := range plans {
		if err := lint.WritePatchAtomic(plan.target.Dir, plan.rel, plan.patch, plan.mode); err != nil {
			return fmt.Errorf("apply fixes for %s: %w", displaySkill(plan.target), err)
		}
		modified[plan.target.Dir] = true
		fixes += len(plan.patch.Rules)
	}
	if fixes > 0 {
		_, _ = fmt.Fprintf(app.Err, "Fixed %d issue(s)\n", fixes)
	}
	remaining := []lint.Diagnostic{}
	failed := false
	for _, entry := range perTarget {
		diags := entry.diags
		s, _ := skill.Load(entry.target.Dir)
		if modified[entry.target.Dir] {
			cache = filefilter.NewCache(root)
			reloadedSkill, _, reloaded, err := loadLintTarget(app, root, entry.target, cfg.Skill.Lint, cfg.Skill.Exclude, cache)
			if err != nil {
				return err
			}
			s = reloadedSkill
			diags = reloaded
		}
		remaining = append(remaining, diags...)
		if blocking(diags, effectiveStrict(override, resolveLintConfig(cfg.Skill.Lint, s, entry.target))) {
			failed = true
		}
	}
	if err := writeDiagnostics(app, opts.Format, remaining); err != nil {
		return err
	}
	if failed {
		return ErrLintFailed
	}
	return nil
}
