package lint

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/agore-dev/agore-skill/internal/config"
	"github.com/agore-dev/agore-skill/internal/inspect"
	"github.com/agore-dev/agore-skill/internal/lint/fix"
	"github.com/agore-dev/agore-skill/internal/skill"
)

const (
	maxNameLength          = 64
	maxDescriptionLength   = 1024
	maxCompatibilityLength = 500
)

var (
	secretRe = regexp.MustCompile(`(sk-[a-zA-Z0-9]{20,}|ghp_[a-zA-Z0-9]{36}|AKIA[0-9A-Z]{16}|/Users/[a-zA-Z0-9._-]+|/home/[a-zA-Z0-9._-]+|[A-Z]:\\Users\\)`)
	triggers = []string{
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
	if c.skill.EntryMissing {
		return []Diagnostic{c.diag("SPEC-001", SeverityError, skill.FileName,
			fmt.Sprintf("%s not found in skill directory %q", skill.FileName, c.skill.Dir))}
	}
	if !c.skill.HasFrontmatter {
		return []Diagnostic{c.diag("SPEC-001", SeverityError, c.entryName(),
			fmt.Sprintf("%s must start with a valid YAML frontmatter block delimited by ---", c.entryName()))}
	}
	if len(c.skill.UnknownFields) > 0 {
		message := fmt.Sprintf("unknown frontmatter field(s) %s (allowed: name, description, license, compatibility, allowed-tools, metadata)", strings.Join(c.skill.UnknownFields, ", "))
		candidate, line, column := spec001AliasFix(c.skill)
		return []Diagnostic{c.diagWithFix("SPEC-001", SeverityError, c.entryName(), message, line, column, candidate)}
	}
	return nil
}

// spec001AliasFix offers the one unambiguous frontmatter rename: the
// underscore typo allowed_tools becomes allowed-tools. It requires the target
// key to be absent, a single unknown field, a byte-accurate plain key token,
// and a parseable result with no unknown fields left.
func spec001AliasFix(s *skill.Skill) (*fix.Fix, int, int) {
	if s == nil || !s.HasFrontmatter || len(s.UnknownFields) != 1 || s.UnknownFields[0] != "allowed_tools" {
		return nil, 0, 0
	}
	raw := rawSkillContent(s)
	if raw == nil {
		return nil, 0, 0
	}
	frontmatter, err := fix.ParseFrontmatter(raw)
	if err != nil || frontmatter.Flow() || frontmatter.HasKey("allowed-tools") {
		return nil, 0, 0
	}
	key, _, ok := frontmatter.MappingKey("allowed_tools")
	if !ok {
		return nil, 0, 0
	}
	start, end, ok := frontmatter.KeySpan(key)
	if !ok {
		return nil, 0, 0
	}
	expected := string(raw[start:end])
	if expected != "allowed_tools" {
		return nil, 0, 0
	}
	edit := fix.SpanEdit(entryFileName(s), start, end, expected, "allowed-tools")
	updated, err := fix.ApplyText(raw, []fix.Edit{edit})
	if err != nil {
		return nil, 0, 0
	}
	parsed := skill.ParseContent(updated)
	if !parsed.HasFrontmatter || len(parsed.UnknownFields) != 0 {
		return nil, 0, 0
	}
	if parsed.Frontmatter.Name != s.Frontmatter.Name ||
		parsed.Frontmatter.Description != s.Frontmatter.Description {
		return nil, 0, 0
	}
	line, column := frontmatter.NodePosition(key)
	return &fix.Fix{
		Description: `Rename frontmatter key "allowed_tools" to "allowed-tools"`,
		Edits:       []fix.Edit{edit},
	}, line, column
}

func ruleSpec002(c *ruleContext) []Diagnostic {
	if c.skill == nil {
		return nil
	}
	name := c.skill.Frontmatter.Name
	dirName := filepath.Base(c.skill.Dir)
	message := spec002Violation(name, dirName)
	if message == "" {
		return nil
	}
	candidate, line, column := spec002LowercaseFix(c.skill, dirName)
	return []Diagnostic{c.diagWithFix("SPEC-002", SeverityError, entryFileName(c.skill), message, line, column, candidate)}
}

// spec002Valid is the single validity check shared by diagnostics and
// repairs. It trims and NFKC-normalizes both the name and the directory base
// name, measures code points, and applies the Unicode name rules.
func spec002Valid(name, dirName string) bool {
	return spec002Violation(name, dirName) == ""
}

// spec002Violation returns the diagnostic message for an invalid SPEC-002
// name, or an empty string when the name is valid.
func spec002Violation(rawName, dirBase string) string {
	trimmed := strings.TrimSpace(rawName)
	if trimmed == "" {
		return "frontmatter name is required"
	}
	name := norm.NFKC.String(trimmed)
	dirName := norm.NFKC.String(dirBase)

	if count := utf8.RuneCountInString(name); count > maxNameLength {
		return fmt.Sprintf("frontmatter name %q must be at most %d characters (got %d)", name, maxNameLength, count)
	}
	if strings.ToLower(name) != name {
		return fmt.Sprintf("frontmatter name %q must be lowercase", name)
	}
	if strings.HasPrefix(name, "-") || strings.HasSuffix(name, "-") {
		return fmt.Sprintf("frontmatter name %q must not start or end with a hyphen", name)
	}
	if strings.Contains(name, "--") {
		return fmt.Sprintf("frontmatter name %q must not contain consecutive hyphens", name)
	}
	for _, r := range name {
		if !unicode.IsLetter(r) && !unicode.IsNumber(r) && r != '-' {
			return fmt.Sprintf("frontmatter name %q may contain only Unicode letters, numbers, and hyphens", name)
		}
	}
	if name != dirName {
		return fmt.Sprintf("frontmatter name %q must match directory name %q", name, dirBase)
	}
	return ""
}

// spec002LowercaseFix offers a lowercase rewrite only when the normalized
// lowercase form passes the shared SPEC-002 validation against the existing
// directory basename. The postcondition is rechecked after parsing the edited
// document, and only the name scalar is rewritten; quote style is preserved.
func spec002LowercaseFix(s *skill.Skill, dirName string) (*fix.Fix, int, int) {
	if s == nil || !s.HasFrontmatter || dirName == "" {
		return nil, 0, 0
	}
	name := s.Frontmatter.Name
	replacement, ok := nameLowercaseCandidate(name, dirName)
	if !ok {
		return nil, 0, 0
	}
	raw := rawSkillContent(s)
	if raw == nil {
		return nil, 0, 0
	}
	frontmatter, err := fix.ParseFrontmatter(raw)
	if err != nil {
		return nil, 0, 0
	}
	_, value, ok := frontmatter.MappingKey("name")
	if !ok {
		return nil, 0, 0
	}
	start, end, style, ok := frontmatter.ScalarSpan(value)
	if !ok {
		return nil, 0, 0
	}
	expected := string(raw[start:end])
	if expected != name {
		return nil, 0, 0
	}
	edit := fix.SpanEdit(entryFileName(s), start, end, expected, fix.QuoteReplacement(replacement, style))
	updated, err := fix.ApplyText(raw, []fix.Edit{edit})
	if err != nil {
		return nil, 0, 0
	}
	parsed := skill.ParseContent(updated)
	if !parsed.HasFrontmatter || parsed.Frontmatter.Name != replacement || !spec002Valid(parsed.Frontmatter.Name, dirName) {
		return nil, 0, 0
	}
	if parsed.Frontmatter.Description != s.Frontmatter.Description || !sameUnknownFields(parsed.UnknownFields, s.UnknownFields) {
		return nil, 0, 0
	}
	line, column := frontmatter.NodePosition(value)
	return &fix.Fix{
		Description: fmt.Sprintf("Lowercase frontmatter name to %q", replacement),
		Edits:       []fix.Edit{edit},
	}, line, column
}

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
	if c.skill == nil {
		return nil
	}
	description := c.skill.Frontmatter.Description
	compatibility := c.skill.Frontmatter.Compatibility
	var diagnostics []Diagnostic
	if strings.TrimSpace(description) == "" {
		diagnostics = append(diagnostics, c.diag("SPEC-003", SeverityError, c.entryName(),
			"description must not be empty"))
	}
	if count := utf8.RuneCountInString(description); count > maxDescriptionLength {
		diagnostics = append(diagnostics, c.diag("SPEC-003", SeverityError, c.entryName(),
			fmt.Sprintf("description must be at most %d characters (got %d)", maxDescriptionLength, count)))
	}
	if count := utf8.RuneCountInString(compatibility); count > maxCompatibilityLength {
		diagnostics = append(diagnostics, c.diag("SPEC-003", SeverityError, c.entryName(),
			fmt.Sprintf("compatibility must be at most %d characters (got %d)", maxCompatibilityLength, count)))
	}
	return diagnostics
}

