package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/agore-dev/agore-skill/internal/config"
	"github.com/agore-dev/agore-skill/internal/inspect"
	"github.com/agore-dev/agore-skill/internal/lint"
	"github.com/agore-dev/agore-skill/internal/lint/fix"
	"github.com/agore-dev/agore-skill/internal/skill"
	"github.com/agore-dev/agore-skill/internal/ui"
	"github.com/agore-dev/agore-skill/internal/workspace"
)

// ErrFixDiff reports that a dry run found pending changes and did not write.
var ErrFixDiff = errors.New("fix dry-run found pending changes")

const maxFixRounds = 3

// lintFixBeforeWrite is a test seam for the window between planning and the
// guarded write. Production leaves it nil.
var lintFixBeforeWrite func(workspace.Target)

type fileChange struct {
	target     workspace.Target
	rel        string
	abs        string
	old        []byte
	updated    []byte
	mode       fs.FileMode
	newMode    fs.FileMode
	textChange bool
	modeChange bool
	rules      []string
	lines      map[string]int
	descs      map[string]string
}

type appliedFix struct {
	path        string
	line        int
	rule        string
	description string
}

func runLintFix(app *App, opts *lintOptions, root string, targets []workspace.Target, cfg config.Config, exclude []string) error {
	lintConfig := cfg.Skill.Lint
	strict := opts.Strict || lintConfig.Strict
	if opts.FixDryRun {
		return runLintFixDryRun(app, root, targets, lintConfig, exclude, strict, opts.JSON, opts.SARIF)
	}

	// Preflight every selected skill before writing anything. This surfaces
	// read-only, symlink, stale-byte and overlap failures with no side effects.
	for _, target := range targets {
		s, report, diagnostics := loadLintTarget(root, target, lintConfig, exclude)
		if _, err := planFixes(target, s, report, diagnostics, lintConfig); err != nil {
			return fmt.Errorf("plan fixes for %s: %w", displaySkill(target), err)
		}
	}

	var applied []appliedFix
	fail := func(err error) error {
		writeFixSummary(app, applied)
		return err
	}
	for _, target := range targets {
		previous := map[string]string{}
		for round := 0; round < maxFixRounds; round++ {
			// Re-plan immediately before writing. The preflight above is only a
			// side-effect-free check; it is never used as the write payload.
			s, report, diagnostics := loadLintTarget(root, target, lintConfig, exclude)
			changes, err := planFixes(target, s, report, diagnostics, lintConfig)
			if err != nil {
				return fail(fmt.Errorf("plan fixes for %s: %w", displaySkill(target), err))
			}
			if len(changes) == 0 {
				break
			}
			if lintFixBeforeWrite != nil {
				lintFixBeforeWrite(target)
			}
			hashes, written, err := writeChanges(changes)
			applied = append(applied, summarizeChanges(written)...)
			if err != nil {
				return fail(fmt.Errorf("apply fixes for %s: %w", displaySkill(target), err))
			}
			if equalHashes(previous, hashes) {
				break
			}
			previous = hashes

			_, _, after := loadLintTarget(root, target, lintConfig, exclude)
			if introduced := newErrors(diagnostics, after); len(introduced) > 0 {
				return fail(fmt.Errorf("fix introduced new lint error(s) in %s: %s", displaySkill(target), describeErrors(introduced)))
			}
		}
	}

	remaining := make([]lint.Diagnostic, 0)
	skillDirs := make(map[string]string)
	for _, target := range targets {
		_, _, final := loadLintTarget(root, target, lintConfig, exclude)
		for _, diagnostic := range final {
			if _, ok := skillDirs[diagnostic.Skill]; !ok {
				skillDirs[diagnostic.Skill] = filepath.ToSlash(target.RelPath)
			}
		}
		remaining = append(remaining, final...)
	}

	writeFixSummary(app, applied)
	if err := writeDiagnostics(app, opts.JSON, opts.SARIF, remaining, skillDirs); err != nil {
		return err
	}
	if lint.HasError(remaining) || (strict && lint.HasWarning(remaining)) {
		return ErrLintFailed
	}
	return nil
}

func runLintFixDryRun(app *App, root string, targets []workspace.Target, lintConfig config.LintConfig, exclude []string, strict, jsonOutput, sarifOutput bool) error {
	remaining := make([]lint.Diagnostic, 0)
	skillDirs := make(map[string]string)
	var diffs []fix.Diff
	for _, target := range targets {
		s, report, diagnostics := loadLintTarget(root, target, lintConfig, exclude)
		for _, diagnostic := range diagnostics {
			if _, ok := skillDirs[diagnostic.Skill]; !ok {
				skillDirs[diagnostic.Skill] = filepath.ToSlash(target.RelPath)
			}
		}
		remaining = append(remaining, diagnostics...)
		changes, err := planFixes(target, s, report, diagnostics, lintConfig)
		if err != nil {
			return fmt.Errorf("plan fixes for %s: %w", displaySkill(target), err)
		}
		for _, change := range changes {
			diffs = append(diffs, fix.Diff{
				Name:    changeDisplayPath(change),
				Old:     change.old,
				New:     change.updated,
				OldMode: change.mode,
				NewMode: change.newMode,
			})
		}
	}

	diff := fix.UnifiedDiff(diffs)
	if jsonOutput || sarifOutput {
		if err := writeDiagnostics(app, jsonOutput, sarifOutput, remaining, skillDirs); err != nil {
			return err
		}
		if diff != "" {
			if _, err := fmt.Fprint(app.errOut(), diff); err != nil {
				return err
			}
		}
	} else if diff != "" {
		if _, err := fmt.Fprint(app.out(), diff); err != nil {
			return err
		}
	}

	if len(diffs) > 0 {
		return ErrFixDiff
	}
	if lint.HasError(remaining) || (strict && lint.HasWarning(remaining)) {
		return ErrLintFailed
	}
	return nil
}

