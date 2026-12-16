package skill

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const goodDescription = "Use when testing template rendering and lifecycle behavior in agore-skill."

func TestRenderTemplateAll(t *testing.T) {
	wantFiles := map[string][]string{
		"minimal": {"SKILL.md"}, "progressive": {"SKILL.md", "references/guide.md"},
		"scripted": {"SKILL.md", "references/guide.md", "scripts/run.sh"},
	}
	for _, name := range TemplateNames() {
		rendered, err := RenderTemplate(name, "demo-skill", goodDescription)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		var paths []string
		for _, file := range rendered.Files {
			paths = append(paths, file.Path)
			text := string(file.Content)
			if !strings.Contains(text, "demo-skill") {
				t.Errorf("%s does not mention name", file.Path)
			}
			if strings.HasPrefix(file.Path, "scripts/") {
				if file.Mode != ScriptMode || !strings.HasPrefix(text, "#!") {
					t.Errorf("%s mode=%o shebang missing", file.Path, file.Mode)
				}
			} else if file.Mode != 0o644 {
				t.Errorf("%s mode = %o", file.Path, file.Mode)
			}
		}
		if strings.Join(paths, ",") != strings.Join(wantFiles[name], ",") {
			t.Errorf("%s files = %#v", name, paths)
		}
	}
}

func TestRenderTemplateDefaultsAndValidation(t *testing.T) {
	rendered, err := RenderTemplate("", "demo", goodDescription)
	if err != nil || rendered.Name != "progressive" {
		t.Fatalf("default = %#v, %v", rendered, err)
	}
	if _, err := RenderTemplate("fancy", "demo", goodDescription); err == nil {
		t.Fatal("expected unknown template error")
	}
	if _, err := RenderTemplate("minimal", "  ", goodDescription); err == nil {
		t.Fatal("expected missing name error")
	}
}

func TestRenderTemplateDescriptions(t *testing.T) {
	rendered, err := RenderTemplate("minimal", "demo", "Use when a value has a colon: and \"quotes\" inside.")
	if err != nil {
		t.Fatal(err)
	}
	parsed := ParseContent(rendered.Files[0].Content)
	if !parsed.HasFrontmatter || !strings.Contains(parsed.Frontmatter.Description, `colon: and "quotes"`) {
		t.Errorf("description = %q err=%v", parsed.Frontmatter.Description, parsed.FrontmatterErr)
	}
	rendered, err = RenderTemplate("minimal", "demo", "  Use   when\n a description spans  lines. ")
	if err != nil {
		t.Fatal(err)
	}
	if got := ParseContent(rendered.Files[0].Content).Frontmatter.Description; got != "Use when a description spans lines." {
		t.Errorf("normalized = %q", got)
	}
	if got := yamlScalar("line\nbreak"); got == "" {
		t.Error("yamlScalar returned empty")
	}
}

func TestWriteTemplate(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "demo-skill")
	rendered, err := RenderTemplate("scripted", "demo-skill", goodDescription)
	if err != nil {
		t.Fatal(err)
	}
	if err := WriteTemplate(target, rendered); err != nil {
		t.Fatal(err)
	}
	for _, file := range rendered.Files {
		path := filepath.Join(target, filepath.FromSlash(file.Path))
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if runtime.GOOS != "windows" && info.Mode().Perm() != file.Mode {
			t.Errorf("%s mode = %o", file.Path, info.Mode().Perm())
		}
	}
	if err := WriteTemplate(target, nil); err == nil {
		t.Error("expected nil template error")
	}
	if err := WriteTemplate(target, &RenderedTemplate{}); err == nil {
		t.Error("expected empty template error")
	}
	existing := filepath.Join(dir, "existing")
	if err := os.WriteFile(existing, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	minimal, _ := RenderTemplate("minimal", "demo-skill", goodDescription)
	if err := WriteTemplate(existing, minimal); err == nil {
		t.Error("expected directory error")
	}
	blocked := filepath.Join(dir, "blocked")
	if err := os.MkdirAll(blocked, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(blocked, "references"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := WriteTemplate(blocked, &RenderedTemplate{Files: []TemplateFile{{Path: "references/guide.md", Content: []byte("x"), Mode: 0o644}}}); err == nil {
		t.Error("expected parent directory error")
	}
}

func TestTemplateExactLinks(t *testing.T) {
	progressive, _ := RenderTemplate("progressive", "demo-skill", goodDescription)
	if !strings.Contains(string(progressive.Files[0].Content), "[references/guide.md](references/guide.md)") {
		t.Error("progressive link missing")
	}
	scripted, _ := RenderTemplate("scripted", "demo-skill", goodDescription)
	for _, link := range []string{"[references/guide.md](references/guide.md)", "[scripts/run.sh](scripts/run.sh)"} {
		if !strings.Contains(string(scripted.Files[0].Content), link) {
			t.Errorf("scripted missing %s", link)
		}
	}
}
