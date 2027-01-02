package lint

import (
	"fmt"
	"github.com/agore-dev/agore-skill/internal/skill"
	"golang.org/x/text/unicode/norm"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	maxNameLength          = 64
	maxDescriptionLength   = 1024
	maxCompatibilityLength = 500
)

var (
	secretRe            = regexp.MustCompile(`(sk-(?:(?:proj|svcacct|admin|ant)-[a-zA-Z0-9_-]{20,}|[a-zA-Z0-9]{20,})|github_pat_[a-zA-Z0-9_]{20,}|ghp_[a-zA-Z0-9]{36}|AKIA[0-9A-Z]{16}|/Users/[a-zA-Z0-9._-]+|/home/[a-zA-Z0-9._-]+|[A-Z]:\\Users\\[a-zA-Z0-9._-]+)`)
	secretPlaceholderRe = regexp.MustCompile(`(?i)(?:your|example|placeholder|sample|dummy|changeme|change[-_]?me|replace[-_]?me|fake|redacted|xxxx|key[-_]?here|token[-_]?here)`)
	asciiTrigger        = regexp.MustCompile(`(?i)\b(?:use when|use this|trigger|when the user|when working|applies when|for)\b`)
)

func frontmatterLine(s *skill.Skill, key string) int {
	if s != nil && s.FieldLines != nil {
		if line, ok := s.FieldLines[key]; ok && line > 0 {
			return line
		}
	}
	fmLines, _, ok := splitFrontmatter(rawSkillContent(s))
	if !ok {
		return 1
	}
	for i, line := range fmLines {
		if topLevelKeyLine(trimLineEOL(line), key) {
			return i + 1
		}
	}
	return 1
}

func ruleSpec001(c *ruleContext) []Diagnostic {
	entry := c.entryName()
	if c.skill.EntryMissing {
		return []Diagnostic{c.diag("SPEC-001", SeverityError, skill.FileName, fmt.Sprintf("%s not found in skill directory %q", skill.FileName, c.skill.Dir))}
	}
	if !c.skill.HasFrontmatter {
		message := fmt.Sprintf("%s must start with a valid YAML frontmatter block delimited by ---", entry)
		if c.skill.FrontmatterErr != nil {
			message += ": " + c.skill.FrontmatterErr.Error()
		}
		return []Diagnostic{c.diagAt("SPEC-001", SeverityError, entry, message, 1)}
	}
	if len(c.skill.UnknownFields) > 0 {
		return []Diagnostic{c.diagAt("SPEC-001", SeverityError, entry,
			fmt.Sprintf("unknown frontmatter field(s) %s (allowed: name, description, license, compatibility, allowed-tools, metadata)", strings.Join(c.skill.UnknownFields, ", ")), frontmatterLine(c.skill, c.skill.UnknownFields[0]))}
	}
	return nil
}

func ruleSpec002(c *ruleContext) []Diagnostic {
	if c.skill == nil {
		return nil
	}
	name, dirName := c.skill.Frontmatter.Name, filepath.Base(c.skill.Dir)
	messages := spec002Violations(name, dirName)
	if len(messages) == 0 {
		return nil
	}
	line := frontmatterLine(c.skill, "name")
	diagnostics := make([]Diagnostic, 0, len(messages))
	for _, message := range messages {
		diagnostics = append(diagnostics, c.diagAt("SPEC-002", SeverityError, entryFileName(c.skill), message, line))
	}
	return diagnostics
}

// spec002Violations reports every naming rule violation for diagnostics.
func spec002Violations(rawName, dirBase string) []string {
	trimmed := strings.TrimSpace(rawName)
	if trimmed == "" {
		return []string{"frontmatter name is required"}
	}
	var messages []string
	for _, msg := range skill.ValidateNameErrors(trimmed) {
		messages = append(messages, strings.Replace(msg, "skill name", "frontmatter name", 1))
	}
	name, dirName := norm.NFKC.String(trimmed), norm.NFKC.String(dirBase)
	if name != dirName {
		messages = append(messages, fmt.Sprintf("frontmatter name %q must match directory name %q", name, dirBase))
	}
	return messages
}

