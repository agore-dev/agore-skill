package config

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestLoadKnownFieldsAndSiblingDomains(t *testing.T) {
	path := filepath.Join(t.TempDir(), "agore.yaml")
	content := `version: 1
project:
  name: demo
skill:
  lint:
    ignore: [TRIG-001]
eval:
  runner: agore-eval
  threshold: 0.9
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Project.Name != "demo" {
		t.Fatalf("cfg = %#v", cfg)
	}
	// init --force style Save preserves the unknown eval sibling.
	cfg.Project.Name = "renamed"
	if err := Save(path, cfg); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if !strings.Contains(string(data), "eval:") || !strings.Contains(string(data), "agore-eval") || !strings.Contains(string(data), "renamed") {
		t.Fatalf("sibling domain lost:\n%s", data)
	}
	// Unknown keys inside owned subtrees are rejected strictly.
	for _, bad := range []string{
		"version: 1\nskill:\n  release:\n    exclude: [x]\n",
		"version: 1\nskill:\n  lint:\n    strictness: true\n",
		"version: 1\nproject:\n  unknown: x\n",
		"- not\n- a\n- mapping\n",
		"version: [\n",
	} {
		if err := os.WriteFile(path, []byte(bad), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(path); err == nil {
			t.Errorf("config should fail strict parse:\n%s", bad)
		}
	}
}

func TestValidateAggregatesAllErrors(t *testing.T) {
	neg := -1
	cfg := Default()
	cfg.Version = 2
	cfg.Workspace.Base = "-bad branch"
	cfg.Skill.Lint.Ignore = []string{"NOPE"}
	cfg.Skill.Lint.Budgets.BodyMaxLines = -1
	cfg.Skill.Lint.Overrides = map[string]LintOverride{
		"demo": {Ignore: []string{"BOGUS"}, Budgets: BudgetOverride{BodyMaxTokens: &neg}},
	}
	cfg.Skill.Exclude = []string{"["}
	cfg.Skill.Release.Publishers = []PublisherConfig{{Type: PublisherClawhub}, {Type: PublisherClawhub}, {Type: PublisherGitHub, Slug: "x"}, {Type: "ftp"}}
	err := Validate(cfg)
	if err == nil {
		t.Fatal("expected validation errors")
	}
	for _, want := range []string{"version 2", "workspace.base", "NOPE", "must not be negative", "BOGUS", "exclude", "duplicate publisher", "must not configure slug", "unsupported publisher"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("missing %q in %q", want, err.Error())
		}
	}
}

func TestValidateBranchNameCases(t *testing.T) {
	valid := []string{"main", "release", "feature/x-1"}
	for _, b := range valid {
		if err := ValidateBranchName(b); err != nil {
			t.Errorf("valid branch %q: %v", b, err)
		}
	}
	invalid := []string{"", "-x", "a b", "a\nb", `a"b`, "a`b", "a..b", "a//b", "/a", "a/", "a.", "a.lock", "a{b}"}
	for _, b := range invalid {
		if err := ValidateBranchName(b); err == nil {
			t.Errorf("invalid branch %q accepted", b)
		}
	}
}

func TestLoadRejectsOversizedConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "agore.yaml")
	big := make([]byte, 1<<20+10)
	for i := range big {
		big[i] = '#'
	}
	if err := os.WriteFile(path, big, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil || !strings.Contains(err.Error(), "config limit") {
		t.Fatalf("oversized config error = %v", err)
	}
}

func TestBudgetOverrideZeroValuesOmitted(t *testing.T) {
	cfg := Default()
	maxLines := 50
	cfg.Skill.Lint.Overrides = map[string]LintOverride{
		"demo": {Budgets: BudgetOverride{BodyMaxLines: &maxLines}},
	}
	path := filepath.Join(t.TempDir(), "agore.yaml")
	if err := Save(path, cfg); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if strings.Contains(string(data), "description_max_tokens: 0") || strings.Contains(string(data), "body_max_tokens: 0") {
		t.Fatalf("zero override polluted config:\n%s", data)
	}
	if !strings.Contains(string(data), "body_max_lines: 50") {
		t.Fatalf("override missing:\n%s", data)
	}
	reloaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if resolved := reloaded.Skill.Lint.ForSkill("demo", ""); resolved.Budgets.DescriptionMaxTokens != 120 || resolved.Budgets.BodyMaxLines != 50 {
		t.Errorf("resolved = %#v", resolved.Budgets)
	}
}

func TestConfigConcurrentLoadForSkill(t *testing.T) {
	path := filepath.Join(t.TempDir(), "agore.yaml")
	if err := Save(path, Default()); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cfg, err := Load(path)
			if err != nil {
				t.Errorf("load: %v", err)
				return
			}
			_ = cfg.Skill.Lint.ForSkill("demo", "skills/demo")
		}()
	}
	wg.Wait()
}
