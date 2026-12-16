package lint
import (
	"fmt"
	"github.com/agore-dev/agore-skill/internal/skill"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"
)
var (
	kebabCaseRe  = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	secretRe     = regexp.MustCompile(`(sk-[a-zA-Z0-9]{20,}|ghp_[a-zA-Z0-9]{36}|AKIA[0-9A-Z]{16}|/Users/[a-zA-Z0-9._-]+|/home/[a-zA-Z0-9._-]+|[A-Z]:\\Users\\)`)
	asciiTrigger = regexp.MustCompile(`(?i)\b(?:use when|use this|trigger|when the user|when working|applies when|for)\b`)
)
func frontmatterLine(s *skill.Skill, key string) int {
	fmLines, _, ok := splitFrontmatter(rawSkillContent(s))
	if !ok { return 1 }
	for i, line := range fmLines {
		if topLevelKeyLine(trimLineEOL(line), key) { return i + 1 }
	}
	return 1
}
func ruleSpec001(c *ruleContext) []Diagnostic {
	if !c.skill.HasFrontmatter { return []Diagnostic{c.diagAt("SPEC-001", SeverityError, skill.FileName, "SKILL.md must start with a valid YAML frontmatter block delimited by ---", 1)} }
	if len(c.skill.UnknownFields) > 0 {
		return []Diagnostic{c.diagAt("SPEC-001", SeverityError, entryFileName(c.skill),
			fmt.Sprintf("unknown frontmatter field(s) %s (allowed: name, description, license, compatibility, allowed-tools, metadata)", strings.Join(c.skill.UnknownFields, ", ")), frontmatterLine(c.skill, c.skill.UnknownFields[0]))}
	}
	return nil
}
func ruleSpec002(c *ruleContext) []Diagnostic {
	name, dirName := c.skillName(), filepath.Base(c.skill.Dir)
	if spec002Valid(name, dirName) { return nil }
	return []Diagnostic{c.diagAt("SPEC-002", SeverityError, entryFileName(c.skill),
		fmt.Sprintf("frontmatter name %q must be kebab-case (1-64 chars) and match directory name %q", name, dirName), frontmatterLine(c.skill, "name"))}
}
func spec002Valid(name, dirName string) bool {
	return name != "" && len(name) <= 64 && kebabCaseRe.MatchString(name) && name == dirName
}
func ruleSpec003(c *ruleContext) []Diagnostic {
	desc := c.skill.Frontmatter.Description
	trimmed := strings.TrimSpace(desc)
	descLen, rawDescLen := utf8.RuneCountInString(trimmed), utf8.RuneCountInString(desc)
	compatLen := utf8.RuneCountInString(c.skill.Frontmatter.Compatibility)
	var parts []string
	line := 0
	if trimmed == "" {
		parts = append(parts, fmt.Sprintf("description must be 1-1024 chars (got %d)", descLen))
		line = frontmatterLine(c.skill, "description")
	} else if rawDescLen > 1024 {
		parts = append(parts, fmt.Sprintf("description must be 1-1024 chars (got %d)", rawDescLen))
		line = frontmatterLine(c.skill, "description")
	}
	if compatLen > 500 {
		parts = append(parts, fmt.Sprintf("compatibility must be <= 500 chars (got %d)", compatLen))
		if line == 0 { line = frontmatterLine(c.skill, "compatibility") }
	}
	if len(parts) == 0 { return nil }
	return []Diagnostic{c.diagAt("SPEC-003", SeverityError, skill.FileName, strings.Join(parts, "; "), line)}
}
func ruleLayout001(c *ruleContext) []Diagnostic {
	rel := "."
	if c.skill != nil && c.skill.RelPath != "" {
		rel = filepath.ToSlash(filepath.Clean(c.skill.RelPath))
	}
	if rel == "." || len(strings.Split(rel, "/")) <= 2 { return nil }
	return []Diagnostic{c.diag("LAYOUT-001", SeverityError, skill.FileName,
		fmt.Sprintf("skill directory %q is nested too deeply for skills.sh discovery (use root, <name>, or skills/<name>)", rel))}
}
func ruleTrig001(c *ruleContext) []Diagnostic {
	description := strings.TrimSpace(c.skill.Frontmatter.Description)
	hasTrigger := asciiTrigger.MatchString(description) || strings.Contains(description, "适用于") || strings.Contains(description, "当")
	if utf8.RuneCountInString(description) >= 40 && hasTrigger { return nil }
	return []Diagnostic{c.diagAt("TRIG-001", SeverityWarning, skill.FileName, `description should clearly state trigger conditions (e.g., "Use when...") and be at least 40 chars`, frontmatterLine(c.skill, "description"))}
}
func ruleCtx001(c *ruleContext) []Diagnostic {
	if c.report == nil { return nil }
	b := c.cfg.Budgets
	if b.DescriptionMaxTokens <= 0 {
		b.DescriptionMaxTokens = 120
	}
	if b.BodyMaxTokens <= 0 {
		b.BodyMaxTokens = 2500
	}
	if b.BodyMaxLines <= 0 {
		b.BodyMaxLines = 300
	}
	if c.report.L1Tokens <= b.DescriptionMaxTokens && c.report.L2Tokens <= b.BodyMaxTokens && c.report.L2Lines <= b.BodyMaxLines { return nil }
	return []Diagnostic{c.diag("CTX-001", SeverityWarning, skill.FileName,
		fmt.Sprintf("context budget exceeded: L1=%d/%d tokens, L2=%d/%d tokens (%d/%d lines)", c.report.L1Tokens, b.DescriptionMaxTokens, c.report.L2Tokens, b.BodyMaxTokens, c.report.L2Lines, b.BodyMaxLines))}
}
func ctxItems(c *ruleContext, ruleID, severity, format string, items []string) []Diagnostic {
	if c.report == nil { return nil }
	diagnostics := make([]Diagnostic, 0, len(items))
	for _, item := range items {
		diagnostics = append(diagnostics, c.diag(ruleID, severity, item, fmt.Sprintf(format, item)))
	}
	return diagnostics
}
func ruleCtx002(c *ruleContext) []Diagnostic {
	if c.report != nil { return ctxItems(c, "CTX-002", SeverityError, "referenced file %q does not exist in skill directory", c.report.BrokenRefs) }
	return nil
}
func ruleCtx003(c *ruleContext) []Diagnostic {
	if c.report != nil { return ctxItems(c, "CTX-003", SeverityWarning, "file %q is never referenced in SKILL.md (progressive disclosure orphan)", c.report.OrphanFiles) }
	return nil
}
func ruleSec001(c *ruleContext) []Diagnostic {
	type pair struct {
		label string
		data  []byte
	}
	raw := c.skill.Raw
	if raw == nil {
		p := c.skill.Path
		if p == "" && c.skill.Dir != "" {
			p = filepath.Join(c.skill.Dir, skill.FileName)
		}
		raw, _ = os.ReadFile(p)
	}
	files := []pair{{skill.FileName, raw}}
	if c.report != nil {
		for _, f := range c.report.Files {
			if !f.Exists || f.Binary || f.RelPath == skill.FileName { continue }
			data := f.Content
			if data == nil {
				data, _ = os.ReadFile(filepath.Join(c.skill.Dir, filepath.FromSlash(f.RelPath)))
			}
			if data != nil {
				files = append(files, pair{f.RelPath, data})
			}
		}
	}
	diagnostics := []Diagnostic{}
	seen := map[string]struct{}{}
	for _, f := range files {
		content := string(f.data)
		for _, loc := range secretRe.FindAllStringIndex(content, -1) {
			match := content[loc[0]:loc[1]]
			key := f.label + "\x00" + match
			if _, ok := seen[key]; ok { continue }
			seen[key] = struct{}{}
			line := 1 + strings.Count(content[:loc[0]], "\n")
			diagnostics = append(diagnostics, c.diagAt("SEC-001", SeverityError, f.label,
				fmt.Sprintf("potential hardcoded secret or local absolute path detected in %s: %s", f.label, match), line))
		}
	}
	return diagnostics
}
func ruleSec002(c *ruleContext) []Diagnostic {
	if c.report == nil { return nil }
	var diagnostics []Diagnostic
	for _, f := range c.report.Files {
		if f.Exists && f.Category == "scripts" && (!f.Executable || !f.HasShebang) {
			diagnostics = append(diagnostics, c.diag("SEC-002", SeverityWarning, f.RelPath,
				fmt.Sprintf("script %q should have executable permissions (+x) and a #! shebang line", f.RelPath)))
		}
	}
	return diagnostics
}
func entryFileName(s *skill.Skill) string {
	if s == nil || s.Path == "" { return skill.FileName }
	return filepath.Base(s.Path)
}
