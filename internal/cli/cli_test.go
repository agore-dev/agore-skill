package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"github.com/agore-dev/agore-skill/internal/config"
	"github.com/agore-dev/agore-skill/internal/inspect"
	"github.com/agore-dev/agore-skill/internal/lint"
	"github.com/agore-dev/agore-skill/internal/release"
	"github.com/agore-dev/agore-skill/internal/skill"
	"github.com/agore-dev/agore-skill/internal/workspace"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const testDescription = "Use when testing the agore-skill command line interface and lifecycle behavior."

type fakeGit struct {
	changed  func(root, base string) ([]string, error)
	describe func(root string) (string, error)
	clean    func(root string) (bool, error)
	remote   func(root string) (string, error)
	skillTag func(root, skill string) (string, error)
}

func (f *fakeGit) ChangedFiles(root, base string) ([]string, error) {
	if f.changed != nil {
		return f.changed(root, base)
	}
	return nil, errors.New("unused")
}
func (f *fakeGit) DescribeTag(root string) (string, error) {
	if f.describe != nil {
		return f.describe(root)
	}
	return "", errors.New("no tags")
}
func (f *fakeGit) WorkingTreeClean(root string) (bool, error) {
	if f.clean != nil {
		return f.clean(root)
	}
	return true, nil
}
func (f *fakeGit) RemoteURL(root string) (string, error) {
	if f.remote != nil {
		return f.remote(root)
	}
	return "", errors.New("no remote")
}
func (f *fakeGit) SkillTagPointsAt(root, skill string) (string, error) {
	if f.skillTag != nil {
		return f.skillTag(root, skill)
	}
	return "", nil
}
func (f *fakeGit) LatestTag(root, skill string, rootSkill bool) string     { return "" }
func (f *fakeGit) PreviousTag(root, skill, relPath, current string) string { return "" }
func (f *fakeGit) ChangelogCommits(root, skillRelPath, previousTag, currentTag string) ([]string, error) {
	return nil, nil
}
func (f *fakeGit) TagMatchesHEAD(root, tag string) (bool, error) { return true, nil }

