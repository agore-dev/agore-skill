// Package lint implements the deterministic static checks for skills.
package lint

import (
	"github.com/agore-dev/agore-skill/internal/config"
	"github.com/agore-dev/agore-skill/internal/inspect"
	"github.com/agore-dev/agore-skill/internal/lint/fix"
	"github.com/agore-dev/agore-skill/internal/skill"
)

// Severity values used by every rule.
const (
	SeverityError   = "Error"
	SeverityWarning = "Warning"
)

// Diagnostic is one rule violation.
//
// Line, Column, Fixable and Fix are optional. They stay absent for rules
// without a candidate repair, so the historical JSON output is unchanged
// byte for byte.
type Diagnostic struct {
	RuleID   string   `json:"rule_id"`
	Severity string   `json:"severity"`
	Skill    string   `json:"skill"`
	File     string   `json:"file,omitempty"`
	Message  string   `json:"message"`
	Line     int      `json:"line,omitempty"`
	Column   int      `json:"column,omitempty"`
	Fixable  bool     `json:"fixable,omitempty"`
	Fix      *fix.Fix `json:"fix,omitempty"`
}

// Result groups diagnostics for one skill.
type Result struct {
	SkillName   string       `json:"skill_name"`
	SkillDir    string       `json:"skill_dir"`
	Diagnostics []Diagnostic `json:"diagnostics"`
	Errors      int          `json:"errors"`
	Warnings    int          `json:"warnings"`
}

// Lint runs all enabled rules in specification order.
func Lint(s *skill.Skill, report *inspect.Report, cfg config.LintConfig) []Diagnostic {
	ignored := make(map[string]struct{}, len(cfg.Ignore))
	for _, id := range cfg.Ignore {
		ignored[id] = struct{}{}
	}
	ctx := &ruleContext{skill: s, report: report, cfg: cfg}
	rules := []struct {
		id string
		fn func(*ruleContext) []Diagnostic
	}{
		{"SPEC-001", ruleSpec001},
		{"SPEC-002", ruleSpec002},
		{"SPEC-003", ruleSpec003},
		{"LAYOUT-001", ruleLayout001},
		{"TRIG-001", ruleTrig001},
		{"CTX-001", ruleCtx001},
		{"CTX-002", ruleCtx002},
		{"CTX-003", ruleCtx003},
		{"SEC-001", ruleSec001},
		{"SEC-002", ruleSec002},
	}
	var diagnostics []Diagnostic
	for _, rule := range rules {
		// A missing or unparsable frontmatter makes every field-dependent rule
		// meaningless. Report SPEC-001 alone instead of cascading false
		// positives from SPEC-002, SPEC-003, TRIG-001, CTX-001, and friends.
		if rule.id != "SPEC-001" && parseBlocked(ctx.skill) {
			break
		}
		if _, skip := ignored[rule.id]; skip {
			continue
		}
		diagnostics = append(diagnostics, rule.fn(ctx)...)
	}
	return diagnostics
}

func parseBlocked(s *skill.Skill) bool {
	return s == nil || s.EntryMissing || !s.HasFrontmatter
}

// Run lints one skill and returns the grouped result.
func Run(s *skill.Skill, report *inspect.Report, cfg config.LintConfig) Result {
	diagnostics := Lint(s, report, cfg)
	name := ""
	dir := ""
	if s != nil {
		name = s.Frontmatter.Name
		if name == "" {
			name = s.Dir
		}
		dir = s.RelPath
	}
	result := Result{SkillName: name, SkillDir: dir, Diagnostics: diagnostics}
	if result.Diagnostics == nil {
		result.Diagnostics = []Diagnostic{}
	}
	for _, diagnostic := range diagnostics {
		switch diagnostic.Severity {
		case SeverityError:
			result.Errors++
		case SeverityWarning:
			result.Warnings++
		}
	}
	return result
}

// HasError reports whether any diagnostic is an Error.
func HasError(diagnostics []Diagnostic) bool {
	for _, diagnostic := range diagnostics {
		if diagnostic.Severity == SeverityError {
			return true
		}
	}
	return false
}

// HasWarning reports whether any diagnostic is a Warning.
func HasWarning(diagnostics []Diagnostic) bool {
	for _, diagnostic := range diagnostics {
		if diagnostic.Severity == SeverityWarning {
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

func (c *ruleContext) skillName() string {
	if c.skill == nil {
		return ""
	}
	return c.skill.Frontmatter.Name
}

func (c *ruleContext) entryName() string {
	if c.skill == nil {
		return skill.FileName
	}
	return c.skill.EntryFileName()
}

func (c *ruleContext) diag(ruleID, severity, file, message string) Diagnostic {
	return Diagnostic{
		RuleID:   ruleID,
		Severity: severity,
		Skill:    c.skillName(),
		File:     file,
		Message:  message,
	}
}

// diagWithFix attaches a candidate repair and its source position.
func (c *ruleContext) diagWithFix(ruleID, severity, file, message string, line, column int, candidate *fix.Fix) Diagnostic {
	diagnostic := c.diag(ruleID, severity, file, message)
	diagnostic.Line = line
	diagnostic.Column = column
	if candidate != nil {
		diagnostic.Fixable = true
		diagnostic.Fix = candidate
	}
	return diagnostic
}
