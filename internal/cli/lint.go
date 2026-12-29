package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/agore-dev/agore-skill/internal/config"
	"github.com/agore-dev/agore-skill/internal/inspect"
	"github.com/agore-dev/agore-skill/internal/lint"
	"github.com/agore-dev/agore-skill/internal/skill"
	"github.com/agore-dev/agore-skill/internal/ui"
	"github.com/agore-dev/agore-skill/internal/workspace"
	"github.com/spf13/cobra"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// ErrLintFailed is part of the public package API.
var ErrLintFailed = errors.New("lint found blocking diagnostics")

// ErrFixDiff is part of the public package API.
var ErrFixDiff = errors.New("fix dry-run found pending changes")

type lintOptions struct{ Changed, Strict, JSON, SARIF, Fix, FixDryRun bool }

func newLintCmd(app *App) *cobra.Command {
	opts := &lintOptions{}
	cmd := &cobra.Command{Use: "lint [target...]", Short: "Run deterministic static checks on one or more skills", Args: cobra.ArbitraryArgs, RunE: func(cmd *cobra.Command, args []string) error { return runLint(cmd, app, opts, args) }}
	cmd.Flags().BoolVar(&opts.Changed, "changed", false, "only lint skills changed against workspace.base")
	cmd.Flags().BoolVar(&opts.Strict, "strict", false, "treat warnings as failures")
	cmd.Flags().BoolVar(&opts.JSON, "json", false, "print diagnostics as JSON")
	cmd.Flags().BoolVar(&opts.SARIF, "sarif", false, "print diagnostics as a SARIF 2.1.0 log")
	cmd.Flags().BoolVar(&opts.Fix, "fix", false, "apply safe fixes atomically, then lint again")
	cmd.Flags().BoolVar(&opts.FixDryRun, "fix-dry-run", false, "print a concise unified diff without writing")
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
		if targets, err = filterChangedTargets(app, root, cfg.Workspace.Base, targets); err != nil {
			return err
		}
	}
	if len(targets) == 0 {
		return emptyLint(app, opts)
	}
	if opts.Fix || opts.FixDryRun {
		return runLintFix(app, opts, root, targets, cfg)
	}
	diagnostics, failed := collectDiagnostics(root, targets, cfg.Skill.Lint, cfg.Skill.Exclude, opts.Strict)
	if err := writeDiagnostics(app, opts.JSON, opts.SARIF, diagnostics); err != nil {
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
	if opts.JSON {
		_, err := fmt.Fprintln(app.Out, "[]")
		return err
	}
	if opts.SARIF {
		return writeJSON(app, lint.ToSARIF(nil, Version))
	}
	msg := "No skills found."
	if opts.Changed {
		msg = "No changed skills."
	}
	_, err := fmt.Fprintln(app.Out, ui.Muted(msg))
	return err
}
func writeDiagnostics(app *App, jsonOutput, sarifOutput bool, diagnostics []lint.Diagnostic) error {
	if jsonOutput {
		return writeJSON(app, diagnostics)
	}
	if sarifOutput {
		return writeJSON(app, lint.ToSARIF(diagnostics, Version))
	}
	return ui.RenderLint(app.Out, diagnostics)
}
func collectDiagnostics(root string, targets []workspace.Target, cfg config.LintConfig, exclude []string, forcedStrict bool) ([]lint.Diagnostic, bool) {
	diagnostics := []lint.Diagnostic{}
	failed := false
	for _, target := range targets {
		s, _, found := loadLintTarget(root, target, cfg, exclude)
		diagnostics = append(diagnostics, found...)
		if blocking(found, forcedStrict || resolveLintConfig(cfg, s, target).Strict) {
			failed = true
		}
	}
	return diagnostics, failed
}
func loadLintTarget(root string, target workspace.Target, lintConfig config.LintConfig, exclude []string) (*skill.Skill, *inspect.Report, []lint.Diagnostic) {
	s, err := skill.Load(target.Dir)
	report := &inspect.Report{SkillName: target.Name, SkillDir: target.RelPath, Files: []inspect.FileStat{}, BrokenRefs: []string{}, OrphanFiles: []string{}}
	if err != nil {
		if s == nil {
			s = skill.ParseFile(filepath.Join(target.Dir, skill.FileName))
		}
		s.Dir = target.Dir
	} else {
		s.Root, s.RelPath = root, target.RelPath
		if analyzed, analyzeErr := inspect.AnalyzeWithOptions(s, inspect.Options{Root: root, Exclude: exclude}); analyzeErr == nil {
			report = analyzed
		}
	}
	s.RelPath = target.RelPath
	return s, report, lint.Lint(s, report, lintConfig)
}

type patchPlan struct {
	target workspace.Target
	patch  lint.FilePatch
	rel    string
	old    []byte
	mode   fs.FileMode
}

