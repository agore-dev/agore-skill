package lint

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/agore-dev/agore-skill/internal/config"
	"github.com/agore-dev/agore-skill/internal/skill"
)

var (
	kebabCaseRe = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	secretRe    = regexp.MustCompile(`(sk-[a-zA-Z0-9]{20,}|ghp_[a-zA-Z0-9]{36}|AKIA[0-9A-Z]{16}|/Users/[a-zA-Z0-9._-]+|/home/[a-zA-Z0-9._-]+|[A-Z]:\\Users\\)`)
	triggers    = []string{
		"use when",
		"use this",
		"trigger",
		"when the user",
		"when working",
		"applies when",
		"for ",
		"适用于",
		"当",
	}
)

func ruleSpec001(c *ruleContext) []Diagnostic {
	if c.skill == nil {
		return []Diagnostic{{
			RuleID:   "SPEC-001",
			Severity: SeverityError,
			File:     skill.FileName,
			Message:  "SKILL.md must start with a valid YAML frontmatter block delimited by ---",
		}}
	}
	if !c.skill.HasFrontmatter {
		return []Diagnostic{c.diag("SPEC-001", SeverityError, skill.FileName,
			"SKILL.md must start with a valid YAML frontmatter block delimited by ---")}
	}
	if len(c.skill.UnknownFields) > 0 {
		return []Diagnostic{c.diag("SPEC-001", SeverityError, skill.FileName,
			fmt.Sprintf("unknown frontmatter field(s) %s (allowed: name, description, license, compatibility, allowed-tools, metadata)", strings.Join(c.skill.UnknownFields, ", ")))}
	}
	return nil
}

func ruleSpec002(c *ruleContext) []Diagnostic {
	name := c.skillName()
	dirName := ""
	if c.skill != nil {
		dirName = filepath.Base(c.skill.Dir)
	}
	if name != "" && len(name) <= 64 && kebabCaseRe.MatchString(name) && name == dirName {
		return nil
	}
	return []Diagnostic{c.diag("SPEC-002", SeverityError, skill.FileName,
		fmt.Sprintf("frontmatter name %q must be kebab-case (1-64 chars) and match directory name %q", name, dirName))}
}

func ruleSpec003(c *ruleContext) []Diagnostic {
	if c.skill == nil {
		return nil
	}
	description := c.skill.Frontmatter.Description
	trimmed := strings.TrimSpace(description)
	if trimmed != "" && len(description) <= 1024 && len(c.skill.Frontmatter.Compatibility) <= 500 {
		return nil
	}
	return []Diagnostic{c.diag("SPEC-003", SeverityError, skill.FileName,
		fmt.Sprintf("description must be 1-1024 chars (got %d); compatibility must be <= 500 chars", len(trimmed)))}
}

func ruleLayout001(c *ruleContext) []Diagnostic {
	rel := "."
	if c.skill != nil && c.skill.RelPath != "" {
		rel = filepath.ToSlash(filepath.Clean(c.skill.RelPath))
	}
	if rel == "." || len(strings.Split(rel, "/")) == 2 {
		return nil
	}
	return []Diagnostic{c.diag("LAYOUT-001", SeverityError, skill.FileName,
		fmt.Sprintf("skill directory %q is nested too deeply for skills.sh discovery (use root or skills/<name>)", rel))}
}

func ruleTrig001(c *ruleContext) []Diagnostic {
	if c.skill == nil {
		return nil
	}
	description := strings.TrimSpace(c.skill.Frontmatter.Description)
	lower := strings.ToLower(description)
	hasTrigger := false
	for _, trigger := range triggers {
		if strings.Contains(lower, trigger) {
			hasTrigger = true
			break
		}
	}
	if len(description) >= 40 && hasTrigger {
		return nil
	}
	return []Diagnostic{c.diag("TRIG-001", SeverityWarning, skill.FileName,
		`description should clearly state trigger conditions (e.g., "Use when...") and be at least 40 chars`)}
}

