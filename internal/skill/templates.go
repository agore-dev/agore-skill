package skill

import (
	"bytes"
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"text/template"

	"gopkg.in/yaml.v3"
)

//go:embed templates
var templateFS embed.FS

// TemplateFile is one file of a rendered scaffold.
type TemplateFile struct {
	// Path is slash separated and relative to the skill directory.
	Path string
	// Content is the rendered file content.
	Content []byte
	// Mode is the file mode to use when writing.
	Mode os.FileMode
}

// RenderedTemplate is a complete scaffold ready to be written.
type RenderedTemplate struct {
	Name  string
	Files []TemplateFile
}

// TemplateNames lists the built-in scaffold names.
func TemplateNames() []string {
	return []string{"minimal", "progressive", "scripted"}
}

// RenderTemplate renders one of the built-in scaffolds.
func RenderTemplate(templateName, skillName, description string) (*RenderedTemplate, error) {
	if templateName == "" {
		templateName = "progressive"
	}
	valid := false
	for _, name := range TemplateNames() {
		if name == templateName {
			valid = true
			break
		}
	}
	if !valid {
		return nil, fmt.Errorf("unknown template %q (allowed: %s)", templateName, strings.Join(TemplateNames(), ", "))
	}
	if strings.TrimSpace(skillName) == "" {
		return nil, fmt.Errorf("skill name is required")
	}

	root := path.Join("templates", templateName)
	rendered := &RenderedTemplate{Name: templateName}
	data := struct {
		Name        string
		Description string
	}{
		Name:        skillName,
		Description: normalizeDescription(description),
	}

	err := fs.WalkDir(templateFS, root, func(filePath string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, filePath)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		rel = strings.TrimSuffix(rel, ".tmpl")
		raw, err := templateFS.ReadFile(filePath)
		if err != nil {
			return err
		}
		tmpl, err := template.New(rel).Funcs(template.FuncMap{"yaml": yamlScalar}).Parse(string(raw))
		if err != nil {
			return fmt.Errorf("parse template %s: %w", filePath, err)
		}
		var buf bytes.Buffer
		if err := tmpl.Execute(&buf, data); err != nil {
			return fmt.Errorf("render template %s: %w", filePath, err)
		}
		rendered.Files = append(rendered.Files, TemplateFile{
			Path:    rel,
			Content: buf.Bytes(),
			Mode:    templateMode(rel),
		})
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

// WriteTemplate writes a rendered scaffold into dir. It never overwrites an
// existing skill directory: callers must ensure the target does not exist.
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
		if err := os.WriteFile(target, file.Content, file.Mode); err != nil {
			return fmt.Errorf("write %s: %w", file.Path, err)
		}
		// WriteFile only applies the mode on creation; enforce it explicitly so
		// generated scripts stay executable even if the umask interfered.
		if err := os.Chmod(target, file.Mode); err != nil {
			return fmt.Errorf("chmod %s: %w", file.Path, err)
		}
	}
	return nil
}