func runLintFix(app *App, opts *lintOptions, root string, targets []workspace.Target, cfg config.Config) error {
	original := []lint.Diagnostic{}
	originalFailed := false
	var plans []patchPlan
	for _, target := range targets {
		s, _, diagnostics := loadLintTarget(root, target, cfg.Skill.Lint, cfg.Skill.Exclude)
		original = append(original, diagnostics...)
		if blocking(diagnostics, opts.Strict || resolveLintConfig(cfg.Skill.Lint, s, target).Strict) {
			originalFailed = true
		}
		patches, err := lint.ApplyFixes(s, diagnostics)
		if err != nil {
			return fmt.Errorf("plan fixes for %s: %w", displaySkill(target), err)
		}
		for _, patch := range patches {
			abs, rel, err := safeSkillPath(target.Dir, patch.File)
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
			if diff := renderPatchDiff(plan, plan.mode|plan.patch.AddMode); diff != "" {
				diffs = append(diffs, diff)
			}
		}
		out := app.Out
		if (opts.JSON || opts.SARIF) && len(diffs) > 0 {
			if err := writeDiagnostics(app, opts.JSON, opts.SARIF, original); err != nil {
				return err
			}
			out = app.Err
		}
		if len(diffs) > 0 {
			sort.Strings(diffs)
			_, _ = fmt.Fprint(out, strings.Join(diffs, ""))
			return ErrFixDiff
		}
		if err := writeDiagnostics(app, opts.JSON, opts.SARIF, original); err != nil {
			return err
		}
		if originalFailed {
			return ErrLintFailed
		}
		return nil
	}
	fixes := 0
	for _, plan := range plans {
		if err := writePatchAtomic(plan); err != nil {
			return fmt.Errorf("apply fixes for %s: %w", displaySkill(plan.target), err)
		}
		fixes += len(plan.patch.Rules)
	}
	if fixes > 0 {
		_, _ = fmt.Fprintf(app.Err, "Fixed %d issue(s)\n", fixes)
	}
	remaining, failed := collectDiagnostics(root, targets, cfg.Skill.Lint, cfg.Skill.Exclude, opts.Strict)
	if err := writeDiagnostics(app, opts.JSON, opts.SARIF, remaining); err != nil {
		return err
	}
	if failed {
		return ErrLintFailed
	}
	return nil
}
func safeSkillPath(skillDir, rel string) (string, string, error) {
	skillDir = filepath.Clean(skillDir)
	rel = filepath.ToSlash(strings.TrimPrefix(rel, "./"))
	clean := path.Clean(rel)
	if rel == "" || strings.HasPrefix(rel, "/") || strings.Contains(rel, `\`) || clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", "", fmt.Errorf("invalid or escaping path %q", rel)
	}
	abs := filepath.Join(skillDir, filepath.FromSlash(clean))
	for cur := abs; ; cur = filepath.Dir(cur) {
		info, err := os.Lstat(cur)
		if err != nil {
			return "", "", err
		}
		if info.Mode()&os.ModeSymlink != 0 || (cur == abs && !info.Mode().IsRegular()) || (cur != abs && !info.IsDir()) {
			return "", "", fmt.Errorf("refusing path %s", cur)
		}
		if cur == skillDir {
			return abs, clean, nil
		}
		if parent := filepath.Dir(cur); parent == cur {
			return "", "", fmt.Errorf("path %s escapes skill directory", abs)
		}
	}
}
func writePatchAtomic(plan patchPlan) (err error) {
	abs, _, err := safeSkillPath(plan.target.Dir, plan.patch.File)
	if err != nil {
		return err
	}
	if plan.patch.Content == nil {
		if plan.patch.AddMode == 0 {
			return nil
		}
		return os.Chmod(abs, plan.mode|plan.patch.AddMode)
	}
	tmp, err := os.CreateTemp(filepath.Dir(abs), ".agore-fix-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer func() {
		if err != nil {
			_ = tmp.Close()
			_ = os.Remove(name)
		}
	}()
	if _, err = tmp.Write(plan.patch.Content); err != nil {
		return err
	}
	if err = tmp.Chmod(plan.mode | plan.patch.AddMode); err != nil {
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	return os.Rename(name, abs)
}
func renderPatchDiff(plan patchPlan, newMode fs.FileMode) string {
	name := changeDisplayPath(plan)
	textChanged := plan.patch.Content != nil && string(plan.old) != string(plan.patch.Content)
	modeChanged := newMode.Perm() != plan.mode.Perm()
	if !textChanged && !modeChanged {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "diff --git a/%s b/%s\n", name, name)
	if modeChanged {
		fmt.Fprintf(&b, "old mode 100%03o\nnew mode 100%03o\n", plan.mode.Perm(), newMode.Perm())
	}
	if !textChanged {
		return b.String()
	}
	oldLines, newLines := splitTrim(string(plan.old)), splitTrim(string(plan.patch.Content))
	first := 0
	for first < len(oldLines) && first < len(newLines) && oldLines[first] == newLines[first] {
		first++
	}
	lastOld, lastNew := len(oldLines)-1, len(newLines)-1
	for lastOld >= first && lastNew >= first && oldLines[lastOld] == newLines[lastNew] {
		lastOld--
		lastNew--
	}
	start := max(0, first-3)
	oldEnd, newEnd := min(lastOld+4, len(oldLines)), min(lastNew+4, len(newLines))
	fmt.Fprintf(&b, "--- a/%s\n+++ b/%s\n@@ -%d,%d +%d,%d @@\n", name, name, start+1, oldEnd-start, start+1, newEnd-start)
	writeDiffLines(&b, " ", oldLines[start:first])
	writeDiffLines(&b, "-", oldLines[first:lastOld+1])
	writeDiffLines(&b, "+", newLines[first:lastNew+1])
	writeDiffLines(&b, " ", oldLines[lastOld+1:oldEnd])
	return b.String()
}
func writeDiffLines(b *strings.Builder, prefix string, lines []string) {
	for _, line := range lines {
		fmt.Fprintf(b, "%s%s\n", prefix, line)
	}
}

func splitTrim(text string) []string {
	if text == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(text, "\n"), "\n")
}
func changeDisplayPath(plan patchPlan) string {
	rel := plan.rel
	if plan.target.RelPath != "" && plan.target.RelPath != "." {
		rel = path.Join(plan.target.RelPath, rel)
	}
	return filepath.ToSlash(rel)
}