func ruleLayout001(c *ruleContext) []Diagnostic {
	rel := "."
	if c.skill != nil && c.skill.RelPath != "" {
		rel = filepath.ToSlash(filepath.Clean(c.skill.RelPath))
	}
	if rel == "." || len(strings.Split(rel, "/")) == 2 {
		return nil
	}
	return []Diagnostic{c.diag("LAYOUT-001", SeverityError, c.entryName(),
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
	return []Diagnostic{c.diag("TRIG-001", SeverityWarning, c.entryName(),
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
	return []Diagnostic{c.diag("CTX-001", SeverityWarning, c.entryName(),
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
			fmt.Sprintf("file %q is never referenced in %s (progressive disclosure orphan)", orphan, c.entryName())))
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
	files := []fileContent{{label: c.entryName(), data: c.skill.Raw}}
	if c.skill.Raw == nil {
		path := c.skill.Path
		if path == "" && c.skill.Dir != "" {
			path = filepath.Join(c.skill.Dir, c.entryName())
		}
		if data, err := os.ReadFile(path); err == nil {
			files[0].data = data
		}
	}
	if c.report != nil {
		for _, file := range c.report.Files {
			if !file.Exists || file.Binary || file.RelPath == c.entryName() {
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
		message := fmt.Sprintf("script %q should have executable permissions (+x) and a #! shebang line", file.RelPath)
		diagnostics = append(diagnostics, c.diagWithFix("SEC-002", SeverityWarning, file.RelPath, message, 0, 0, sec002ChmodFix(c.skill, file)))
	}
	return diagnostics
}

// sec002ChmodFix adds the execute bits for a script that already has a shebang
// but lacks +x. A missing shebang is never invented, and Windows has no POSIX
// execute bits, so both cases yield no candidate.
func sec002ChmodFix(s *skill.Skill, file inspect.FileStat) *fix.Fix {
	if runtime.GOOS == "windows" || s == nil || !file.HasShebang || file.Executable {
		return nil
	}
	if _, err := fix.ResolveTarget(s.Dir, file.RelPath); err != nil {
		return nil
	}
	return &fix.Fix{
		Description: fmt.Sprintf("Add executable permissions to %s", file.RelPath),
		Edits:       []fix.Edit{fix.ChmodEdit(file.RelPath, 0o111)},
	}
}

func rawSkillContent(s *skill.Skill) []byte {
	if s == nil {
		return nil
	}
	if s.Raw != nil {
		return s.Raw
	}
	path := s.Path
	if path == "" && s.Dir != "" {
		path = filepath.Join(s.Dir, skill.FileName)
	}
	if path == "" {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return data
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

func sameUnknownFields(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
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
