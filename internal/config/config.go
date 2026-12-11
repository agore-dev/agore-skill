// Package config defines the agore.yaml model, its defaults and its loader.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// DefaultFileName is the conventional configuration file name.
const DefaultFileName = "agore.yaml"

// Config is the root of an agore.yaml document.
//
// Agore is the parent domain and skill is one sub-domain. Other top-level
// sub-domains (for example a future "eval:" section) are intentionally ignored
// by the loader so that old binaries keep working with newer configuration
// files.
type Config struct {
	Version   int             `yaml:"version"`
	Project   ProjectConfig   `yaml:"project"`
	Workspace WorkspaceConfig `yaml:"workspace"`
	Skill     SkillConfig     `yaml:"skill"`
}

// ProjectConfig identifies the project that owns the skills.
type ProjectConfig struct {
	Name       string `yaml:"name"`
	Repository string `yaml:"repository"`
}

// WorkspaceConfig records the branch used for --changed filtering.
type WorkspaceConfig struct {
	Base string `yaml:"base"`
}

// SkillConfig controls discovery, linting and release behavior for skills.
type SkillConfig struct {
	Paths   []string      `yaml:"paths"`
	Exclude []string      `yaml:"exclude"`
	Lint    LintConfig    `yaml:"lint"`
	Release ReleaseConfig `yaml:"release"`
}

// EffectiveExclude merges the promoted skill.exclude list with the legacy
// skill.release.exclude list and removes duplicates. Order is preserved so the
// first occurrence of a pattern wins.
func (s SkillConfig) EffectiveExclude() []string {
	seen := make(map[string]struct{}, len(s.Exclude)+len(s.Release.Exclude))
	merged := make([]string, 0, len(s.Exclude)+len(s.Release.Exclude))
	for _, patterns := range [][]string{s.Exclude, s.Release.Exclude} {
		for _, pattern := range patterns {
			if _, ok := seen[pattern]; ok {
				continue
			}
			seen[pattern] = struct{}{}
			merged = append(merged, pattern)
		}
	}
	return merged
}

// LintConfig selects strictness, ignored rule IDs and context budgets.
type LintConfig struct {
	Strict  bool         `yaml:"strict"`
	Ignore  []string     `yaml:"ignore"`
	Budgets BudgetConfig `yaml:"budgets"`
}

// BudgetConfig holds the token and line limits enforced by lint.
type BudgetConfig struct {
	DescriptionMaxTokens int `yaml:"description_max_tokens"`
	BodyMaxTokens        int `yaml:"body_max_tokens"`
	BodyMaxLines         int `yaml:"body_max_lines"`
}

// ReleaseConfig lists legacy bundle exclusions and enabled publishers.
//
// Exclude is retained for backwards compatibility with agore.yaml files that
// predate the promoted skill.exclude key. New configurations should use
// skill.exclude; EffectiveExclude merges both lists.
type ReleaseConfig struct {
	Exclude    []string          `yaml:"exclude,omitempty"`
	Publishers []PublisherConfig `yaml:"publishers"`
}

// PublisherConfig names one release publisher.
//
// Slug is optional and only honored by the clawhub publisher: it overrides
// the registry skill slug that the clawhub CLI would otherwise derive from
// the skill name.
type PublisherConfig struct {
	Type string `yaml:"type"`
	Slug string `yaml:"slug,omitempty"`
}

// PublisherBundle, PublisherGitHub and PublisherClawhub are the supported
// publishers. bundle and github are enabled by default; clawhub is opt-in.
const (
	PublisherBundle  = "bundle"
	PublisherGitHub  = "github"
	PublisherClawhub = "clawhub"
)

