package cli

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/agore-dev/agore-skill/internal/config"
	"github.com/agore-dev/agore-skill/internal/release"
	"github.com/agore-dev/agore-skill/internal/workspace"
)

func TestInitPreservesSiblingDomainAndValidatesBranch(t *testing.T) {
	env := newTestEnv(t)
	env.mustRun("init", "--yes")
	path := filepath.Join(env.dir, "agore.yaml")
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := config.Save(path, cfg); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	if err := os.WriteFile(path, append(raw, []byte("\neval:\n  runner: agore-eval\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	env.mustRun("init", "--yes", "--force")
	merged, _ := os.ReadFile(path)
	if !strings.Contains(string(merged), "eval:") || !strings.Contains(string(merged), "agore-eval") {
		t.Fatalf("sibling domain lost:\n%s", merged)
	}
	env.app.IsTTY = true
	env.app.PromptInit = func(InitDefaults) (InitValues, error) {
		return InitValues{Name: "demo", Base: "-bad branch"}, nil
	}
	if _, err := env.run("init", "--force"); err == nil || !strings.Contains(err.Error(), "workspace.base") {
		t.Fatalf("invalid branch error = %v", err)
	}
	env.app.PromptInit = func(InitDefaults) (InitValues, error) {
		return InitValues{Name: "demo", Repository: "https://user:token@github.com/owner/repo.git", Base: "main"}, nil
	}
	env.mustRun("init", "--force")
	cfg, _ = config.Load(path)
	if strings.Contains(cfg.Project.Repository, "token") || cfg.Project.Repository != "https://github.com/owner/repo.git" {
		t.Errorf("repository credentials not stripped: %q", cfg.Project.Repository)
	}
}

func TestInspectFormatVerboseAndPerSkillBudget(t *testing.T) {
	env := newTestEnv(t)
	env.setup()
	if _, err := env.run("inspect", "--format", "xml"); err == nil || !strings.Contains(err.Error(), "invalid --format") {
		t.Fatalf("format error = %v", err)
	}
	out := env.mustRun("inspect", "--verbose")
	if !strings.Contains(out, "debug: loading config") || !strings.Contains(out, "debug: inspecting") {
		t.Errorf("verbose output missing debug lines: %q", out)
	}
	cfg, _ := config.Load(filepath.Join(env.dir, "agore.yaml"))
	descMax := 777
	cfg.Skill.Lint.Overrides = map[string]config.LintOverride{
		"demo-skill": {Budgets: config.BudgetOverride{DescriptionMaxTokens: &descMax}},
	}
	if err := config.Save(filepath.Join(env.dir, "agore.yaml"), cfg); err != nil {
		t.Fatal(err)
	}
	out = env.mustRun("inspect", "demo-skill")
	if !strings.Contains(out, "/ 777 tokens") {
		t.Errorf("per-skill budget not rendered:\n%s", out)
	}
}

func TestLintStrictFalseOverridesConfigAndVerbose(t *testing.T) {
	env := newTestEnv(t)
	env.setup()
	env.mustRun("create", "warn-skill", "-d", "Use when short.")
	cfg, _ := config.Load(filepath.Join(env.dir, "agore.yaml"))
	cfg.Skill.Lint.Strict = true
	if err := config.Save(filepath.Join(env.dir, "agore.yaml"), cfg); err != nil {
		t.Fatal(err)
	}
	if _, err := env.run("lint", "warn-skill"); !errors.Is(err, ErrLintFailed) {
		t.Fatalf("config strict should fail: %v", err)
	}
	out, err := env.run("lint", "warn-skill", "--strict=false", "--verbose")
	if err != nil {
		t.Fatalf("strict=false should override config: %v\n%s", err, out)
	}
	if !strings.Contains(out, "TRIG-001") || !strings.Contains(out, "debug:") {
		t.Errorf("output missing diagnostics/debug: %q", out)
	}
	if _, err := env.run("lint", "--format", "yaml"); err == nil || !strings.Contains(err.Error(), "invalid --format") {
		t.Fatalf("format error = %v", err)
	}
}

func TestLintJSONFieldsLowercaseSeverity(t *testing.T) {
	env := newTestEnv(t)
	env.setup()
	env.mustRun("create", "warn-skill", "-d", "Use when short.")
	out, err := env.run("lint", "warn-skill", "--format", "json")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"skill_name"`, `"skill_dir"`, `"severity": "warning"`} {
		if !strings.Contains(out, want) {
			t.Errorf("JSON missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, `"severity": "Warning"`) {
		t.Errorf("severity not lowercase:\n%s", out)
	}
}

func TestReleaseFlagsAndPublisherOrder(t *testing.T) {
	env := newTestEnv(t)
	env.setup()
	if _, err := env.run("release", "--snapshot", "--tag", "demo-skill/v1.0.0"); err == nil {
		t.Fatal("tag/snapshot conflict accepted")
	}
	if _, err := env.run("release", "--tag", "demo-skill/v1.0.0", "--skill", "demo-skill"); err == nil || !strings.Contains(err.Error(), "cannot be combined") {
		t.Fatalf("tag/skill conflict = %v", err)
	}
	cfg, _ := config.Load(filepath.Join(env.dir, "agore.yaml"))
	cfg.Skill.Release.Publishers = []config.PublisherConfig{
		{Type: config.PublisherClawhub, Slug: "demo-skill", Owner: "agore-dev"},
		{Type: config.PublisherGitHub},
	}
	if err := config.Save(filepath.Join(env.dir, "agore.yaml"), cfg); err != nil {
		t.Fatal(err)
	}
	env.git.describe = func(string) (string, error) { return "demo-skill/v1.0.0", nil }
	var order []string
	env.app.PublishGitHub = func(context.Context, release.GitHubRequest) error {
		order = append(order, "github")
		return nil
	}
	env.app.PublishClawhub = func(_ context.Context, req release.ClawhubRequest) error {
		order = append(order, "clawhub")
		if len(req.Files) == 0 {
			t.Error("clawhub did not reuse bundle file list")
		}
		if req.Owner != "agore-dev" {
			t.Errorf("clawhub owner = %q", req.Owner)
		}
		return nil
	}
	out := env.mustRun("release", "--verbose")
	if len(order) != 2 || order[0] != "clawhub" || order[1] != "github" {
		t.Fatalf("publisher order = %#v", order)
	}
	if !strings.Contains(out, "Published demo-skill v1.0.0 to ClawHub") || !strings.Contains(out, "debug:") || !strings.Contains(out, "owner agore-dev") {
		t.Errorf("output = %q", out)
	}
}

func TestDefaultGitDelegationAndDisplayHelpers(t *testing.T) {
	root := t.TempDir()
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=T", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=T", "GIT_COMMITTER_EMAIL=t@example.com")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	runGit("init", "-b", "main")
	if err := os.WriteFile(filepath.Join(root, "SKILL.md"), []byte("---\nname: demo-skill\ndescription: Use when testing default git delegation.\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit("add", ".")
	runGit("commit", "-m", "initial")
	runGit("tag", "v1.0.0")
	runGit("tag", "demo-skill/v1.0.0")
	runGit("remote", "add", "origin", "https://user:secret@github.com/owner/repo.git")
	g := defaultGit{}
	if files, err := g.ChangedFiles(root, "main"); err != nil || len(files) != 0 {
		t.Errorf("changed = %#v, %v", files, err)
	}
	if tag, err := g.DescribeTag(root); err != nil || tag == "" {
		t.Errorf("describe = %q, %v", tag, err)
	}
	if clean, err := g.WorkingTreeClean(root); err != nil || !clean {
		t.Errorf("clean = %v, %v", clean, err)
	}
	if remote, err := g.RemoteURL(root); err != nil || strings.Contains(remote, "secret") {
		t.Errorf("remote = %q, %v", remote, err)
	}
	if tag, err := g.SkillTagPointsAt(root, "demo-skill"); err != nil || tag != "demo-skill/v1.0.0" {
		t.Errorf("skill tag = %q, %v", tag, err)
	}
	if tag := g.LatestTag(root, "demo-skill", true); tag == "" {
		t.Error("latest tag empty")
	}
	_ = g.PreviousTag(root, "demo-skill", ".", "demo-skill/v1.0.0")
	if _, err := g.ChangelogCommits(root, ".", "", ""); err != nil {
		t.Errorf("commits = %v", err)
	}
	if ok, err := g.TagMatchesHEAD(root, "v1.0.0"); err != nil || !ok {
		t.Errorf("tag match = %v, %v", ok, err)
	}
	if ok, err := g.TagMatchesHEAD(root, "missing"); err == nil || ok {
		t.Errorf("missing tag = %v, %v", ok, err)
	}
	if displaySkill(workspace.Target{Name: "root", RelPath: "."}) != "root" || displaySkill(workspace.Target{Name: "x", RelPath: "skills/x"}) != "skills/x" {
		t.Error("displaySkill mismatch")
	}
}

func TestNewAppDefaultsAndWorkdir(t *testing.T) {
	app := NewApp()
	if app.Version == "" || app.UI == nil || app.LookupEnv == nil || app.Git == nil {
		t.Fatalf("NewApp defaults = %#v", app)
	}
	if _, err := app.workdir(); err != nil {
		t.Errorf("workdir fallback: %v", err)
	}
	if err := app.PublishGitHub(context.Background(), release.GitHubRequest{}); err == nil {
		t.Error("empty github request accepted")
	}
	if err := app.PublishClawhub(context.Background(), release.ClawhubRequest{}); err == nil {
		t.Error("empty clawhub request accepted")
	}
	if app.PromptInit == nil || app.PromptCreate == nil {
		t.Error("prompt callbacks missing")
	}
}
