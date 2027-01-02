// Package config provides the CLI implementation.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"github.com/agore-dev/agore-skill/internal/atomicfile"
	"github.com/agore-dev/agore-skill/internal/filefilter"
	"github.com/agore-dev/agore-skill/internal/skill"
	"gopkg.in/yaml.v3"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// DefaultFileName is part of the public package API.
const DefaultFileName = "agore.yaml"

// KnownRuleIDs lists every lint rule that may appear in ignore configuration.
var KnownRuleIDs = []string{
	"SPEC-001", "SPEC-002", "SPEC-003", "LAYOUT-001", "TRIG-001",
	"CTX-001", "CTX-002", "CTX-003", "SEC-001", "SEC-002",
}

var knownTopLevel = map[string]struct{}{"version": {}, "project": {}, "workspace": {}, "skill": {}}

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
	Strict  *bool          `yaml:"strict,omitempty"`
	Ignore  []string       `yaml:"ignore,omitempty"`
	Budgets BudgetOverride `yaml:"budgets,omitempty"`
}

// BudgetOverride holds optional per-skill budget overrides. Pointer fields keep
// omitted values out of serialized configuration.
type BudgetOverride struct {
	DescriptionMaxTokens *int `yaml:"description_max_tokens,omitempty"`
	BodyMaxTokens        *int `yaml:"body_max_tokens,omitempty"`
	BodyMaxLines         *int `yaml:"body_max_lines,omitempty"`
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
		if override.Budgets.DescriptionMaxTokens != nil && *override.Budgets.DescriptionMaxTokens > 0 {
			resolved.Budgets.DescriptionMaxTokens = *override.Budgets.DescriptionMaxTokens
		}
		if override.Budgets.BodyMaxTokens != nil && *override.Budgets.BodyMaxTokens > 0 {
			resolved.Budgets.BodyMaxTokens = *override.Budgets.BodyMaxTokens
		}
		if override.Budgets.BodyMaxLines != nil && *override.Budgets.BodyMaxLines > 0 {
			resolved.Budgets.BodyMaxLines = *override.Budgets.BodyMaxLines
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
	Type  string `yaml:"type"`
	Slug  string `yaml:"slug,omitempty"`
	Owner string `yaml:"owner,omitempty"`
}

var clawhubOwnerPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)

// normalizeClawhubOwner trims surrounding whitespace and an optional leading
// '@' from a ClawHub owner handle, then validates it as 1..64 characters.
func normalizeClawhubOwner(raw string) (string, error) {
	owner := strings.TrimPrefix(strings.TrimSpace(raw), "@")
	if owner == "" {
		return "", fmt.Errorf("invalid clawhub owner %q: handle must not be empty", raw)
	}
	if len(owner) > 64 || !clawhubOwnerPattern.MatchString(owner) {
		return "", fmt.Errorf("invalid clawhub owner %q: handle must match ^[A-Za-z0-9][A-Za-z0-9_-]*$ and be 1..64 characters", raw)
	}
	return owner, nil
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
	data, err := readBounded(path, skill.MaxConfigBytes)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return cfg, nil
		}
		return Config{}, fmt.Errorf("read config %s: %w", path, err)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return Config{}, fmt.Errorf("parse config %s: %w", path, err)
	}
	if doc.Kind != 0 {
		if len(doc.Content) == 0 {
			return Config{}, fmt.Errorf("parse config %s: empty document", path)
		}
		top := doc.Content[0]
		if top.Kind != yaml.MappingNode {
			return Config{}, fmt.Errorf("parse config %s: top-level value must be a mapping", path)
		}
		if err := decodeKnownSections(top, &cfg); err != nil {
			return Config{}, fmt.Errorf("parse config %s: %w", path, err)
		}
	}
	if cfg.Version == 0 {
		cfg.Version = 1
	}
	if err := Validate(cfg); err != nil {
		return Config{}, fmt.Errorf("invalid config %s: %w", path, err)
	}
	return cfg, nil
}

func readBounded(path string, limit int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("%s exceeds the %d-byte config limit", filepath.Base(path), limit)
	}
	return data, nil
}

func decodeKnownSections(top *yaml.Node, cfg *Config) error {
	for i := 0; i+1 < len(top.Content); i += 2 {
		key, value := top.Content[i].Value, top.Content[i+1]
		var target any
		switch key {
		case "version":
			target = &cfg.Version
		case "project":
			target = &cfg.Project
		case "workspace":
			target = &cfg.Workspace
		case "skill":
			target = &cfg.Skill
		default:
			// Unknown sibling domains (for example `eval:`) are intentionally
			// preserved and ignored by agore-skill.
			continue
		}
		if value.Kind == yaml.ScalarNode && value.Tag == "!!null" {
			continue
		}
		if err := decodeStrict(value, target); err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}
	}
	return nil
}

func decodeStrict(value *yaml.Node, target any) error {
	raw, err := yaml.Marshal(value)
	if err != nil {
		return err
	}
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(target); err != nil {
		return err
	}
	return nil
}

// ValidateBranchName validates a git branch name for configuration and YAML
// template safety.
func ValidateBranchName(base string) error {
	if base == "" {
		return errors.New("workspace.base must not be empty")
	}
	if strings.HasPrefix(base, "-") {
		return fmt.Errorf("workspace.base %q must not start with '-'", base)
	}
	if strings.ContainsAny(base, "\"'`$\\{}[]") {
		return fmt.Errorf("workspace.base %q contains disallowed characters", base)
	}
	for _, r := range base {
		if r == '\n' || r == '\r' || unicode.IsControl(r) || unicode.IsSpace(r) {
			return fmt.Errorf("workspace.base %q must not contain whitespace or control characters", base)
		}
	}
	if strings.Contains(base, "..") || strings.Contains(base, "//") || strings.HasPrefix(base, "/") || strings.HasSuffix(base, "/") || strings.HasSuffix(base, ".") || strings.HasSuffix(base, ".lock") {
		return fmt.Errorf("workspace.base %q is not a valid git branch name", base)
	}
	return nil
}

