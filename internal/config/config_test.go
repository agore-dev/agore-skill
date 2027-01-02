package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestDefault(t *testing.T) {
	cfg := Default()
	if cfg.Version != 1 || cfg.Workspace.Base != "main" {
		t.Fatalf("defaults = %#v", cfg)
	}
	if !reflect.DeepEqual(cfg.Skill.Paths, []string{".", "skills/*"}) {
		t.Errorf("paths = %#v", cfg.Skill.Paths)
	}
	if !reflect.DeepEqual(cfg.Skill.Exclude, []string{"evals/**", "tests/**", "**/*_test.*"}) {
		t.Errorf("exclude = %#v", cfg.Skill.Exclude)
	}
	if cfg.Skill.Lint.Strict || cfg.Skill.Lint.Ignore == nil || len(cfg.Skill.Lint.Ignore) != 0 {
		t.Errorf("lint = %#v", cfg.Skill.Lint)
	}
	b := cfg.Skill.Lint.Budgets
	if b.DescriptionMaxTokens != 120 || b.BodyMaxTokens != 2500 || b.BodyMaxLines != 300 {
		t.Errorf("budgets = %#v", b)
	}
	want := []PublisherConfig{{Type: PublisherGitHub}}
	if !reflect.DeepEqual(cfg.Skill.Release.Publishers, want) {
		t.Errorf("publishers = %#v", cfg.Skill.Release.Publishers)
	}
}