type testEnv struct {
	t   *testing.T
	dir string
	app *App
	buf *bytes.Buffer
	git *fakeGit
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	buf := &bytes.Buffer{}
	git := &fakeGit{}
	app := NewApp()
	app.Out, app.Err, app.WorkDir, app.IsTTY = buf, buf, t.TempDir(), false
	app.Git = git
	return &testEnv{t: t, dir: app.WorkDir, app: app, buf: buf, git: git}
}
func (e *testEnv) run(args ...string) (string, error) {
	e.t.Helper()
	e.buf.Reset()
	cmd := NewRootCmd(e.app)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return e.buf.String(), err
}
func (e *testEnv) mustRun(args ...string) string {
	e.t.Helper()
	out, err := e.run(args...)
	if err != nil {
		e.t.Fatalf("agore-skill %v: %v\n%s", args, err, out)
	}
	return out
}
func (e *testEnv) setup() {
	e.t.Helper()
	e.mustRun("init", "--yes")
	e.mustRun("create", "demo-skill", "-t", "progressive", "-d", testDescription)
}
func TestInitFreshInteractiveAndForce(t *testing.T) {
	env := newTestEnv(t)
	env.git.remote = func(root string) (string, error) {
		if root != env.dir {
			t.Errorf("remote root = %q", root)
		}
		return "https://github.com/owner/repo", nil
	}
	out := env.mustRun("init", "--yes", "--verbose")
	if !strings.Contains(out, "Created") || !strings.Contains(out, "wrote config") {
		t.Errorf("output = %q", out)
	}
	cfg, err := config.Load(filepath.Join(env.dir, "agore.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Project.Name != filepath.Base(env.dir) || cfg.Project.Repository != "https://github.com/owner/repo" || cfg.Workspace.Base != "main" {
		t.Errorf("config = %#v", cfg)
	}
	workflow, err := os.ReadFile(filepath.Join(env.dir, ".github", "workflows", "agore-skill.yml"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(workflow)
	for _, want := range []string{
		"name: Skill Lifecycle", `branches: ["main"]`, "uses: agore-dev/setup-agore@73c087a316e80061d7a7ab9124117105a34bf3ff", "plugins: skill",
		"agore skill inspect --changed", "agore skill lint --changed --strict",
		"\n        run: agore skill inspect\n", "\n        run: agore skill lint --strict\n",
		"actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1",
		`agore skill release --clean --tag "${GITHUB_REF_NAME}"`,
	} {
		if !strings.Contains(text, want) {
			t.Errorf("workflow missing %q:\n%s", want, text)
		}
	}
	for _, unwanted := range []string{"actions/setup-go", "go install", "agore-skill lint", "agore-skill inspect", "agore-skill release"} {
		if strings.Contains(text, unwanted) {
			t.Errorf("workflow still contains %q:\n%s", unwanted, text)
		}
	}
	if strings.Contains(text, " eval") || strings.Contains(text, "agore-skill eval") {
		t.Errorf("S4 workflow still has eval:\n%s", text)
	}
	if _, err := env.run("init", "--yes"); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("existing error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(env.dir, "agore.yaml"), []byte("broken: ["), 0o644); err != nil {
		t.Fatal(err)
	}
	env.mustRun("init", "--yes", "--force")
	if _, err := config.Load(filepath.Join(env.dir, "agore.yaml")); err != nil {
		t.Fatal(err)
	}
	env.app.IsTTY = true
	env.app.PromptInit = func(d InitDefaults) (InitValues, error) {
		if d.Base != "main" {
			t.Errorf("defaults = %#v", d)
		}
		return InitValues{Name: "custom", Repository: "", Base: "trunk"}, nil
	}
	env.mustRun("init", "--force")
	cfg, _ = config.Load(filepath.Join(env.dir, "agore.yaml"))
	if cfg.Project.Name != "custom" || cfg.Workspace.Base != "trunk" {
		t.Errorf("interactive config = %#v", cfg)
	}
	workflow, _ = os.ReadFile(filepath.Join(env.dir, ".github", "workflows", "agore-skill.yml"))
	if !strings.Contains(string(workflow), `branches: ["trunk"]`) {
		t.Errorf("S4 workflow base not dynamic:\n%s", workflow)
	}
	env.app.PromptInit = func(InitDefaults) (InitValues, error) { return InitValues{}, errors.New("cancelled") }
	if _, err := env.run("init", "--force"); err == nil || !strings.Contains(err.Error(), "init cancelled") {
		t.Fatalf("cancel error = %v", err)
	}
	env.app.PromptInit = func(InitDefaults) (InitValues, error) { return InitValues{Name: "  ", Base: " "}, nil }
	if _, err := env.run("init", "--force"); err == nil || !strings.Contains(err.Error(), "project name") {
		t.Fatalf("empty name error = %v", err)
	}
}
func TestInitHelpersAndErrors(t *testing.T) {
	for _, tc := range []struct {
		name  string
		setup func(dir string)
		want  []string
	}{
		{"empty", func(string) {}, []string{".", "skills/*"}},
		{"root", func(dir string) { _ = os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("x"), 0o644) }, []string{"."}},
		{"skills", func(dir string) { _ = os.MkdirAll(filepath.Join(dir, "skills"), 0o755) }, []string{"skills/*"}},
		{"both", func(dir string) {
			_ = os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("x"), 0o644)
			_ = os.MkdirAll(filepath.Join(dir, "skills"), 0o755)
		}, []string{".", "skills/*"}},
	} {
		dir := t.TempDir()
		tc.setup(dir)
		if got := detectSkillPaths(dir); strings.Join(got, ",") != strings.Join(tc.want, ",") {
			t.Errorf("%s = %#v", tc.name, got)
		}
	}
	env := newTestEnv(t)
	env.mustRun("init", "--yes", "--no-ci")
	if _, err := os.Stat(filepath.Join(env.dir, ".github", "workflows", "agore-skill.yml")); !os.IsNotExist(err) {
		t.Fatal("workflow generated with --no-ci")
	}
	if err := os.WriteFile(filepath.Join(env.dir, ".gitignore"), []byte("bin/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	env.mustRun("init", "--yes", "--force", "--no-ci")
	gitignore, _ := os.ReadFile(filepath.Join(env.dir, ".gitignore"))
	if !strings.Contains(string(gitignore), "bin/\ndist/\n") {
		t.Errorf("gitignore = %q", gitignore)
	}
	workflowPath := filepath.Join(env.dir, ".github", "workflows", "agore-skill.yml")
	env.mustRun("init", "--yes", "--force")
	if err := os.WriteFile(workflowPath, []byte("custom\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(env.dir, "agore.yaml")); err != nil {
		t.Fatal(err)
	}
	env.mustRun("init", "--yes")
	data, _ := os.ReadFile(workflowPath)
	if string(data) != "custom\n" {
		t.Errorf("workflow overwritten without force: %q", data)
	}
	env.mustRun("init", "--yes", "--force", "--config", "nested/custom.yaml")
	if _, err := os.Stat(filepath.Join(env.dir, "nested", "custom.yaml")); err != nil {
		t.Fatal(err)
	}
	blocker := filepath.Join(env.dir, "blocker")
	_ = os.WriteFile(blocker, []byte("x"), 0o644)
	if _, err := env.run("init", "--yes", "--force", "--config", filepath.Join("blocker", "agore.yaml")); err == nil {
		t.Fatal("expected save error")
	}
	dirErr := newTestEnv(t)
	if err := os.MkdirAll(filepath.Join(dirErr.dir, ".gitignore"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := dirErr.run("init", "--yes"); err == nil {
		t.Fatal("expected gitignore error")
	}
	wfErr := newTestEnv(t)
	if err := os.WriteFile(filepath.Join(wfErr.dir, ".github"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := wfErr.run("init", "--yes"); err == nil {
		t.Fatal("expected workflow path error")
	}
}
func TestCreateTemplatesAndErrors(t *testing.T) {
	for name, files := range map[string][]string{
		"minimal": {"SKILL.md"}, "progressive": {"SKILL.md", "references/guide.md"}, "scripted": {"SKILL.md", "references/guide.md", "scripts/run.sh"},
	} {
		env := newTestEnv(t)
		env.mustRun("init", "--yes")
		out := env.mustRun("create", name+"-skill", "-t", name, "-d", testDescription)
		if !strings.Contains(out, name) {
			t.Errorf("output = %q", out)
		}
		dir := filepath.Join(env.dir, "skills", name+"-skill")
		for _, file := range files {
			if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(file))); err != nil {
				t.Errorf("%s: %v", file, err)
			}
		}
		env.mustRun("lint", name+"-skill", "--strict")
	}
	env := newTestEnv(t)
	env.mustRun("init", "--yes")
	if _, err := env.run("create"); err == nil || !strings.Contains(err.Error(), "name is required") {
		t.Fatalf("name error = %v", err)
	}
	if _, err := env.run("create", "demo-skill"); err == nil || !strings.Contains(err.Error(), "--description") {
		t.Fatalf("description error = %v", err)
	}
	if _, err := env.run("create", "Bad_Name", "-d", testDescription); err == nil || !strings.Contains(err.Error(), "skill name") {
		t.Fatalf("kebab error = %v", err)
	}
	if _, err := env.run("create", "demo-skill", "-t", "fancy", "-d", testDescription); err == nil {
		t.Fatal("expected unknown template error")
	}
	env.mustRun("create", "demo-skill", "-d", testDescription)
	if _, err := env.run("create", "demo-skill", "-d", testDescription); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("exists error = %v", err)
	}
	env.mustRun("create", "custom-skill", "-d", testDescription, "--dir", "custom")
	if _, err := os.Stat(filepath.Join(env.dir, "custom", "custom-skill", "SKILL.md")); err != nil {
		t.Fatal(err)
	}
	env.app.IsTTY = true
	env.app.PromptCreate = func(d CreateDefaults) (CreateValues, error) {
		if d.Template != "progressive" {
			t.Errorf("defaults = %#v", d)
		}
		return CreateValues{Name: "interactive-skill", What: "Exercise interactive creation.", When: "the user asks for a scaffold", Template: "minimal"}, nil
	}
	env.mustRun("create")
	created, _ := skill.Load(filepath.Join(env.dir, "skills", "interactive-skill"))
	if created.Frontmatter.Description != "Exercise interactive creation. Use when the user asks for a scaffold." {
		t.Errorf("description = %q", created.Frontmatter.Description)
	}
	env.app.PromptCreate = func(CreateDefaults) (CreateValues, error) { return CreateValues{}, errors.New("cancelled") }
	if _, err := env.run("create"); err == nil || !strings.Contains(err.Error(), "create cancelled") {
		t.Fatalf("cancel = %v", err)
	}
	for _, tc := range []struct{ what, when, want string }{
		{"Does a thing", "the user asks", "Does a thing. Use when the user asks."},
		{"Does a thing.", "Use when the user asks.", "Does a thing. Use when the user asks."},
		{"", "the user asks", "Use when the user asks."}, {"Does a thing", "", "Does a thing"},
	} {
		if got := composeDescription(tc.what, tc.when); got != tc.want {
			t.Errorf("compose(%q,%q) = %q", tc.what, tc.when, got)
		}
	}
	if skill.ValidateName("demo-skill") != nil {
		t.Error("valid name rejected")
	}
	for _, name := range []string{"", "Demo", "demo_skill", "-demo", "demo-", "demo--skill", strings.Repeat("a", 65), "技能"} {
		if skill.ValidateName(name) == nil {
			t.Errorf("invalid name %q accepted", name)
		}
	}
	if !usesSkillsGlob([]string{".", "skills/*"}) || usesSkillsGlob([]string{"."}) || usesSkillsGlob([]string{"skills/team/*"}) {
		t.Error("usesSkillsGlob mismatch")
	}
}
func TestInspect(t *testing.T) {
	env := newTestEnv(t)
	env.setup()
	out := env.mustRun("inspect")
	for _, want := range []string{"demo-skill", "L1 Metadata", "guide.md"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
	out = env.mustRun("inspect", "--format", "json")
	var reports []inspect.Report
	if err := json.Unmarshal([]byte(out), &reports); err != nil || len(reports) != 1 || reports[0].SkillName != "demo-skill" || len(reports[0].Files) != 1 {
		t.Fatalf("reports = %#v, %v", reports, err)
	}
	env.git.changed = func(root, base string) ([]string, error) {
		if base != "main" {
			t.Errorf("base = %q", base)
		}
		return []string{"skills/demo-skill/SKILL.md"}, nil
	}
	if out = env.mustRun("inspect", "--changed"); !strings.Contains(out, "demo-skill") {
		t.Errorf("changed output = %q", out)
	}
	env.git.changed = func(string, string) ([]string, error) { return []string{"README.md"}, nil }
	if out = env.mustRun("inspect", "--changed"); !strings.Contains(out, "No changed skills") {
		t.Errorf("no changed output = %q", out)
	}
	env.git.changed = func(string, string) ([]string, error) { return nil, errors.New("git down") }
	if _, err := env.run("inspect", "--changed"); err == nil {
		t.Fatal("expected changed error")
	}
	if _, err := env.run("inspect", "missing-skill"); err == nil {
		t.Fatal("expected missing target error")
	}
	if _, _, err := analyzeTargetFiltered(env.dir, workspaceTarget("missing", filepath.Join(env.dir, "missing"), "missing"), nil); err == nil {
		t.Fatal("expected analyze load error")
	}
	empty := newTestEnv(t)
	empty.mustRun("init", "--yes")
	if out := empty.mustRun("inspect"); !strings.Contains(out, "No skills found") {
		t.Errorf("empty = %q", out)
	}
	if out := empty.mustRun("inspect", "--format", "json"); strings.TrimSpace(out) != "[]" {
		t.Errorf("empty json = %q", out)
	}
	env.app.Out = failingWriter{}
	if _, err := env.run("inspect"); err == nil {
		t.Error("expected inspect render write error")
	}
	if _, err := env.run("inspect", "--format", "json"); err == nil {
		t.Error("expected inspect json write error")
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }
func TestLintAndSARIF(t *testing.T) {
	env := newTestEnv(t)
	env.setup()
	if out := env.mustRun("lint", "--strict"); !strings.Contains(out, "No lint issues") {
		t.Errorf("clean = %q", out)
	}
	env.mustRun("create", "warn-skill", "-d", "Use when short.")
	out, err := env.run("lint", "warn-skill")
	if err != nil || !strings.Contains(out, "TRIG-001") || !strings.Contains(out, "warning") {
		t.Fatalf("warn = %q, %v", out, err)
	}
	if _, err := env.run("lint", "warn-skill", "--strict"); !errors.Is(err, ErrLintFailed) {
		t.Fatalf("strict err = %v", err)
	}
	out, err = env.run("lint", "warn-skill", "--format", "json")
	if err != nil {
		t.Fatal(err)
	}
	var diagnostics []lint.Diagnostic
	if err := json.Unmarshal([]byte(out), &diagnostics); err != nil || len(diagnostics) != 1 || diagnostics[0].RuleID != "TRIG-001" || diagnostics[0].SkillDir != "skills/warn-skill" {
		t.Fatalf("diagnostics = %#v, %v", diagnostics, err)
	}
	out, err = env.run("lint", "warn-skill", "--format", "sarif")
	if err != nil {
		t.Fatal(err)
	}
	var sarif map[string]any
	if err := json.Unmarshal([]byte(out), &sarif); err != nil {
		t.Fatalf("SARIF JSON: %v\n%s", err, out)
	}
	if strings.Contains(out, `"msg"`) || !strings.Contains(out, `"message"`) {
		t.Fatalf("SARIF message field broken:\n%s", out)
	}
	runs := sarif["runs"].([]any)
	run := runs[0].(map[string]any)
	if run["columnKind"] != "utf16CodeUnits" {
		t.Errorf("columnKind = %v", run["columnKind"])
	}
	results := run["results"].([]any)
	result := results[0].(map[string]any)
	loc := result["locations"].([]any)[0].(map[string]any)["physicalLocation"].(map[string]any)
	region := loc["region"].(map[string]any)
	if int(region["startLine"].(float64)) < 1 || result["message"].(map[string]any)["text"] == "" {
		t.Errorf("result = %#v", result)
	}
	if result["ruleIndex"].(float64) < 0 {
		t.Errorf("ruleIndex = %v", result["ruleIndex"])
	}
	bad := newTestEnv(t)
	bad.mustRun("init", "--yes")
	badDir := filepath.Join(bad.dir, "skills", "bad-skill")
	if err := os.MkdirAll(badDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(badDir, "SKILL.md"), []byte("# no frontmatter\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err = bad.run("lint", "bad-skill", "--format", "sarif")
	if !errors.Is(err, ErrLintFailed) || !strings.Contains(out, `"message"`) || strings.Contains(out, `"msg"`) {
		t.Fatalf("bad sarif err=%v out=%s", err, out)
	}
	if _, err := bad.run("lint", "bad-skill", "--format", "xml"); err == nil || !strings.Contains(err.Error(), "invalid --format") {
		t.Fatalf("format error = %v", err)
	}
	out, err = bad.run("lint", "bad-skill", "--format", "json")
	if !errors.Is(err, ErrLintFailed) {
		t.Fatalf("broken frontmatter error = %v", err)
	}
	diagnostics = nil
	if err := json.Unmarshal([]byte(out), &diagnostics); err != nil {
		t.Fatalf("JSON: %v\n%s", err, out)
	}
	if len(diagnostics) != 1 || diagnostics[0].RuleID != "SPEC-001" {
		t.Errorf("broken frontmatter should report SPEC-001 only: %#v", diagnostics)
	}
	emptySARIF := newTestEnv(t)
	emptySARIF.mustRun("init", "--yes")
	if out = emptySARIF.mustRun("lint", "--format", "sarif"); !strings.Contains(out, `"results": []`) {
		t.Errorf("empty sarif = %q", out)
	}
	bad.mustRun("create", "warn-skill", "-d", "Use when short.")
	if _, err := bad.run("lint", "warn-skill", "--format", "sarif", "--strict"); !errors.Is(err, ErrLintFailed) {
		t.Fatalf("strict sarif = %v", err)
	}
	cfg, _ := config.Load(filepath.Join(bad.dir, "agore.yaml"))
	cfg.Skill.Lint.Strict = true
	_ = config.Save(filepath.Join(bad.dir, "agore.yaml"), cfg)
	if _, err := bad.run("lint", "warn-skill"); !errors.Is(err, ErrLintFailed) {
		t.Fatalf("config strict = %v", err)
	}
	env.git.changed = func(string, string) ([]string, error) { return []string{"skills/demo-skill/references/guide.md"}, nil }
	env.mustRun("lint", "--changed", "--strict")
	env.git.changed = func(string, string) ([]string, error) { return []string{"README.md"}, nil }
	if out = env.mustRun("lint", "--changed"); !strings.Contains(out, "No changed skills") {
		t.Errorf("changed = %q", out)
	}
	env.git.changed = func(string, string) ([]string, error) { return nil, errors.New("git down") }
	if _, err := env.run("lint", "--changed"); err == nil {
		t.Fatal("expected changed error")
	}
	if _, err := env.run("lint", "missing-skill"); err == nil {
		t.Fatal("expected missing error")
	}
	empty := newTestEnv(t)
	empty.mustRun("init", "--yes")
	if out := empty.mustRun("lint"); !strings.Contains(out, "No skills found") {
		t.Errorf("empty = %q", out)
	}
	if out := empty.mustRun("lint", "--format", "json"); strings.TrimSpace(out) != "[]" {
		t.Errorf("empty json = %q", out)
	}
	for _, flag := range []string{"--fix", "--fix-dry-run"} {
		if out := empty.mustRun("lint", flag, "--format", "json"); strings.TrimSpace(out) != "[]" {
			t.Errorf("empty %s json = %q", flag, out)
		}
		if out := empty.mustRun("lint", flag); !strings.Contains(out, "No skills found") {
			t.Errorf("empty %s = %q", flag, out)
		}
	}
	env.app.Out = failingWriter{}
	if _, err := env.run("lint", "warn-skill"); err == nil {
		t.Error("expected lint render error")
	}
	if _, err := env.run("lint", "warn-skill", "--format", "json"); err == nil {
		t.Error("expected lint json error")
	}
}
func TestLintPerSkillStrictOverride(t *testing.T) {
	env := newTestEnv(t)
	env.setup()
	env.mustRun("create", "warn-skill", "-d", "Use when short.")
	env.mustRun("create", "other-warn-skill", "-d", "Use when short.")
	cfg, err := config.Load(filepath.Join(env.dir, "agore.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	strict := true
	cfg.Skill.Lint.Overrides = map[string]config.LintOverride{"warn-skill": {Strict: &strict}}
	if err := config.Save(filepath.Join(env.dir, "agore.yaml"), cfg); err != nil {
		t.Fatal(err)
	}
	if _, err := env.run("lint", "warn-skill"); !errors.Is(err, ErrLintFailed) {
		t.Fatalf("per-skill strict override should fail warning: %v", err)
	}
	if out, err := env.run("lint", "other-warn-skill"); err != nil || !strings.Contains(out, "TRIG-001") {
		t.Fatalf("unrelated skill should stay non-strict: out=%q err=%v", out, err)
	}
	if _, err := env.run("lint", "warn-skill", "--fix-dry-run"); !errors.Is(err, ErrFixDiff) && !errors.Is(err, ErrLintFailed) {
		t.Fatalf("fix dry run should surface diagnostics: %v", err)
	}
}

func TestLintExplicitDirectoryMissingEntry(t *testing.T) {
	env := newTestEnv(t)
	env.mustRun("init", "--yes")
	orphan := filepath.Join(env.dir, "skills", "orphan")
	if err := os.MkdirAll(orphan, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(orphan, "README.md"), []byte("not a skill\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Default discovery still skips the directory.
	out := env.mustRun("lint")
	if !strings.Contains(out, "No skills found") {
		t.Errorf("default output = %q", out)
	}
	out, err := env.run("lint", "skills/orphan", "--format", "json")
	if !errors.Is(err, ErrLintFailed) {
		t.Fatalf("error = %v\n%s", err, out)
	}
	var diagnostics []lint.Diagnostic
	if err := json.Unmarshal([]byte(out), &diagnostics); err != nil {
		t.Fatalf("JSON: %v\n%s", err, out)
	}
	if len(diagnostics) != 1 || diagnostics[0].RuleID != "SPEC-001" {
		t.Fatalf("diagnostics = %#v", diagnostics)
	}
	if !strings.Contains(diagnostics[0].Message, "SKILL.md not found in skill directory") {
		t.Errorf("message = %q", diagnostics[0].Message)
	}
}

func TestLintFixFlow(t *testing.T) {
	env := newTestEnv(t)
	env.mustRun("init", "--yes")
	body := "\n# Body kept exactly\n\n中文 bytes\n"
	aliasContent := "---\nname: alias-skill\ndescription: " + testDescription + "\nallowed_tools: bash   # keep this comment\nmetadata:\n  owner: team\n---\n" + body
	mysContent := "---\nname: MySkill\ndescription: " + testDescription + "\n---\n" + body
	files := map[string]string{
		"skills/alias-skill/SKILL.md":        aliasContent,
		"skills/myskill/SKILL.md":            mysContent,
		"skills/script-skill/SKILL.md":       "---\nname: script-skill\ndescription: " + testDescription + "\n---\n\nRun [run.sh](scripts/run.sh).\n",
		"skills/script-skill/scripts/run.sh": "#!/usr/bin/env sh\necho hi\n",
	}
	for rel, content := range files {
		path := filepath.Join(env.dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	aliasPath := filepath.Join(env.dir, "skills/alias-skill/SKILL.md")
	mysPath := filepath.Join(env.dir, "skills/myskill/SKILL.md")
	scriptPath := filepath.Join(env.dir, "skills/script-skill/scripts/run.sh")
	out, err := env.run("lint", "--fix-dry-run")
	if !errors.Is(err, ErrFixDiff) {
		t.Fatalf("dry run err = %v\n%s", err, out)
	}
	for _, want := range []string{"--- a/skills/myskill/SKILL.md", "+++ b/skills/myskill/SKILL.md", "-name: MySkill", "+name: myskill", "allowed-tools"} {
		if !strings.Contains(out, want) {
			t.Errorf("dry diff missing %q:\n%s", want, out)
		}
	}
	if runtime.GOOS != "windows" && (!strings.Contains(out, "old mode 100644") || !strings.Contains(out, "new mode 100755")) {
		t.Errorf("mode diff missing:\n%s", out)
	}
	if data, _ := os.ReadFile(mysPath); string(data) != mysContent {
		t.Error("dry run modified SKILL.md")
	}
	if info, _ := os.Stat(scriptPath); info.Mode().Perm()&0o111 != 0 {
		t.Error("dry run changed script mode")
	}
	out, err = env.run("lint", "--fix")
	if err != nil {
		t.Fatalf("fix err = %v\n%s", err, out)
	}
	if !strings.Contains(out, "No lint issues") || !strings.Contains(out, "Fixed 3 issue(s)") {
		t.Errorf("fix output = %q", out)
	}
	afterAlias, _ := os.ReadFile(aliasPath)
	if !strings.Contains(string(afterAlias), "allowed-tools: bash   # keep this comment") || strings.Contains(string(afterAlias), "allowed_tools") {
		t.Errorf("alias = %q", afterAlias)
	}
	if !strings.HasSuffix(string(afterAlias), body) {
		t.Errorf("body bytes changed: %q", afterAlias)
	}
	afterMys, _ := os.ReadFile(mysPath)
	if !strings.Contains(string(afterMys), "name: myskill") || !strings.HasSuffix(string(afterMys), body) {
		t.Errorf("myskill = %q", afterMys)
	}
	if runtime.GOOS != "windows" {
		if info, _ := os.Stat(scriptPath); info.Mode().Perm()&0o111 == 0 {
			t.Errorf("script mode = %o", info.Mode().Perm())
		}
	}
	beforeInfo, _ := os.Stat(mysPath)
	beforeData, _ := os.ReadFile(mysPath)
	if out, err = env.run("lint", "--fix"); err != nil || strings.Contains(out, "Fixed ") {
		t.Fatalf("second fix = %q, %v", out, err)
	}
	afterInfo, _ := os.Stat(mysPath)
	afterData, _ := os.ReadFile(mysPath)
	if !afterInfo.ModTime().Equal(beforeInfo.ModTime()) || string(afterData) != string(beforeData) {
		t.Error("second --fix rewrote file")
	}
	// Dry run without fixes reports diagnostics instead of diff.
	cleanEnv := newTestEnv(t)
	cleanEnv.setup()
	if out, err = cleanEnv.run("lint", "--fix-dry-run"); err != nil || !strings.Contains(out, "No lint issues") {
		t.Fatalf("clean dry run = %q, %v", out, err)
	}
	if out, err = cleanEnv.run("lint", "--fix"); err != nil || !strings.Contains(out, "No lint issues") {
		t.Fatalf("clean fix = %q, %v", out, err)
	}
	// Symlink target is refused.
	linkEnv := newTestEnv(t)
	linkEnv.mustRun("init", "--yes")
	outside := filepath.Join(t.TempDir(), "outside.md")
	original := "---\nname: MySkill\ndescription: " + testDescription + "\n---\n"
	if err := os.WriteFile(outside, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	linkDir := filepath.Join(linkEnv.dir, "skills", "myskill")
	if err := os.MkdirAll(linkDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(linkDir, "SKILL.md")); err == nil {
		if _, err := linkEnv.run("lint", "skills/myskill", "--fix"); err == nil {
			t.Fatal("expected symlink fix refusal")
		}
		if data, _ := os.ReadFile(outside); string(data) != original {
			t.Error("symlink target was modified")
		}
	}
	// Remaining blocking diagnostics after fix return ErrLintFailed.
	failEnv := newTestEnv(t)
	failEnv.mustRun("init", "--yes")
	badDir := filepath.Join(failEnv.dir, "skills", "bad-skill")
	_ = os.MkdirAll(badDir, 0o755)
	_ = os.WriteFile(filepath.Join(badDir, "SKILL.md"), []byte("# no frontmatter\n"), 0o644)
	if _, err := failEnv.run("lint", "--fix"); !errors.Is(err, ErrLintFailed) {
		t.Fatalf("fix blocking err = %v", err)
	}
	failEnv.app.Out = failingWriter{}
	if _, err := failEnv.run("lint", "bad-skill", "--fix-dry-run"); err == nil {
		t.Error("expected dry-run write error")
	}
}
func TestReleaseSnapshotAndCleanTiming(t *testing.T) {
	// Snapshot works without agore.yaml (zero-config product contract).
	env := newTestEnv(t)
	env.mustRun("create", "demo-skill", "-d", testDescription)
	skillPath := filepath.Join(env.dir, "skills", "demo-skill", "SKILL.md")
	before, _ := os.ReadFile(skillPath)
	out, err := env.run("release", "--snapshot")
	if err != nil || !strings.Contains(out, "Bundled demo-skill v0.0.0-snapshot") {
		t.Fatalf("snapshot no config = %q, %v", out, err)
	}
	for _, name := range []string{"demo-skill_v0.0.0-snapshot.zip", "demo-skill_v0.0.0-snapshot.tar.gz", "demo-skill_v0.0.0-snapshot_checksums.txt", "demo-skill_v0.0.0-snapshot_CHANGELOG.md"} {
		if _, err := os.Stat(filepath.Join(env.dir, "dist", name)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	after, _ := os.ReadFile(skillPath)
	if string(before) != string(after) {
		t.Error("release rewrote SKILL.md")
	}
	if err := os.WriteFile(filepath.Join(env.dir, "dist", "old.txt"), []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	env.mustRun("release", "--snapshot", "--clean")
	if _, err := os.Stat(filepath.Join(env.dir, "dist", "old.txt")); !os.IsNotExist(err) {
		t.Error("--clean did not remove old dist contents")
	}
	// S5: failing lint gate with --clean preserves old dist.
	if err := os.WriteFile(filepath.Join(env.dir, "dist", "keep.txt"), []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	brokenDir := filepath.Join(env.dir, "skills", "broken-skill")
	_ = os.MkdirAll(brokenDir, 0o755)
	_ = os.WriteFile(filepath.Join(brokenDir, "SKILL.md"), []byte("---\nname: broken-skill\ndescription: "+testDescription+"\n---\n\n[missing](references/missing.md)\n"), 0o644)
	if _, err := env.run("release", "--snapshot", "--skill", "broken-skill", "--clean"); err == nil || !strings.Contains(err.Error(), "lint gate failed") {
		t.Fatalf("broken release = %v", err)
	}
	if _, err := os.Stat(filepath.Join(env.dir, "dist", "keep.txt")); err != nil {
		t.Fatalf("S5 --clean ran before lint gate: %v", err)
	}
	env.mustRun("create", "second-skill", "-d", testDescription)
	if _, err := env.run("release", "--snapshot"); err == nil || !strings.Contains(err.Error(), "requires --skill") {
		t.Fatalf("multi snapshot = %v", err)
	}
	if _, err := env.run("release", "--snapshot", "--skill", "missing"); err == nil {
		t.Fatal("expected missing skill error")
	}
	noConfig := newTestEnv(t)
	noConfig.mustRun("create", "only-skill", "-d", testDescription)
	noConfig.mustRun("release", "--snapshot")
	if _, err := noConfig.run("release"); err == nil || !strings.Contains(err.Error(), "agore.yaml not found") {
		t.Fatalf("non-snapshot no config = %v", err)
	}
	empty := newTestEnv(t)
	empty.mustRun("init", "--yes")
	if _, err := empty.run("release", "--snapshot"); err == nil || !strings.Contains(err.Error(), "no skills") {
		t.Fatalf("no skills = %v", err)
	}
	corrupt := newTestEnv(t)
	corrupt.mustRun("init", "--yes")
	_ = os.WriteFile(filepath.Join(corrupt.dir, "agore.yaml"), []byte("skill: ["), 0o644)
	if _, err := corrupt.run("release", "--snapshot"); err == nil {
		t.Fatal("expected config parse error")
	}
	w := newTestEnv(t)
	w.setup()
	w.app.Out = failingWriter{}
	if _, err := w.run("release", "--snapshot", "--skill", "demo-skill"); err == nil {
		t.Fatal("expected release print error")
	}
}
func TestReleaseTaggedAndPublishers(t *testing.T) {
	env := newTestEnv(t)
	env.git.remote = func(string) (string, error) { return "https://github.com/owner/repo", nil }
	env.setup()
	env.git.describe = func(string) (string, error) { return "demo-skill/v1.2.0", nil }
	var gh []release.GitHubRequest
	var ch []release.ClawhubRequest
	env.app.PublishGitHub = func(_ context.Context, req release.GitHubRequest) error { gh = append(gh, req); return nil }
	env.app.PublishClawhub = func(_ context.Context, req release.ClawhubRequest) error { ch = append(ch, req); return nil }
	out := env.mustRun("release")
	if !strings.Contains(out, "v1.2.0") || len(gh) != 1 {
		t.Fatalf("out=%q gh=%#v", out, gh)
	}
	req := gh[0]
	if req.Tag != "demo-skill/v1.2.0" || req.Title != "demo-skill v1.2.0" || req.Repository == "" || len(req.Files) != 4 || !strings.HasSuffix(req.Files[0], ".zip") {
		t.Errorf("gh request = %#v", req)
	}
	if len(ch) != 0 {
		t.Errorf("clawhub ran by default: %#v", ch)
	}
	// Clawhub configured, GitHub omitted.
	cfg, _ := config.Load(filepath.Join(env.dir, "agore.yaml"))
	cfg.Skill.Release.Publishers = []config.PublisherConfig{{Type: config.PublisherClawhub, Slug: "acme-skill", Owner: "@agore-dev"}}
	_ = config.Save(filepath.Join(env.dir, "agore.yaml"), cfg)
	gh = nil
	out = env.mustRun("release", "--tag", "v2.0.0")
	if len(gh) != 0 || len(ch) != 1 || !strings.Contains(out, "Published demo-skill v2.0.0 to ClawHub") {
		t.Fatalf("clawhub out=%q gh=%#v ch=%#v", out, gh, ch)
	}
	cr := ch[0]
	if cr.Version != "v2.0.0" || cr.Slug != "acme-skill" || cr.Owner != "@agore-dev" || cr.SkillDir == "" || cr.Root != env.dir || !strings.HasSuffix(cr.ChangelogPath, "demo-skill_v2.0.0_CHANGELOG.md") || len(cr.Exclude) == 0 {
		t.Errorf("clawhub request = %#v", cr)
	}
	// GitHub env tag and publisher failure.
	t.Setenv("GITHUB_REF_TYPE", "tag")
	t.Setenv("GITHUB_REF_NAME", "demo-skill/v9.9.9")
	cfg.Skill.Release.Publishers = []config.PublisherConfig{{Type: config.PublisherGitHub}}
	_ = config.Save(filepath.Join(env.dir, "agore.yaml"), cfg)
	env.app.PublishGitHub = func(_ context.Context, req release.GitHubRequest) error {
		if req.Tag != "demo-skill/v9.9.9" {
			t.Errorf("env tag = %q", req.Tag)
		}
		return errors.New("publish failed")
	}
	if _, err := env.run("release"); err == nil || !strings.Contains(err.Error(), "publish failed") {
		t.Fatalf("publish error = %v", err)
	}
	// Snapshot skips publishers.
	env.app.PublishGitHub = func(context.Context, release.GitHubRequest) error { t.Error("github ran in snapshot"); return nil }
	env.app.PublishClawhub = func(context.Context, release.ClawhubRequest) error { t.Error("clawhub ran in snapshot"); return nil }
	env.mustRun("release", "--snapshot", "--skill", "demo-skill")
	// No publishers configured still bundles.
	cfg.Skill.Release.Publishers = nil
	_ = config.Save(filepath.Join(env.dir, "agore.yaml"), cfg)
	env.mustRun("release", "--tag", "v3.0.0")
	// Tagged errors and --skill tag lookup.
	env.git.describe = func(string) (string, error) { return "", errors.New("no tags") }
	t.Setenv("GITHUB_REF_TYPE", "")
	t.Setenv("GITHUB_REF_NAME", "")
	if _, err := env.run("release", "--tag", ""); err == nil {
		t.Fatal("expected describe error")
	}
	env.git.skillTag = func(root, skill string) (string, error) { return "demo-skill/v4.0.0", nil }
	out = env.mustRun("release", "--skill", "demo-skill")
	if !strings.Contains(out, "v4.0.0") {
		t.Errorf("skill tag release = %q", out)
	}
	env.git.clean = func(string) (bool, error) { return false, errors.New("dirty?") }
	if _, err := env.run("release", "--tag", "demo-skill/v1.0.0"); err == nil {
		t.Fatal("expected status error")
	}
	env.git.clean = func(string) (bool, error) { return false, nil }
	if _, err := env.run("release", "--tag", "demo-skill/v1.0.0"); err == nil || !strings.Contains(err.Error(), "not clean") {
		t.Fatalf("dirty error = %v", err)
	}
	env.git.clean = func(string) (bool, error) { return true, nil }
	if _, err := env.run("release", "--tag", "other/v1.0.0"); err == nil {
		t.Fatal("expected unknown skill tag error")
	}
	if _, err := env.run("release", "--tag", "not-a-tag"); err == nil {
		t.Fatal("expected malformed tag error")
	}
	env.mustRun("create", "second-skill", "-d", testDescription)
	if _, err := env.run("release", "--tag", "v2.0.0"); err == nil {
		t.Fatal("expected ambiguous plain tag error")
	}
	env.app.PublishClawhub = func(context.Context, release.ClawhubRequest) error { return errors.New("clawhub failed") }
	cfg.Skill.Release.Publishers = []config.PublisherConfig{{Type: config.PublisherClawhub}}
	_ = config.Save(filepath.Join(env.dir, "agore.yaml"), cfg)
	env.git.skillTag = nil
	env.git.describe = func(string) (string, error) { return "demo-skill/v5.0.0", nil }
	if _, err := env.run("release"); err == nil || !strings.Contains(err.Error(), "clawhub failed") {
		t.Fatalf("clawhub error = %v", err)
	}
}
func TestReleaseFindsSkillTagAtHeadWithRealGit(t *testing.T) {
	env := newTestEnv(t)
	env.app.Git = NewApp().Git
	env.setup()
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", env.dir}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com", "GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	runGit("init", "-b", "main")
	runGit("add", ".")
	runGit("commit", "-m", "initial")
	runGit("tag", "v1.0.0")
	runGit("tag", "demo-skill/v2.0.0")
	var reqs []release.GitHubRequest
	env.app.PublishGitHub = func(_ context.Context, req release.GitHubRequest) error { reqs = append(reqs, req); return nil }
	out := env.mustRun("release", "--skill", "demo-skill")
	if !strings.Contains(out, "v2.0.0") || len(reqs) != 1 || reqs[0].Tag != "demo-skill/v2.0.0" {
		t.Fatalf("out=%q reqs=%#v", out, reqs)
	}
}
func TestRootHelpAndErrors(t *testing.T) {
	env := newTestEnv(t)
	out, err := env.run()
	if err != nil || !strings.Contains(out, "agore-skill") || !strings.Contains(out, "release") {
		t.Errorf("root help = %q, %v", out, err)
	}
	if _, err := env.run("nope"); err == nil {
		t.Fatal("expected unknown command error")
	}
	if cmd := NewRootCmd(nil); cmd == nil || cmd.Use != "agore-skill" {
		t.Fatal("new root cmd nil")
	}
	cmd := NewRootCmd(env.app)
	found := map[string]bool{}
	for _, child := range cmd.Commands() {
		found[child.Name()] = true
	}
	for _, name := range []string{"init", "create", "inspect", "lint", "release"} {
		if !found[name] {
			t.Errorf("missing subcommand %q", name)
		}
	}
	if found["eval"] || found["completion"] {
		t.Errorf("unexpected command: %#v", found)
	}
	if !strings.Contains(env.mustRun("--help"), "init") {
		t.Error("help text missing init")
	}
	if _, err := env.run("help", "lint"); err != nil {
		t.Errorf("help subcommand = %v", err)
	}
	corrupt := newTestEnv(t)
	corrupt.mustRun("init", "--yes")
	_ = os.WriteFile(filepath.Join(corrupt.dir, "agore.yaml"), []byte("skill: ["), 0o644)
	for _, args := range [][]string{{"inspect"}, {"lint"}, {"create", "demo-skill", "-d", testDescription}, {"release", "--snapshot"}} {
		if _, err := corrupt.run(args...); err == nil {
			t.Errorf("expected corrupt config error for %v", args)
		}
	}
	if _, err := env.run("init", "--yes", "--config", ""); err != nil {
		t.Errorf("empty config flag = %v", err)
	}
	if abs := filepath.Join(t.TempDir(), "abs.yaml"); func() bool {
		_, err := env.run("init", "--yes", "--config", abs)
		return err == nil
	}() {
		if _, err := os.Stat(abs); err != nil {
			t.Errorf("absolute config missing: %v", err)
		}
	}
	if got := writerIsTTY(&bytes.Buffer{}); got {
		t.Error("buffer reported TTY")
	}
	if got := writerIsTTY(os.Stdout); got {
		// In test runners stdout is usually a pipe; no assertion on real TTY.
		_ = got
	}
}
func workspaceTarget(name, dir, rel string) workspace.Target {
	return workspace.Target{Name: name, Dir: dir, RelPath: rel}
}
func TestNewAppIsTTYMatchesStdin(t *testing.T) {
	info, err := os.Stdin.Stat()
	want := err == nil && info.Mode()&os.ModeCharDevice != 0
	if got := NewApp().IsTTY; got != want {
		t.Fatalf("NewApp IsTTY = %v, want %v", got, want)
	}
}
func TestNoColorFlagThroughRootCmd(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	devNull, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = devNull.Close() }()
	app := NewApp()
	app.Out, app.Err, app.WorkDir = devNull, devNull, t.TempDir()
	run := func(args ...string) error { cmd := NewRootCmd(app); cmd.SetArgs(args); return cmd.Execute() }
	if err := run(); err != nil {
		t.Fatal(err)
	}
	if app.UI.Title("x") == "x" {
		t.Fatal("expected color output on a TTY without --no-color")
	}
	if err := run("--no-color"); err != nil {
		t.Fatal(err)
	}
	if app.UI.Title("x") != "x" {
		t.Fatalf("--no-color was ignored: %q", app.UI.Title("x"))
	}
}