// Validate is part of the public package API.
func Validate(cfg Config) error {
	var problems []string
	add := func(format string, args ...any) { problems = append(problems, fmt.Sprintf(format, args...)) }
	if cfg.Version != 0 && cfg.Version != 1 {
		add("unsupported config version %d (expected 1)", cfg.Version)
	}
	if cfg.Workspace.Base != "" {
		if err := ValidateBranchName(cfg.Workspace.Base); err != nil {
			add("%v", err)
		}
	}
	knownRules := map[string]struct{}{}
	for _, id := range KnownRuleIDs {
		knownRules[id] = struct{}{}
	}
	for _, id := range cfg.Skill.Lint.Ignore {
		if _, ok := knownRules[id]; !ok {
			add("unknown lint rule %q in skill.lint.ignore", id)
		}
	}
	if cfg.Skill.Lint.Budgets.DescriptionMaxTokens < 0 || cfg.Skill.Lint.Budgets.BodyMaxTokens < 0 || cfg.Skill.Lint.Budgets.BodyMaxLines < 0 {
		add("skill.lint.budgets values must not be negative")
	}
	overrideKeys := make([]string, 0, len(cfg.Skill.Lint.Overrides))
	for key := range cfg.Skill.Lint.Overrides {
		overrideKeys = append(overrideKeys, key)
	}
	sort.Strings(overrideKeys)
	for _, key := range overrideKeys {
		override := cfg.Skill.Lint.Overrides[key]
		for _, id := range override.Ignore {
			if _, ok := knownRules[id]; !ok {
				add("unknown lint rule %q in skill.lint.overrides.%s.ignore", id, key)
			}
		}
		b := override.Budgets
		if (b.DescriptionMaxTokens != nil && *b.DescriptionMaxTokens < 0) ||
			(b.BodyMaxTokens != nil && *b.BodyMaxTokens < 0) ||
			(b.BodyMaxLines != nil && *b.BodyMaxLines < 0) {
			add("skill.lint.overrides.%s.budgets values must not be negative", key)
		}
	}
	for _, pattern := range cfg.Skill.Exclude {
		if err := filefilter.ValidatePattern(pattern); err != nil {
			add("invalid skill.exclude pattern %q: %v", pattern, err)
		}
	}
	seenPublishers := map[string]struct{}{}
	for _, publisher := range cfg.Skill.Release.Publishers {
		if publisher.Type != PublisherGitHub && publisher.Type != PublisherClawhub {
			add("unsupported publisher type %q (allowed: %s, %s)", publisher.Type, PublisherGitHub, PublisherClawhub)
			continue
		}
		if _, dup := seenPublishers[publisher.Type]; dup {
			add("duplicate publisher type %q", publisher.Type)
		}
		seenPublishers[publisher.Type] = struct{}{}
		if publisher.Type == PublisherGitHub && strings.TrimSpace(publisher.Slug) != "" {
			add("publisher type %s must not configure slug", PublisherGitHub)
		}
		if publisher.Type == PublisherGitHub && publisher.Owner != "" {
			add("publisher type %s: owner is only valid for clawhub publisher", PublisherGitHub)
		}
		if publisher.Type == PublisherClawhub && publisher.Owner != "" {
			if _, err := normalizeClawhubOwner(publisher.Owner); err != nil {
				add("%v", err)
			}
		}
	}
	if len(problems) > 0 {
		return errors.New(strings.Join(problems, "; "))
	}
	return nil
}

// Save is part of the public package API. It writes the configuration
// atomically and preserves unknown top-level sibling domains from an existing
// file (for example `eval:`).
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
	output := buffer.Bytes()
	if existing, err := readBounded(path, skill.MaxConfigBytes); err == nil {
		if merged, mergeErr := mergeUnknownSiblings(existing, output); mergeErr == nil {
			output = merged
		}
	}
	if err := atomicfile.WriteFile(path, output, 0o644); err != nil {
		return fmt.Errorf("write config %s: %w", path, err)
	}
	return nil
}

func mergeUnknownSiblings(existing, rendered []byte) ([]byte, error) {
	var oldDoc, newDoc yaml.Node
	if err := yaml.Unmarshal(existing, &oldDoc); err != nil || oldDoc.Kind == 0 || len(oldDoc.Content) == 0 {
		return nil, errors.New("no existing mapping")
	}
	if err := yaml.Unmarshal(rendered, &newDoc); err != nil || newDoc.Kind == 0 || len(newDoc.Content) == 0 {
		return nil, errors.New("cannot parse rendered config")
	}
	oldTop, newTop := oldDoc.Content[0], newDoc.Content[0]
	if oldTop.Kind != yaml.MappingNode || newTop.Kind != yaml.MappingNode {
		return nil, errors.New("config is not a mapping")
	}
	for i := 0; i+1 < len(oldTop.Content); i += 2 {
		key := oldTop.Content[i].Value
		if _, known := knownTopLevel[key]; known {
			continue
		}
		newTop.Content = append(newTop.Content, oldTop.Content[i], oldTop.Content[i+1])
	}
	var out bytes.Buffer
	out.WriteString("# Generated by agore-skill init. Edit freely.\n")
	enc := yaml.NewEncoder(&out)
	enc.SetIndent(2)
	if err := enc.Encode(&newDoc); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
