package lint

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// SARIFVersion and SARIFSchema identify the emitted SARIF document.
const (
	SARIFVersion        = "2.1.0"
	SARIFSchema         = "https://json.schemastore.org/sarif-2.1.0.json"
	sarifInformationURI = "https://skill.agore.dev"
	sarifRuleHelpURI    = "https://skill.agore.dev/en/docs/reference/lint-rules"
)

// SarifLog is part of the public package API.
type SarifLog map[string]any

func sarifRule(id, name, desc, level string) map[string]any {
	return map[string]any{"id": id, "name": name, "shortDescription": map[string]any{"text": desc}, "helpUri": sarifRuleHelpURI, "defaultConfiguration": map[string]any{"level": level}}
}

var sarifRules = func() []map[string]any {
	rules := []map[string]any{
		sarifRule("SPEC-001", "ValidFrontmatter", "SKILL.md must start with valid YAML frontmatter and contain only allowed fields.", "error"),
		sarifRule("SPEC-002", "SkillNameValidity", "Frontmatter name must be lowercase, use Unicode letters, numbers, and hyphens, be at most 64 code points, and match the normalized skill directory name.", "error"),
		sarifRule("SPEC-003", "DescriptionBounds", "Description must be 1-1024 chars and compatibility at most 500 chars.", "error"),
		sarifRule("LAYOUT-001", "DiscoverableDepth", "Skill directory must be root, <name>, or skills/<name> for discovery.", "error"),
		sarifRule("TRIG-001", "TriggerDescription", "Description should state trigger conditions and be at least 40 chars.", "warning"),
		sarifRule("CTX-001", "ContextBudget", "L1/L2 token and line budgets must not be exceeded.", "warning"),
		sarifRule("CTX-002", "NoDeadReferences", "Every file referenced from SKILL.md must exist in the skill directory.", "error"),
		sarifRule("CTX-003", "NoOrphanFiles", "Every bundled file should be referenced from SKILL.md (progressive disclosure).", "warning"),
		sarifRule("SEC-001", "NoHardcodedSecrets", "No hardcoded secrets or local absolute paths in skill files.", "error"),
		sarifRule("SEC-002", "ScriptHygiene", "Scripts must have executable permissions and a shebang line.", "warning"),
	}
	sort.Slice(rules, func(i, j int) bool { return rules[i]["id"].(string) < rules[j]["id"].(string) })
	return rules
}()

func sarifIndex(id string) int {
	for i, rule := range sarifRules {
		if rule["id"] == id {
			return i
		}
	}
	return 0
}
func sarifLevel(severity string) string {
	if severity == SeverityError {
		return "error"
	}
	return "warning"
}
func sarifURI(d Diagnostic) string {
	if d.File == "" {
		return ""
	}
	uri := path.Clean(filepath.ToSlash(d.File))
	if d.SkillDir != "" && d.SkillDir != "." {
		uri = path.Join(path.Clean(filepath.ToSlash(d.SkillDir)), uri)
	}
	uri = strings.TrimPrefix(strings.TrimPrefix(uri, "./"), "/")
	if uri == "" || uri == "." {
		return ""
	}
	segments := strings.Split(uri, "/")
	for i, segment := range segments {
		segments[i] = url.PathEscape(segment)
	}
	return strings.Join(segments, "/")
}

func cloneSarifRules() []map[string]any {
	cloned := make([]map[string]any, 0, len(sarifRules))
	for _, rule := range sarifRules {
		copyRule := make(map[string]any, len(rule))
		for k, v := range rule {
			switch typed := v.(type) {
			case map[string]any:
				inner := make(map[string]any, len(typed))
				for ik, iv := range typed {
					inner[ik] = iv
				}
				copyRule[k] = inner
			default:
				copyRule[k] = v
			}
		}
		cloned = append(cloned, copyRule)
	}
	return cloned
}
func sarifFingerprint(d Diagnostic, uri string) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s\x00%s\x00%d\x00%s", d.RuleID, uri, d.Line, d.Message)))
	return hex.EncodeToString(sum[:])[:16]
}

// ToSARIF is part of the public package API.
func ToSARIF(diagnostics []Diagnostic, version string) SarifLog {
	if version == "" {
		version = "dev"
	}
	results := make([]map[string]any, 0, len(diagnostics))
	for _, d := range diagnostics {
		uri := sarifURI(d)
		text := d.Message
		if d.Skill != "" {
			text = fmt.Sprintf("[%s] %s", d.Skill, d.Message)
		}
		result := map[string]any{
			"ruleId": d.RuleID, "ruleIndex": sarifIndex(d.RuleID), "level": sarifLevel(d.Severity),
			"message":             map[string]any{"text": text},
			"partialFingerprints": map[string]any{"primaryLocationLineHash": sarifFingerprint(d, uri)},
		}
		if uri != "" {
			physical := map[string]any{"artifactLocation": map[string]any{"uri": uri}}
			if d.Line > 0 {
				col := d.Column
				if col < 1 {
					col = 1
				}
				physical["region"] = map[string]any{"startLine": d.Line, "startColumn": col}
			}
			result["locations"] = []map[string]any{{"physicalLocation": physical}}
		}
		results = append(results, result)
	}
	rules := cloneSarifRules()
	return SarifLog{
		"$schema": SARIFSchema, "version": SARIFVersion,
		"runs": []map[string]any{{
			"tool": map[string]any{"driver": map[string]any{
				"name": "agore-skill", "semanticVersion": version, "informationUri": sarifInformationURI, "rules": rules,
			}},
			"columnKind": "utf16CodeUnits", "results": results,
		}},
	}
}
