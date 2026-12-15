package lint

import (
	"fmt"
	"path/filepath"
	"strings"
)

// SARIF 2.1.0 constants for the agore-skill tool descriptor.
const (
	SARIFVersion        = "2.1.0"
	SARIFSchema         = "https://raw.githubusercontent.com/oasis-tcs/sarif-spec/master/Schemata/sarif-schema-2.1.0.json"
	sarifInformationURI = "https://github.com/agore-dev/agore-skill"
	sarifRuleHelpURI    = "https://skill.agore.dev/en/docs/user/reference/lint-rules"
)

// SarifLog is the root of a SARIF 2.1.0 document.
type SarifLog struct {
	Schema  string     `json:"$schema"`
	Version string     `json:"version"`
	Runs    []SarifRun `json:"runs"`
}

// SarifRun is a single analysis run.
type SarifRun struct {
	Tool    SarifTool     `json:"tool"`
	Results []SarifResult `json:"results"`
}

// SarifTool describes the tool that produced the run.
type SarifTool struct {
	Driver SarifDriver `json:"driver"`
}

// SarifDriver describes the primary analysis component.
type SarifDriver struct {
	Name           string      `json:"name"`
	InformationURI string      `json:"informationUri"`
	Rules          []SarifRule `json:"rules"`
}

// SarifRule is one reporting descriptor in tool.driver.rules.
type SarifRule struct {
	ID               string       `json:"id"`
	Name             string       `json:"name"`
	ShortDescription SarifMessage `json:"shortDescription"`
	HelpURI          string       `json:"helpUri,omitempty"`
}

// SarifMessage is a plain-text message object.
type SarifMessage struct {
	Text string `json:"text"`
}

// SarifResult is one diagnostic in the run.
type SarifResult struct {
	RuleID    string          `json:"ruleId"`
	Level     string          `json:"level"`
	Message   SarifMessage    `json:"msg"`
	Locations []SarifLocation `json:"locations,omitempty"`
}

// SarifLocation wraps the physical location of a result.
type SarifLocation struct {
	PhysicalLocation SarifPhysicalLocation `json:"physicalLocation"`
}

// SarifPhysicalLocation points at an artifact.
type SarifPhysicalLocation struct {
	ArtifactLocation SarifArtifactLocation `json:"artifactLocation"`
}

// SarifArtifactLocation is a URI reference to a file.
type SarifArtifactLocation struct {
	URI string `json:"uri"`
}

// sarifRules documents every rule in tool.driver.rules.
var sarifRules = []SarifRule{
	{ID: "SPEC-001", Name: "ValidFrontmatter", ShortDescription: SarifMessage{Text: "SKILL.md must start with valid YAML frontmatter and contain only allowed fields."}, HelpURI: sarifRuleHelpURI},
	{ID: "SPEC-002", Name: "SkillNameValidity", ShortDescription: SarifMessage{Text: "Frontmatter name must be lowercase, use Unicode letters, numbers, and hyphens, be at most 64 code points, and match the normalized skill directory name."}, HelpURI: sarifRuleHelpURI},
	{ID: "SPEC-003", Name: "DescriptionBounds", ShortDescription: SarifMessage{Text: "Description must be 1-1024 chars and compatibility at most 500 chars."}, HelpURI: sarifRuleHelpURI},
	{ID: "LAYOUT-001", Name: "DiscoverableDepth", ShortDescription: SarifMessage{Text: "Skill directory must be the workspace root or exactly one level deep for skills.sh discovery."}, HelpURI: sarifRuleHelpURI},
	{ID: "TRIG-001", Name: "TriggerDescription", ShortDescription: SarifMessage{Text: "Description should state trigger conditions and be at least 40 chars."}, HelpURI: sarifRuleHelpURI},
	{ID: "CTX-001", Name: "ContextBudget", ShortDescription: SarifMessage{Text: "L1/L2 token and line budgets must not be exceeded."}, HelpURI: sarifRuleHelpURI},
	{ID: "CTX-002", Name: "NoDeadReferences", ShortDescription: SarifMessage{Text: "Every file referenced from SKILL.md must exist in the skill directory."}, HelpURI: sarifRuleHelpURI},
	{ID: "CTX-003", Name: "NoOrphanFiles", ShortDescription: SarifMessage{Text: "Every bundled file should be referenced from SKILL.md (progressive disclosure)."}, HelpURI: sarifRuleHelpURI},
	{ID: "SEC-001", Name: "NoHardcodedSecrets", ShortDescription: SarifMessage{Text: "No hardcoded secrets or local absolute paths in skill files."}, HelpURI: sarifRuleHelpURI},
	{ID: "SEC-002", Name: "ScriptHygiene", ShortDescription: SarifMessage{Text: "Scripts must have executable permissions and a shebang line."}, HelpURI: sarifRuleHelpURI},
}

// ToSARIF converts diagnostics into a SARIF 2.1.0 log with a single run,
// suitable for github/codeql-action/upload-sarif. skillDirs maps a
// diagnostic's Skill value to the skill directory relative to the workspace
// root (forward slashes, "." for the root) so result URIs are
// repo-root-relative; diagnostics for skills missing from the map keep their
// skill-relative file path. Diagnostics with an empty File emit no locations.
func ToSARIF(diagnostics []Diagnostic, skillDirs map[string]string) SarifLog {
	results := make([]SarifResult, 0, len(diagnostics))
	for _, d := range diagnostics {
		text := d.Message
		if d.Skill != "" {
			text = fmt.Sprintf("[%s] %s", d.Skill, d.Message)
		}
		results = append(results, SarifResult{
			RuleID:    d.RuleID,
			Level:     sarifLevel(d.Severity),
			Message:   SarifMessage{Text: text},
			Locations: sarifLocations(d, skillDirs),
		})
	}
	return SarifLog{
		Schema:  SARIFSchema,
		Version: SARIFVersion,
		Runs: []SarifRun{{
			Tool: SarifTool{Driver: SarifDriver{
				Name:           "agore-skill",
				InformationURI: sarifInformationURI,
				Rules:          sarifRules,
			}},
			Results: results,
		}},
	}
}

func sarifLevel(severity string) string {
	if severity == SeverityError {
		return "error"
	}
	return "warning"
}

func sarifLocations(d Diagnostic, skillDirs map[string]string) []SarifLocation {
	uri := filepath.ToSlash(d.File)
	if uri == "" {
		return nil
	}
	if dir, ok := skillDirs[d.Skill]; ok {
		dir = filepath.ToSlash(dir)
		if dir != "" && dir != "." {
			uri = strings.TrimSuffix(dir, "/") + "/" + uri
		}
	}
	return []SarifLocation{{
		PhysicalLocation: SarifPhysicalLocation{
			ArtifactLocation: SarifArtifactLocation{URI: uri},
		},
	}}
}