func TestLoadMissingAndPartial(t *testing.T) {
	cfg, err := Load(filepath.Join(t.TempDir(), "absent.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Workspace.Base != "main" || len(cfg.Skill.Paths) != 2 || len(cfg.Skill.Release.Publishers) != 1 {
		t.Errorf("missing file defaults = %#v", cfg)
	}
	path := filepath.Join(t.TempDir(), "agore.yaml")
	if err := os.WriteFile(path, []byte("project:\n  name: x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err = Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Project.Name != "x" || cfg.Workspace.Base != "main" || len(cfg.Skill.Exclude) != 3 || len(cfg.Skill.Release.Publishers) != 1 {
		t.Errorf("partial defaults not preserved: %#v", cfg)
	}
	if cfg.Skill.Lint.Budgets.BodyMaxLines != 300 {
		t.Errorf("budget default = %#v", cfg.Skill.Lint.Budgets)
	}
}

func TestLoadCustom(t *testing.T) {
	path := filepath.Join(t.TempDir(), "agore.yaml")
	content := `version: 1
project:
  name: my-skills
  repository: https://github.com/agore-dev/my-skills
workspace:
  base: trunk
skill:
  paths: ["."]
  exclude: ["fixtures/**"]
  lint:
    strict: true
    ignore: [TRIG-001]
    budgets:
      description_max_tokens: 50
      body_max_tokens: 100
      body_max_lines: 20
  release:
    publishers:
      - type: clawhub
        slug: acme-skill
eval:
  runner: agore-eval
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Project.Name != "my-skills" || cfg.Workspace.Base != "trunk" || cfg.Project.Repository == "" {
		t.Errorf("cfg = %#v", cfg)
	}
	if !cfg.Skill.Lint.Strict || !reflect.DeepEqual(cfg.Skill.Lint.Ignore, []string{"TRIG-001"}) {
		t.Errorf("lint = %#v", cfg.Skill.Lint)
	}
	if cfg.Skill.Lint.Budgets.DescriptionMaxTokens != 50 || cfg.Skill.Lint.Budgets.BodyMaxTokens != 100 || cfg.Skill.Lint.Budgets.BodyMaxLines != 20 {
		t.Errorf("budgets = %#v", cfg.Skill.Lint.Budgets)
	}
	if !reflect.DeepEqual(cfg.Skill.Exclude, []string{"fixtures/**"}) || !reflect.DeepEqual(cfg.Skill.Paths, []string{"."}) {
		t.Errorf("skill lists = %#v", cfg.Skill)
	}
	p := cfg.Skill.Release.Publishers
	if len(p) != 1 || p[0].Type != PublisherClawhub || p[0].Slug != "acme-skill" {
		t.Errorf("publishers = %#v", p)
	}
}

func TestLoadErrors(t *testing.T) {
	if _, err := Load(t.TempDir()); err == nil || !strings.Contains(err.Error(), "read config") {
		t.Fatalf("directory error = %v", err)
	}
	path := filepath.Join(t.TempDir(), "agore.yaml")
	if err := os.WriteFile(path, []byte("skill: [\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil || !strings.Contains(err.Error(), "parse config") {
		t.Fatalf("parse error = %v", err)
	}
	for _, pub := range []string{"bundle", "nexus"} {
		if err := os.WriteFile(path, []byte("skill:\n  release:\n    publishers:\n      - type: "+pub+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(path); err == nil || !strings.Contains(err.Error(), "unsupported publisher") {
			t.Fatalf("publisher %s error = %v", pub, err)
		}
	}
}

func TestValidateClawhubOwner(t *testing.T) {
	for _, owner := range []string{"agore-dev", "@agore-dev", "  @agore-dev  ", "A1_b-c"} {
		cfg := Default()
		cfg.Skill.Release.Publishers = []PublisherConfig{{Type: PublisherClawhub, Owner: owner}}
		if err := Validate(cfg); err != nil {
			t.Errorf("valid clawhub owner %q rejected: %v", owner, err)
		}
	}
	omitted := Default()
	omitted.Skill.Release.Publishers = []PublisherConfig{{Type: PublisherClawhub}}
	if err := Validate(omitted); err != nil {
		t.Fatalf("clawhub without owner rejected: %v", err)
	}
	github := Default()
	github.Skill.Release.Publishers = []PublisherConfig{{Type: PublisherGitHub, Owner: "agore-dev"}}
	if err := Validate(github); err == nil || !strings.Contains(err.Error(), "owner is only valid for clawhub publisher") {
		t.Fatalf("github owner error = %v", err)
	}
	for _, owner := range []string{"@", "   ", "agore dev", "agore/dev", "..", "agore..dev", "-bad", "bad!", strings.Repeat("a", 65), "agore\x00dev", "@@agore-dev"} {
		cfg := Default()
		cfg.Skill.Release.Publishers = []PublisherConfig{{Type: PublisherClawhub, Owner: owner}}
		if err := Validate(cfg); err == nil || !strings.Contains(err.Error(), "clawhub owner") {
			t.Errorf("invalid clawhub owner %q accepted or wrong error: %v", owner, err)
		}
	}
	path := filepath.Join(t.TempDir(), "agore.yaml")
	if err := os.WriteFile(path, []byte("version: 1\nskill:\n  release:\n    publishers:\n      - type: clawhub\n        slug: acme-skill\n        owner: \"@agore-dev\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Skill.Release.Publishers) != 1 || loaded.Skill.Release.Publishers[0].Owner != "@agore-dev" {
		t.Fatalf("loaded publishers = %#v", loaded.Skill.Release.Publishers)
	}
}

func TestSaveRoundTripAndErrors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "agore.yaml")
	cfg := Default()
	cfg.Project.Name, cfg.Project.Repository, cfg.Skill.Lint.Strict = "demo", "https://github.com/owner/demo", true
	if err := Save(path, cfg); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "# Generated by agore-skill init") {
		t.Errorf("header missing:\n%s", data)
	}
	loaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Project.Name != "demo" || !loaded.Skill.Lint.Strict {
		t.Errorf("round trip = %#v", loaded)
	}
	blocker := filepath.Join(t.TempDir(), "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Save(filepath.Join(blocker, "agore.yaml"), Default()); err == nil {
		t.Fatal("expected save error")
	}
}

func TestExistsAndValidate(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "agore.yaml")
	if Exists(file) || Exists(dir) {
		t.Error("missing/directory reported as existing config")
	}
	if err := os.WriteFile(file, []byte("version: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !Exists(file) {
		t.Error("file reported missing")
	}
	if err := Validate(Default()); err != nil {
		t.Fatal(err)
	}
	cfg := Default()
	cfg.Skill.Release.Publishers = []PublisherConfig{{Type: "ftp"}}
	if err := Validate(cfg); err == nil {
		t.Fatal("expected invalid publisher error")
	}
}

func TestLintOverridesParseAndResolve(t *testing.T) {
	path := filepath.Join(t.TempDir(), "agore.yaml")
	content := `version: 1
skill:
  lint:
    strict: false
    ignore: [TRIG-001]
    budgets:
      description_max_tokens: 120
      body_max_tokens: 2500
      body_max_lines: 300
    overrides:
      diataxis:
        strict: true
        ignore: [CTX-003, TRIG-001]
        budgets:
          description_max_tokens: 140
      skills/other-skill/:
        budgets:
          body_max_lines: 120
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Skill.Lint.Overrides) != 2 {
		t.Fatalf("overrides = %#v", cfg.Skill.Lint.Overrides)
	}
	diataxis := cfg.Skill.Lint.Overrides["diataxis"]
	if diataxis.Strict == nil || !*diataxis.Strict || !reflect.DeepEqual(diataxis.Ignore, []string{"CTX-003", "TRIG-001"}) || diataxis.Budgets.DescriptionMaxTokens == nil || *diataxis.Budgets.DescriptionMaxTokens != 140 {
		t.Fatalf("diataxis override = %#v", diataxis)
	}
	resolved := cfg.Skill.Lint.ForSkill("diataxis", "skills/diataxis")
	if !resolved.Strict || resolved.Budgets.DescriptionMaxTokens != 140 || resolved.Budgets.BodyMaxTokens != 2500 || resolved.Budgets.BodyMaxLines != 300 {
		t.Errorf("resolved diataxis = %#v", resolved)
	}
	if !reflect.DeepEqual(resolved.Ignore, []string{"TRIG-001", "CTX-003"}) {
		t.Errorf("resolved ignore = %#v", resolved.Ignore)
	}
	pathResolved := cfg.Skill.Lint.ForSkill("other-skill", "skills/other-skill")
	if pathResolved.Budgets.BodyMaxLines != 120 || pathResolved.Budgets.DescriptionMaxTokens != 120 || pathResolved.Strict {
		t.Errorf("path resolved = %#v", pathResolved)
	}
	unchanged := cfg.Skill.Lint.ForSkill("demo-skill", "skills/demo-skill")
	if unchanged.Strict || unchanged.Budgets.DescriptionMaxTokens != 120 || !reflect.DeepEqual(unchanged.Ignore, []string{"TRIG-001"}) {
		t.Errorf("fallback resolved = %#v", unchanged)
	}
	withoutOverrides := Default().Skill.Lint
	if got := withoutOverrides.ForSkill("diataxis", "skills/diataxis"); !reflect.DeepEqual(got, withoutOverrides) {
		t.Errorf("no-overrides resolution changed config: %#v", got)
	}
	explicitFalse := false
	base := LintConfig{Ignore: []string{"TRIG-001"}, Budgets: BudgetConfig{DescriptionMaxTokens: 120}, Overrides: map[string]LintOverride{
		"demo-skill": {Strict: &explicitFalse, Ignore: []string{"CTX-003"}},
	}}
	resolved = base.ForSkill("demo-skill", "")
	if resolved.Strict || !reflect.DeepEqual(resolved.Ignore, []string{"TRIG-001", "CTX-003"}) || len(base.Ignore) != 1 {
		t.Errorf("slice isolation / strict false failed: %#v base=%#v", resolved, base)
	}
	roundTripPath := filepath.Join(t.TempDir(), "agore.yaml")
	cfg.Skill.Lint = base
	if err := Save(roundTripPath, cfg); err != nil {
		t.Fatal(err)
	}
	reloaded, err := Load(roundTripPath)
	if err != nil {
		t.Fatal(err)
	}
	if o := reloaded.Skill.Lint.Overrides["demo-skill"]; o.Strict == nil || *o.Strict || !reflect.DeepEqual(o.Ignore, []string{"CTX-003"}) {
		t.Errorf("round-tripped override = %#v", o)
	}
}
