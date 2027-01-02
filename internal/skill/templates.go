package skill

import (
	"bytes"
	"embed"
	"fmt"
	"github.com/agore-dev/agore-skill/internal/atomicfile"
	"gopkg.in/yaml.v3"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"text/template"
)

//go:embed templates
var templateFS embed.FS

// ScriptMode is the executable mode applied to bundled scripts.
const ScriptMode os.FileMode = 0o755

// TemplateFile is part of the public package API.
type TemplateFile struct {
	Path    string
	Content []byte
	Mode    os.FileMode
}

// RenderedTemplate is part of the public package API.
type RenderedTemplate struct {
	Name  string
	Files []TemplateFile
}

// TemplateNames is part of the public package API.
func TemplateNames() []string { return []string{"minimal", "progressive", "scripted"} }

// RenderTemplate is part of the public package API.
func RenderTemplate(templateName, skillName, description string) (*RenderedTemplate, error) {
	if templateName == "" {
		templateName = "progressive"
	}
	if !slices.Contains(TemplateNames(), templateName) {
		return nil, fmt.Errorf("unknown template %q (allowed: %s)", templateName, strings.Join(TemplateNames(), ", "))
	}
	if err := ValidateName(strings.TrimSpace(skillName)); err != nil {
		return nil, err
	}
	skillName = strings.TrimSpace(skillName)
	root := path.Join("templates", templateName)
	rendered := &RenderedTemplate{Name: templateName}
	data := struct{ Name, Description string }{skillName, normalizeDescription(description)}
	err := fs.WalkDir(templateFS, root, func(filePath string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		rel, err := filepath.Rel(root, filePath)
		if err != nil {
			return err
		}
		rel = strings.TrimSuffix(filepath.ToSlash(rel), ".tmpl")
		raw, err := templateFS.ReadFile(filePath)
		if err != nil {
			return err
		}
		tmpl, err := template.New(rel).Funcs(template.FuncMap{"yaml": yamlScalar}).Parse(string(raw))
		if err != nil {
			return err
		}
		var buf bytes.Buffer
		if err := tmpl.Execute(&buf, data); err != nil {
			return err
		}
		rendered.Files = append(rendered.Files, TemplateFile{Path: rel, Content: buf.Bytes(), Mode: templateMode(rel)})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("render template %s: %w", templateName, err)
	}
	sort.Slice(rendered.Files, func(i, j int) bool { return rendered.Files[i].Path < rendered.Files[j].Path })
	if len(rendered.Files) == 0 {
		return nil, fmt.Errorf("template %q has no files", templateName)
	}
	return rendered, nil
}

func normalizeDescription(description string) string {
	return strings.Join(strings.Fields(description), " ")
}

func yamlScalar(value string) string {
	data, err := yaml.Marshal(value)
	if err != nil {
		return fmt.Sprintf("%q", value)
	}
	return strings.TrimSuffix(string(data), "\n")
}

// WriteTemplate is part of the public package API.
func WriteTemplate(dir string, rendered *RenderedTemplate) error {
	if rendered == nil || len(rendered.Files) == 0 {
		return fmt.Errorf("nothing to write")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create skill directory: %w", err)
	}
	for _, file := range rendered.Files {
		target := filepath.Join(dir, filepath.FromSlash(file.Path))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return fmt.Errorf("create directory for %s: %w", file.Path, err)
		}
		if err := atomicfile.WriteFile(target, file.Content, file.Mode); err != nil {
			return fmt.Errorf("write %s: %w", file.Path, err)
		}
	}
	return nil
}
