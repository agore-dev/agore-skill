package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/agore-dev/agore-skill/internal/config"
	"github.com/agore-dev/agore-skill/internal/lint"
	"github.com/agore-dev/agore-skill/internal/lint/fix"
	"github.com/agore-dev/agore-skill/internal/skill"
	"github.com/agore-dev/agore-skill/internal/workspace"
)

const fixDescription = "Use when checking the lint autofix pipeline end to end."

func writeFixFixture(t *testing.T, root string) {
	t.Helper()
	skills := filepath.Join(root, "skills")
	files := map[string]string{
		"alias-skill/SKILL.md":        "---\nname: alias-skill\ndescription: " + fixDescription + "\nallowed_tools: bash   # keep this comment\nmetadata:\n  owner: team\n---\n\n# Alias\n",
		"myskill/SKILL.md":            "---\nname: MySkill\ndescription: " + fixDescription + "\n---\n\n# Demo\n",
		"script-skill/SKILL.md":       "---\nname: script-skill\ndescription: " + fixDescription + "\n---\n\nRun [run.sh](scripts/run.sh).\n",
		"script-skill/scripts/run.sh": "#!/usr/bin/env sh\necho hi\n",
	}
	for rel, content := range files {
		path := filepath.Join(skills, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func newFixEnv(t *testing.T) *testEnv {
	t.Helper()
	env := newTestEnv(t)
	env.mustRun("init", "--yes")
	writeFixFixture(t, env.dir)
	return env
}

func runSplit(t *testing.T, env *testEnv, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	var out, errOut bytes.Buffer
	env.app.Out = &out
	env.app.Err = &errOut
	cmd := NewRootCmdWithApp(env.app)
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SetArgs(args)
	err = cmd.Execute()
	return out.String(), errOut.String(), err
}

func readText(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestLintFixAppliesSafeFixes(t *testing.T) {
	env := newFixEnv(t)
	script := filepath.Join(env.dir, "skills", "script-skill", "scripts", "run.sh")
	windows := runtime.GOOS == "windows"
	wantFixes, wantFiles := 3, 3
	if windows {
		// Windows treats a shebang as executable and offers no SEC-002 fix.
		wantFixes, wantFiles = 2, 2
	}

	out, err := env.run("lint", "--fix")
	if err != nil {
		t.Fatalf("lint --fix: %v\n%s", err, out)
	}
	if !strings.Contains(out, fmt.Sprintf("Fixed %d issue(s) in %d file(s)", wantFixes, wantFiles)) {
		t.Errorf("summary = %q", out)
	}
	if got := readText(t, filepath.Join(env.dir, "skills", "alias-skill", "SKILL.md")); !strings.Contains(got, "allowed-tools: bash   # keep this comment") || strings.Contains(got, "allowed_tools") {
		t.Errorf("alias file = %q", got)
	}
	if got := readText(t, filepath.Join(env.dir, "skills", "myskill", "SKILL.md")); !strings.Contains(got, "name: myskill") {
		t.Errorf("name file = %q", got)
	}
	if !windows {
		info, err := os.Stat(script)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm()&0o111 == 0 {
			t.Errorf("script mode = %o", info.Mode().Perm())
		}
	}

	before, err := os.Stat(filepath.Join(env.dir, "skills", "myskill", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	contentBefore := readText(t, filepath.Join(env.dir, "skills", "myskill", "SKILL.md"))
	time.Sleep(10 * time.Millisecond)
	out, err = env.run("lint", "--fix")
	if err != nil {
		t.Fatalf("second lint --fix: %v\n%s", err, out)
	}
	if strings.Contains(out, "Fixed ") {
		t.Errorf("second run reported fixes: %q", out)
	}
	after, err := os.Stat(filepath.Join(env.dir, "skills", "myskill", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !after.ModTime().Equal(before.ModTime()) || readText(t, filepath.Join(env.dir, "skills", "myskill", "SKILL.md")) != contentBefore {
		t.Error("second --fix rewrote a file")
	}
}

func TestLintFixDryRun(t *testing.T) {
	env := newFixEnv(t)
	skillPath := filepath.Join(env.dir, "skills", "myskill", "SKILL.md")
	script := filepath.Join(env.dir, "skills", "script-skill", "scripts", "run.sh")
	before := readText(t, skillPath)
	scriptInfo, err := os.Stat(script)
	if err != nil {
		t.Fatal(err)
	}

	out, err := env.run("lint", "--fix-dry-run")
	if !errors.Is(err, ErrFixDiff) {
		t.Fatalf("error = %v\n%s", err, out)
	}
	wants := []string{"--- a/skills/myskill/SKILL.md", "+++ b/skills/myskill/SKILL.md", "-name: MySkill", "+name: myskill"}
	if runtime.GOOS != "windows" {
		wants = append(wants, "old mode 100644", "new mode 100755")
	}
	for _, want := range wants {
		if !strings.Contains(out, want) {
			t.Errorf("diff missing %q:\n%s", want, out)
		}
	}
	if readText(t, skillPath) != before {
		t.Error("dry run wrote SKILL.md")
	}
	afterInfo, err := os.Stat(script)
	if err != nil {
		t.Fatal(err)
	}
	if afterInfo.Mode() != scriptInfo.Mode() {
		t.Error("dry run changed script mode")
	}

	stdout, stderr, err := runSplit(t, env, "lint", "--fix-dry-run", "--json")
	if !errors.Is(err, ErrFixDiff) {
		t.Fatalf("json dry-run error = %v", err)
	}
	var diagnostics []lint.Diagnostic
	if err := json.Unmarshal([]byte(stdout), &diagnostics); err != nil {
		t.Fatalf("stdout is not JSON: %v\n%s", err, stdout)
	}
	if len(diagnostics) == 0 || !diagnostics[0].Fixable {
		t.Errorf("diagnostics = %#v", diagnostics)
	}
	if !strings.Contains(stderr, "--- a/skills/myskill/SKILL.md") {
		t.Errorf("stderr diff = %q", stderr)
	}
	if strings.Contains(stdout, "--- a/") {
		t.Errorf("diff leaked into JSON stdout: %s", stdout)
	}
}

func TestLintFixJSON(t *testing.T) {
	env := newFixEnv(t)
	wantFixes, wantFiles := 3, 3
	if runtime.GOOS == "windows" {
		wantFixes, wantFiles = 2, 2
	}
	stdout, stderr, err := runSplit(t, env, "lint", "--fix", "--json")
	if err != nil {
		t.Fatalf("lint --fix --json: %v", err)
	}
	var diagnostics []lint.Diagnostic
	if err := json.Unmarshal([]byte(stdout), &diagnostics); err != nil {
		t.Fatalf("stdout is not JSON: %v\n%s", err, stdout)
	}
	if len(diagnostics) != 0 {
		t.Errorf("remaining diagnostics = %#v", diagnostics)
	}
	if !strings.Contains(stderr, fmt.Sprintf("Fixed %d issue(s) in %d file(s)", wantFixes, wantFiles)) {
		t.Errorf("stderr summary = %q", stderr)
	}
	for _, unwanted := range []string{"Fixed 3", "No lint issues"} {
		if strings.Contains(stdout, unwanted) {
			t.Errorf("stdout contains human text %q: %s", unwanted, stdout)
		}
	}
}

func TestLintFixSARIF(t *testing.T) {
	env := newFixEnv(t)
	wantFixes, wantFiles := 3, 3
	if runtime.GOOS == "windows" {
		wantFixes, wantFiles = 2, 2
	}
	stdout, stderr, err := runSplit(t, env, "lint", "--fix", "--sarif")
	if err != nil {
		t.Fatalf("lint --fix --sarif: %v", err)
	}
	var log lint.SarifLog
	if err := json.Unmarshal([]byte(stdout), &log); err != nil {
		t.Fatalf("stdout is not SARIF: %v\n%s", err, stdout)
	}
	if len(log.Runs) != 1 || len(log.Runs[0].Results) != 0 {
		t.Errorf("SARIF log = %#v", log)
	}
	if !strings.Contains(stderr, fmt.Sprintf("Fixed %d issue(s) in %d file(s)", wantFixes, wantFiles)) {
		t.Errorf("stderr summary = %q", stderr)
	}

	dry := newFixEnv(t)
	stdout, stderr, err = runSplit(t, dry, "lint", "--fix-dry-run", "--sarif")
	if !errors.Is(err, ErrFixDiff) {
		t.Fatalf("dry-run error = %v", err)
	}
	if err := json.Unmarshal([]byte(stdout), &log); err != nil {
		t.Fatalf("dry-run stdout is not SARIF: %v\n%s", err, stdout)
	}
	if len(log.Runs) != 1 || len(log.Runs[0].Results) == 0 {
		t.Errorf("dry-run SARIF log = %#v", log)
	}
	if !strings.Contains(stderr, "--- a/skills/myskill/SKILL.md") {
		t.Errorf("dry-run stderr diff = %q", stderr)
	}
}

func TestLintFixExitCodes(t *testing.T) {
	t.Run("remaining error", func(t *testing.T) {
		env := newTestEnv(t)
		env.mustRun("init", "--yes")
		dir := filepath.Join(env.dir, "skills", "myskill")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		content := "---\nname: MySkill\ndescription: " + fixDescription + "\n---\n\nSee [missing](references/missing.md).\n"
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		out, err := env.run("lint", "--fix")
		if !errors.Is(err, ErrLintFailed) {
			t.Fatalf("error = %v\n%s", err, out)
		}
		if !strings.Contains(out, "CTX-002") {
			t.Errorf("remaining error missing: %q", out)
		}
	})
	t.Run("strict warning", func(t *testing.T) {
		env := newTestEnv(t)
		env.mustRun("init", "--yes")
		dir := filepath.Join(env.dir, "skills", "script-skill")
		if err := os.MkdirAll(filepath.Join(dir, "scripts"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: script-skill\ndescription: "+fixDescription+"\n---\n\nRun [run.sh](scripts/run.sh).\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "scripts", "run.sh"), []byte("echo hi\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := env.run("lint", "--fix"); err != nil {
			t.Fatalf("non-strict warning should pass: %v", err)
		}
		if _, err := env.run("lint", "--fix", "--strict"); !errors.Is(err, ErrLintFailed) {
			t.Fatalf("strict error = %v", err)
		}
	})
	t.Run("dry run with unfixable error", func(t *testing.T) {
		env := newTestEnv(t)
		env.mustRun("init", "--yes")
		dir := filepath.Join(env.dir, "skills", "broken-skill")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		content := "---\nname: broken-skill\ndescription: " + fixDescription + "\n---\n\n[missing](references/missing.md)\n"
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := env.run("lint", "--fix-dry-run"); !errors.Is(err, ErrLintFailed) {
			t.Fatalf("error = %v", err)
		}
	})
	t.Run("no skills", func(t *testing.T) {
		env := newTestEnv(t)
		env.mustRun("init", "--yes")
		out, err := env.run("lint", "--fix")
		if err != nil || !strings.Contains(out, "No skills found") {
			t.Fatalf("output = %q, %v", out, err)
		}
		out, err = env.run("lint", "--fix-dry-run", "--json")
		if err != nil || strings.TrimSpace(out) != "[]" {
			t.Fatalf("json = %q, %v", out, err)
		}
	})
	t.Run("clean skill", func(t *testing.T) {
		env := newTestEnv(t)
		env.setup()
		out, err := env.run("lint", "--fix")
		if err != nil || !strings.Contains(out, "No lint issues") {
			t.Fatalf("output = %q, %v", out, err)
		}
	})
}

func TestLintFixChangedAndIgnore(t *testing.T) {
	t.Run("changed", func(t *testing.T) {
		env := newTestEnv(t)
		env.mustRun("init", "--yes")
		for _, name := range []string{"first-skill", "second-skill"} {
			dir := filepath.Join(env.dir, "skills", name)
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			upper := strings.ToUpper(name[:1]) + name[1:]
			content := "---\nname: " + upper + "\ndescription: " + fixDescription + "\n---\n"
			if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		env.app.ChangedFiles = func(string, string) ([]string, error) {
			return []string{"skills/first-skill/SKILL.md"}, nil
		}
		if _, err := env.run("lint", "--fix", "--changed"); err != nil {
			t.Fatal(err)
		}
		if got := readText(t, filepath.Join(env.dir, "skills", "first-skill", "SKILL.md")); !strings.Contains(got, "name: first-skill") {
			t.Errorf("changed skill not fixed: %q", got)
		}
		if got := readText(t, filepath.Join(env.dir, "skills", "second-skill", "SKILL.md")); !strings.Contains(got, "name: Second-skill") {
			t.Errorf("unchanged skill was fixed: %q", got)
		}
	})
	t.Run("ignore", func(t *testing.T) {
		env := newTestEnv(t)
		env.mustRun("init", "--yes")
		dir := filepath.Join(env.dir, "skills", "myskill")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		content := "---\nname: MySkill\ndescription: " + fixDescription + "\n---\n"
		path := filepath.Join(dir, "SKILL.md")
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		cfg, err := config.Load(filepath.Join(env.dir, "agore.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		cfg.Skill.Lint.Ignore = []string{"SPEC-002"}
		if err := config.Save(filepath.Join(env.dir, "agore.yaml"), cfg); err != nil {
			t.Fatal(err)
		}
		if _, err := env.run("lint", "--fix"); err != nil {
			t.Fatal(err)
		}
		if readText(t, path) != content {
			t.Error("ignored rule still produced a fix")
		}
	})
}

func TestLintFixFlagConflicts(t *testing.T) {
	env := newTestEnv(t)
	if _, err := env.run("lint", "--fix", "--fix-dry-run"); err == nil {
		t.Fatal("expected mutually exclusive flag error")
	}
}

func TestLintFixSafety(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permission tests")
	}
	if os.Geteuid() == 0 {
		t.Skip("root can write through read-only permissions")
	}
	t.Run("read-only script", func(t *testing.T) {
		env := newTestEnv(t)
		env.mustRun("init", "--yes")
		dir := filepath.Join(env.dir, "skills", "script-skill")
		if err := os.MkdirAll(filepath.Join(dir, "scripts"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: script-skill\ndescription: "+fixDescription+"\n---\n\nRun [run.sh](scripts/run.sh).\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		script := filepath.Join(dir, "scripts", "run.sh")
		if err := os.WriteFile(script, []byte("#!/usr/bin/env sh\n"), 0o444); err != nil {
			t.Fatal(err)
		}
		_, err := env.run("lint", "--fix")
		if !errors.Is(err, fix.ErrReadOnly) {
			t.Fatalf("error = %v", err)
		}
		info, err := os.Stat(script)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o444 {
			t.Errorf("mode changed to %o", info.Mode().Perm())
		}
	})
	t.Run("symlink script", func(t *testing.T) {
		env := newTestEnv(t)
		env.mustRun("init", "--yes")
		dir := filepath.Join(env.dir, "skills", "script-skill")
		if err := os.MkdirAll(filepath.Join(dir, "scripts"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: script-skill\ndescription: "+fixDescription+"\n---\n\nRun [run.sh](scripts/run.sh).\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		outside := filepath.Join(t.TempDir(), "outside.sh")
		if err := os.WriteFile(outside, []byte("#!/usr/bin/env sh\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, filepath.Join(dir, "scripts", "run.sh")); err != nil {
			t.Skipf("symlinks are unavailable: %v", err)
		}
		if _, err := env.run("lint", "--fix"); err != nil {
			t.Fatalf("a symlink must never be offered a fix: %v", err)
		}
		info, err := os.Stat(outside)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o644 {
			t.Errorf("outside file mode = %o", info.Mode().Perm())
		}
	})
	t.Run("write failure", func(t *testing.T) {
		env := newTestEnv(t)
		env.mustRun("init", "--yes")
		dir := filepath.Join(env.dir, "skills", "myskill")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		content := "---\nname: MySkill\ndescription: " + fixDescription + "\n---\n"
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(dir, 0o555); err != nil {
			t.Fatal(err)
		}
		defer func() { _ = os.Chmod(dir, 0o755) }()
		if _, err := env.run("lint", "--fix"); err == nil {
			t.Fatal("expected write failure")
		}
	})
}

func TestPlanFixesRejectsConflicts(t *testing.T) {
	env := newTestEnv(t)
	env.mustRun("init", "--yes")
	dir := filepath.Join(env.dir, "skills", "myskill")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	content := "---\nname: MySkill\ndescription: " + fixDescription + "\n---\n"
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	target := workspace.Target{Name: "myskill", Dir: dir, RelPath: "skills/myskill"}
	cfg := config.Default()
	s, report, diagnostics := loadLintTarget(env.dir, target, cfg.Skill.Lint, cfg.Skill.EffectiveExclude())
	if s == nil {
		t.Fatal("nil skill")
	}

	mismatch := []lint.Diagnostic{{
		RuleID: "SPEC-002", Severity: lint.SeverityError, File: "SKILL.md",
		Fix: &fix.Fix{
			Description: "stale",
			Edits:       []fix.Edit{fix.SpanEdit("SKILL.md", 0, 3, "zzz", "yyy")},
		},
	}}
	if _, err := planFixes(target, s, report, mismatch, cfg.Skill.Lint); !errors.Is(err, fix.ErrExpectedMismatch) {
		t.Errorf("mismatch error = %v", err)
	}

	overlap := []lint.Diagnostic{{
		RuleID: "SPEC-002", Severity: lint.SeverityError, File: "SKILL.md",
		Fix: &fix.Fix{
			Description: "overlap",
			Edits: []fix.Edit{
				fix.SpanEdit("SKILL.md", 0, 4, content[0:4], "x"),
				fix.SpanEdit("SKILL.md", 2, 6, content[2:6], "y"),
			},
		},
	}}
	if _, err := planFixes(target, s, report, overlap, cfg.Skill.Lint); !errors.Is(err, fix.ErrOverlappingEdits) {
		t.Errorf("overlap error = %v", err)
	}

	var spec002 *lint.Diagnostic
	for i := range diagnostics {
		if diagnostics[i].RuleID == "SPEC-002" {
			spec002 = &diagnostics[i]
		}
	}
	if spec002 == nil || spec002.Fix == nil {
		t.Fatalf("expected a SPEC-002 fix, got %#v", diagnostics)
	}
	broken := *spec002
	brokenEdits := append([]fix.Edit(nil), broken.Fix.Edits...)
	brokenEdits[0].Replacement = "notvalid"
	broken.Fix = &fix.Fix{Description: "broken", Edits: brokenEdits}
	if _, err := planFixes(target, s, report, []lint.Diagnostic{broken}, cfg.Skill.Lint); err == nil || !strings.Contains(err.Error(), "did not clear") {
		t.Errorf("postcondition error = %v", err)
	}

	if err := checkEntryPostconditions(s, report, []byte("no frontmatter"), []string{"SPEC-002"}, cfg.Skill.Lint); err == nil {
		t.Error("expected frontmatter error")
	}
}

func TestLintFixHelpers(t *testing.T) {
	if !equalHashes(map[string]string{"a": "1"}, map[string]string{"a": "1"}) {
		t.Error("equal maps reported different")
	}
	for _, right := range []map[string]string{{"a": "2"}, {"b": "1"}} {
		if equalHashes(map[string]string{"a": "1"}, right) {
			t.Errorf("different maps reported equal: %#v", right)
		}
	}
	if !containsString([]string{"a", "b"}, "b") || containsString([]string{"a"}, "c") {
		t.Error("containsString mismatch")
	}
	if got := displaySkill(workspace.Target{Name: "root", RelPath: "."}); got != "root" {
		t.Errorf("root display = %q", got)
	}
	if got := displaySkill(workspace.Target{Name: "demo", RelPath: "skills/demo"}); got != "skills/demo" {
		t.Errorf("nested display = %q", got)
	}

	before := []lint.Diagnostic{{RuleID: "SPEC-001", Severity: lint.SeverityError, File: "SKILL.md", Message: "m"}}
	after := append(append([]lint.Diagnostic(nil), before...), lint.Diagnostic{RuleID: "CTX-002", Severity: lint.SeverityError, File: "x", Message: "n"})
	introduced := newErrors(before, after)
	if len(introduced) != 1 || introduced[0].RuleID != "CTX-002" {
		t.Errorf("introduced = %#v", introduced)
	}
	if got := describeErrors(introduced); !strings.Contains(got, "CTX-002") {
		t.Errorf("describeErrors = %q", got)
	}
	if !hasRule(after, "CTX-002") || hasRule(after, "SPEC-002") {
		t.Error("hasRule mismatch")
	}
}

func TestEntryFileFallbacks(t *testing.T) {
	root := t.TempDir()
	target := workspace.Target{Name: "demo", Dir: filepath.Join(root, "demo"), RelPath: "skills/demo"}
	if got := entryFile(target, nil); got != skill.FileName {
		t.Errorf("nil skill entry = %q", got)
	}
	s := &skill.Skill{Path: filepath.Join(target.Dir, "skill.md")}
	if got := entryFile(target, s); got != "skill.md" {
		t.Errorf("lowercase entry = %q", got)
	}
	s = &skill.Skill{Path: filepath.Join(t.TempDir(), "SKILL.md")}
	if got := entryFile(target, s); got != skill.FileName {
		t.Errorf("foreign path entry = %q", got)
	}
}

func TestReleaseDoesNotFixButHints(t *testing.T) {
	env := newTestEnv(t)
	env.mustRun("init", "--yes")
	dir := filepath.Join(env.dir, "skills", "alias-skill")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	content := "---\nname: alias-skill\ndescription: " + fixDescription + "\nallowed_tools: bash\n---\n"
	path := filepath.Join(dir, "SKILL.md")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := env.run("release", "--snapshot", "--skill", "alias-skill")
	if err == nil || !strings.Contains(err.Error(), "lint --fix") {
		t.Fatalf("error = %v", err)
	}
	if readText(t, path) != content {
		t.Error("release wrote to the skill directory")
	}
}

func TestLintFixDryRunCleanAndWriteErrors(t *testing.T) {
	env := newTestEnv(t)
	env.setup()
	out, err := env.run("lint", "--fix-dry-run")
	if err != nil {
		t.Fatalf("clean dry run: %v\n%s", err, out)
	}
	if strings.Contains(out, "--- a/") {
		t.Errorf("clean dry run printed a diff: %q", out)
	}
	out, err = env.run("lint", "--fix-dry-run", "--json")
	if err != nil || strings.TrimSpace(out) != "[]" {
		t.Fatalf("clean JSON dry run = %q, %v", out, err)
	}

	warn := newTestEnv(t)
	warn.mustRun("init", "--yes")
	dir := filepath.Join(warn.dir, "skills", "script-skill")
	if err := os.MkdirAll(filepath.Join(dir, "scripts"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: script-skill\ndescription: "+fixDescription+"\n---\n\nRun [run.sh](scripts/run.sh).\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "scripts", "run.sh"), []byte("echo hi\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	warn.app.Out = failingWriter{}
	if _, err := warn.run("lint", "--fix"); err == nil {
		t.Error("expected lint --fix render error")
	}
	if _, err := warn.run("lint", "--fix", "--json"); err == nil {
		t.Error("expected lint --fix JSON write error")
	}
	if _, err := warn.run("lint", "--fix-dry-run", "--json"); err == nil {
		t.Error("expected dry-run JSON write error")
	}
}

func TestLintFixPreflightsAllSkills(t *testing.T) {
	env := newTestEnv(t)
	env.mustRun("init", "--yes")
	writeNamedSkill := func(name, field string) string {
		dir := filepath.Join(env.dir, "skills", name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, "SKILL.md")
		content := "---\nname: " + field + "\ndescription: " + fixDescription + "\n---\n"
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	safe := writeNamedSkill("aaa-safe", "Aaa-Safe")
	readonly := writeNamedSkill("zzz-ro", "Zzz-Ro")
	if err := os.Chmod(readonly, 0o444); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chmod(readonly, 0o644) }()

	_, err := env.run("lint", "--fix")
	if err == nil || !strings.Contains(err.Error(), "skills/zzz-ro") {
		t.Fatalf("error = %v", err)
	}
	if got := readText(t, safe); !strings.Contains(got, "name: Aaa-Safe") {
		t.Errorf("aaa-safe was written before preflight failed: %q", got)
	}
}

func TestLintFixReportsWrittenFixesOnMidRunFailure(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX directory permissions are required to force a write failure")
	}
	if os.Geteuid() == 0 {
		t.Skip("root can write through read-only directory permissions")
	}
	env := newTestEnv(t)
	env.mustRun("init", "--yes")
	writeNamedSkill := func(name, field string) string {
		dir := filepath.Join(env.dir, "skills", name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, "SKILL.md")
		content := "---\nname: " + field + "\ndescription: " + fixDescription + "\n---\n"
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	safe := writeNamedSkill("aaa-safe", "Aaa-Safe")
	failing := writeNamedSkill("zzz-writefail", "Zzz-Writefail")
	failingDir := filepath.Dir(failing)
	if err := os.Chmod(failingDir, 0o555); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chmod(failingDir, 0o755) }()

	out, err := env.run("lint", "--fix")
	if err == nil || !strings.Contains(err.Error(), "skills/zzz-writefail") {
		t.Fatalf("error = %v\n%s", err, out)
	}
	if !strings.Contains(out, "Fixed 1 issue(s) in 1 file(s)") || !strings.Contains(out, "skills/aaa-safe") {
		t.Errorf("missing applied summary after failure: %q", out)
	}
	if got := readText(t, safe); !strings.Contains(got, "name: aaa-safe") {
		t.Errorf("aaa-safe was not fixed: %q", got)
	}
}

func TestWriteChangesRejectsStaleFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "SKILL.md")
	original := []byte("---\nname: Old\ndescription: x\n---\n")
	if err := os.WriteFile(path, original, 0o644); err != nil {
		t.Fatal(err)
	}
	userEdit := []byte("---\nname: User\ndescription: x\n---\n")
	if err := os.WriteFile(path, userEdit, 0o644); err != nil {
		t.Fatal(err)
	}
	target := workspace.Target{Name: "demo", Dir: dir, RelPath: "skills/demo"}
	change := fileChange{
		target:     target,
		rel:        "SKILL.md",
		abs:        path,
		old:        original,
		updated:    []byte("---\nname: fixed\ndescription: x\n---\n"),
		mode:       0o644,
		newMode:    0o644,
		textChange: true,
	}
	hashes, written, err := writeChanges([]fileChange{change})
	if err == nil || !strings.Contains(err.Error(), "changed since lint") {
		t.Fatalf("error = %v", err)
	}
	if len(hashes) != 0 || len(written) != 0 {
		t.Errorf("reported writes for a rejected change: %v %v", hashes, written)
	}
	if got := readText(t, path); got != string(userEdit) {
		t.Errorf("stale guard overwrote the user edit: %q", got)
	}
}

func TestWriteChangesRejectsStaleMode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permission bits are required to change mode independently")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "scripts", "run.sh")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o755); err != nil {
		t.Fatal(err)
	}
	target := workspace.Target{Name: "demo", Dir: dir, RelPath: "skills/demo"}
	change := fileChange{
		target:     target,
		rel:        "scripts/run.sh",
		abs:        path,
		old:        []byte("#!/bin/sh\n"),
		mode:       0o644,
		newMode:    0o755,
		modeChange: true,
	}
	_, written, err := writeChanges([]fileChange{change})
	if err == nil || !strings.Contains(err.Error(), "mode changed since lint") {
		t.Fatalf("error = %v", err)
	}
	if len(written) != 0 {
		t.Errorf("reported writes for a rejected mode change: %v", written)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o755 {
		t.Errorf("stale mode guard changed mode to %o", info.Mode().Perm())
	}
}

func TestLintFixRejectsConcurrentModification(t *testing.T) {
	env := newTestEnv(t)
	env.mustRun("init", "--yes")
	writeNamedSkill := func(name, field string) (string, string) {
		dir := filepath.Join(env.dir, "skills", name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, "SKILL.md")
		content := "---\nname: " + field + "\ndescription: " + fixDescription + "\n---\n"
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return path, content
	}
	safe, _ := writeNamedSkill("aaa-safe", "Aaa-Safe")
	racePath, raceContent := writeNamedSkill("zzz-race", "Zzz-Race")

	modified := strings.Replace(raceContent, "Zzz-Race", "Zzz-Other", 1)
	oldHook := lintFixBeforeWrite
	mutated := false
	lintFixBeforeWrite = func(target workspace.Target) {
		if target.Name != "zzz-race" || mutated {
			return
		}
		mutated = true
		if err := os.WriteFile(racePath, []byte(modified), 0o644); err != nil {
			t.Errorf("simulate concurrent edit: %v", err)
		}
	}
	defer func() { lintFixBeforeWrite = oldHook }()

	out, err := env.run("lint", "--fix")
	if err == nil || !strings.Contains(err.Error(), "changed since lint") || !strings.Contains(err.Error(), "skills/zzz-race") {
		t.Fatalf("error = %v\n%s", err, out)
	}
	if got := readText(t, racePath); got != modified {
		t.Errorf("concurrent edit was overwritten: %q", got)
	}
	if !strings.Contains(out, "Fixed 1 issue(s) in 1 file(s)") || !strings.Contains(out, "skills/aaa-safe") {
		t.Errorf("missing applied summary after rejecting the stale file: %q", out)
	}
	if got := readText(t, safe); !strings.Contains(got, "name: aaa-safe") {
		t.Errorf("aaa-safe was not fixed before the failure: %q", got)
	}
}

func TestWriteChangesRejectsStaleModeContent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "scripts", "run.sh")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	original := []byte("#!/usr/bin/env sh\necho hi\n")
	if err := os.WriteFile(path, original, 0o644); err != nil {
		t.Fatal(err)
	}
	userEdit := []byte("echo hi\n")
	if err := os.WriteFile(path, userEdit, 0o644); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	target := workspace.Target{Name: "demo", Dir: dir, RelPath: "skills/demo"}
	change := fileChange{
		target:     target,
		rel:        "scripts/run.sh",
		abs:        path,
		old:        original,
		updated:    original,
		mode:       info.Mode(),
		newMode:    info.Mode() | 0o111,
		modeChange: true,
	}
	_, written, err := writeChanges([]fileChange{change})
	if err == nil || !strings.Contains(err.Error(), "changed since lint") {
		t.Fatalf("error = %v", err)
	}
	if len(written) != 0 {
		t.Errorf("reported writes for a rejected mode change: %v", written)
	}
	if got := readText(t, path); got != string(userEdit) {
		t.Errorf("stale content guard overwrote the user edit: %q", got)
	}
	after, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if after.Mode() != info.Mode() {
		t.Errorf("stale content guard changed mode from %v to %v", info.Mode(), after.Mode())
	}
}

func TestWriteChangesAppliesTextAndMode(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "scripts", "run.sh")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	original := []byte("#!/usr/bin/env sh\necho old\n")
	if err := os.WriteFile(path, original, 0o644); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	updated := []byte("#!/usr/bin/env sh\necho new\n")
	target := workspace.Target{Name: "demo", Dir: dir, RelPath: "skills/demo"}
	change := fileChange{
		target:     target,
		rel:        "scripts/run.sh",
		abs:        path,
		old:        original,
		updated:    updated,
		mode:       info.Mode(),
		newMode:    info.Mode() | 0o111,
		textChange: true,
		modeChange: true,
	}
	hashes, written, err := writeChanges([]fileChange{change})
	if err != nil {
		t.Fatalf("writeChanges: %v", err)
	}
	if len(hashes) != 1 || len(written) != 1 {
		t.Errorf("hashes/written = %v/%v", hashes, written)
	}
	if got := readText(t, path); got != string(updated) {
		t.Errorf("content = %q", got)
	}
	after, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		if after.Mode().Perm()&0o200 == 0 {
			t.Errorf("windows file should stay writable: %v", after.Mode())
		}
	} else if after.Mode().Perm() != 0o755 {
		t.Errorf("combined text+mode fix left mode %o", after.Mode().Perm())
	}
}

func TestLintFixRejectsStaleScriptBeforeChmod(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not offer the SEC-002 chmod fix")
	}
	env := newTestEnv(t)
	env.mustRun("init", "--yes")
	dir := filepath.Join(env.dir, "skills", "script-skill")
	if err := os.MkdirAll(filepath.Join(dir, "scripts"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: script-skill\ndescription: "+fixDescription+"\n---\n\nRun [run.sh](scripts/run.sh).\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(dir, "scripts", "run.sh")
	if err := os.WriteFile(script, []byte("#!/usr/bin/env sh\necho hi\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	oldHook := lintFixBeforeWrite
	mutated := false
	lintFixBeforeWrite = func(target workspace.Target) {
		if target.Name != "script-skill" || mutated {
			return
		}
		mutated = true
		if err := os.WriteFile(script, []byte("echo hi\n"), 0o644); err != nil {
			t.Errorf("simulate concurrent script edit: %v", err)
		}
	}
	defer func() { lintFixBeforeWrite = oldHook }()

	_, err := env.run("lint", "--fix")
	if err == nil || !strings.Contains(err.Error(), "changed since lint") || !strings.Contains(err.Error(), "skills/script-skill") {
		t.Fatalf("error = %v", err)
	}
	if got := readText(t, script); got != "echo hi\n" {
		t.Errorf("script content was overwritten: %q", got)
	}
	info, err := os.Stat(script)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o644 {
		t.Errorf("stale script was chmodded to %o", info.Mode().Perm())
	}
}
