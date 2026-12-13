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
	if cfg.Version != 1 {
		t.Errorf("Version = %d, want 1", cfg.Version)
	}
	if cfg.Workspace.Base != "main" {
		t.Errorf("Base = %q, want main", cfg.Workspace.Base)
	}
	if len(cfg.Skill.Paths) != 2 || cfg.Skill.Paths[0] != "." || cfg.Skill.Paths[1] != "skills/*" {
		t.Errorf("Paths = %#v", cfg.Skill.Paths)
	}
	if cfg.Skill.Lint.Strict {
		t.Error("Strict should default to false")
	}
	if cfg.Skill.Lint.Ignore == nil {
		t.Error("Ignore should be a non-nil empty slice")
	}
	b := cfg.Skill.Lint.Budgets
	if b.DescriptionMaxTokens != 120 || b.BodyMaxTokens != 2500 || b.BodyMaxLines != 300 {
		t.Errorf("Budgets = %#v", b)
	}
	if len(cfg.Skill.Exclude) != 3 {
		t.Errorf("Exclude = %#v", cfg.Skill.Exclude)
	}
	if cfg.Skill.Release.Exclude != nil {
		t.Errorf("legacy release exclude should be empty by default: %#v", cfg.Skill.Release.Exclude)
	}
	if len(cfg.Skill.Release.Publishers) != 2 {
		t.Fatalf("Publishers = %#v", cfg.Skill.Release.Publishers)
	}
	if cfg.Skill.Release.Publishers[0].Type != PublisherBundle || cfg.Skill.Release.Publishers[1].Type != PublisherGitHub {
		t.Errorf("Publishers = %#v", cfg.Skill.Release.Publishers)
	}
}

func TestLoadMissingReturnsDefaults(t *testing.T) {
	cfg, err := Load(filepath.Join(t.TempDir(), "absent.yaml"))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Workspace.Base != "main" || len(cfg.Skill.Paths) != 2 {
		t.Errorf("defaults not applied: %#v", cfg)
	}
}

