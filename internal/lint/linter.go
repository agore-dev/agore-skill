package lint

import (
	"github.com/agore-dev/agore-skill/internal/config"
	"github.com/agore-dev/agore-skill/internal/inspect"
	"github.com/agore-dev/agore-skill/internal/skill"
	"path/filepath"
	"strings"
)

// SeverityError and SeverityWarning are the fixed diagnostic severities.
const (
	SeverityError   = "Error"
	SeverityWarning = "Warning"
)

// Diagnostic is part of the public package API.
type Diagnostic struct {
	RuleID   string `json:"rule_id"`
	Severity string `json:"severity"`
	Skill    string `json:"skill"`
	SkillDir string `json:"skill_dir,omitempty"`
	File     string `json:"file,omitempty"`
	Message  string `json:"message"`
	Line     int    `json:"line,omitempty"`
	Column   int    `json:"column,omitempty"`
}

// FixContext is part of the public package API.
type FixContext struct {
	Skill      *skill.Skill
	Diagnostic Diagnostic
}

// FixFunc is part of the public package API.
type FixFunc func(FixContext) (*FilePatch, error)
type ruleDef struct {
	id  string
	run func(*ruleContext) []Diagnostic
	fix FixFunc
}

var registry = []ruleDef{
	{id: "SPEC-001", run: ruleSpec001, fix: fixSpec001},
	{id: "SPEC-002", run: ruleSpec002, fix: fixSpec002},
	{id: "SPEC-003", run: ruleSpec003},
	{id: "LAYOUT-001", run: ruleLayout001},
	{id: "TRIG-001", run: ruleTrig001},
	{id: "CTX-001", run: ruleCtx001},
	{id: "CTX-002", run: ruleCtx002},
	{id: "CTX-003", run: ruleCtx003},
	{id: "SEC-001", run: ruleSec001},
	{id: "SEC-002", run: ruleSec002, fix: fixSec002},
}

// Lint is part of the public package API.
func Lint(s *skill.Skill, report *inspect.Report, cfg config.LintConfig) []Diagnostic {
	cfg = lintConfigFor(s, cfg)
	ignored := map[string]struct{}{}
	for _, id := range cfg.Ignore {
		ignored[id] = struct{}{}
	}
	if s == nil {
		ctx := &ruleContext{cfg: cfg}
		return []Diagnostic{ctx.diagAt("SPEC-001", SeverityError, skill.FileName, "SKILL.md must start with a valid YAML frontmatter block delimited by ---", 1)}
	}
	ctx := &ruleContext{skill: s, report: report, cfg: cfg}
	var diagnostics []Diagnostic
	for _, rule := range registry {
		// A missing or unparsable frontmatter makes every field-dependent rule
		// meaningless. Report SPEC-001 alone instead of cascading false
		// positives from SPEC-002, SPEC-003, TRIG-001, CTX-001, and friends.
		if rule.id != "SPEC-001" && parseBlocked(ctx.skill) {
			break
		}
		if _, skip := ignored[rule.id]; !skip {
			diagnostics = append(diagnostics, rule.run(ctx)...)
		}
	}
	return diagnostics
}
func parseBlocked(s *skill.Skill) bool { return s == nil || s.EntryMissing || !s.HasFrontmatter }
func lintConfigFor(s *skill.Skill, cfg config.LintConfig) config.LintConfig {
	if len(cfg.Overrides) == 0 {
		return cfg
	}
	name, rel := "", ""
	if s != nil {
		name = strings.TrimSpace(s.Frontmatter.Name)
		if name == "" && s.Dir != "" {
			name = filepath.Base(s.Dir)
		}
		rel = s.RelPath
	}
	return cfg.ForSkill(name, rel)
}

// HasError is part of the public package API.
func HasError(diagnostics []Diagnostic) bool {
	for _, d := range diagnostics {
		if d.Severity == SeverityError {
			return true
		}
	}
	return false
}

// HasWarning is part of the public package API.
func HasWarning(diagnostics []Diagnostic) bool {
	for _, d := range diagnostics {
		if d.Severity == SeverityWarning {
			return true
		}
	}
	return false
}

type ruleContext struct {
	skill  *skill.Skill
	report *inspect.Report
	cfg    config.LintConfig
}

func (c *ruleContext) entryName() string {
	if c.skill == nil {
		return skill.FileName
	}
	return c.skill.EntryFileName()
}
func (c *ruleContext) diag(ruleID, severity, file, message string) Diagnostic {
	return c.diagAt(ruleID, severity, file, message, 0)
}
func (c *ruleContext) diagAt(ruleID, severity, file, message string, line int) Diagnostic {
	var name, dir string
	if c.skill != nil {
		name = c.skill.Frontmatter.Name
		if c.skill.RelPath != "" {
			dir = filepath.ToSlash(filepath.Clean(c.skill.RelPath))
		}
	}
	column := 0
	if line > 0 {
		column = 1
	} else {
		line = 0
	}
	return Diagnostic{RuleID: ruleID, Severity: severity, Skill: name, SkillDir: dir, File: file, Message: message, Line: line, Column: column}
}
