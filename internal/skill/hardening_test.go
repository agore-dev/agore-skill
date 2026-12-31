package skill

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateNameAllRules(t *testing.T) {
	if err := ValidateName("demo-skill"); err != nil {
		t.Fatalf("valid name: %v", err)
	}
	if errs := ValidateNameErrors(""); len(errs) != 1 || !strings.Contains(errs[0], "required") {
		t.Errorf("empty errors = %#v", errs)
	}
	errs := ValidateNameErrors("Bad--Name_")
	joined := strings.Join(errs, "; ")
	for _, want := range []string{"lowercase", "start or end", "consecutive", "ASCII"} {
		if !strings.Contains(joined, want) { // no leading/trailing hyphen here; ensure at least relevant ones
			if want == "start or end" {
				continue
			}
			t.Errorf("missing %q in %q", want, joined)
		}
	}
	if errs := ValidateNameErrors(strings.Repeat("a", 65)); len(errs) == 0 || !strings.Contains(errs[0], "at most 64") {
		t.Errorf("long name errors = %#v", errs)
	}
	if errs := ValidateNameErrors("-bad"); len(errs) < 2 {
		t.Errorf("leading hyphen errors = %#v", errs)
	}
}

func TestEntryFileRejectsSymlinksAndNonRegular(t *testing.T) {
	dir := t.TempDir()
	outside := filepath.Join(t.TempDir(), "SKILL.md")
	if err := os.WriteFile(outside, []byte("---\nname: demo\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, FileName)); err != nil {
		t.Skipf("symlink unsupported: %v", err)
	}
	if _, err := FindEntryFile(dir); err == nil {
		t.Fatal("symlink entry file accepted")
	}
	if _, err := Load(dir); err == nil {
		t.Fatal("Load followed symlink entry file")
	}
	dir2 := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir2, FileName), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := FindEntryFile(dir2); err == nil {
		t.Error("directory entry file accepted")
	}
}

func TestTemplateNameQuotingAndValidation(t *testing.T) {
	if _, err := RenderTemplate("minimal", "Bad Name", "Use when testing."); err == nil {
		t.Error("invalid skill name accepted by template renderer")
	}
	rendered, err := RenderTemplate("minimal", "demo-skill", "Use when testing: \"quotes\" and newlines.")
	if err != nil {
		t.Fatal(err)
	}
	parsed := ParseContent(rendered.Files[0].Content)
	if !parsed.HasFrontmatter || parsed.Frontmatter.Name != "demo-skill" {
		t.Fatalf("parsed template = %#v err=%v", parsed.Frontmatter, parsed.FrontmatterErr)
	}
	if parsed.FieldLines["name"] != 2 {
		t.Errorf("field lines = %#v", parsed.FieldLines)
	}
}