func TestLoadCustomAndUnknownTopLevel(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "agore.yaml")
	content := `version: 1
project:
  name: my-skills
  repository: https://github.com/agore-dev/my-skills
workspace:
  base: trunk
skill:
  paths:
    - "."
    - "skills/*"
  lint:
    strict: true
    ignore:
      - TRIG-001
    budgets:
      description_max_tokens: 50
      body_max_tokens: 100
      body_max_lines: 20
  release:
    exclude:
      - "fixtures/**"
    publishers:
      - type: bundle
eval:
  runner: agore-eval
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Project.Name != "my-skills" || cfg.Project.Repository != "https://github.com/agore-dev/my-skills" {
		t.Errorf("project = %#v", cfg.Project)
	}
	if cfg.Workspace.Base != "trunk" {
		t.Errorf("Base = %q", cfg.Workspace.Base)
	}
	if !cfg.Skill.Lint.Strict || len(cfg.Skill.Lint.Ignore) != 1 || cfg.Skill.Lint.Ignore[0] != "TRIG-001" {
		t.Errorf("lint = %#v", cfg.Skill.Lint)
	}
	if cfg.Skill.Lint.Budgets.DescriptionMaxTokens != 50 || cfg.Skill.Lint.Budgets.BodyMaxTokens != 100 || cfg.Skill.Lint.Budgets.BodyMaxLines != 20 {
		t.Errorf("budgets = %#v", cfg.Skill.Lint.Budgets)
	}
	if len(cfg.Skill.Exclude) != 1 || cfg.Skill.Exclude[0] != "fixtures/**" {
		t.Errorf("legacy exclude was not promoted: %#v", cfg.Skill.Exclude)
	}
	if effective := cfg.Skill.EffectiveExclude(); len(effective) != 1 || effective[0] != "fixtures/**" {
		t.Errorf("effective exclude = %#v", effective)
	}
	if len(cfg.Skill.Release.Publishers) != 1 || cfg.Skill.Release.Publishers[0].Type != PublisherBundle {
		t.Errorf("publishers = %#v", cfg.Skill.Release.Publishers)
	}
}

func TestLoadFillsPartialConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "agore.yaml")
	if err := os.WriteFile(path, []byte("project:\n  name: x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Version != 1 || cfg.Workspace.Base != "main" {
		t.Errorf("defaults missing: %#v", cfg)
	}
	if cfg.Skill.Lint.Budgets.BodyMaxLines != 300 {
		t.Errorf("budget default missing: %#v", cfg.Skill.Lint.Budgets)
	}
	if len(cfg.Skill.Exclude) != 3 || len(cfg.Skill.Release.Publishers) != 2 {
		t.Errorf("skill defaults missing: %#v", cfg.Skill)
	}
}

func TestLoadErrors(t *testing.T) {
	t.Run("invalid yaml", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "agore.yaml")
		if err := os.WriteFile(path, []byte("skill: [\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(path); err == nil || !strings.Contains(err.Error(), "parse config") {
			t.Fatalf("Load error = %v", err)
		}
	})

	t.Run("invalid publisher", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "agore.yaml")
		content := "skill:\n  release:\n    publishers:\n      - type: nexus\n"
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(path); err == nil || !strings.Contains(err.Error(), "unsupported publisher") {
			t.Fatalf("Load error = %v", err)
		}
	})

	t.Run("clawhub publisher with slug", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "agore.yaml")
		content := "skill:\n  release:\n    publishers:\n      - type: clawhub\n        slug: acme-skill\n"
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		cfg, err := Load(path)
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		publishers := cfg.Skill.Release.Publishers
		if len(publishers) != 1 || publishers[0].Type != PublisherClawhub || publishers[0].Slug != "acme-skill" {
			t.Errorf("publishers = %#v", publishers)
		}
	})

	t.Run("directory path", func(t *testing.T) {
		path := t.TempDir()
		if _, err := Load(path); err == nil {
			t.Fatal("expected read error")
		}
	})
}

func TestSaveRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "agore.yaml")
	cfg := Default()
	cfg.Project.Name = "demo"
	cfg.Project.Repository = "https://github.com/owner/demo"
	cfg.Skill.Lint.Strict = true
	if err := Save(path, cfg); err != nil {
		t.Fatalf("Save: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "# Generated by agore-skill init") {
		t.Errorf("missing header:\n%s", data)
	}
	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if loaded.Project.Name != "demo" || !loaded.Skill.Lint.Strict {
		t.Errorf("round trip mismatch: %#v", loaded)
	}
}

func TestExists(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "agore.yaml")
	if Exists(file) {
		t.Error("missing file reported as existing")
	}
	if err := os.WriteFile(file, []byte("version: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !Exists(file) {
		t.Error("file reported as missing")
	}
	if Exists(dir) {
		t.Error("directory reported as existing config file")
	}
}

func TestValidate(t *testing.T) {
	if err := Validate(Default()); err != nil {
		t.Fatalf("Validate(default) = %v", err)
	}
	cfg := Default()
	cfg.Skill.Release.Publishers = []PublisherConfig{{Type: "bundle"}, {Type: "ftp"}}
	if err := Validate(cfg); err == nil {
		t.Fatal("expected error for unknown publisher")
	}
}

func TestSaveError(t *testing.T) {
	dir := t.TempDir()
	// A regular file where a directory is needed makes MkdirAll fail.
	blocker := filepath.Join(dir, "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := Save(filepath.Join(blocker, "agore.yaml"), Default())
	if err == nil {
		t.Fatal("expected Save error")
	}
}

func TestApplyDefaultsFromZero(t *testing.T) {
	cfg := Config{}
	applyDefaults(&cfg)
	if cfg.Version != 1 || cfg.Workspace.Base != "main" {
		t.Errorf("scalars = %#v", cfg)
	}
	if len(cfg.Skill.Paths) != 2 {
		t.Errorf("paths = %#v", cfg.Skill.Paths)
	}
	if cfg.Skill.Lint.Ignore == nil || len(cfg.Skill.Lint.Ignore) != 0 {
		t.Errorf("ignore = %#v", cfg.Skill.Lint.Ignore)
	}
	b := cfg.Skill.Lint.Budgets
	if b.DescriptionMaxTokens != 120 || b.BodyMaxTokens != 2500 || b.BodyMaxLines != 300 {
		t.Errorf("budgets = %#v", b)
	}
	if len(cfg.Skill.Exclude) != 3 || len(cfg.Skill.Release.Publishers) != 2 {
		t.Errorf("skill = %#v", cfg.Skill)
	}
}

func TestLoadPromotedExclude(t *testing.T) {
	path := filepath.Join(t.TempDir(), "agore.yaml")
	content := `skill:
  exclude:
    - "fixtures/**"
    - "assets/**"
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(cfg.Skill.Exclude) != 2 || cfg.Skill.Exclude[0] != "fixtures/**" || cfg.Skill.Exclude[1] != "assets/**" {
		t.Errorf("Exclude = %#v", cfg.Skill.Exclude)
	}
	if len(cfg.Skill.Release.Exclude) != 0 {
		t.Errorf("legacy exclude = %#v", cfg.Skill.Release.Exclude)
	}
}

func TestEffectiveExcludeMergesAndDeduplicates(t *testing.T) {
	cfg := SkillConfig{
		Exclude: []string{"evals/**", "shared/**"},
		Release: ReleaseConfig{Exclude: []string{"shared/**", "legacy/**"}},
	}
	got := cfg.EffectiveExclude()
	want := []string{"evals/**", "shared/**", "legacy/**"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("EffectiveExclude = %#v, want %#v", got, want)
	}
	if cfg := (SkillConfig{}); len(cfg.EffectiveExclude()) != 0 {
		t.Errorf("empty EffectiveExclude = %#v", cfg.EffectiveExclude())
	}
}
