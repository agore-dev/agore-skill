package lint

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"
)

func TestToSARIFContract(t *testing.T) {
	log := ToSARIF(nil, "1.2.3")
	if log["$schema"] != SARIFSchema || log["version"] != "2.1.0" {
		t.Errorf("header = %#v", log)
	}
	runs := log["runs"].([]map[string]any)
	if len(runs) != 1 || runs[0]["columnKind"] != "utf16CodeUnits" {
		t.Fatalf("runs = %#v", runs)
	}
	driver := runs[0]["tool"].(map[string]any)["driver"].(map[string]any)
	if driver["name"] != "agore-skill" || driver["semanticVersion"] != "1.2.3" || driver["informationUri"] != "https://skill.agore.dev" {
		t.Errorf("driver = %#v", driver)
	}
	rules := driver["rules"].([]map[string]any)
	if len(rules) != 10 {
		t.Fatalf("rules = %d", len(rules))
	}
	for i, rule := range rules {
		id := rule["id"].(string)
		if i > 0 && id < rules[i-1]["id"].(string) {
			t.Errorf("rules not sorted at %d", i)
		}
		if rule["name"] == "" || rule["shortDescription"].(map[string]any)["text"] == "" || rule["helpUri"] != "https://skill.agore.dev/en/docs/reference/lint-rules" || rule["defaultConfiguration"].(map[string]any)["level"] == "" {
			t.Errorf("incomplete rule = %#v", rule)
		}
		if rule["helpUri"] != sarifRuleHelpURI {
			t.Errorf("helpUri = %v", rule["helpUri"])
		}
	}
	results := runs[0]["results"].([]map[string]any)
	if results == nil || len(results) != 0 {
		t.Errorf("empty results = %#v", results)
	}
	data, err := json.Marshal(log)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"$schema"`) || !strings.Contains(string(data), `"message"`) && strings.Contains(string(data), `"msg"`) {
		t.Errorf("unexpected schema keys: %s", data)
	}
}

func TestSARIFRealLinesAndUnnamedSkills(t *testing.T) {
	log := ToSARIF([]Diagnostic{
		{RuleID: "SEC-001", Severity: SeverityError, SkillDir: "skills/a", File: "SKILL.md", Message: "secret", Line: 5},
		{RuleID: "SPEC-001", Severity: SeverityError, SkillDir: "skills/b", File: "SKILL.md", Message: "unknown", Line: 3},
		{RuleID: "LAYOUT-001", Severity: SeverityError, SkillDir: "skills/c", File: "SKILL.md", Message: "deep"},
	}, "1")
	data, _ := json.Marshal(log)
	text := string(data)
	for _, want := range []string{`"uri":"skills/a/SKILL.md"`, `"uri":"skills/b/SKILL.md"`, `"startLine":5`, `"startLine":3`} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %s: %s", want, text)
		}
	}
	if strings.Contains(text, `"startLine":0`) || strings.Count(text, `"region"`) != 2 {
		t.Fatalf("unexpected regions: %s", text)
	}
}

func TestToSARIFResults(t *testing.T) {
	diagnostics := []Diagnostic{
		{RuleID: "CTX-002", Severity: SeverityError, Skill: "demo-skill", SkillDir: "skills/demo-skill", File: "references/missing.md", Message: "dead reference", Line: 0},
		{RuleID: "TRIG-001", Severity: SeverityWarning, Skill: "demo-skill", SkillDir: "skills/demo-skill", File: "SKILL.md", Message: "weak description", Line: 4, Column: 2},
		{RuleID: "SPEC-001", Severity: SeverityError, Skill: "root-skill", SkillDir: ".", File: ".//SKILL.md", Message: "no frontmatter", Line: 0},
		{RuleID: "SEC-002", Severity: SeverityWarning, Skill: "other-skill", File: "scripts/run.sh", Message: "missing shebang", Line: 1, Column: -1},
	}
	log := ToSARIF(diagnostics, "")
	data, err := json.Marshal(log)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if strings.Contains(text, `"msg"`) || !strings.Contains(text, `"message"`) {
		t.Fatalf("message field broken: %s", text)
	}
	if strings.Contains(text, `"startLine":0`) {
		t.Fatalf("startLine zero emitted: %s", text)
	}
	var decoded struct {
		Schema  string `json:"$schema"`
		Version string `json:"version"`
		Runs    []struct {
			ColumnKind string `json:"columnKind"`
			Tool       struct {
				Driver struct {
					SemanticVersion string `json:"semanticVersion"`
					Rules           []struct {
						ID string `json:"id"`
					} `json:"rules"`
				} `json:"driver"`
			} `json:"tool"`
			Results []struct {
				RuleID    string `json:"ruleId"`
				RuleIndex int    `json:"ruleIndex"`
				Level     string `json:"level"`
				Message   struct {
					Text string `json:"text"`
				} `json:"message"`
				Locations []struct {
					PhysicalLocation struct {
						ArtifactLocation struct {
							URI string `json:"uri"`
						} `json:"artifactLocation"`
						Region *struct {
							StartLine   int `json:"startLine"`
							StartColumn int `json:"startColumn"`
						} `json:"region"`
					} `json:"physicalLocation"`
				} `json:"locations"`
				PartialFingerprints map[string]string `json:"partialFingerprints"`
			} `json:"results"`
		} `json:"runs"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("decode SARIF: %v\n%s", err, text)
	}
	if decoded.Schema != "https://json.schemastore.org/sarif-2.1.0.json" || decoded.Version != "2.1.0" || decoded.Runs[0].ColumnKind != "utf16CodeUnits" || decoded.Runs[0].Tool.Driver.SemanticVersion != "dev" {
		t.Errorf("envelope = %#v", decoded)
	}
	for _, result := range decoded.Runs[0].Results {
		idx := result.RuleIndex
		rules := decoded.Runs[0].Tool.Driver.Rules
		if idx < 0 || idx >= len(rules) || rules[idx].ID != result.RuleID {
			t.Errorf("ruleIndex mismatch for %s: %d", result.RuleID, idx)
		}
		fp := result.PartialFingerprints["primaryLocationLineHash"]
		if !regexp.MustCompile(`^[0-9a-f]{16}$`).MatchString(fp) {
			t.Errorf("fingerprint = %q", fp)
		}
	}
	results := decoded.Runs[0].Results
	if results[0].Message.Text != "[demo-skill] dead reference" || results[0].Level != "error" {
		t.Errorf("result0 = %#v", results[0])
	}
	uri0 := results[0].Locations[0].PhysicalLocation.ArtifactLocation.URI
	if uri0 != "skills/demo-skill/references/missing.md" || results[0].Locations[0].PhysicalLocation.Region != nil {
		t.Errorf("result0 location = %q region=%#v", uri0, results[0].Locations[0].PhysicalLocation.Region)
	}
	loc1 := results[1].Locations[0].PhysicalLocation
	if loc1.ArtifactLocation.URI != "skills/demo-skill/SKILL.md" || loc1.Region == nil || loc1.Region.StartLine != 4 || loc1.Region.StartColumn != 2 {
		t.Errorf("result1 location = %#v", loc1)
	}
	if results[1].Level != "warning" {
		t.Errorf("result1 level = %q", results[1].Level)
	}
	if results[2].Locations[0].PhysicalLocation.ArtifactLocation.URI != "SKILL.md" {
		t.Errorf("root uri = %q", results[2].Locations[0].PhysicalLocation.ArtifactLocation.URI)
	}
	loc3 := results[3].Locations[0].PhysicalLocation
	if loc3.ArtifactLocation.URI != "scripts/run.sh" || loc3.Region == nil || loc3.Region.StartLine != 1 || loc3.Region.StartColumn != 1 {
		t.Errorf("result3 location = %#v", loc3)
	}
	noFile := ToSARIF([]Diagnostic{{RuleID: "SPEC-001", Severity: SeverityError, Message: "m", Line: 1}}, "1")
	raw, _ := json.Marshal(noFile)
	if strings.Contains(string(raw), "locations") {
		t.Errorf("empty file should omit locations: %s", raw)
	}
	if strings.Contains(string(raw), `"ruleIndex":`) == false {
		t.Errorf("missing ruleIndex: %s", raw)
	}
}