func spec002Valid(name, dirName string) bool { return len(spec002Violations(name, dirName)) == 0 }

// nameLowercaseCandidate is the single decision point for a name-case fix. It
// derives the replacement from the trimmed, NFKC-normalized name and accepts
// it only when lowercasing changes it and the result passes SPEC-002.
func nameLowercaseCandidate(name, dirName string) (string, bool) {
	normalized := norm.NFKC.String(strings.TrimSpace(name))
	lower := strings.ToLower(normalized)
	if lower == normalized || !spec002Valid(lower, dirName) {
		return "", false
	}
	return lower, true
}

func ruleSpec003(c *ruleContext) []Diagnostic {
	desc, compat := c.skill.Frontmatter.Description, c.skill.Frontmatter.Compatibility
	var diagnostics []Diagnostic
	if strings.TrimSpace(desc) == "" {
		diagnostics = append(diagnostics, c.diagAt("SPEC-003", SeverityError, c.entryName(), "description must not be empty", frontmatterLine(c.skill, "description")))
	}
	if count := utf8.RuneCountInString(desc); count > maxDescriptionLength {
		diagnostics = append(diagnostics, c.diagAt("SPEC-003", SeverityError, c.entryName(),
			fmt.Sprintf("description must be at most %d characters (got %d)", maxDescriptionLength, count), frontmatterLine(c.skill, "description")))
	}
	if count := utf8.RuneCountInString(compat); count > maxCompatibilityLength {
		diagnostics = append(diagnostics, c.diagAt("SPEC-003", SeverityError, c.entryName(),
			fmt.Sprintf("compatibility must be at most %d characters (got %d)", maxCompatibilityLength, count), frontmatterLine(c.skill, "compatibility")))
	}
	return diagnostics
}

func ruleLayout001(c *ruleContext) []Diagnostic {
	rel := "."
	if c.skill != nil && c.skill.RelPath != "" {
		rel = filepath.ToSlash(filepath.Clean(c.skill.RelPath))
	}
	if rel == "." || len(strings.Split(rel, "/")) <= 2 {
		return nil
	}
	return []Diagnostic{c.diag("LAYOUT-001", SeverityError, c.entryName(),
		fmt.Sprintf("skill directory %q is nested too deeply for skills.sh discovery (use root, <name>, or skills/<name>)", rel))}
}

func ruleTrig001(c *ruleContext) []Diagnostic {
	description := strings.TrimSpace(c.skill.Frontmatter.Description)
	hasTrigger := asciiTrigger.MatchString(description) || strings.Contains(description, "适用于") || strings.Contains(description, "当")
	if utf8.RuneCountInString(description) >= 40 && hasTrigger {
		return nil
	}
	return []Diagnostic{c.diagAt("TRIG-001", SeverityWarning, c.entryName(), `description should clearly state trigger conditions (e.g., "Use when...") and be at least 40 chars`, frontmatterLine(c.skill, "description"))}
}

func ruleCtx001(c *ruleContext) []Diagnostic {
	if c.report == nil {
		return nil
	}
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
	if c.report.L1Tokens <= b.DescriptionMaxTokens && c.report.L2Tokens <= b.BodyMaxTokens && c.report.L2Lines <= b.BodyMaxLines {
		return nil
	}
	return []Diagnostic{c.diag("CTX-001", SeverityWarning, c.entryName(),
		fmt.Sprintf("context budget exceeded: L1=%d/%d tokens, L2=%d/%d tokens (%d/%d lines)", c.report.L1Tokens, b.DescriptionMaxTokens, c.report.L2Tokens, b.BodyMaxTokens, c.report.L2Lines, b.BodyMaxLines))}
}