// planFixes turns diagnostics with a safe fix into validated in-memory file
// changes. It never writes. Safety failures (symlink, read-only, stale bytes,
// overlap, empty result) abort the whole plan.
func planFixes(target workspace.Target, s *skill.Skill, report *inspect.Report, diagnostics []lint.Diagnostic, lintConfig config.LintConfig) ([]fileChange, error) {
	type editRef struct {
		rule        string
		description string
		line        int
		edit        fix.Edit
	}
	byFile := make(map[string][]editRef)
	for _, diagnostic := range diagnostics {
		if diagnostic.Fix == nil {
			continue
		}
		for _, edit := range diagnostic.Fix.Edits {
			byFile[edit.File] = append(byFile[edit.File], editRef{
				rule:        diagnostic.RuleID,
				description: diagnostic.Fix.Description,
				line:        diagnostic.Line,
				edit:        edit,
			})
		}
	}
	if len(byFile) == 0 {
		return nil, nil
	}

	files := make([]string, 0, len(byFile))
	for file := range byFile {
		files = append(files, file)
	}
	sort.Strings(files)

	changes := make([]fileChange, 0, len(files))
	entry := entryFile(target, s)
	for _, file := range files {
		resolved, err := fix.ResolveTarget(target.Dir, file)
		if err != nil {
			return nil, fmt.Errorf("refuse to fix %s: %w", file, err)
		}
		if err := fix.RequireWritable(resolved); err != nil {
			return nil, fmt.Errorf("refuse to fix %s: %w", file, err)
		}
		original, err := os.ReadFile(resolved.Path)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", file, err)
		}
		edits := make([]fix.Edit, 0, len(byFile[file]))
		change := fileChange{
			target: target,
			rel:    resolved.Rel,
			abs:    resolved.Path,
			old:    original,
			mode:   resolved.Mode,
			lines:  make(map[string]int),
			descs:  make(map[string]string),
		}
		for _, ref := range byFile[file] {
			edits = append(edits, ref.edit)
			if !containsString(change.rules, ref.rule) {
				change.rules = append(change.rules, ref.rule)
			}
			if _, seen := change.descs[ref.rule]; !seen {
				change.descs[ref.rule] = ref.description
			}
			if ref.line > 0 {
				if _, seen := change.lines[ref.rule]; !seen {
					change.lines[ref.rule] = ref.line
				}
			}
		}
		updated, newMode, changed, err := fix.ApplyToFile(original, resolved.Mode, edits)
		if err != nil {
			return nil, fmt.Errorf("apply fix to %s: %w", file, err)
		}
		if !changed {
			continue
		}
		change.updated = updated
		change.newMode = newMode
		change.textChange = string(original) != string(updated)
		change.modeChange = newMode != resolved.Mode
		if change.rel == entry && change.textChange {
			if err := checkEntryPostconditions(s, report, updated, change.rules, lintConfig); err != nil {
				return nil, err
			}
		}
		changes = append(changes, change)
	}
	return changes, nil
}

// checkEntryPostconditions reparses an in-memory entry file and confirms that
// every rule being fixed no longer fires on it, before anything touches disk.
func checkEntryPostconditions(s *skill.Skill, report *inspect.Report, updated []byte, rules []string, lintConfig config.LintConfig) error {
	parsed := skill.ParseContent(updated)
	if s != nil {
		parsed.Root = s.Root
		parsed.Dir = s.Dir
		parsed.RelPath = s.RelPath
		parsed.Path = s.Path
	}
	if !parsed.HasFrontmatter {
		return errors.New("fix would leave SKILL.md without valid frontmatter")
	}
	after := lint.Lint(parsed, report, lintConfig)
	for _, rule := range rules {
		if hasRule(after, rule) {
			return fmt.Errorf("fix for %s did not clear the diagnostic; nothing was written", rule)
		}
	}
	return nil
}

