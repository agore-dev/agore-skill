package lint

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/agore-dev/agore-skill/internal/inspect"
	"github.com/agore-dev/agore-skill/internal/lint/fix"
	"github.com/agore-dev/agore-skill/internal/skill"
)

func writeSkill(t *testing.T, name string, content []byte) *skill.Skill {
	t.Helper()
	dir := filepath.Join(t.TempDir(), name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), content, 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := skill.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	s.RelPath = "skills/" + name
	return s
}

func lintLoaded(t *testing.T, s *skill.Skill) []Diagnostic {
	t.Helper()
	report := baseReport(t, s)
	return Lint(s, report, defaultLintConfig())
}

func applyFixEdit(t *testing.T, s *skill.Skill, diagnostic Diagnostic) []byte {
	t.Helper()
	if diagnostic.Fix == nil || len(diagnostic.Fix.Edits) != 1 {
		t.Fatalf("diagnostic has no single edit: %#v", diagnostic)
	}
	updated, err := fix.ApplyText(s.Raw, diagnostic.Fix.Edits)
	if err != nil {
		t.Fatal(err)
	}
	return updated
}

func rereadSkill(t *testing.T, s *skill.Skill, content []byte) *skill.Skill {
	t.Helper()
	if err := os.WriteFile(s.Path, content, 0o644); err != nil {
		t.Fatal(err)
	}
	reloaded, err := skill.Load(s.Dir)
	if err != nil {
		t.Fatal(err)
	}
	reloaded.RelPath = s.RelPath
	return reloaded
}

func TestSpec001AliasFix(t *testing.T) {
	content := []byte("---\nname: alias-skill\ndescription: " + validDescription + "\nallowed_tools: bash   # keep this comment\nmetadata:\n  owner: team\n---\n\n# Alias\n")
	s := writeSkill(t, "alias-skill", content)
	got := findRule(lintLoaded(t, s), "SPEC-001")
	if len(got) != 1 || !got[0].Fixable || got[0].Fix == nil {
		t.Fatalf("diagnostic = %#v", got)
	}
	if got[0].Line != 4 || got[0].Column != 1 {
		t.Errorf("position = %d:%d", got[0].Line, got[0].Column)
	}
	edit := got[0].Fix.Edits[0]
	if edit.Op != fix.OpText || edit.Expected != "allowed_tools" || edit.Replacement != "allowed-tools" {
		t.Errorf("edit = %#v", edit)
	}
	if *edit.StartByte < 0 || string(content[*edit.StartByte:*edit.EndByte]) != "allowed_tools" {
		t.Errorf("byte span = %d,%d", *edit.StartByte, *edit.EndByte)
	}

	updated := applyFixEdit(t, s, got[0])
	want := strings.Replace(string(content), "allowed_tools: bash   # keep this comment", "allowed-tools: bash   # keep this comment", 1)
	if string(updated) != want {
		t.Errorf("updated =\n%s\nwant\n%s", updated, want)
	}
	reloaded := rereadSkill(t, s, updated)
	if remaining := lintLoaded(t, reloaded); len(remaining) != 0 {
		t.Errorf("remaining diagnostics = %#v", remaining)
	}

	// A second pass must not produce another fix.
	if again := findRule(lintLoaded(t, reloaded), "SPEC-001"); len(again) != 0 {
		t.Errorf("second pass = %#v", again)
	}
}

func TestSpec001AliasFixPreservesBOMAndCRLF(t *testing.T) {
	content := []byte("\xef\xbb\xbf---\r\nname: alias-skill\r\ndescription: " + validDescription + "\r\nallowed_tools: bash\r\n---\r\n\r\nbody\r\n")
	s := writeSkill(t, "alias-skill", content)
	got := findRule(lintLoaded(t, s), "SPEC-001")
	if len(got) != 1 || got[0].Fix == nil {
		t.Fatalf("diagnostic = %#v", got)
	}
	updated := applyFixEdit(t, s, got[0])
	if !bytes.HasPrefix(updated, []byte("\xef\xbb\xbf---\r\n")) {
		t.Errorf("BOM or CRLF lost: %q", updated)
	}
	if !bytes.Contains(updated, []byte("allowed-tools: bash\r\n")) {
		t.Errorf("CRLF line ending lost: %q", updated)
	}
	if bytes.Contains(updated, []byte("allowed_tools")) {
		t.Errorf("old key remained: %q", updated)
	}
}