// Default returns the built-in zero-config configuration.
func Default() Config {
	return Config{
		Version: 1,
		Project: ProjectConfig{},
		Workspace: WorkspaceConfig{
			Base: "main",
		},
		Skill: SkillConfig{
			Paths:   []string{".", "skills/*"},
			Exclude: []string{"evals/**", "tests/**", "**/*_test.*"},
			Lint: LintConfig{
				Strict: false,
				Ignore: []string{},
				Budgets: BudgetConfig{
					DescriptionMaxTokens: 120,
					BodyMaxTokens:        2500,
					BodyMaxLines:         300,
				},
			},
			Release: ReleaseConfig{
				Publishers: []PublisherConfig{
					{Type: PublisherBundle},
					{Type: PublisherGitHub},
				},
			},
		},
	}
}

// Exists reports whether path names an existing regular file.
func Exists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// Load reads agore.yaml from path. A missing file is not an error: Load returns
// the built-in defaults so that inspect and lint work without configuration.
// Defaults are also applied to fields missing from an existing file.
func Load(path string) (Config, error) {
	var cfg Config

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			applyDefaults(&cfg)
			return cfg, nil
		}
		return Config{}, fmt.Errorf("read config %s: %w", path, err)
	}

	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse config %s: %w", path, err)
	}
	applyDefaults(&cfg)
	if err := Validate(cfg); err != nil {
		return Config{}, fmt.Errorf("invalid config %s: %w", path, err)
	}
	return cfg, nil
}

// Validate checks the small set of constrained values.
func Validate(cfg Config) error {
	for _, publisher := range cfg.Skill.Release.Publishers {
		switch publisher.Type {
		case PublisherBundle, PublisherGitHub, PublisherClawhub:
		default:
			return fmt.Errorf("unsupported publisher type %q (allowed: %s, %s, %s)", publisher.Type, PublisherBundle, PublisherGitHub, PublisherClawhub)
		}
	}
	return nil
}

// Save writes cfg as formatted YAML, creating parent directories as needed.
func Save(path string, cfg Config) error {
	var buffer bytes.Buffer
	buffer.WriteString("# Generated by agore-skill init. Edit freely.\n")
	encoder := yaml.NewEncoder(&buffer)
	encoder.SetIndent(2)
	if err := encoder.Encode(cfg); err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}
	if err := encoder.Close(); err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}
	if err := os.WriteFile(path, buffer.Bytes(), 0o644); err != nil {
		return fmt.Errorf("write config %s: %w", path, err)
	}
	return nil
}

func applyDefaults(cfg *Config) {
	if cfg.Version == 0 {
		cfg.Version = 1
	}
	if cfg.Workspace.Base == "" {
		cfg.Workspace.Base = "main"
	}
	if len(cfg.Skill.Paths) == 0 {
		cfg.Skill.Paths = []string{".", "skills/*"}
	}
	if cfg.Skill.Lint.Ignore == nil {
		cfg.Skill.Lint.Ignore = []string{}
	}
	if cfg.Skill.Lint.Budgets.DescriptionMaxTokens == 0 {
		cfg.Skill.Lint.Budgets.DescriptionMaxTokens = 120
	}
	if cfg.Skill.Lint.Budgets.BodyMaxTokens == 0 {
		cfg.Skill.Lint.Budgets.BodyMaxTokens = 2500
	}
	if cfg.Skill.Lint.Budgets.BodyMaxLines == 0 {
		cfg.Skill.Lint.Budgets.BodyMaxLines = 300
	}
	if len(cfg.Skill.Exclude) == 0 && len(cfg.Skill.Release.Exclude) > 0 {
		cfg.Skill.Exclude = append([]string(nil), cfg.Skill.Release.Exclude...)
	}
	if len(cfg.Skill.Exclude) == 0 {
		cfg.Skill.Exclude = []string{"evals/**", "tests/**", "**/*_test.*"}
	}
	if len(cfg.Skill.Release.Publishers) == 0 {
		cfg.Skill.Release.Publishers = []PublisherConfig{
			{Type: PublisherBundle},
			{Type: PublisherGitHub},
		}
	}
}
