package lint

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestToSARIFDocument(t *testing.T) {
	log := ToSARIF(nil, nil)
	if log.Version != "2.1.0" {
		t.Errorf("version = %q", log.Version)
	}
	if !strings.Contains(log.Schema, "sarif-schema-2.1.0.json") {
		t.Errorf("$schema = %q", log.Schema)
	}
	if len(log.Runs) != 1 {
		t.Fatalf("runs = %#v", log.Runs)
	}
	driver := log.Runs[0].Tool.Driver
	if driver.Name != "agore-skill" {
		t.Errorf("driver name = %q", driver.Name)
	}
	if driver.InformationURI != "https://github.com/agore-dev/agore-skill" {
		t.Errorf("informationUri = %q", driver.InformationURI)
	}
	if len(driver.Rules) != 10 {
		t.Fatalf("rules = %d, want 10", len(driver.Rules))
	}
	for _, rule := range driver.Rules {
		if rule.ID == "" || rule.Name == "" || rule.ShortDescription.Text == "" || rule.HelpURI == "" {
			t.Errorf("incomplete rule: %#v", rule)
		}
	}
	if log.Runs[0].Results == nil || len(log.Runs[0].Results) != 0 {
		t.Errorf("empty diagnostics should produce an empty results array: %#v", log.Runs[0].Results)
	}

	data, err := json.Marshal(log)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("SARIF log is not valid JSON: %v", err)
	}
	if _, ok := decoded["$schema"]; !ok {
		t.Errorf("missing $schema key: %s", data)
	}
}

func TestToSARIFResults(t *testing.T) {
	cases := []struct {
		name        string
		diagnostic  Diagnostic
		skillDirs   map[string]string
		wantLevel   string
		wantMessage string
		wantURI     string
	}{
		{
			name: "error maps to error level with repo-relative URI",
			diagnostic: Diagnostic{
				RuleID:   "CTX-002",
				Severity: SeverityError,
				Skill:    "demo-skill",
				File:     "references/missing.md",
				Message:  `referenced file "references/missing.md" does not exist in skill directory`,
			},
			skillDirs:   map[string]string{"demo-skill": "skills/demo-skill"},
			wantLevel:   "error",
			wantMessage: `[demo-skill] referenced file "references/missing.md" does not exist in skill directory`,
			wantURI:     "skills/demo-skill/references/missing.md",
		},
		{
			name: "warning maps to warning level",
			diagnostic: Diagnostic{
				RuleID:   "TRIG-001",
				Severity: SeverityWarning,
				Skill:    "demo-skill",
				File:     "SKILL.md",
				Message:  "weak description",
			},
			skillDirs:   map[string]string{"demo-skill": "skills/demo-skill"},
			wantLevel:   "warning",
			wantMessage: "[demo-skill] weak description",
			wantURI:     "skills/demo-skill/SKILL.md",
		},
		{
			name: "root skill keeps plain file path",
			diagnostic: Diagnostic{
				RuleID:   "SPEC-001",
				Severity: SeverityError,
				Skill:    "root-skill",
				File:     "SKILL.md",
				Message:  "no frontmatter",
			},
			skillDirs:   map[string]string{"root-skill": "."},
			wantLevel:   "error",
			wantMessage: "[root-skill] no frontmatter",
			wantURI:     "SKILL.md",
		},
		{
			name: "skill without directory keeps skill-relative path",
			diagnostic: Diagnostic{
				RuleID:   "SEC-002",
				Severity: SeverityWarning,
				Skill:    "other-skill",
				File:     "scripts/run.sh",
				Message:  "missing shebang",
			},
			skillDirs:   map[string]string{},
			wantLevel:   "warning",
			wantMessage: "[other-skill] missing shebang",
			wantURI:     "scripts/run.sh",
		},
		{
			name: "empty skill name leaves message untouched",
			diagnostic: Diagnostic{
				RuleID:   "SPEC-001",
				Severity: SeverityError,
				File:     "SKILL.md",
				Message:  "no frontmatter",
			},
			wantLevel:   "error",
			wantMessage: "no frontmatter",
			wantURI:     "SKILL.md",
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			log := ToSARIF([]Diagnostic{tc.diagnostic}, tc.skillDirs)
			results := log.Runs[0].Results
			if len(results) != 1 {
				t.Fatalf("results = %#v", results)
			}
			result := results[0]
			if result.RuleID != tc.diagnostic.RuleID {
				t.Errorf("ruleId = %q", result.RuleID)
			}
			if result.Level != tc.wantLevel {
				t.Errorf("level = %q, want %q", result.Level, tc.wantLevel)
			}
			if result.Message.Text != tc.wantMessage {
				t.Errorf("msg.text = %q, want %q", result.Message.Text, tc.wantMessage)
			}
			if len(result.Locations) != 1 {
				t.Fatalf("locations = %#v", result.Locations)
			}
			uri := result.Locations[0].PhysicalLocation.ArtifactLocation.URI
			if uri != tc.wantURI {
				t.Errorf("uri = %q, want %q", uri, tc.wantURI)
			}
		})
	}
}

func TestToSARIFEmptyFileOmitsLocations(t *testing.T) {
	diagnostics := []Diagnostic{{
		RuleID:   "SPEC-001",
		Severity: SeverityError,
		Skill:    "demo-skill",
		Message:  "no frontmatter",
	}}
	log := ToSARIF(diagnostics, map[string]string{"demo-skill": "skills/demo-skill"})
	result := log.Runs[0].Results[0]
	if result.Locations != nil {
		t.Errorf("locations = %#v, want omitted", result.Locations)
	}
	data, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "locations") {
		t.Errorf("locations should be omitted: %s", data)
	}
}

func TestToSARIFMarshalsSchemaKeys(t *testing.T) {
	diagnostics := []Diagnostic{{
		RuleID:   "CTX-002",
		Severity: SeverityError,
		Skill:    "demo-skill",
		File:     "references/missing.md",
		Message:  "dead reference",
	}}
	data, err := json.Marshal(ToSARIF(diagnostics, map[string]string{"demo-skill": "skills/demo-skill"}))
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{`"$schema"`, `"version"`, `"runs"`, `"tool"`, `"driver"`, `"rules"`, `"shortDescription"`, `"helpUri"`, `"results"`, `"ruleId"`, `"level"`, `"msg"`, `"locations"`, `"physicalLocation"`, `"artifactLocation"`, `"uri"`} {
		if !strings.Contains(string(data), key) {
			t.Errorf("missing key %s in %s", key, data)
		}
	}
}