func TestSpec001AliasFixSkipsRiskyShapes(t *testing.T) {
	cases := map[string]string{
		"target already exists": "---\nname: demo\ndescription: " + validDescription + "\nallowed_tools: bash\nallowed-tools: sh\n---\n",
		"quoted key":            "---\nname: demo\ndescription: " + validDescription + "\n'allowed_tools': bash\n---\n",
		"flow mapping":          "---\n{name: demo, description: " + validDescription + ", allowed_tools: bash}\n---\n",
		"other unknown field":   "---\nname: demo\ndescription: " + validDescription + "\nversion: 1\n---\n",
		"multiple unknown":      "---\nname: demo\ndescription: " + validDescription + "\nallowed_tools: bash\nversion: 1\n---\n",
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			s := writeSkill(t, "demo", []byte(content))
			got := findRule(lintLoaded(t, s), "SPEC-001")
			if len(got) == 0 {
				t.Fatal("expected a SPEC-001 diagnostic")
			}
			if got[0].Fix != nil || got[0].Fixable {
				t.Errorf("unexpected fix = %#v", got[0].Fix)
			}
		})
	}
}

func TestSpec001AliasFixReadsFromDiskWhenRawMissing(t *testing.T) {
	content := []byte("---\nname: demo\ndescription: " + validDescription + "\nallowed_tools: bash\n---\n")
	s := writeSkill(t, "demo", content)
	s.Raw = nil
	got := findRule(lintLoaded(t, s), "SPEC-001")
	if len(got) != 1 || got[0].Fix == nil {
		t.Fatalf("diagnostic = %#v", got)
	}
}

func TestSpec002LowercaseFix(t *testing.T) {
	content := []byte("---\nname: MySkill\ndescription: " + validDescription + "\n---\n\n# Demo\n")
	s := writeSkill(t, "myskill", content)
	got := findRule(lintLoaded(t, s), "SPEC-002")
	if len(got) != 1 || got[0].Fix == nil || !got[0].Fixable {
		t.Fatalf("diagnostic = %#v", got)
	}
	if got[0].Line != 2 || got[0].Column != 7 {
		t.Errorf("position = %d:%d", got[0].Line, got[0].Column)
	}
	updated := applyFixEdit(t, s, got[0])
	if string(updated) != strings.Replace(string(content), "name: MySkill", "name: myskill", 1) {
		t.Errorf("updated = %q", updated)
	}
	reloaded := rereadSkill(t, s, updated)
	if remaining := lintLoaded(t, reloaded); len(remaining) != 0 {
		t.Errorf("remaining diagnostics = %#v", remaining)
	}
	if again := findRule(lintLoaded(t, reloaded), "SPEC-002"); len(again) != 0 {
		t.Errorf("second pass = %#v", again)
	}
}

func TestSpec002LowercaseFixQuotedAndCRLF(t *testing.T) {
	content := []byte("\xef\xbb\xbf---\r\nname: \"MySkill\"\r\ndescription: " + validDescription + "\r\n---\r\n\r\n# Demo\r\n")
	s := writeSkill(t, "myskill", content)
	got := findRule(lintLoaded(t, s), "SPEC-002")
	if len(got) != 1 || got[0].Fix == nil {
		t.Fatalf("diagnostic = %#v", got)
	}
	updated := applyFixEdit(t, s, got[0])
	if !bytes.Contains(updated, []byte(`name: "myskill"`)) {
		t.Errorf("quote style lost: %q", updated)
	}
	if !bytes.Contains(updated, []byte("\xef\xbb\xbf---\r\n")) {
		t.Errorf("BOM or CRLF lost: %q", updated)
	}
}

func TestSpec002LowercaseFixSkipsRiskyShapes(t *testing.T) {
	cases := []struct {
		name    string
		dir     string
		content string
	}{
		{"different directory", "demo", "---\nname: Other\ndescription: " + validDescription + "\n---\n"},
		{"blank name", "demo", "---\nname: \"   \"\ndescription: " + validDescription + "\n---\n"},
		{"empty name", "demo", "---\nname:\ndescription: " + validDescription + "\n---\n"},
		{"unicode directory mismatch", "другой-навык", "---\nname: Мой-Навык\ndescription: " + validDescription + "\n---\n"},
		{"uppercase directory", "MySkill", "---\nname: MySkill\ndescription: " + validDescription + "\n---\n"},
		{"consecutive hyphens", "my-skill", "---\nname: my--skill\ndescription: " + validDescription + "\n---\n"},
		{"leading hyphen", "leading", "---\nname: -leading\ndescription: " + validDescription + "\n---\n"},
		{"unicode consecutive hyphens", "мой--навык", "---\nname: Мой--Навык\ndescription: " + validDescription + "\n---\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := writeSkill(t, tc.dir, []byte(tc.content))
			got := findRule(lintLoaded(t, s), "SPEC-002")
			if len(got) != 1 {
				t.Fatalf("diagnostic = %#v", got)
			}
			if got[0].Fix != nil {
				t.Errorf("unexpected fix = %#v", got[0].Fix)
			}
		})
	}
}