func ruleCtx001(c *ruleContext) []Diagnostic {
	if c.report == nil {
		return nil
	}
	budgets := effectiveBudgets(c.cfg.Budgets)
	if c.report.L1Tokens <= budgets.DescriptionMaxTokens &&
		c.report.L2Tokens <= budgets.BodyMaxTokens &&
		c.report.L2Lines <= budgets.BodyMaxLines {
		return nil
	}
	return []Diagnostic{c.diag("CTX-001", SeverityWarning, skill.FileName,
		fmt.Sprintf("context budget exceeded: L1=%d/%d tokens, L2=%d/%d tokens (%d/%d lines)",
			c.report.L1Tokens, budgets.DescriptionMaxTokens,
			c.report.L2Tokens, budgets.BodyMaxTokens,
			c.report.L2Lines, budgets.BodyMaxLines))}
}

func ruleCtx002(c *ruleContext) []Diagnostic {
	if c.report == nil {
		return nil
	}
	diagnostics := make([]Diagnostic, 0, len(c.report.BrokenRefs))
	for _, ref := range c.report.BrokenRefs {
		diagnostics = append(diagnostics, c.diag("CTX-002", SeverityError, ref,
			fmt.Sprintf("referenced file %q does not exist in skill directory", ref)))
	}
	return diagnostics
}

func ruleCtx003(c *ruleContext) []Diagnostic {
	if c.report == nil {
		return nil
	}
	diagnostics := make([]Diagnostic, 0, len(c.report.OrphanFiles))
	for _, orphan := range c.report.OrphanFiles {
		diagnostics = append(diagnostics, c.diag("CTX-003", SeverityWarning, orphan,
			fmt.Sprintf("file %q is never referenced in SKILL.md (progressive disclosure orphan)", orphan)))
	}
	return diagnostics
}

func ruleSec001(c *ruleContext) []Diagnostic {
	if c.skill == nil {
		return nil
	}
	type fileContent struct {
		label string
		data  []byte
	}
	files := []fileContent{{label: skill.FileName, data: c.skill.Raw}}
	if c.skill.Raw == nil {
		path := c.skill.Path
		if path == "" && c.skill.Dir != "" {
			path = filepath.Join(c.skill.Dir, skill.FileName)
		}
		if data, err := os.ReadFile(path); err == nil {
			files[0].data = data
		}
	}
	if c.report != nil {
		for _, file := range c.report.Files {
			if !file.Exists || file.Binary || file.RelPath == skill.FileName {
				continue
			}
			path := filepath.Join(c.skill.Dir, filepath.FromSlash(file.RelPath))
			data, err := os.ReadFile(path)
			if err != nil {
				continue
			}
			files = append(files, fileContent{label: file.RelPath, data: data})
		}
	}

	var diagnostics []Diagnostic
	seen := make(map[string]struct{})
	for _, file := range files {
		for _, match := range secretRe.FindAllString(string(file.data), -1) {
			key := file.label + "\x00" + match
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			diagnostics = append(diagnostics, c.diag("SEC-001", SeverityError, file.label,
				fmt.Sprintf("potential hardcoded secret or local absolute path detected in %s: %s", file.label, match)))
		}
	}
	return diagnostics
}

func ruleSec002(c *ruleContext) []Diagnostic {
	if c.report == nil {
		return nil
	}
	var diagnostics []Diagnostic
	for _, file := range c.report.Files {
		if !file.Exists || file.Category != "scripts" {
			continue
		}
		if file.Executable && file.HasShebang {
			continue
		}
		diagnostics = append(diagnostics, c.diag("SEC-002", SeverityWarning, file.RelPath,
			fmt.Sprintf("script %q should have executable permissions (+x) and a #! shebang line", file.RelPath)))
	}
	return diagnostics
}

func effectiveBudgets(b config.BudgetConfig) config.BudgetConfig {
	defaults := config.Default().Skill.Lint.Budgets
	if b.DescriptionMaxTokens <= 0 {
		b.DescriptionMaxTokens = defaults.DescriptionMaxTokens
	}
	if b.BodyMaxTokens <= 0 {
		b.BodyMaxTokens = defaults.BodyMaxTokens
	}
	if b.BodyMaxLines <= 0 {
		b.BodyMaxLines = defaults.BodyMaxLines
	}
	return b
}