func writeChanges(changes []fileChange) (map[string]string, []fileChange, error) {
	hashes := make(map[string]string, len(changes))
	written := make([]fileChange, 0, len(changes))
	for _, change := range changes {
		// Re-resolve instead of trusting the preflight result: a path could have
		// become a symlink or left the skill directory since planning.
		resolved, err := fix.ResolveTarget(change.target.Dir, change.rel)
		if err != nil {
			return hashes, written, fmt.Errorf("revalidate %s: %w", change.rel, err)
		}
		// The same guard covers text and mode-only edits: a chmod must not
		// apply to a script whose contents changed after lint either.
		current, err := os.ReadFile(resolved.Path)
		if err != nil {
			return hashes, written, fmt.Errorf("reread %s: %w", change.rel, err)
		}
		if !bytes.Equal(current, change.old) {
			return hashes, written, fmt.Errorf("fix: %s changed since lint; refusing to overwrite", change.rel)
		}
		if resolved.Mode != change.mode {
			return hashes, written, fmt.Errorf("fix: %s mode changed since lint; refusing to overwrite", change.rel)
		}
		if change.textChange {
			if err := fix.WriteFile(resolved.Path, change.updated, change.newMode); err != nil {
				return hashes, written, err
			}
		} else if change.modeChange {
			if err := fix.ChmodFile(resolved.Path, change.newMode); err != nil {
				return hashes, written, err
			}
		}
		sum := sha256.Sum256(change.updated)
		hashes[change.rel] = hex.EncodeToString(sum[:])
		written = append(written, change)
	}
	return hashes, written, nil
}

func equalHashes(left, right map[string]string) bool {
	if len(left) != len(right) {
		return false
	}
	for file, hash := range left {
		if right[file] != hash {
			return false
		}
	}
	return true
}

func newErrors(before, after []lint.Diagnostic) []lint.Diagnostic {
	seen := make(map[string]struct{}, len(before))
	for _, diagnostic := range before {
		if diagnostic.Severity == lint.SeverityError {
			seen[diagnosticKey(diagnostic)] = struct{}{}
		}
	}
	var introduced []lint.Diagnostic
	for _, diagnostic := range after {
		if diagnostic.Severity != lint.SeverityError {
			continue
		}
		if _, ok := seen[diagnosticKey(diagnostic)]; ok {
			continue
		}
		introduced = append(introduced, diagnostic)
	}
	return introduced
}

func diagnosticKey(diagnostic lint.Diagnostic) string {
	return diagnostic.RuleID + "\x00" + diagnostic.File + "\x00" + diagnostic.Message
}

func describeErrors(diagnostics []lint.Diagnostic) string {
	var parts []string
	for _, diagnostic := range diagnostics {
		parts = append(parts, diagnostic.RuleID+" "+diagnostic.File+": "+diagnostic.Message)
	}
	return strings.Join(parts, "; ")
}

func hasRule(diagnostics []lint.Diagnostic, rule string) bool {
	for _, diagnostic := range diagnostics {
		if diagnostic.RuleID == rule {
			return true
		}
	}
	return false
}

func summarizeChanges(changes []fileChange) []appliedFix {
	var fixes []appliedFix
	for _, change := range changes {
		for _, rule := range change.rules {
			fixes = append(fixes, appliedFix{
				path:        changeDisplayPath(change),
				line:        change.lines[rule],
				rule:        rule,
				description: change.descs[rule],
			})
		}
	}
	return fixes
}

func writeFixSummary(app *App, applied []appliedFix) {
	if len(applied) == 0 {
		return
	}
	files := make(map[string]struct{})
	for _, fix := range applied {
		files[fix.path] = struct{}{}
	}
	_, _ = fmt.Fprintf(app.errOut(), "Fixed %d issue(s) in %d file(s):\n", len(applied), len(files))
	for _, item := range applied {
		location := item.path
		if item.line > 0 {
			location = fmt.Sprintf("%s:%d", item.path, item.line)
		}
		_, _ = fmt.Fprintf(app.errOut(), "  %-44s %-9s %s\n", location, item.rule, item.description)
	}
}

func writeDiagnostics(app *App, jsonOutput, sarifOutput bool, diagnostics []lint.Diagnostic, skillDirs map[string]string) error {
	if jsonOutput {
		data, err := json.MarshalIndent(diagnostics, "", "  ")
		if err != nil {
			return fmt.Errorf("encode lint JSON: %w", err)
		}
		_, err = fmt.Fprintln(app.out(), string(data))
		return err
	}
	if sarifOutput {
		return printSARIF(app, lint.ToSARIF(diagnostics, skillDirs))
	}
	return ui.RenderLint(app.out(), diagnostics)
}

func changeDisplayPath(change fileChange) string {
	rel := change.rel
	if change.target.RelPath != "" && change.target.RelPath != "." {
		rel = path.Join(change.target.RelPath, rel)
	}
	return filepath.ToSlash(rel)
}

func entryFile(target workspace.Target, s *skill.Skill) string {
	if s != nil && s.Path != "" && filepath.Dir(s.Path) == target.Dir {
		return filepath.Base(s.Path)
	}
	return skill.FileName
}

func displaySkill(target workspace.Target) string {
	if target.RelPath == "" || target.RelPath == "." {
		return target.Name
	}
	return filepath.ToSlash(target.RelPath)
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