func TestNameLowercaseCandidate(t *testing.T) {
	cases := []struct {
		name, dir, want string
		ok              bool
	}{
		{"MySkill", "myskill", "myskill", true},
		{"myskill", "myskill", "", false},
		{"MySkill", "other", "", false},
		{"My_Skill", "my_skill", "", false},
		{"Мой-Навык", "мой-навык", "мой-навык", true},
		{"  MySkill  ", "myskill", "myskill", true},
		{"Ｃａｆｅ", "cafe", "cafe", true},
		{"Cafe", "ｃａｆｅ", "cafe", true},
		{"Мой-Навык", "другой-навык", "", false},
		{"Мой_Навык", "мой_навык", "", false},
		{"Мой--Навык", "мой--навык", "", false},
		{"-Мой", "-мой", "", false},
		{strings.Repeat("A", 65), strings.Repeat("a", 65), "", false},
		{strings.Repeat("Ж", 65), strings.Repeat("ж", 65), "", false},
	}
	for _, tc := range cases {
		got, ok := nameLowercaseCandidate(tc.name, tc.dir)
		if got != tc.want || ok != tc.ok {
			t.Errorf("nameLowercaseCandidate(%q,%q) = %q,%v", tc.name, tc.dir, got, ok)
		}
	}
}

func writeScriptSkill(t *testing.T, name string, scriptMode os.FileMode, scriptContent string, symlinkTo string) (*skill.Skill, *inspect.Report) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), name)
	if err := os.MkdirAll(filepath.Join(dir, "scripts"), 0o755); err != nil {
		t.Fatal(err)
	}
	content := []byte("---\nname: " + name + "\ndescription: " + validDescription + "\n---\n\nRun [run.sh](scripts/run.sh).\n")
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), content, 0o644); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(dir, "scripts", "run.sh")
	if symlinkTo != "" {
		if err := os.WriteFile(symlinkTo, []byte(scriptContent), scriptMode); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(symlinkTo, script); err != nil {
			t.Skipf("symlinks are unavailable: %v", err)
		}
	} else if err := os.WriteFile(script, []byte(scriptContent), scriptMode); err != nil {
		t.Fatal(err)
	}
	s, err := skill.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	s.RelPath = "skills/" + name
	report := baseReport(t, s)
	return s, report
}

func TestSec002ChmodFix(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no POSIX execute bits")
	}
	s, report := writeScriptSkill(t, "script-skill", 0o644, "#!/usr/bin/env sh\necho hi\n", "")
	got := findRule(Lint(s, report, defaultLintConfig()), "SEC-002")
	if len(got) != 1 || got[0].Fix == nil || !got[0].Fixable {
		t.Fatalf("diagnostic = %#v", got)
	}
	edit := got[0].Fix.Edits[0]
	if edit.Op != fix.OpChmod || edit.AddMode != "0111" || edit.File != "scripts/run.sh" {
		t.Errorf("edit = %#v", edit)
	}
	if got[0].Line != 0 || got[0].Column != 0 {
		t.Errorf("position = %d:%d", got[0].Line, got[0].Column)
	}

	if _, mode, changed, err := fix.ApplyToFile(nil, 0o644, []fix.Edit{edit}); err != nil || !changed || mode != 0o755 {
		t.Fatalf("apply chmod = %v %v", changed, err)
	}
}

