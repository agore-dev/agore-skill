package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/agore-dev/agore-skill/internal/config"
	"github.com/agore-dev/agore-skill/internal/inspect"
	"github.com/agore-dev/agore-skill/internal/lint"
	"github.com/agore-dev/agore-skill/internal/release"
	"github.com/agore-dev/agore-skill/internal/skill"
	"github.com/agore-dev/agore-skill/internal/workspace"
	"github.com/spf13/cobra"
)

const testDescription = "Use when testing the agore-skill command line interface and lifecycle behavior."

type testEnv struct {
	t   *testing.T
	dir string
	app *App
	buf *bytes.Buffer
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	buf := &bytes.Buffer{}
	app := NewApp()
	app.Out = buf
	app.Err = buf
	app.In = strings.NewReader("")
	app.WorkDir = t.TempDir()
	app.IsTTY = false
	app.Getenv = func(string) string { return "" }
	app.LookPath = func(string) (string, error) { return "", errors.New("not found") }
	return &testEnv{t: t, dir: app.WorkDir, app: app, buf: buf}
}

func (e *testEnv) run(args ...string) (string, error) {
	e.t.Helper()
	e.buf.Reset()
	cmd := NewRootCmdWithApp(e.app)
	cmd.SetOut(e.buf)
	cmd.SetErr(e.buf)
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

// testShellCommand returns a shell that prints text, for tests that exercise
// the real RunCommand on every platform.
func testShellCommand(text string) (string, []string) {
	if runtime.GOOS == "windows" {
		return "cmd", []string{"/c", "echo " + text}
	}
	return "sh", []string{"-c", "printf " + text}
}

func TestInitFresh(t *testing.T) {
	env := newTestEnv(t)
	env.app.RemoteURL = func(root string) (string, error) {
		if root != env.dir {
			t.Errorf("RemoteURL root = %q", root)
		}
		return "https://github.com/owner/repo", nil
	}
	out := env.mustRun("init", "--yes", "--verbose")
	if !strings.Contains(out, "Created") {
		t.Errorf("output = %q", out)
	}
	cfg, err := config.Load(filepath.Join(env.dir, "agore.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Project.Name != filepath.Base(env.dir) || cfg.Project.Repository != "https://github.com/owner/repo" {
		t.Errorf("project = %#v", cfg.Project)
	}
	if cfg.Workspace.Base != "main" {
		t.Errorf("base = %q", cfg.Workspace.Base)
	}
	if !strings.Contains(out, "wrote config") {
		t.Errorf("verbose debug missing: %q", out)
	}
}

func TestInitExistingAndForce(t *testing.T) {
	env := newTestEnv(t)
	env.mustRun("init", "--yes")
	if _, err := env.run("init", "--yes"); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("error = %v", err)
	}
	env.mustRun("init", "--yes", "--force")

	// A corrupt existing config is replaced by --force.
	path := filepath.Join(env.dir, "agore.yaml")
	if err := os.WriteFile(path, []byte("broken: ["), 0o644); err != nil {
		t.Fatal(err)
	}
	env.mustRun("init", "--yes", "--force")
	if _, err := config.Load(path); err != nil {
		t.Fatalf("config after force = %v", err)
	}
}

func TestInitInteractive(t *testing.T) {
	env := newTestEnv(t)
	env.app.IsTTY = true
	env.app.PromptInit = func(defaults InitDefaults) (InitValues, error) {
		if defaults.Base != "main" {
			t.Errorf("defaults = %#v", defaults)
		}
		return InitValues{Name: "custom-project", Repository: "https://github.com/a/b", Base: "trunk"}, nil
	}
	env.mustRun("init")
	cfg, err := config.Load(filepath.Join(env.dir, "agore.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Project.Name != "custom-project" || cfg.Workspace.Base != "trunk" {
		t.Errorf("config = %#v", cfg)
	}
}

func TestInitInteractiveErrors(t *testing.T) {
	env := newTestEnv(t)
	env.app.IsTTY = true
	env.app.PromptInit = func(InitDefaults) (InitValues, error) { return InitValues{}, errors.New("cancelled") }
	if _, err := env.run("init"); err == nil || !strings.Contains(err.Error(), "init cancelled") {
		t.Fatalf("error = %v", err)
	}

	env.app.PromptInit = func(InitDefaults) (InitValues, error) { return InitValues{Name: "ok"}, nil }
	env.app.RemoteURL = func(string) (string, error) { return "", errors.New("no remote") }
	env.mustRun("init", "--force")
}

func TestInitEmptyNameFromPrompt(t *testing.T) {
	env := newTestEnv(t)
	env.app.IsTTY = true
	env.app.PromptInit = func(InitDefaults) (InitValues, error) {
		return InitValues{Name: "   ", Base: "  "}, nil
	}
	if _, err := env.run("init"); err == nil || !strings.Contains(err.Error(), "project name") {
		t.Fatalf("error = %v", err)
	}
}

func TestInitCustomConfigPath(t *testing.T) {
	env := newTestEnv(t)
	env.mustRun("init", "--yes", "--config", "nested/custom.yaml")
	if _, err := os.Stat(filepath.Join(env.dir, "nested", "custom.yaml")); err != nil {
		t.Fatal(err)
	}
}

func TestInitSaveError(t *testing.T) {
	env := newTestEnv(t)
	blocker := filepath.Join(env.dir, "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := env.run("init", "--yes", "--config", filepath.Join("blocker", "agore.yaml")); err == nil {
		t.Fatal("expected save error")
	}
}

func TestInitCreatesGitignoreAndWorkflow(t *testing.T) {
	env := newTestEnv(t)
	env.mustRun("init", "--yes")

	gitignore, err := os.ReadFile(filepath.Join(env.dir, ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(gitignore), "dist/") || !strings.Contains(string(gitignore), ".DS_Store") {
		t.Errorf(".gitignore = %q", gitignore)
	}
	workflow, err := os.ReadFile(filepath.Join(env.dir, ".github", "workflows", "agore-skill.yml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"name: Skill Lifecycle",
		"agore-skill inspect --changed",
		`agore-skill release --clean --tag "${GITHUB_REF_NAME}"`,
	} {
		if !strings.Contains(string(workflow), want) {
			t.Errorf("workflow missing %q:\n%s", want, workflow)
		}
	}
}

func TestInitNoCIAndGitignoreAppend(t *testing.T) {
	env := newTestEnv(t)
	if err := os.WriteFile(filepath.Join(env.dir, ".gitignore"), []byte("bin/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	env.mustRun("init", "--yes", "--no-ci")
	if _, err := os.Stat(filepath.Join(env.dir, ".github", "workflows", "agore-skill.yml")); !os.IsNotExist(err) {
		t.Fatalf("workflow should be skipped with --no-ci: %v", err)
	}
	gitignore, err := os.ReadFile(filepath.Join(env.dir, ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(gitignore), "bin/\ndist/\n") {
		t.Errorf(".gitignore = %q", gitignore)
	}
}

func TestInitPreservesWorkflowUnlessForced(t *testing.T) {
	env := newTestEnv(t)
	env.mustRun("init", "--yes")
	workflowPath := filepath.Join(env.dir, ".github", "workflows", "agore-skill.yml")
	if err := os.WriteFile(workflowPath, []byte("custom workflow\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(env.dir, "agore.yaml")); err != nil {
		t.Fatal(err)
	}
	env.mustRun("init", "--yes")
	data, err := os.ReadFile(workflowPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "custom workflow\n" {
		t.Errorf("workflow was overwritten without --force: %q", data)
	}

	env.mustRun("init", "--yes", "--force")
	data, err = os.ReadFile(workflowPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "name: Skill Lifecycle") {
		t.Errorf("workflow was not regenerated with --force: %q", data)
	}
}

func TestDetectSkillPaths(t *testing.T) {
	cases := []struct {
		name  string
		setup func(dir string)
		want  []string
	}{
		{
			name:  "empty repository keeps defaults",
			setup: func(string) {},
			want:  []string{".", "skills/*"},
		},
		{
			name: "root skill uses dot",
			setup: func(dir string) {
				if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("x"), 0o644); err != nil {
					t.Fatal(err)
				}
			},
			want: []string{"."},
		},
		{
			name: "skills directory uses glob",
			setup: func(dir string) {
				if err := os.MkdirAll(filepath.Join(dir, "skills", "demo"), 0o755); err != nil {
					t.Fatal(err)
				}
			},
			want: []string{"skills/*"},
		},
		{
			name: "both layouts keep defaults",
			setup: func(dir string) {
				if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("x"), 0o644); err != nil {
					t.Fatal(err)
				}
				if err := os.MkdirAll(filepath.Join(dir, "skills"), 0o755); err != nil {
					t.Fatal(err)
				}
			},
			want: []string{".", "skills/*"},
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			tc.setup(dir)
			got := detectSkillPaths(dir)
			if strings.Join(got, ",") != strings.Join(tc.want, ",") {
				t.Errorf("detectSkillPaths = %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestInitGitignoreAndWorkflowErrors(t *testing.T) {
	t.Run("gitignore directory", func(t *testing.T) {
		env := newTestEnv(t)
		if err := os.MkdirAll(filepath.Join(env.dir, ".gitignore"), 0o755); err != nil {
			t.Fatal(err)
		}
		if _, err := env.run("init", "--yes"); err == nil {
			t.Fatal("expected .gitignore read error")
		}
	})
	t.Run("workflow parent is a file", func(t *testing.T) {
		env := newTestEnv(t)
		if err := os.WriteFile(filepath.Join(env.dir, ".github"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := env.run("init", "--yes"); err == nil {
			t.Fatal("expected workflow path error")
		}
	})
}

func TestUsesDefaultDescribeTag(t *testing.T) {
	if !(&App{}).usesDefaultDescribeTag() {
		t.Error("nil DescribeTag should count as the default")
	}
	if !NewApp().usesDefaultDescribeTag() {
		t.Error("NewApp DescribeTag should be the default")
	}
	app := NewApp()
	app.DescribeTag = func(string) (string, error) { return "x", nil }
	if app.usesDefaultDescribeTag() {
		t.Error("mocked DescribeTag was treated as the default")
	}
}

func TestGitSkillTagPointsAt(t *testing.T) {
	root := t.TempDir()
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	runGit("init", "-b", "main")
	runGit("commit", "--allow-empty", "-m", "initial")
	if tag, err := gitSkillTagPointsAt(root, "demo-skill"); err != nil || tag != "" {
		t.Fatalf("empty = %q, %v", tag, err)
	}
	runGit("tag", "other-skill/v1.0.0")
	runGit("tag", "demo-skill/v1.0.0")
	runGit("tag", "demo-skill/v2.0.0")
	if tag, err := gitSkillTagPointsAt(root, "demo-skill"); err != nil || tag != "demo-skill/v1.0.0" {
		t.Fatalf("tag = %q, %v", tag, err)
	}
	if _, err := gitSkillTagPointsAt(t.TempDir(), "demo-skill"); err == nil {
		t.Fatal("expected error outside a repository")
	}
}

func TestCreateTemplates(t *testing.T) {
	cases := map[string][]string{
		"minimal":     {"SKILL.md"},
		"progressive": {"SKILL.md", "references/guide.md"},
		"scripted":    {"SKILL.md", "references/guide.md", "scripts/run.sh"},
	}
	for templateName, files := range cases {
		templateName := templateName
		t.Run(templateName, func(t *testing.T) {
			env := newTestEnv(t)
			env.mustRun("init", "--yes")
			name := templateName + "-skill"
			out := env.mustRun("create", name, "-t", templateName, "-d", testDescription)
			if !strings.Contains(out, name) || !strings.Contains(out, templateName) {
				t.Errorf("output = %q", out)
			}
			dir := filepath.Join(env.dir, "skills", name)
			for _, file := range files {
				if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(file))); err != nil {
					t.Errorf("%s: %v", file, err)
				}
			}
			if _, err := os.Stat(filepath.Join(dir, "references", "guide.md")); templateName == "minimal" && err == nil {
				t.Error("minimal should not create a guide")
			}
			if templateName == "scripted" && runtime.GOOS != "windows" {
				info, err := os.Stat(filepath.Join(dir, "scripts", "run.sh"))
				if err != nil {
					t.Fatal(err)
				}
				if info.Mode().Perm()&0o111 == 0 {
					t.Errorf("script mode = %o", info.Mode().Perm())
				}
			}
			env.mustRun("lint", name, "--strict")
		})
	}
}

func TestCreateErrors(t *testing.T) {
	env := newTestEnv(t)
	env.mustRun("init", "--yes")

	if _, err := env.run("create"); err == nil || !strings.Contains(err.Error(), "name is required") {
		t.Fatalf("error = %v", err)
	}
	if _, err := env.run("create", "demo-skill"); err == nil || !strings.Contains(err.Error(), "--description") {
		t.Fatalf("error = %v", err)
	}
	if _, err := env.run("create", "Bad_Name", "-d", testDescription); err == nil || !strings.Contains(err.Error(), "kebab-case") {
		t.Fatalf("error = %v", err)
	}
	if _, err := env.run("create", strings.Repeat("a", 65), "-d", testDescription); err == nil {
		t.Fatal("expected long name error")
	}
	if _, err := env.run("create", "demo-skill", "-t", "fancy", "-d", testDescription); err == nil {
		t.Fatal("expected unknown template error")
	}
	if _, err := env.run("create", "demo-skill", "-d", "   "); err == nil {
		t.Fatal("expected description error")
	}
	env.mustRun("create", "demo-skill", "-d", testDescription)
	if _, err := env.run("create", "demo-skill", "-d", testDescription); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(env.dir, "skills", "file-skill"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := env.run("create", "file-skill", "-d", testDescription); err == nil || !strings.Contains(err.Error(), "file") {
		t.Fatalf("error = %v", err)
	}
}

func TestCreateCustomDirAndRootLayout(t *testing.T) {
	env := newTestEnv(t)
	env.mustRun("init", "--yes")
	env.mustRun("create", "custom-skill", "-d", testDescription, "--dir", "custom")
	if _, err := os.Stat(filepath.Join(env.dir, "custom", "custom-skill", "SKILL.md")); err != nil {
		t.Fatal(err)
	}

	cfg := config.Default()
	cfg.Skill.Paths = []string{"."}
	if err := config.Save(filepath.Join(env.dir, "agore.yaml"), cfg); err != nil {
		t.Fatal(err)
	}
	env.mustRun("create", "root-skill", "-d", testDescription)
	if _, err := os.Stat(filepath.Join(env.dir, "root-skill", "SKILL.md")); err != nil {
		t.Fatal(err)
	}
}

func TestCreateInteractive(t *testing.T) {
	env := newTestEnv(t)
	env.mustRun("init", "--yes")
	env.app.IsTTY = true
	env.app.PromptCreate = func(defaults CreateDefaults) (CreateValues, error) {
		if defaults.Template != "progressive" {
			t.Errorf("defaults = %#v", defaults)
		}
		return CreateValues{
			Name:     "interactive-skill",
			What:     "Exercise interactive skill creation.",
			When:     "the user asks for an interactive scaffold",
			Template: "minimal",
		}, nil
	}
	env.mustRun("create")
	s, err := skill.Load(filepath.Join(env.dir, "skills", "interactive-skill"))
	if err != nil {
		t.Fatal(err)
	}
	want := "Exercise interactive skill creation. Use when the user asks for an interactive scaffold."
	if s.Frontmatter.Description != want {
		t.Errorf("Description = %q, want %q", s.Frontmatter.Description, want)
	}
	env.mustRun("lint", "interactive-skill", "--strict")
}

func TestCreateInteractiveErrors(t *testing.T) {
	env := newTestEnv(t)
	env.mustRun("init", "--yes")
	env.app.IsTTY = true
	env.app.PromptCreate = func(CreateDefaults) (CreateValues, error) {
		return CreateValues{}, errors.New("cancelled")
	}
	if _, err := env.run("create"); err == nil || !strings.Contains(err.Error(), "create cancelled") {
		t.Fatalf("error = %v", err)
	}
}

func TestComposeDescriptionAndValidation(t *testing.T) {
	cases := []struct {
		what, when, want string
	}{
		{"Does a thing", "the user asks", "Does a thing. Use when the user asks."},
		{"Does a thing.", "Use when the user asks.", "Does a thing. Use when the user asks."},
		{"", "the user asks", "Use when the user asks."},
		{"Does a thing", "", "Does a thing"},
		{"", "", ""},
	}
	for _, tc := range cases {
		if got := composeDescription(tc.what, tc.when); got != tc.want {
			t.Errorf("composeDescription(%q,%q) = %q, want %q", tc.what, tc.when, got, tc.want)
		}
	}
	if err := validateSkillName("demo-skill"); err != nil {
		t.Errorf("valid name: %v", err)
	}
	for _, name := range []string{"", "Demo", "demo_skill", "-demo", "demo-", strings.Repeat("a", 65)} {
		if err := validateSkillName(name); err == nil {
			t.Errorf("validateSkillName(%q) = nil", name)
		}
	}
	if !usesSkillsGlob([]string{".", "skills/*"}) || usesSkillsGlob([]string{"."}) || usesSkillsGlob([]string{"skills/team/*"}) {
		t.Error("usesSkillsGlob mismatch")
	}
}

func TestInspectHumanAndJSON(t *testing.T) {
	env := newTestEnv(t)
	env.setup()
	out := env.mustRun("inspect")
	for _, want := range []string{"demo-skill", "L1 Metadata", "guide.md"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}

	out = env.mustRun("inspect", "--json")
	var reports []inspect.Report
	if err := json.Unmarshal([]byte(out), &reports); err != nil {
		t.Fatalf("JSON: %v\n%s", err, out)
	}
	if len(reports) != 1 || reports[0].SkillName != "demo-skill" || len(reports[0].Files) != 1 {
		t.Errorf("reports = %#v", reports)
	}
	if strings.Contains(out, "L1 Metadata") {
		t.Errorf("JSON output contains styling: %s", out)
	}
}

func TestInspectChangedAndErrors(t *testing.T) {
	env := newTestEnv(t)
	env.setup()
	env.app.ChangedFiles = func(root, base string) ([]string, error) {
		if base != "main" {
			t.Errorf("base = %q", base)
		}
		return []string{"skills/demo-skill/SKILL.md"}, nil
	}
	out := env.mustRun("inspect", "--changed")
	if !strings.Contains(out, "demo-skill") {
		t.Errorf("output = %q", out)
	}

	env.app.ChangedFiles = func(string, string) ([]string, error) { return nil, nil }
	out = env.mustRun("inspect", "--changed")
	if !strings.Contains(out, "No changed skills") {
		t.Errorf("output = %q", out)
	}

	env.app.ChangedFiles = func(string, string) ([]string, error) { return nil, errors.New("git down") }
	if _, err := env.run("inspect", "--changed"); err == nil {
		t.Fatal("expected changed error")
	}

	if _, err := env.run("inspect", "missing-skill"); err == nil {
		t.Fatal("expected missing target error")
	}
}

func TestInspectNoSkills(t *testing.T) {
	env := newTestEnv(t)
	env.mustRun("init", "--yes")
	out := env.mustRun("inspect")
	if !strings.Contains(out, "No skills found") {
		t.Errorf("output = %q", out)
	}
	out = env.mustRun("inspect", "--json")
	if strings.TrimSpace(out) != "[]" {
		t.Errorf("JSON = %q", out)
	}
}

func TestLintCleanWarningAndStrict(t *testing.T) {
	env := newTestEnv(t)
	env.setup()
	out := env.mustRun("lint", "--strict")
	if !strings.Contains(out, "No lint issues") {
		t.Errorf("output = %q", out)
	}

	env.mustRun("create", "warn-skill", "-d", "Use when short.")
	out, err := env.run("lint", "warn-skill")
	if err != nil {
		t.Fatalf("non-strict lint failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, "TRIG-001") || !strings.Contains(out, "warning") {
		t.Errorf("output = %q", out)
	}
	if _, err := env.run("lint", "warn-skill", "--strict"); !errors.Is(err, ErrLintFailed) {
		t.Fatalf("strict error = %v", err)
	}
	out, err = env.run("lint", "warn-skill", "--json")
	if err != nil {
		t.Fatalf("JSON lint: %v", err)
	}
	var diagnostics []lint.Diagnostic
	if err := json.Unmarshal([]byte(out), &diagnostics); err != nil {
		t.Fatalf("JSON: %v\n%s", err, out)
	}
	if len(diagnostics) != 1 || diagnostics[0].RuleID != "TRIG-001" {
		t.Errorf("diagnostics = %#v", diagnostics)
	}
}

func TestLintErrorAndConfigStrict(t *testing.T) {
	env := newTestEnv(t)
	env.mustRun("init", "--yes")
	badDir := filepath.Join(env.dir, "skills", "bad-skill")
	if err := os.MkdirAll(badDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(badDir, "SKILL.md"), []byte("# no frontmatter\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := env.run("lint", "bad-skill", "--json")
	if !errors.Is(err, ErrLintFailed) {
		t.Fatalf("error = %v", err)
	}
	var diagnostics []lint.Diagnostic
	if err := json.Unmarshal([]byte(out), &diagnostics); err != nil {
		t.Fatalf("JSON: %v\n%s", err, out)
	}
	if len(diagnostics) != 1 || diagnostics[0].RuleID != "SPEC-001" {
		t.Errorf("broken frontmatter should report SPEC-001 only: %#v", diagnostics)
	}

	// config strict turns a warning into a failure.
	env.mustRun("create", "warn-skill", "-d", "Use when short.")
	cfg, err := config.Load(filepath.Join(env.dir, "agore.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	cfg.Skill.Lint.Strict = true
	if err := config.Save(filepath.Join(env.dir, "agore.yaml"), cfg); err != nil {
		t.Fatal(err)
	}
	if _, err := env.run("lint", "warn-skill"); !errors.Is(err, ErrLintFailed) {
		t.Fatalf("config strict error = %v", err)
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

	out, err := env.run("lint", "skills/orphan", "--json")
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

func containsRule(diagnostics []lint.Diagnostic, id string) bool {
	for _, diagnostic := range diagnostics {
		if diagnostic.RuleID == id {
			return true
		}
	}
	return false
}

func TestLintSARIF(t *testing.T) {
	env := newTestEnv(t)
	env.setup()
	env.mustRun("create", "warn-skill", "-d", "Use when short.")
	out, err := env.run("lint", "warn-skill", "--sarif")
	if err != nil {
		t.Fatalf("SARIF lint: %v\n%s", err, out)
	}
	var log lint.SarifLog
	if err := json.Unmarshal([]byte(out), &log); err != nil {
		t.Fatalf("SARIF: %v\n%s", err, out)
	}
	if log.Version != "2.1.0" || len(log.Runs) != 1 {
		t.Fatalf("log = %#v", log)
	}
	driver := log.Runs[0].Tool.Driver
	if driver.Name != "agore-skill" || len(driver.Rules) != 10 {
		t.Errorf("driver = %#v", driver)
	}
	results := log.Runs[0].Results
	if len(results) != 1 || results[0].RuleID != "TRIG-001" || results[0].Level != "warning" {
		t.Fatalf("results = %#v", results)
	}
	if !strings.Contains(results[0].Message.Text, "warn-skill") {
		t.Errorf("msg.text missing skill name: %q", results[0].Message.Text)
	}
	uri := results[0].Locations[0].PhysicalLocation.ArtifactLocation.URI
	if uri != "skills/warn-skill/SKILL.md" {
		t.Errorf("uri = %q", uri)
	}
}

func TestLintSARIFExitCodeAndConflict(t *testing.T) {
	env := newTestEnv(t)
	env.mustRun("init", "--yes")
	badDir := filepath.Join(env.dir, "skills", "bad-skill")
	if err := os.MkdirAll(badDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(badDir, "SKILL.md"), []byte("# no frontmatter\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := env.run("lint", "bad-skill", "--sarif")
	if !errors.Is(err, ErrLintFailed) {
		t.Fatalf("error = %v", err)
	}
	var log lint.SarifLog
	if err := json.Unmarshal([]byte(out), &log); err != nil {
		t.Fatalf("SARIF on failing lint: %v\n%s", err, out)
	}
	if _, err := env.run("lint", "bad-skill", "--json", "--sarif"); err == nil || !strings.Contains(err.Error(), "mutually exclusive") {
		t.Fatalf("conflict error = %v", err)
	}

	env.mustRun("create", "warn-skill", "-d", "Use when short.")
	if _, err := env.run("lint", "warn-skill", "--sarif", "--strict"); !errors.Is(err, ErrLintFailed) {
		t.Fatalf("strict SARIF error = %v", err)
	}
}

func TestLintSARIFEmpty(t *testing.T) {
	env := newTestEnv(t)
	env.mustRun("init", "--yes")
	out := env.mustRun("lint", "--sarif")
	var log lint.SarifLog
	if err := json.Unmarshal([]byte(out), &log); err != nil {
		t.Fatalf("SARIF: %v\n%s", err, out)
	}
	if len(log.Runs) != 1 || log.Runs[0].Results == nil || len(log.Runs[0].Results) != 0 {
		t.Errorf("log = %#v", log)
	}
}

func TestLintChangedAndEmpty(t *testing.T) {
	env := newTestEnv(t)
	env.setup()
	env.app.ChangedFiles = func(string, string) ([]string, error) {
		return []string{"skills/demo-skill/references/guide.md"}, nil
	}
	env.mustRun("lint", "--changed", "--strict")
	env.app.ChangedFiles = func(string, string) ([]string, error) { return []string{"README.md"}, nil }
	out := env.mustRun("lint", "--changed")
	if !strings.Contains(out, "No changed skills") {
		t.Errorf("output = %q", out)
	}
	env.app.ChangedFiles = func(string, string) ([]string, error) { return nil, errors.New("git down") }
	if _, err := env.run("lint", "--changed"); err == nil {
		t.Fatal("expected changed error")
	}

	empty := newTestEnv(t)
	empty.mustRun("init", "--yes")
	out = empty.mustRun("lint")
	if !strings.Contains(out, "No skills found") {
		t.Errorf("output = %q", out)
	}
	out = empty.mustRun("lint", "--json")
	if strings.TrimSpace(out) != "[]" {
		t.Errorf("JSON = %q", out)
	}
}

func TestEvalMissingAndFound(t *testing.T) {
	env := newTestEnv(t)
	out := env.mustRun("eval", "--json", "case.yaml")
	if !strings.Contains(out, "agore-eval binary not found in PATH") {
		t.Errorf("output = %q", out)
	}

	var gotPath string
	var gotArgs []string
	env.app.LookPath = func(name string) (string, error) {
		if name != "agore-eval" {
			t.Errorf("LookPath(%q)", name)
		}
		return "/usr/bin/agore-eval", nil
	}
	env.app.RunCommand = func(ctx context.Context, path string, args []string, stdin io.Reader, stdout, stderr io.Writer) error {
		gotPath = path
		gotArgs = append([]string(nil), args...)
		_, _ = io.WriteString(stdout, "eval output")
		return nil
	}
	out = env.mustRun("eval", "--json", "case.yaml")
	if gotPath != "/usr/bin/agore-eval" || strings.Join(gotArgs, ",") != "--json,case.yaml" {
		t.Errorf("path/args = %q %#v", gotPath, gotArgs)
	}
	if !strings.Contains(out, "eval output") {
		t.Errorf("output = %q", out)
	}

	env.app.RunCommand = func(context.Context, string, []string, io.Reader, io.Writer, io.Writer) error {
		return errors.New("eval boom")
	}
	if _, err := env.run("eval"); err == nil || !strings.Contains(err.Error(), "agore-eval failed") {
		t.Fatalf("error = %v", err)
	}
}

func TestReleaseSnapshot(t *testing.T) {
	env := newTestEnv(t)
	env.setup()
	skillPath := filepath.Join(env.dir, "skills", "demo-skill", "SKILL.md")
	before, err := os.ReadFile(skillPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(env.dir, "dist"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(env.dir, "dist", "old.txt"), []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := env.mustRun("release", "--skill", "demo-skill", "--snapshot", "--clean")
	if !strings.Contains(out, "Bundled demo-skill v0.0.0-snapshot") {
		t.Errorf("output = %q", out)
	}
	if _, err := os.Stat(filepath.Join(env.dir, "dist", "old.txt")); !os.IsNotExist(err) {
		t.Error("--clean did not remove old dist contents")
	}
	for _, name := range []string{
		"demo-skill_v0.0.0-snapshot.zip",
		"demo-skill_v0.0.0-snapshot.tar.gz",
		"demo-skill_v0.0.0-snapshot_checksums.txt",
		"demo-skill_v0.0.0-snapshot_CHANGELOG.md",
	} {
		if _, err := os.Stat(filepath.Join(env.dir, "dist", name)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	after, err := os.ReadFile(skillPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Error("SKILL.md changed during release")
	}
}

func TestReleaseSnapshotSingleSkillWithoutFlag(t *testing.T) {
	env := newTestEnv(t)
	env.setup()
	env.mustRun("release", "--snapshot")

	env.mustRun("create", "second-skill", "-d", testDescription)
	if _, err := env.run("release", "--snapshot"); err == nil || !strings.Contains(err.Error(), "requires --skill") {
		t.Fatalf("error = %v", err)
	}
	if _, err := env.run("release", "--snapshot", "--skill", "missing"); err == nil {
		t.Fatal("expected missing skill error")
	}
}

func TestReleaseErrors(t *testing.T) {
	env := newTestEnv(t)
	if _, err := env.run("release", "--snapshot"); err == nil || !strings.Contains(err.Error(), "agore.yaml not found") {
		t.Fatalf("error = %v", err)
	}

	env.mustRun("init", "--yes")
	if _, err := env.run("release", "--snapshot"); err == nil || !strings.Contains(err.Error(), "no skills") {
		t.Fatalf("error = %v", err)
	}

	env.mustRun("create", "demo-skill", "-d", testDescription)
	brokenDir := filepath.Join(env.dir, "skills", "broken-skill")
	if err := os.MkdirAll(brokenDir, 0o755); err != nil {
		t.Fatal(err)
	}
	content := "---\nname: broken-skill\ndescription: " + testDescription + "\n---\n\n[missing](references/missing.md)\n"
	if err := os.WriteFile(filepath.Join(brokenDir, "SKILL.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := env.run("release", "--snapshot", "--skill", "broken-skill"); err == nil || !strings.Contains(err.Error(), "lint gate failed") {
		t.Fatalf("error = %v", err)
	}
}

func TestReleaseTaggedWithFakePublisher(t *testing.T) {
	env := newTestEnv(t)
	env.setup()
	env.app.DescribeTag = func(root string) (string, error) { return "demo-skill/v1.2.0", nil }
	env.app.WorkingTreeClean = func(root string) (bool, error) { return true, nil }
	var requests []release.GitHubRequest
	env.app.PublishGitHub = func(ctx context.Context, req release.GitHubRequest) error {
		requests = append(requests, req)
		return nil
	}
	out := env.mustRun("release")
	if !strings.Contains(out, "v1.2.0") {
		t.Errorf("output = %q", out)
	}
	if len(requests) != 1 {
		t.Fatalf("publish requests = %#v", requests)
	}
	req := requests[0]
	if req.Tag != "demo-skill/v1.2.0" || req.Title != "demo-skill v1.2.0" || req.Repository == "" {
		t.Errorf("request = %#v", req)
	}
	if len(req.Files) != 4 || !strings.HasSuffix(req.Files[0], ".zip") {
		t.Errorf("files = %#v", req.Files)
	}
}

func TestReleaseUsesGitHubRefTag(t *testing.T) {
	env := newTestEnv(t)
	env.setup()
	env.app.Getenv = func(name string) string {
		switch name {
		case "GITHUB_REF_TYPE":
			return "tag"
		case "GITHUB_REF_NAME":
			return "demo-skill/v9.9.9"
		default:
			return ""
		}
	}
	env.app.WorkingTreeClean = func(string) (bool, error) { return true, nil }
	var requests []release.GitHubRequest
	env.app.PublishGitHub = func(_ context.Context, req release.GitHubRequest) error {
		requests = append(requests, req)
		return nil
	}
	out := env.mustRun("release")
	if !strings.Contains(out, "v9.9.9") {
		t.Errorf("output = %q", out)
	}
	if len(requests) != 1 || requests[0].Tag != "demo-skill/v9.9.9" {
		t.Errorf("requests = %#v", requests)
	}
}

func TestReleaseFindsSkillTagAtHead(t *testing.T) {
	env := newTestEnv(t)
	env.setup()
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", env.dir}, args...)...)
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	runGit("init", "-b", "main")
	runGit("add", ".")
	runGit("commit", "-m", "initial")
	runGit("tag", "v1.0.0")
	runGit("tag", "demo-skill/v2.0.0")

	var requests []release.GitHubRequest
	env.app.PublishGitHub = func(_ context.Context, req release.GitHubRequest) error {
		requests = append(requests, req)
		return nil
	}
	out := env.mustRun("release", "--skill", "demo-skill")
	if !strings.Contains(out, "v2.0.0") {
		t.Errorf("output = %q", out)
	}
	if len(requests) != 1 || requests[0].Tag != "demo-skill/v2.0.0" {
		t.Errorf("requests = %#v", requests)
	}
}

func TestGitDescribeTagPrefersSortedSemver(t *testing.T) {
	root := t.TempDir()
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	runGit("init", "-b", "main")
	if err := os.WriteFile(filepath.Join(root, "file.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit("add", ".")
	runGit("commit", "-m", "initial")
	runGit("tag", "not-semver")
	runGit("tag", "v9.0.0")
	runGit("tag", "demo-skill/v1.0.0")
	tag, err := gitDescribeTag(root)
	if err != nil || tag != "demo-skill/v1.0.0" {
		t.Fatalf("describeTag = %q, %v", tag, err)
	}
}

func TestReleaseTaggedErrors(t *testing.T) {
	env := newTestEnv(t)
	env.setup()
	env.app.DescribeTag = func(string) (string, error) { return "", errors.New("no tags") }
	if _, err := env.run("release"); err == nil {
		t.Fatal("expected describe tag error")
	}

	env.app.DescribeTag = func(string) (string, error) { return "demo-skill/v1.0.0", nil }
	env.app.WorkingTreeClean = func(string) (bool, error) { return false, errors.New("dirty?") }
	if _, err := env.run("release"); err == nil {
		t.Fatal("expected status error")
	}
	env.app.WorkingTreeClean = func(string) (bool, error) { return false, nil }
	if _, err := env.run("release"); err == nil || !strings.Contains(err.Error(), "not clean") {
		t.Fatalf("error = %v", err)
	}

	env.app.WorkingTreeClean = func(string) (bool, error) { return true, nil }
	env.app.PublishGitHub = func(context.Context, release.GitHubRequest) error { return nil }
	if _, err := env.run("release", "--tag", "other/v1.0.0"); err == nil {
		t.Fatal("expected unknown tag skill error")
	}
	if _, err := env.run("release", "--tag", "not-a-tag"); err == nil {
		t.Fatal("expected malformed tag error")
	}
	env.mustRun("create", "second-skill", "-d", testDescription)
	if _, err := env.run("release", "--tag", "v2.0.0"); err == nil {
		t.Fatal("expected ambiguous plain tag error")
	}
}

func TestReleasePlainTagAndBundleOnly(t *testing.T) {
	env := newTestEnv(t)
	env.setup()
	env.app.WorkingTreeClean = func(string) (bool, error) { return true, nil }
	env.app.PublishGitHub = func(context.Context, release.GitHubRequest) error {
		t.Error("publisher must not run when only bundle is configured")
		return nil
	}
	cfg, err := config.Load(filepath.Join(env.dir, "agore.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	cfg.Skill.Release.Publishers = []config.PublisherConfig{{Type: config.PublisherBundle}}
	if err := config.Save(filepath.Join(env.dir, "agore.yaml"), cfg); err != nil {
		t.Fatal(err)
	}
	env.mustRun("release", "--tag", "v2.0.0")
	if _, err := os.Stat(filepath.Join(env.dir, "dist", "demo-skill_v2.0.0.zip")); err != nil {
		t.Fatal(err)
	}
}

func TestReleasePublisherError(t *testing.T) {
	env := newTestEnv(t)
	env.setup()
	env.app.DescribeTag = func(string) (string, error) { return "demo-skill/v1.0.0", nil }
	env.app.WorkingTreeClean = func(string) (bool, error) { return true, nil }
	env.app.PublishGitHub = func(context.Context, release.GitHubRequest) error {
		return errors.New("publish failed")
	}
	if _, err := env.run("release"); err == nil || !strings.Contains(err.Error(), "publish failed") {
		t.Fatalf("error = %v", err)
	}
}

func (e *testEnv) setPublishers(t *testing.T, publishers ...config.PublisherConfig) {
	t.Helper()
	path := filepath.Join(e.dir, "agore.yaml")
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Skill.Release.Publishers = publishers
	if err := config.Save(path, cfg); err != nil {
		t.Fatal(err)
	}
}

func TestReleaseClawhubPublisher(t *testing.T) {
	env := newTestEnv(t)
	env.setup()
	env.app.WorkingTreeClean = func(string) (bool, error) { return true, nil }
	env.setPublishers(t,
		config.PublisherConfig{Type: config.PublisherBundle},
		config.PublisherConfig{Type: config.PublisherClawhub, Slug: "acme-skill"},
	)
	env.app.PublishGitHub = func(context.Context, release.GitHubRequest) error {
		t.Error("github publisher must not run when it is not configured")
		return nil
	}
	var requests []release.ClawhubRequest
	env.app.PublishClawhub = func(_ context.Context, req release.ClawhubRequest) error {
		requests = append(requests, req)
		return nil
	}
	out := env.mustRun("release", "--tag", "v2.0.0")
	if !strings.Contains(out, "Published demo-skill v2.0.0 to ClawHub") {
		t.Errorf("output = %q", out)
	}
	if len(requests) != 1 {
		t.Fatalf("clawhub requests = %#v", requests)
	}
	req := requests[0]
	if req.Version != "v2.0.0" || req.Slug != "acme-skill" {
		t.Errorf("request = %#v", req)
	}
	if !strings.HasSuffix(req.ZipPath, "demo-skill_v2.0.0.zip") {
		t.Errorf("zip path = %q", req.ZipPath)
	}
	if !strings.HasSuffix(req.ChangelogPath, "demo-skill_v2.0.0_CHANGELOG.md") {
		t.Errorf("changelog path = %q", req.ChangelogPath)
	}
	if _, err := os.Stat(req.ZipPath); err != nil {
		t.Errorf("zip artifact missing: %v", err)
	}
}

func TestReleaseClawhubRunsAlongsideGitHub(t *testing.T) {
	env := newTestEnv(t)
	env.setup()
	env.app.DescribeTag = func(string) (string, error) { return "demo-skill/v1.2.0", nil }
	env.app.WorkingTreeClean = func(string) (bool, error) { return true, nil }
	env.setPublishers(t,
		config.PublisherConfig{Type: config.PublisherGitHub},
		config.PublisherConfig{Type: config.PublisherClawhub},
	)
	githubCalled := false
	env.app.PublishGitHub = func(context.Context, release.GitHubRequest) error {
		githubCalled = true
		return nil
	}
	clawhubCalled := false
	env.app.PublishClawhub = func(_ context.Context, req release.ClawhubRequest) error {
		clawhubCalled = true
		if req.Slug != "" {
			t.Errorf("slug should default to empty: %#v", req)
		}
		return nil
	}
	env.mustRun("release")
	if !githubCalled || !clawhubCalled {
		t.Errorf("github = %v, clawhub = %v", githubCalled, clawhubCalled)
	}
}

func TestReleaseClawhubDisabledByDefault(t *testing.T) {
	env := newTestEnv(t)
	env.setup()
	env.app.DescribeTag = func(string) (string, error) { return "demo-skill/v1.2.0", nil }
	env.app.WorkingTreeClean = func(string) (bool, error) { return true, nil }
	env.app.PublishGitHub = func(context.Context, release.GitHubRequest) error { return nil }
	env.app.PublishClawhub = func(context.Context, release.ClawhubRequest) error {
		t.Error("clawhub publisher must not run by default")
		return nil
	}
	env.mustRun("release")
}

func TestReleaseClawhubSkippedOnSnapshot(t *testing.T) {
	env := newTestEnv(t)
	env.setup()
	env.setPublishers(t,
		config.PublisherConfig{Type: config.PublisherBundle},
		config.PublisherConfig{Type: config.PublisherClawhub},
	)
	env.app.PublishClawhub = func(context.Context, release.ClawhubRequest) error {
		t.Error("clawhub publisher must not run in snapshot mode")
		return nil
	}
	env.mustRun("release", "--snapshot", "--skill", "demo-skill")
}

func TestReleaseClawhubPublisherError(t *testing.T) {
	env := newTestEnv(t)
	env.setup()
	env.app.WorkingTreeClean = func(string) (bool, error) { return true, nil }
	env.setPublishers(t, config.PublisherConfig{Type: config.PublisherClawhub})
	env.app.PublishClawhub = func(context.Context, release.ClawhubRequest) error {
		return errors.New("clawhub publish failed")
	}
	if _, err := env.run("release", "--tag", "v1.0.0"); err == nil || !strings.Contains(err.Error(), "clawhub publish failed") {
		t.Fatalf("error = %v", err)
	}
}

func TestRootHelpAndErrors(t *testing.T) {
	env := newTestEnv(t)
	out := env.mustRun()
	if !strings.Contains(out, "agore-skill") || !strings.Contains(out, "release") {
		t.Errorf("help = %q", out)
	}
	if _, err := env.run("nope"); err == nil {
		t.Fatal("expected unknown command error")
	}
	out = env.mustRun("--help")
	if !strings.Contains(out, "init") {
		t.Errorf("help = %q", out)
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func TestAppDefaultsAndFallbacks(t *testing.T) {
	app := NewApp()
	if app.Out == nil || app.Err == nil || app.In == nil || app.Getenv == nil || app.LookPath == nil || app.RunCommand == nil {
		t.Fatalf("defaults = %#v", app)
	}
	app.WorkDir = t.TempDir()
	var out bytes.Buffer
	shell, shellArgs := testShellCommand("default-run")
	if err := app.RunCommand(context.Background(), shell, shellArgs, strings.NewReader(""), &out, io.Discard); err != nil {
		t.Fatalf("RunCommand: %v", err)
	}
	if strings.TrimSpace(out.String()) != "default-run" {
		t.Errorf("output = %q", out.String())
	}
	if app.getenv("PATH") == "" {
		t.Error("getenv PATH is empty")
	}
	if _, err := app.lookPath(shell); err != nil {
		t.Errorf("lookPath(%s): %v", shell, err)
	}
	if app.out() == nil || app.errOut() == nil {
		t.Error("out/errOut returned nil")
	}
	app.debug("hidden")
	app.Verbose = true
	app.Err = &out
	app.debug("visible debug")

	if _, err := app.changedFiles(app.WorkDir, "main"); err == nil {
		t.Error("changedFiles outside a repo should error")
	}
	if _, err := app.describeTag(app.WorkDir); err == nil {
		t.Error("describeTag outside a repo should error")
	}
	if _, err := app.workingTreeClean(app.WorkDir); err == nil {
		t.Error("workingTreeClean outside a repo should error")
	}
	if _, err := app.remoteURL(app.WorkDir); err == nil {
		t.Error("remoteURL outside a repo should error")
	}

	empty := &App{}
	if empty.out() != io.Discard {
		t.Error("out fallback is not io.Discard")
	}
	if empty.errOut() != io.Discard {
		t.Error("errOut fallback is not io.Discard")
	}
	if empty.getenv("PATH") == "" {
		t.Error("getenv fallback is empty")
	}
	if _, err := empty.lookPath(shell); err != nil {
		t.Errorf("lookPath fallback: %v", err)
	}
}

func TestWorkdirAndConfigPathFallbacks(t *testing.T) {
	app := &App{Out: io.Discard, Err: io.Discard}
	dir, err := app.workdir()
	if err != nil || dir == "" {
		t.Fatalf("workdir = %q, %v", dir, err)
	}
	app.WorkDir = t.TempDir()
	plain := &cobra.Command{Use: "plain"}
	path, err := app.configPath(plain)
	if err != nil || !strings.HasSuffix(path, "agore.yaml") {
		t.Fatalf("configPath = %q, %v", path, err)
	}
	absolute := filepath.Join(t.TempDir(), "abs.yaml")
	cmd := NewRootCmdWithApp(app)
	if err := cmd.PersistentFlags().Set("config", absolute); err != nil {
		t.Fatal(err)
	}
	path, err = app.configPath(cmd)
	if err != nil || path != absolute {
		t.Fatalf("absolute configPath = %q, %v", path, err)
	}
}

func TestGitHelpers(t *testing.T) {
	root := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-b", "main")
	if err := os.WriteFile(filepath.Join(root, "file.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	run("add", ".")
	run("commit", "-m", "init")
	if _, err := gitDescribeTag(root); err == nil {
		t.Fatal("expected no-tag error")
	}
	run("tag", "demo-skill/v1.0.0")
	tag, err := gitDescribeTag(root)
	if err != nil || tag != "demo-skill/v1.0.0" {
		t.Fatalf("describeTag = %q, %v", tag, err)
	}
	clean, err := gitWorkingTreeClean(root)
	if err != nil || !clean {
		t.Fatalf("clean = %v, %v", clean, err)
	}
	if err := os.WriteFile(filepath.Join(root, "file.txt"), []byte("changed"), 0o644); err != nil {
		t.Fatal(err)
	}
	clean, err = gitWorkingTreeClean(root)
	if err != nil || clean {
		t.Fatalf("dirty clean = %v, %v", clean, err)
	}
	run("remote", "add", "origin", "https://github.com/owner/repo.git")
	remote, err := gitRemoteURL(root)
	if err != nil || remote != "https://github.com/owner/repo.git" {
		t.Fatalf("remote = %q, %v", remote, err)
	}
}

func TestNewRootCmdFactory(t *testing.T) {
	cmd := NewRootCmd()
	if cmd == nil || cmd.Use != "agore-skill" {
		t.Fatalf("cmd = %#v", cmd)
	}
	for _, name := range []string{"init", "create", "inspect", "lint", "eval", "release"} {
		found := false
		for _, child := range cmd.Commands() {
			if child.Name() == name {
				found = true
			}
		}
		if !found {
			t.Errorf("missing subcommand %q", name)
		}
	}
}

func TestEvalDefaultRunCommand(t *testing.T) {
	env := newTestEnv(t)
	shell, args := testShellCommand("passthrough")
	env.app.LookPath = func(string) (string, error) { return shell, nil }
	env.app.RunCommand = nil
	out := env.mustRun(append([]string{"eval"}, args...)...)
	if !strings.Contains(out, "passthrough") {
		t.Errorf("output = %q", out)
	}
}

func TestReleasePrintWriteError(t *testing.T) {
	env := newTestEnv(t)
	env.setup()
	env.app.Out = failingWriter{}
	if _, err := env.run("release", "--snapshot", "--skill", "demo-skill"); err == nil {
		t.Fatal("expected write error")
	}
}

func TestInspectAnalyzeTargetError(t *testing.T) {
	root := t.TempDir()
	target := workspaceTarget("missing-skill", filepath.Join(root, "missing-skill"), "missing-skill")
	if _, _, err := analyzeTarget(root, target); err == nil {
		t.Fatal("expected load error")
	}
}

func TestLintTargetLoadFailure(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "broken-skill")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	target := workspaceTarget("broken-skill", dir, "broken-skill")
	diagnostics := lintTarget(root, target, config.Default().Skill.Lint)
	if !containsRule(diagnostics, "SPEC-001") {
		t.Fatalf("diagnostics = %#v", diagnostics)
	}
}

func TestLintMissingTargetError(t *testing.T) {
	env := newTestEnv(t)
	env.setup()
	if _, err := env.run("lint", "missing-skill"); err == nil {
		t.Fatal("expected missing target error")
	}
}

func TestCreateTargetStatError(t *testing.T) {
	env := newTestEnv(t)
	env.mustRun("init", "--yes")
	blocker := filepath.Join(env.dir, "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := env.run("create", "demo-skill", "-d", testDescription, "--dir", filepath.Join("blocker", "child")); err == nil {
		t.Fatal("expected target path error")
	}
}

func TestReleaseCorruptConfig(t *testing.T) {
	env := newTestEnv(t)
	env.mustRun("init", "--yes")
	if err := os.WriteFile(filepath.Join(env.dir, "agore.yaml"), []byte("skill: ["), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := env.run("release", "--snapshot"); err == nil {
		t.Fatal("expected config parse error")
	}
}

func workspaceTarget(name, dir, rel string) workspace.Target {
	return workspace.Target{Name: name, Dir: dir, RelPath: rel}
}

func TestPromptFormsWithoutTTY(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("huh reads the Windows console directly; there is no no-TTY error to assert")
	}
	if _, err := promptInitHuh(InitDefaults{Name: "x", Base: "main"}); err == nil {
		t.Log("promptInitHuh unexpectedly succeeded without a TTY")
	}
	if _, err := promptCreateHuh(CreateDefaults{Name: "demo-skill"}); err == nil {
		t.Log("promptCreateHuh unexpectedly succeeded without a TTY")
	}
}

func TestEmptyAppFallbackMethods(t *testing.T) {
	app := &App{}
	root := t.TempDir()
	if _, err := app.changedFiles(root, "main"); err == nil {
		t.Error("expected changedFiles error")
	}
	if _, err := app.describeTag(root); err == nil {
		t.Error("expected describeTag error")
	}
	if _, err := app.workingTreeClean(root); err == nil {
		t.Error("expected workingTreeClean error")
	}
	if _, err := app.remoteURL(root); err == nil {
		t.Error("expected remoteURL error")
	}
}

func TestAsExitError(t *testing.T) {
	var target *exec.ExitError
	if asExitError(errors.New("plain"), &target) {
		t.Error("plain error matched")
	}
	wrapped := fmt.Errorf("wrapped: %w", &exec.ExitError{})
	if !asExitError(wrapped, &target) || target == nil {
		t.Error("wrapped exit error not matched")
	}
}

func TestConfigPathEmptyFlag(t *testing.T) {
	app := &App{WorkDir: t.TempDir()}
	cmd := NewRootCmdWithApp(app)
	if err := cmd.PersistentFlags().Set("config", ""); err != nil {
		t.Fatal(err)
	}
	path, err := app.configPath(cmd)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(path, "agore.yaml") {
		t.Errorf("path = %q", path)
	}
}

func TestCorruptConfigErrors(t *testing.T) {
	env := newTestEnv(t)
	env.mustRun("init", "--yes")
	if err := os.WriteFile(filepath.Join(env.dir, "agore.yaml"), []byte("skill: ["), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := env.run("inspect"); err == nil {
		t.Error("expected inspect config error")
	}
	if _, err := env.run("lint"); err == nil {
		t.Error("expected lint config error")
	}
	if _, err := env.run("create", "demo-skill", "-d", testDescription); err == nil {
		t.Error("expected create config error")
	}
}

func TestOutputWriteErrors(t *testing.T) {
	env := newTestEnv(t)
	env.setup()
	env.mustRun("create", "warn-skill", "-d", "Use when short.")
	env.app.Out = failingWriter{}
	if _, err := env.run("inspect"); err == nil {
		t.Error("expected inspect render write error")
	}
	if _, err := env.run("inspect", "--json"); err == nil {
		t.Error("expected inspect JSON write error")
	}

	if _, err := env.run("lint", "warn-skill"); err == nil {
		t.Error("expected lint render write error")
	}
	if _, err := env.run("lint", "warn-skill", "--json"); err == nil {
		t.Error("expected lint JSON write error")
	}
}

func TestCreateOutputWriteError(t *testing.T) {
	env := newTestEnv(t)
	env.mustRun("init", "--yes")
	env.app.Out = failingWriter{}
	if _, err := env.run("create", "demo-skill", "-d", testDescription); err == nil {
		t.Error("expected create write error")
	}
}
