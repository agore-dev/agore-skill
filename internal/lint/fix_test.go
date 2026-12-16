package lint

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/agore-dev/agore-skill/internal/skill"
)

func writeSkillDir(t *testing.T, name, content string) *skill.Skill {
	t.Helper()
	dir := filepath.Join(t.TempDir(), name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := skill.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	s.RelPath = "skills/" + name
	return s
}

func lintSkill(t *testing.T, s *skill.Skill) []Diagnostic {
	t.Helper()
	report := baseReport(t, s)
	return Lint(s, report, defaultLintConfig())
}

func TestSplitFrontmatter(t *testing.T) {
	raw := []byte("\xef\xbb\xbf---\r\nname: MySkill\r\ndescription: x\r\n---\r\n\r\n# Body\r\nkeep\r\n")
	lines, body, ok := splitFrontmatter(raw)
	if !ok || !strings.HasPrefix(lines[0], "\xef\xbb\xbf---\r\n") || string(body) != "\r\n# Body\r\nkeep\r\n" {
		t.Fatalf("split = %#v body=%q ok=%v", lines, body, ok)
	}
	if !bytes.Equal(joinFrontmatter(lines, body), raw) {
		t.Error("split/join not byte identical")
	}
	for _, bad := range []string{"no frontmatter", "---\nname: x\n", "---"} {
		if _, _, ok := splitFrontmatter([]byte(bad)); ok {
			t.Errorf("splitFrontmatter(%q) ok", bad)
		}
	}
	if got, ok := replaceScalarValue("  name: x\n", "y"); ok || got != "" {
		t.Errorf("indented type name replaced: %q %v", got, ok)
	}
	if got, ok := replaceScalarValue("name: 'X'\r\n", "x"); !ok || got != "name: 'x'\r\n" {
		t.Errorf("quoted replace = %q %v", got, ok)
	}
	if got, ok := replaceScalarValue("name: X # note\n", "x"); !ok || got != "name: x # note\n" {
		t.Errorf("comment replace = %q %v", got, ok)
	}
	if _, ok := replaceScalarValue("name: \"X\n", "x"); ok {
		t.Error("unclosed quote accepted")
	}
	if _, ok := replaceScalarValue("name: \"X\" tail\n", "x"); ok {
		t.Error("trailing tail accepted")
	}
	if _, ok := replaceScalarValue("other: x\n", "y"); ok {
		t.Error("other key accepted")
	}
}

func TestApplyFixesThreeClasses(t *testing.T) {
	body := "\n# Kept Body\n\nExact bytes: 中文\n"
	content := "\xef\xbb\xbf---\r\nname: MySkill\r\ndescription: " + validDescription + "\r\nallowed_tools: bash   # keep comment\r\nmetadata:\r\n  owner: team\r\n---\r\n" + body
	s := writeSkillDir(t, "myskill", content)
	script := filepath.Join(s.Dir, "scripts", "run.sh")
	if err := os.MkdirAll(filepath.Dir(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(script, []byte("#!/usr/bin/env sh\necho hi\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s.References = []string{"scripts/run.sh"}
	diagnostics := lintSkill(t, s)
	if len(findRule(diagnostics, "SPEC-001")) != 1 || len(findRule(diagnostics, "SPEC-002")) != 1 || len(findRule(diagnostics, "SEC-002")) != 1 {
		t.Fatalf("diagnostics = %#v", diagnostics)
	}
	patches, err := ApplyFixes(s, diagnostics)
	if err != nil {
		t.Fatal(err)
	}
	if len(patches) != 2 {
		t.Fatalf("patches = %#v", patches)
	}
	byFile := map[string]FilePatch{}
	for _, p := range patches {
		byFile[p.File] = p
	}
	entry := byFile["SKILL.md"]
	if len(entry.Rules) != 2 || entry.Content == nil {
		t.Fatalf("entry patch = %#v", entry)
	}
	got := string(entry.Content)
	if !strings.Contains(got, "name: myskill\r\n") || !strings.Contains(got, "allowed-tools: bash   # keep comment\r\n") {
		t.Errorf("entry patch did not fix frontmatter:\n%s", got)
	}
	if !strings.HasPrefix(got, "\xef\xbb\xbf---\r\n") || !strings.HasSuffix(got, "---\r\n"+body) {
		t.Errorf("BOM/body bytes changed:\n%q", got)
	}
	parsed := skill.ParseContent(entry.Content)
	if parsed.Frontmatter.Name != "myskill" || parsed.Frontmatter.AllowedTools != "bash" || len(parsed.UnknownFields) != 0 {
		t.Errorf("parsed fixed = %#v unknown=%#v", parsed.Frontmatter, parsed.UnknownFields)
	}
	sec := byFile["scripts/run.sh"]
	if sec.AddMode != 0o111 || sec.Content != nil {
		t.Errorf("sec patch = %#v", sec)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(script)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm()&0o111 != 0 {
			// ApplyFixes never writes; the CLI applies patches.
			t.Errorf("ApplyFixes wrote disk mode: %o", info.Mode().Perm())
		}
	}
}

func TestApplyFixesSkipsRiskyShapes(t *testing.T) {
	if _, err := ApplyFixes(nil, nil); err != nil {
		t.Fatal(err)
	}
	s := writeSkillDir(t, "demo", "---\nname: demo\ndescription: "+validDescription+"\n---\nbody\n")
	if p, err := FixFor(Diagnostic{RuleID: "UNKNOWN", File: "SKILL.md"}, s); err != nil || p != nil {
		t.Fatalf("unknown rule fix = %#v, %v", p, err)
	}
	cases := []struct {
		name    string
		dir     string
		content string
	}{
		{"SPEC-001 target exists", "demo", "---\nname: demo\ndescription: " + validDescription + "\nallowed_tools: bash\nallowed-tools: sh\n---\n"},
		{"SPEC-001 quoted key", "demo", "---\nname: demo\ndescription: " + validDescription + "\n'allowed_tools': bash\n---\n"},
		{"SPEC-001 no key", "demo", "---\nname: demo\ndescription: " + validDescription + "\n---\n"},
		{"SPEC-002 different dir", "demo", "---\nname: Other\ndescription: " + validDescription + "\n---\n"},
		{"SPEC-002 unicode directory mismatch", "другой-навык", "---\nname: Мой-Навык\ndescription: " + validDescription + "\n---\n"},
		{"SPEC-002 unicode consecutive hyphens", "мой--навык", "---\nname: Мой--Навык\ndescription: " + validDescription + "\n---\n"},
		{"SPEC-002 uppercase dir", "MySkill", "---\nname: MySkill\ndescription: " + validDescription + "\n---\n"},
		{"SPEC-002 no frontmatter", "demo", "no frontmatter\n"},
	}
	for _, tc := range cases {
		s := writeSkillDir(t, tc.dir, tc.content)
		diagnostics := lintSkill(t, s)
		patches, err := ApplyFixes(s, diagnostics)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if len(patches) != 0 {
			t.Errorf("%s: unexpected patch %#v", tc.name, patches)
		}
	}
}

func TestSec002FixConditions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no POSIX execute bits")
	}
	s := writeSkillDir(t, "demo", "---\nname: demo\ndescription: "+validDescription+"\n---\n")
	scriptDir := filepath.Join(s.Dir, "scripts")
	if err := os.MkdirAll(scriptDir, 0o755); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(scriptDir, "run.sh")
	if err := os.WriteFile(script, []byte("#!/usr/bin/env sh\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s.References = []string{"scripts/run.sh"}
	diagnostics := Lint(s, baseReport(t, s), defaultLintConfig())
	patch, err := FixFor(findRule(diagnostics, "SEC-002")[0], s)
	if err != nil || patch == nil || patch.AddMode != 0o111 || patch.File != "scripts/run.sh" {
		t.Fatalf("patch = %#v, %v", patch, err)
	}
	if err := os.Chmod(script, 0o755); err != nil {
		t.Fatal(err)
	}
	if p, _ := FixFor(Diagnostic{RuleID: "SEC-002", File: "scripts/run.sh"}, s); p != nil {
		t.Errorf("already executable patch = %#v", p)
	}
	if err := os.Chmod(script, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(script, []byte("echo no shebang\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if p, _ := FixFor(Diagnostic{RuleID: "SEC-002", File: "scripts/run.sh"}, s); p != nil {
		t.Errorf("missing shebang patch = %#v", p)
	}
	link := filepath.Join(scriptDir, "link.sh")
	if err := os.Symlink(script, link); err != nil {
		t.Skipf("symlink unsupported: %v", err)
	}
	if p, _ := FixFor(Diagnostic{RuleID: "SEC-002", File: "scripts/link.sh"}, s); p != nil {
		t.Errorf("symlink patch = %#v", p)
	}
	if p, _ := FixFor(Diagnostic{RuleID: "SEC-002", File: "../escape.sh"}, s); p != nil {
		t.Errorf("escape patch = %#v", p)
	}
	if p, _ := FixFor(Diagnostic{RuleID: "SEC-002", File: "scripts/missing.sh"}, s); p != nil {
		t.Errorf("missing patch = %#v", p)
	}
	if p, _ := FixFor(Diagnostic{RuleID: "SEC-002", File: "scripts/run.sh"}, &skill.Skill{}); p != nil {
		t.Errorf("nil dir patch = %#v", p)
	}
}

func TestApplyFixesSkipsMalformed(t *testing.T) {
	s := writeSkillDir(t, "demo", "---\nname: demo\ndescription: "+validDescription+"\n---\n")
	s.Path = filepath.Join(t.TempDir(), "missing.md")
	s.Raw = nil
	if p, err := FixFor(Diagnostic{RuleID: "SPEC-001"}, s); err != nil || p != nil {
		t.Errorf("missing raw fix = %#v %v", p, err)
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
			t.Errorf("nameLowercaseCandidate(%q,%q) = %q,%v want %q,%v", tc.name, tc.dir, got, ok, tc.want, tc.ok)
		}
	}
}

func TestSpec002UnicodeAndNFKCFix(t *testing.T) {
	cases := []struct {
		name, dir, scalar, replacement string
	}{
		{name: "uppercase cyrillic", dir: "мой-навык", scalar: "Мой-Навык", replacement: "мой-навык"},
		{name: "fullwidth uppercase", dir: "cafe", scalar: "Ｃａｆｅ", replacement: "cafe"},
		{name: "quoted trimmed uppercase", dir: "myskill", scalar: `"  MySkill  "`, replacement: `"myskill"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			content := "---\nname: " + tc.scalar + "\ndescription: " + validDescription + "\n---\n\n# Demo\n"
			s := writeSkillDir(t, tc.dir, content)
			diagnostics := lintSkill(t, s)
			got := findRule(diagnostics, "SPEC-002")
			if len(got) != 1 {
				t.Fatalf("diagnostic = %#v", got)
			}
			patches, err := ApplyFixes(s, diagnostics)
			if err != nil {
				t.Fatal(err)
			}
			if len(patches) != 1 || patches[0].File != "SKILL.md" {
				t.Fatalf("patches = %#v", patches)
			}
			want := strings.Replace(content, "name: "+tc.scalar+"\n", "name: "+tc.replacement+"\n", 1)
			if string(patches[0].Content) != want {
				t.Errorf("updated =\n%s\nwant\n%s", patches[0].Content, want)
			}
			if !strings.Contains(string(patches[0].Content), "description: "+validDescription) {
				t.Errorf("description changed: %q", patches[0].Content)
			}
		})
	}
}

func TestSpec002FixRejectsInvalidPostcondition(t *testing.T) {
	content := "---\nname: My_Skill\ndescription: " + validDescription + "\n---\n"
	s := writeSkillDir(t, "my_skill", content)
	diagnostics := lintSkill(t, s)
	if got := findRule(diagnostics, "SPEC-002"); len(got) != 1 {
		t.Fatalf("diagnostic = %#v", got)
	}
	if patches, err := ApplyFixes(s, diagnostics); err != nil || len(patches) != 0 {
		t.Fatalf("underscore dir patches = %#v, %v", patches, err)
	}
	overlong := strings.Repeat("Ж", 65)
	content = "---\nname: " + overlong + "\ndescription: " + validDescription + "\n---\n"
	s = writeSkillDir(t, strings.Repeat("ж", 65), content)
	diagnostics = lintSkill(t, s)
	if got := findRule(diagnostics, "SPEC-002"); len(got) != 1 {
		t.Fatalf("diagnostic = %#v", got)
	}
	if patches, err := ApplyFixes(s, diagnostics); err != nil || len(patches) != 0 {
		t.Fatalf("overlong patches = %#v, %v", patches, err)
	}
}

func TestFixLowercaseEntryFile(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "myskill")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	content := "---\nname: MySkill\ndescription: " + validDescription + "\n---\nbody\n"
	if err := os.WriteFile(filepath.Join(dir, skill.LowercaseFileName), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := skill.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	s.RelPath = "skills/myskill"
	diagnostics := Lint(s, baseReport(t, s), defaultLintConfig())
	patches, err := ApplyFixes(s, diagnostics)
	if err != nil {
		t.Fatal(err)
	}
	if len(patches) != 1 || patches[0].File != skill.LowercaseFileName || !strings.Contains(string(patches[0].Content), "name: myskill") {
		t.Fatalf("patches = %#v", patches)
	}
}