func TestSec002ChmodFixSkipsRiskyShapes(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no POSIX execute bits")
	}
	t.Run("missing shebang", func(t *testing.T) {
		s, report := writeScriptSkill(t, "script-skill", 0o644, "echo hi\n", "")
		got := findRule(Lint(s, report, defaultLintConfig()), "SEC-002")
		if len(got) != 1 || got[0].Fix != nil {
			t.Fatalf("diagnostic = %#v", got)
		}
	})
	t.Run("symlink", func(t *testing.T) {
		outside := filepath.Join(t.TempDir(), "outside.sh")
		s, report := writeScriptSkill(t, "script-skill", 0o644, "#!/usr/bin/env sh\n", outside)
		got := findRule(Lint(s, report, defaultLintConfig()), "SEC-002")
		if len(got) != 1 || got[0].Fix != nil {
			t.Fatalf("diagnostic = %#v", got)
		}
	})
	t.Run("already executable", func(t *testing.T) {
		s, report := writeScriptSkill(t, "script-skill", 0o755, "#!/usr/bin/env sh\n", "")
		if got := findRule(Lint(s, report, defaultLintConfig()), "SEC-002"); len(got) != 0 {
			t.Fatalf("diagnostic = %#v", got)
		}
	})
	t.Run("not a script", func(t *testing.T) {
		s := writeSkill(t, "demo", []byte("---\nname: demo\ndescription: "+validDescription+"\n---\n"))
		got := findRule(lintLoaded(t, s), "SEC-002")
		if len(got) != 0 {
			t.Fatalf("diagnostic = %#v", got)
		}
	})
}

