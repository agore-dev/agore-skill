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
		"minimal":     {"SKILL.md"},
		"progressive": {"SKILL.md", "references/guide.md"},
		"scripted":    {"SKILL.md", "references/guide.md", "scripts/run.sh"},
	}
	for _, name := range TemplateNames() {
		name := name
		t.Run(name, func(t *testing.T) {
			rendered, err := RenderTemplate(name, "demo-skill", goodDescription)
			if err != nil {
				t.Fatalf("RenderTemplate: %v", err)
			}
			if rendered.Name != name {
				t.Errorf("Name = %q", rendered.Name)
			}
			var paths []string
			for _, file := range rendered.Files {
				paths = append(paths, file.Path)
				text := string(file.Content)
				if !strings.Contains(text, "demo-skill") {
					t.Errorf("%s does not mention skill name:\n%s", file.Path, text)
				}
				if strings.HasPrefix(file.Path, "scripts/") {
					if file.Mode != ScriptMode {
						t.Errorf("%s mode = %o", file.Path, file.Mode)
					}
					if !strings.HasPrefix(text, "#!") {
						t.Errorf("%s missing shebang", file.Path)
					}
				} else if file.Mode != 0o644 {
					t.Errorf("%s mode = %o", file.Path, file.Mode)
				}
			}
			if strings.Join(paths, ",") != strings.Join(wantFiles[name], ",") {
				t.Errorf("files = %#v, want %#v", paths, wantFiles[name])
			}
		})
	}
}

func TestRenderTemplateDefaultsAndValidation(t *testing.T) {
	rendered, err := RenderTemplate("", "demo", goodDescription)
	if err != nil {
		t.Fatalf("RenderTemplate: %v", err)
	}
	if rendered.Name != "progressive" {
		t.Errorf("default Name = %q", rendered.Name)
	}
	if _, err := RenderTemplate("fancy", "demo", goodDescription); err == nil {
		t.Fatal("expected unknown template error")
	}
	if _, err := RenderTemplate("minimal", "  ", goodDescription); err == nil {
		t.Fatal("expected missing name error")
	}
}

func TestRenderTemplateQuotesDescription(t *testing.T) {
	rendered, err := RenderTemplate("minimal", "demo", "Use when a value has a colon: and \"quotes\" inside.")
	if err != nil {
		t.Fatalf("RenderTemplate: %v", err)
	}
	skillMD := string(rendered.Files[0].Content)
	parsed := ParseContent([]byte(skillMD))
	if !parsed.HasFrontmatter {
		t.Fatalf("rendered SKILL.md has invalid frontmatter: %v\n%s", parsed.FrontmatterErr, skillMD)
	}
	if !strings.Contains(parsed.Frontmatter.Description, `colon: and "quotes"`) {
		t.Errorf("Description = %q", parsed.Frontmatter.Description)
	}
}

func TestRenderTemplateNormalizesWhitespace(t *testing.T) {
	rendered, err := RenderTemplate("minimal", "demo", "  Use   when\n a description spans  lines. ")
	if err != nil {
		t.Fatal(err)
	}
	parsed := ParseContent(rendered.Files[0].Content)
	if parsed.Frontmatter.Description != "Use when a description spans lines." {
		t.Errorf("Description = %q", parsed.Frontmatter.Description)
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
		t.Fatalf("WriteTemplate: %v", err)
	}
	for _, file := range rendered.Files {
		path := filepath.Join(target, filepath.FromSlash(file.Path))
		info, err := os.Stat(path)
		if err != nil {
			t.Fatalf("%s: %v", file.Path, err)
		}
		// Windows has no POSIX permission bits; the files still exist and are
		// readable, which is all the platform can represent.
		if runtime.GOOS == "windows" {
			continue
		}
		if info.Mode().Perm() != file.Mode {
			t.Errorf("%s mode = %o, want %o", file.Path, info.Mode().Perm(), file.Mode)
		}
	}
}

func TestWriteTemplateErrors(t *testing.T) {
	if err := WriteTemplate(t.TempDir(), nil); err == nil {
		t.Fatal("expected error for nil template")
	}
	if err := WriteTemplate(t.TempDir(), &RenderedTemplate{}); err == nil {
		t.Fatal("expected error for empty template")
	}
}

func TestYAMLScalarFallback(t *testing.T) {
	// Normal values are valid YAML scalars.
	for _, value := range []string{"plain text", "with: colon", "line\nbreak", ""} {
		if got := yamlScalar(value); got == "" && value != `""` {
			t.Errorf("yamlScalar(%q) = %q", value, got)
		}
	}
}

func TestWriteTemplateTargetIsFile(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "existing")
	if err := os.WriteFile(target, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	rendered, err := RenderTemplate("minimal", "demo-skill", goodDescription)
	if err != nil {
		t.Fatal(err)
	}
	if err := WriteTemplate(target, rendered); err == nil {
		t.Fatal("expected directory creation error")
	}
}

func TestWriteTemplateParentIsFile(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "demo-skill")
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "references"), []byte("blocker"), 0o644); err != nil {
		t.Fatal(err)
	}
	rendered := &RenderedTemplate{Files: []TemplateFile{{Path: "references/guide.md", Content: []byte("x"), Mode: 0o644}}}
	if err := WriteTemplate(target, rendered); err == nil {
		t.Fatal("expected parent directory error")
	}
}

func TestProgressiveAndScriptedExactLinks(t *testing.T) {
	progressive, err := RenderTemplate("progressive", "demo-skill", goodDescription)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(progressive.Files[0].Content), "[references/guide.md](references/guide.md)") {
		t.Error("progressive SKILL.md is missing the exact guide link")
	}
	scripted, err := RenderTemplate("scripted", "demo-skill", goodDescription)
	if err != nil {
		t.Fatal(err)
	}
	content := string(scripted.Files[0].Content)
	for _, link := range []string{"[references/guide.md](references/guide.md)", "[scripts/run.sh](scripts/run.sh)"} {
		if !strings.Contains(content, link) {
			t.Errorf("scripted SKILL.md is missing %s", link)
		}
	}
}
