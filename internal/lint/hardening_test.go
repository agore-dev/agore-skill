package lint

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/agore-dev/agore-skill/internal/config"
	"github.com/agore-dev/agore-skill/internal/skill"
)

func TestSafeSkillPathAndAtomicPatch(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink assertions are POSIX-oriented")
	}
	dir := t.TempDir()
	skillDir := filepath.Join(dir, "demo")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(skillDir, "SKILL.md")
	if err := os.WriteFile(target, []byte("old\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	abs, rel, err := SafeSkillPath(skillDir, "./SKILL.md")
	if err != nil || rel != "SKILL.md" || abs != target {
		t.Fatalf("SafeSkillPath = %q, %q, %v", abs, rel, err)
	}
	for _, bad := range []string{"", "/etc/passwd", "../x", "a/../../x", `a\b`, "."} {
		if _, _, err := SafeSkillPath(skillDir, bad); err == nil {
			t.Errorf("SafeSkillPath(%q) accepted", bad)
		}
	}
	linkDir := filepath.Join(skillDir, "links")
	if err := os.Symlink(dir, linkDir); err != nil {
		t.Fatal(err)
	}
	if _, _, err := SafeSkillPath(skillDir, "links/evil"); err == nil {
		t.Error("symlink path accepted")
	}
	// Content patch via atomic rewrite.
	if err := WritePatchAtomic(skillDir, "SKILL.md", FilePatch{Content: []byte("new\n")}, 0o644); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(target); string(data) != "new\n" {
		t.Fatalf("content = %q", data)
	}
	// Mode-only patch rewrites through a new inode, breaking hard links.
	hardlink := filepath.Join(dir, "hardlink")
	if err := os.Link(target, hardlink); err == nil {
		if err := WritePatchAtomic(skillDir, "SKILL.md", FilePatch{AddMode: 0o111}, 0o644); err != nil {
			t.Fatal(err)
		}
		linkedInfo, _ := os.Stat(hardlink)
		skillInfo, _ := os.Stat(target)
		if runtime.GOOS != "windows" && linkedInfo.Mode().Perm()&0o111 != 0 {
			t.Errorf("hard link permissions escaped: %o", linkedInfo.Mode().Perm())
		}
		if runtime.GOOS != "windows" && skillInfo.Mode().Perm()&0o111 == 0 {
			t.Errorf("target not executable: %o", skillInfo.Mode().Perm())
		}
	}
	if err := WritePatchAtomic(skillDir, "SKILL.md", FilePatch{}, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := WritePatchAtomic(skillDir, "missing.md", FilePatch{Content: []byte("x")}, 0o644); err == nil {
		t.Error("missing patch target accepted")
	}
	diff := RenderPatchDiff("skills/demo", "SKILL.md", []byte("a\nb\n"), 0o644, FilePatch{Content: []byte("a\nc\n"), AddMode: 0o111})
	for _, want := range []string{"diff --git a/skills/demo/SKILL.md", "old mode 100644", "new mode 100755", "-b", "+c"} {
		if !strings.Contains(diff, want) {
			t.Errorf("diff missing %q:\n%s", want, diff)
		}
	}
	if modeOnly := RenderPatchDiff(".", "scripts/run.sh", []byte("x\n"), 0o644, FilePatch{AddMode: 0o111}); !strings.Contains(modeOnly, "new mode 100755") || strings.Contains(modeOnly, "@@") {
		t.Errorf("mode-only diff = %q", modeOnly)
	}
	if empty := RenderPatchDiff(".", "x", []byte("x"), 0o644, FilePatch{}); empty != "" {
		t.Errorf("unchanged diff = %q", empty)
	}
}

func TestParseBlockedOnlySkipsFrontmatterRules(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "skills", "demo-skill")
	if err := os.MkdirAll(filepath.Join(dir, "references"), 0o755); err != nil {
		t.Fatal(err)
	}
	content := "# missing frontmatter\nkey sk-abcdefghijklmnopqrstuvwx\nRead [x](references/missing.md).\n"
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "references", "orphan.md"), []byte("orphan\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := skill.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	s.RelPath = "skills/demo-skill"
	report := baseReport(t, s)
	diagnostics := Lint(s, report, defaultLintConfig())
	rules := map[string]bool{}
	for _, d := range diagnostics {
		rules[d.RuleID] = true
	}
	for _, want := range []string{"SPEC-001", "SEC-001", "CTX-002", "CTX-003"} {
		if !rules[want] {
			t.Errorf("missing %s in diagnostics: %#v", want, diagnostics)
		}
	}
	for _, skipped := range []string{"SPEC-002", "SPEC-003", "TRIG-001", "CTX-001"} {
		if rules[skipped] {
			t.Errorf("%s should be skipped when frontmatter is blocked: %#v", skipped, diagnostics)
		}
	}
	// Deep layout also runs without frontmatter.
	s.RelPath = "skills/team/nested/demo-skill"
	if got := findRule(Lint(s, report, defaultLintConfig()), "LAYOUT-001"); len(got) != 1 {
		t.Errorf("LAYOUT-001 = %#v", got)
	}
}

func TestSec001RedactionNeverLeaksPlaintext(t *testing.T) {
	content := "---\nname: demo-skill\ndescription: " + validDescription + "\n---\n" +
		"sk-proj-abcdefghijklmnopqrstuvwxyz0123456789\n" +
		"ghp_abcdefghijklmnopqrstuvwxyz0123456789AB\n" +
		"AKIAABCDEFGHIJKLMNOP\n" +
		"/Users/alice/secret\n" +
		"/home/bob/secret\n" +
		`C:\Users\carol\secret` + "\n"
	s := writeSkillDir(t, "demo-skill", content)
	got := findRule(lintSkill(t, s), "SEC-001")
	if len(got) != 6 {
		t.Fatalf("SEC-001 = %#v", got)
	}
	combined := ""
	for _, d := range got {
		combined += d.Message + "\n"
	}
	for _, secret := range []string{"abcdefghijklmnopqrstuvwxyz0123456789", "ghp_abcdefghijklmnopqrstuvwxyz0123456789AB", "AKIAABCDEFGHIJKLMNOP", "alice", "bob", "carol"} {
		if strings.Contains(combined, secret) {
			t.Errorf("plaintext %q leaked: %s", secret, combined)
		}
	}
	for _, masked := range []string{"sk-proj-****", "ghp_****", "AKIA****", "/Users/<redacted>", "/home/<redacted>", `C:\Users\<redacted>`} {
		if !strings.Contains(combined, masked) {
			t.Errorf("missing mask %q in %s", masked, combined)
		}
	}
	if redactMatch("mystery") != "****" {
		t.Errorf("fallback redaction = %q", redactMatch("mystery"))
	}
}

func TestFrontmatterFieldLinesFromNode(t *testing.T) {
	content := "---\nname: demo-skill\ndescription: " + validDescription + "\nallowed_tools: bash\n---\nbody\n"
	s := skill.ParseContent([]byte(content))
	if s.FieldLines["name"] != 2 || s.FieldLines["description"] != 3 || s.FieldLines["allowed_tools"] != 4 {
		t.Fatalf("field lines = %#v", s.FieldLines)
	}
	if got := frontmatterLine(s, "name"); got != 2 {
		t.Errorf("frontmatterLine = %d", got)
	}
	if got := frontmatterLine(nil, "name"); got != 1 {
		t.Errorf("nil frontmatterLine = %d", got)
	}
}

func TestLintConfigForFallbacks(t *testing.T) {
	cfg := config.LintConfig{Overrides: map[string]config.LintOverride{"demo": {}}}
	if resolved := lintConfigFor(&skill.Skill{Dir: filepath.Join(t.TempDir(), "demo")}, cfg); len(resolved.Overrides) != 0 {
		t.Errorf("fallback resolution = %#v", resolved)
	}
	if resolved := lintConfigFor(&skill.Skill{Dir: "/tmp/other"}, cfg); len(resolved.Overrides) != 0 {
		t.Errorf("unknown dir resolution = %#v", resolved)
	}
	if !HasWarning([]Diagnostic{{Severity: SeverityWarning}}) || HasWarning(nil) {
		t.Error("HasWarning mismatch")
	}
}

func TestConcurrentLintAndSARIFIsolation(t *testing.T) {
	t.Parallel()
	for i := 0; i < 4; i++ {
		t.Run("parallel", func(t *testing.T) {
			t.Parallel()
			content := "---\nname: demo-skill\ndescription: " + validDescription + "\n---\nkey sk-abcdefghijklmnopqrstuvwx\n"
			s := skill.ParseContent([]byte(content))
			s.Dir = filepath.Join(t.TempDir(), "demo-skill")
			s.RelPath = "skills/demo-skill"
			diagnostics := Lint(s, nil, defaultLintConfig())
			if len(diagnostics) == 0 {
				t.Fatal("expected diagnostics")
			}
			log := ToSARIF(diagnostics, "1.0.0")
			runs := log["runs"].([]map[string]any)
			driver := runs[0]["tool"].(map[string]any)["driver"].(map[string]any)
			rules := driver["rules"].([]map[string]any)
			rules[0]["id"] = "MUTATED"
			rules[0]["shortDescription"].(map[string]any)["text"] = "MUTATED"
			fresh := ToSARIF(nil, "1.0.0")
			freshDriver := fresh["runs"].([]map[string]any)[0]["tool"].(map[string]any)["driver"].(map[string]any)
			freshRules := freshDriver["rules"].([]map[string]any)
			if freshRules[0]["id"] == "MUTATED" || freshRules[0]["shortDescription"].(map[string]any)["text"] == "MUTATED" {
				t.Fatal("ToSARIF shared mutable rule state across calls")
			}
			// Conversion of a sparse diagnostic exercises URI/location fallbacks.
			_ = ToSARIF([]Diagnostic{{RuleID: "UNKNOWN", Severity: "info", Skill: "demo", File: "references/a b.md"}}, "1")
		})
	}
}