func ctxItems(c *ruleContext, ruleID, severity, format string, items []string) []Diagnostic {
	if c.report == nil {
		return nil
	}
	diagnostics := make([]Diagnostic, 0, len(items))
	for _, item := range items {
		diagnostics = append(diagnostics, c.diag(ruleID, severity, item, fmt.Sprintf(format, item)))
	}
	return diagnostics
}

func ruleCtx002(c *ruleContext) []Diagnostic {
	if c.report != nil {
		return ctxItems(c, "CTX-002", SeverityError, "referenced file %q does not exist in skill directory", c.report.BrokenRefs)
	}
	return nil
}

func ruleCtx003(c *ruleContext) []Diagnostic {
	if c.report != nil {
		return ctxItems(c, "CTX-003", SeverityWarning, fmt.Sprintf("file %%q is never referenced in %s (progressive disclosure orphan)", c.entryName()), c.report.OrphanFiles)
	}
	return nil
}

// redactMatch masks secrets and local usernames so diagnostics never leak
// credentials or personal paths into terminals, JSON, or SARIF.
func redactMatch(match string) string {
	lower := strings.ToLower(match)
	for _, prefix := range []string{"sk-proj-", "sk-svcacct-", "sk-admin-", "sk-ant-", "sk-", "github_pat_", "ghp_", "akia"} {
		if strings.HasPrefix(lower, prefix) {
			return match[:len(prefix)] + "****"
		}
	}
	switch {
	case strings.HasPrefix(match, "/Users/"):
		return "/Users/<redacted>"
	case strings.HasPrefix(match, "/home/"):
		return "/home/<redacted>"
	case len(match) >= len(`C:\Users\`) && strings.EqualFold(match[:len(`C:\Users\`)], `C:\Users\`):
		return `C:\Users\<redacted>`
	}
	return "****"
}

func ruleSec001(c *ruleContext) []Diagnostic {
	type pair struct {
		label string
		data  []byte
	}
	entry := entryFileName(c.skill)
	raw := c.skill.Raw
	if raw == nil {
		p := c.skill.Path
		if p == "" && c.skill.Dir != "" {
			p = filepath.Join(c.skill.Dir, entry)
		}
		raw, _ = os.ReadFile(p)
	}
	files := []pair{{entry, raw}}
	if c.report != nil {
		for _, f := range c.report.Files {
			if !f.Exists || f.Binary || f.RelPath == entry {
				continue
			}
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
		line, cursor := 1, 0
		for _, loc := range secretRe.FindAllStringIndex(content, -1) {
			match := content[loc[0]:loc[1]]
			if isPlaceholderSecret(match) {
				continue
			}
			key := f.label + "\x00" + match
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			line += strings.Count(content[cursor:loc[0]], "\n")
			cursor = loc[0]
			diagnostics = append(diagnostics, c.diagAt("SEC-001", SeverityError, f.label,
				fmt.Sprintf("potential hardcoded secret or local absolute path detected in %s: %s", f.label, redactMatch(match)), line))
		}
	}
	return diagnostics
}

func isPlaceholderSecret(match string) bool {
	lower := strings.ToLower(match)
	credential := strings.HasPrefix(lower, "sk-") || strings.HasPrefix(lower, "github_pat_") || strings.HasPrefix(lower, "ghp_") || strings.HasPrefix(lower, "akia")
	if !credential {
		return false
	}
	if secretPlaceholderRe.MatchString(lower) {
		return true
	}
	run, previous := 0, rune(0)
	for _, r := range lower {
		if r == previous {
			run++
		} else {
			previous, run = r, 1
		}
		if run >= 8 {
			return true
		}
	}
	return false
}

func ruleSec002(c *ruleContext) []Diagnostic {
	if c.report == nil {
		return nil
	}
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
	if s == nil {
		return skill.FileName
	}
	if s.FileName != "" {
		return s.FileName
	}
	if s.Path != "" {
		return filepath.Base(s.Path)
	}
	return skill.FileName
}
