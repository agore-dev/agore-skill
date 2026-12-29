// Package config provides the CLI implementation.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"gopkg.in/yaml.v3"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// DefaultFileName is part of the public package API.
const DefaultFileName = "agore.yaml"

// Config is part of the public package API.
type Config struct {
	Version   int             `yaml:"version"`
	Project   ProjectConfig   `yaml:"project"`
	Workspace WorkspaceConfig `yaml:"workspace"`
	Skill     SkillConfig     `yaml:"skill"`
}

// ProjectConfig is part of the public package API.
type ProjectConfig struct {
	Name       string `yaml:"name"`
	Repository string `yaml:"repository"`
}

// WorkspaceConfig is part of the public package API.
type WorkspaceConfig struct {
	Base string `yaml:"base"`
}

// SkillConfig is part of the public package API.
type SkillConfig struct {
	Paths   []string      `yaml:"paths"`
	Exclude []string      `yaml:"exclude"`
	Lint    LintConfig    `yaml:"lint"`
	Release ReleaseConfig `yaml:"release"`
}

// LintConfig is part of the public package API.
type LintConfig struct {
	Strict    bool                    `yaml:"strict"`
	Ignore    []string                `yaml:"ignore"`
	Budgets   BudgetConfig            `yaml:"budgets"`
	Overrides map[string]LintOverride `yaml:"overrides,omitempty"`
}

// LintOverride is part of the public package API.
type LintOverride struct {
	Strict  *bool        `yaml:"strict,omitempty"`
	Ignore  []string     `yaml:"ignore,omitempty"`
	Budgets BudgetConfig `yaml:"budgets,omitempty"`
}

// BudgetConfig is part of the public package API.
type BudgetConfig struct {
	DescriptionMaxTokens int `yaml:"description_max_tokens"`
	BodyMaxTokens        int `yaml:"body_max_tokens"`
	BodyMaxLines         int `yaml:"body_max_lines"`
}

// ForSkill resolves the lint configuration for a skill identified by its
// frontmatter name and workspace-relative path. Matching overrides are applied
// in order: by name first, then by relative path. Zero-valued override budgets
// inherit the base value, override ignores append to the base ignore list, and
// a non-nil strict pointer replaces the base strict flag.
func (c LintConfig) ForSkill(name, relPath string) LintConfig {
	if len(c.Overrides) == 0 {
		return c
	}
	resolved := c
	resolved.Overrides = nil
	if resolved.Ignore != nil {
		resolved.Ignore = append([]string(nil), resolved.Ignore...)
	}
	var keys []string
	if trimmed := strings.TrimSpace(name); trimmed != "" {
		keys = append(keys, trimmed)
	}
	if strings.TrimSpace(relPath) != "" {
		rel := filepath.ToSlash(filepath.Clean(filepath.FromSlash(strings.TrimSpace(relPath))))
		if rel != "" && (len(keys) == 0 || rel != keys[0]) {
			keys = append(keys, rel)
		}
	}
	for _, key := range keys {
		override, ok := c.overrideFor(key)
		if !ok {
			continue
		}
		if override.Budgets.DescriptionMaxTokens > 0 {
			resolved.Budgets.DescriptionMaxTokens = override.Budgets.DescriptionMaxTokens
		}
		if override.Budgets.BodyMaxTokens > 0 {
			resolved.Budgets.BodyMaxTokens = override.Budgets.BodyMaxTokens
		}
		if override.Budgets.BodyMaxLines > 0 {
			resolved.Budgets.BodyMaxLines = override.Budgets.BodyMaxLines
		}
		if override.Ignore != nil {
			resolved.Ignore = appendUnique(resolved.Ignore, override.Ignore...)
		}
		if override.Strict != nil {
			resolved.Strict = *override.Strict
		}
	}
	return resolved
}

func (c LintConfig) overrideFor(key string) (LintOverride, bool) {
	if override, ok := c.Overrides[key]; ok {
		return override, true
	}
	normalized := normalizeOverrideKey(key)
	keys := make([]string, 0, len(c.Overrides))
	for candidate := range c.Overrides {
		keys = append(keys, candidate)
	}
	sort.Strings(keys)
	for _, candidate := range keys {
		if normalizeOverrideKey(candidate) == normalized {
			return c.Overrides[candidate], true
		}
	}
	return LintOverride{}, false
}

func normalizeOverrideKey(key string) string {
	key = strings.TrimSpace(key)
	if key == "" {
		return ""
	}
	return strings.TrimPrefix(filepath.ToSlash(filepath.Clean(filepath.FromSlash(key))), "./")
}

func appendUnique(base []string, items ...string) []string {
	for _, item := range items {
		found := false
		for _, existing := range base {
			if existing == item {
				found = true
				break
			}
		}
		if !found {
			base = append(base, item)
		}
	}
	return base
}

// ReleaseConfig is part of the public package API.
type ReleaseConfig struct {
	Publishers []PublisherConfig `yaml:"publishers"`
}

// PublisherConfig is part of the public package API.
type PublisherConfig struct {
	Type string `yaml:"type"`
	Slug string `yaml:"slug,omitempty"`
}

// PublisherGitHub and PublisherClawhub are the supported remote publishers.
const (
	PublisherGitHub  = "github"
	PublisherClawhub = "clawhub"
)

// Default is part of the public package API.
func Default() Config {
	return Config{
		Version: 1, Workspace: WorkspaceConfig{Base: "main"},
		Skill: SkillConfig{
			Paths: []string{".", "skills/*"}, Exclude: []string{"evals/**", "tests/**", "**/*_test.*"},
			Lint:    LintConfig{Ignore: []string{}, Budgets: BudgetConfig{DescriptionMaxTokens: 120, BodyMaxTokens: 2500, BodyMaxLines: 300}},
			Release: ReleaseConfig{Publishers: []PublisherConfig{{Type: PublisherGitHub}}},
		},
	}
}

// Exists is part of the public package API.
func Exists(path string) bool { info, err := os.Stat(path); return err == nil && !info.IsDir() }

// Load is part of the public package API.
func Load(path string) (Config, error) {
	cfg := Default()
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return cfg, nil
		}
		return Config{}, fmt.Errorf("read config %s: %w", path, err)
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse config %s: %w", path, err)
	}
	if err := Validate(cfg); err != nil {
		return Config{}, fmt.Errorf("invalid config %s: %w", path, err)
	}
	return cfg, nil
}

// Validate is part of the public package API.
func Validate(cfg Config) error {
	for _, publisher := range cfg.Skill.Release.Publishers {
		if publisher.Type != PublisherGitHub && publisher.Type != PublisherClawhub {
			return fmt.Errorf("unsupported publisher type %q (allowed: %s, %s)", publisher.Type, PublisherGitHub, PublisherClawhub)
		}
	}
	return nil
}

// Save is part of the public package API.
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