func TestDiagnosticJSONBackwardCompatible(t *testing.T) {
	plain := Diagnostic{RuleID: "TRIG-001", Severity: SeverityWarning, Skill: "demo", File: "SKILL.md", Message: "m"}
	encoded, err := json.Marshal(plain)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"rule_id":"TRIG-001","severity":"Warning","skill":"demo","file":"SKILL.md","message":"m"}`
	if string(encoded) != want {
		t.Errorf("plain JSON = %s", encoded)
	}

	start, end := 1, 2
	withFix := Diagnostic{
		RuleID: "SPEC-002", Severity: SeverityError, Skill: "demo", File: "SKILL.md", Message: "m",
		Line: 2, Column: 7, Fixable: true,
		Fix: &fix.Fix{
			Description: "lower",
			Edits:       []fix.Edit{fix.SpanEdit("SKILL.md", start, end, "a", "b")},
		},
	}
	encoded, err = json.Marshal(withFix)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{`"line":2`, `"column":7`, `"fixable":true`, `"fix":{`, `"description":"lower"`} {
		if !strings.Contains(string(encoded), key) {
			t.Errorf("JSON %s missing %s", encoded, key)
		}
	}
}

func TestFixBuildersSkipUnreadableInput(t *testing.T) {
	if candidate, _, _ := spec001AliasFix(nil); candidate != nil {
		t.Error("nil skill got a SPEC-001 fix")
	}
	base := &skill.Skill{HasFrontmatter: true, UnknownFields: []string{"allowed_tools"}, Raw: []byte("---\nname: demo\n---\n")}
	if candidate, _, _ := spec001AliasFix(base); candidate != nil {
		t.Error("missing key got a SPEC-001 fix")
	}
	base.Raw = []byte("not frontmatter")
	if candidate, _, _ := spec001AliasFix(base); candidate != nil {
		t.Error("invalid frontmatter got a SPEC-001 fix")
	}
	base.Raw = nil
	base.Path = filepath.Join(t.TempDir(), "missing.md")
	if candidate, _, _ := spec001AliasFix(base); candidate != nil {
		t.Error("unreadable file got a SPEC-001 fix")
	}

	if candidate, _, _ := spec002LowercaseFix(nil, "myskill"); candidate != nil {
		t.Error("nil skill got a SPEC-002 fix")
	}
	nameSkill := &skill.Skill{
		HasFrontmatter: true,
		Frontmatter:    skill.Frontmatter{Name: "MySkill"},
		Dir:            filepath.Join(t.TempDir(), "myskill"),
		Raw:            []byte("---\nname: Other\ndescription: x\n---\n"),
	}
	if candidate, _, _ := spec002LowercaseFix(nameSkill, "myskill"); candidate != nil {
		t.Error("stale value got a SPEC-002 fix")
	}
	nameSkill.Raw = []byte("---\nname: \"My\\u0053kill\"\ndescription: x\n---\n")
	nameSkill.Frontmatter.Description = "x"
	if candidate, _, _ := spec002LowercaseFix(nameSkill, "myskill"); candidate != nil {
		t.Error("escaped scalar got a SPEC-002 fix")
	}
	nameSkill.Raw = nil
	nameSkill.Path = filepath.Join(t.TempDir(), "missing.md")
	if candidate, _, _ := spec002LowercaseFix(nameSkill, "myskill"); candidate != nil {
		t.Error("unreadable file got a SPEC-002 fix")
	}

	if rawSkillContent(nil) != nil {
		t.Error("nil skill content is not nil")
	}
	if rawSkillContent(&skill.Skill{Path: filepath.Join(t.TempDir(), "missing.md")}) != nil {
		t.Error("missing skill content is not nil")
	}
	if sameUnknownFields(nil, []string{"x"}) {
		t.Error("different unknown field lists matched")
	}
	if !sameUnknownFields([]string{"a"}, []string{"a"}) {
		t.Error("same unknown field lists did not match")
	}
	if got := entryFileName(nil); got != skill.FileName {
		t.Errorf("nil entry name = %q", got)
	}
	if fixCandidate := sec002ChmodFix(nil, inspect.FileStat{RelPath: "scripts/run.sh", HasShebang: true}); fixCandidate != nil {
		t.Error("nil skill got a SEC-002 fix")
	}
}

func TestSpec002LowercaseKelvinSign(t *testing.T) {
	content := []byte("---\nname: \u212askill\ndescription: " + validDescription + "\n---\n")
	s := writeSkill(t, "kskill", content)
	got := findRule(lintLoaded(t, s), "SPEC-002")
	if len(got) != 1 || got[0].Fix == nil {
		t.Fatalf("diagnostic = %#v", got)
	}
	updated := applyFixEdit(t, s, got[0])
	if !strings.Contains(string(updated), "name: kskill") {
		t.Errorf("updated = %q", updated)
	}
	reloaded := rereadSkill(t, s, updated)
	if remaining := lintLoaded(t, reloaded); len(remaining) != 0 {
		t.Errorf("remaining = %#v", remaining)
	}
}

func TestSpec002LowercaseFixUnicodeAndNormalized(t *testing.T) {
	cases := []struct {
		name        string
		dir         string
		scalar      string
		want        string
		replacement string
	}{
		{name: "uppercase cyrillic", dir: "мой-навык", scalar: "Мой-Навык", replacement: "мой-навык"},
		{name: "fullwidth uppercase", dir: "cafe", scalar: "Ｃａｆｅ", replacement: "cafe"},
		{name: "quoted trimmed uppercase", dir: "myskill", scalar: `"  MySkill  "`, replacement: `"myskill"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			content := []byte("---\nname: " + tc.scalar + "\ndescription: " + validDescription + "\n---\n\n# Demo\n")
			s := writeSkill(t, tc.dir, content)
			got := findRule(lintLoaded(t, s), "SPEC-002")
			if len(got) != 1 || got[0].Fix == nil || !got[0].Fixable {
				t.Fatalf("diagnostic = %#v", got)
			}
			updated := applyFixEdit(t, s, got[0])
			want := strings.Replace(string(content), "name: "+tc.scalar+"\n", "name: "+tc.replacement+"\n", 1)
			if string(updated) != want {
				t.Errorf("updated =\n%s\nwant\n%s", updated, want)
			}
			if !strings.Contains(string(updated), "description: "+validDescription) {
				t.Errorf("description changed: %q", updated)
			}
			reloaded := rereadSkill(t, s, updated)
			if remaining := lintLoaded(t, reloaded); len(remaining) != 0 {
				t.Errorf("remaining diagnostics = %#v", remaining)
			}
		})
	}
}

func TestSpec002LowercaseFixRejectsInvalidPostcondition(t *testing.T) {
	// A directory whose normalized base contains an underscore cannot be
	// matched by a valid SPEC-002 name, so no repair is offered.
	content := []byte("---\nname: My_Skill\ndescription: " + validDescription + "\n---\n")
	s := writeSkill(t, "my_skill", content)
	got := findRule(lintLoaded(t, s), "SPEC-002")
	if len(got) != 1 || got[0].Fix != nil || got[0].Fixable {
		t.Fatalf("diagnostic = %#v", got)
	}
	// An overlong Unicode name stays invalid after lowercasing.
	overlong := strings.Repeat("Ж", 65)
	content = []byte("---\nname: " + overlong + "\ndescription: " + validDescription + "\n---\n")
	s = writeSkill(t, strings.Repeat("ж", 65), content)
	got = findRule(lintLoaded(t, s), "SPEC-002")
	if len(got) != 1 || got[0].Fix != nil || got[0].Fixable {
		t.Fatalf("diagnostic = %#v", got)
	}
}
