// Package skill provides the CLI implementation.
package skill

import (
	"errors"
	"fmt"
	"gopkg.in/yaml.v3"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// FileName is part of the public package API.
const FileName = "SKILL.md"

// Frontmatter is part of the public package API.
type Frontmatter struct {
	Name          string            `yaml:"name"`
	Description   string            `yaml:"description"`
	License       string            `yaml:"license,omitempty"`
	Compatibility string            `yaml:"compatibility,omitempty"`
	AllowedTools  string            `yaml:"allowed-tools,omitempty"`
	Metadata      map[string]string `yaml:"metadata,omitempty"`
}
// Skill is part of the public package API.
type Skill struct {
	Root           string
	Dir            string
	RelPath        string
	Path           string
	Raw            []byte
	Frontmatter    Frontmatter
	Body           string
	HasFrontmatter bool
	FrontmatterErr error
	References     []string
	UnknownFields  []string
}

var (
	markdownLinkRe = regexp.MustCompile(`\[[^\]]*\]\(([^)#\s]+)`)
	explicitRefRe  = regexp.MustCompile("(?:^|[\\s`\"'(\\[])((?:\\./)?(?:references|scripts|assets)/[a-zA-Z0-9._/-]+)")
	schemeRe       = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*:`)
	allowedFields  = map[string]struct{}{"name": {}, "description": {}, "license": {}, "compatibility": {}, "allowed-tools": {}, "metadata": {}}
)

// Load is part of the public package API.
func Load(dir string) (*Skill, error) {
	abs, err := filepath.Abs(dir)
	if err != nil { return nil, fmt.Errorf("resolve skill directory %s: %w", dir, err) }
	s := ParseFile(filepath.Join(abs, FileName))
	s.Dir, s.RelPath = abs, filepath.ToSlash(filepath.Base(abs))
	data, readErr := os.ReadFile(s.Path)
	if readErr != nil { return s, fmt.Errorf("read %s: %w", s.Path, readErr) }
	parsed := ParseContent(data)
	parsed.Root, parsed.Dir, parsed.RelPath, parsed.Path = s.Root, abs, s.RelPath, s.Path
	return parsed, nil
}
// ParseFile is part of the public package API.
func ParseFile(skillPath string) *Skill { return &Skill{Path: skillPath, Dir: filepath.Dir(skillPath)} }
// ParseContent is part of the public package API.
func ParseContent(content []byte) *Skill {
	s := &Skill{Raw: content}
	normalized := strings.ReplaceAll(strings.TrimPrefix(string(content), "\ufeff"), "\r\n", "\n")
	s.Body = normalized
	if !strings.HasPrefix(normalized, "---\n") {
		s.FrontmatterErr = errors.New("missing frontmatter opening delimiter")
		s.References = ExtractReferences(normalized)
		return s
	}
	rest := normalized[4:]
	end := findClosingDelimiter(rest)
	if end < 0 {
		s.FrontmatterErr = errors.New("missing frontmatter closing delimiter")
		s.References = ExtractReferences(normalized)
		return s
	}
	after := rest[end:]
	if idx := strings.Index(after, "\n"); idx >= 0 {
		s.Body = after[idx+1:]
	} else {
		s.Body = ""
	}
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(rest[:end]), &doc); err != nil {
		s.FrontmatterErr = fmt.Errorf("parse frontmatter: %w", err)
	} else if err := doc.Decode(&s.Frontmatter); err != nil {
		s.FrontmatterErr = fmt.Errorf("parse frontmatter: %w", err)
	} else {
		s.HasFrontmatter = true
		s.UnknownFields = unknownFields(&doc)
	}
	s.References = ExtractReferences(s.Body)
	return s
}
func unknownFields(doc *yaml.Node) []string {
	if doc == nil || doc.Kind != yaml.DocumentNode || len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode { return nil }
	var unknown []string
	m := doc.Content[0]
	for i := 0; i+1 < len(m.Content); i += 2 {
		if _, ok := allowedFields[m.Content[i].Value]; !ok {
			unknown = append(unknown, m.Content[i].Value)
		}
	}
	sort.Strings(unknown)
	return unknown
}
func findClosingDelimiter(rest string) int {
	for offset := 0; offset <= len(rest); {
		next := strings.IndexByte(rest[offset:], '\n')
		line := rest[offset:]
		if next >= 0 {
			line = rest[offset : offset+next]
		}
		if strings.TrimSpace(line) == "---" { return offset }
		if next < 0 { return -1 }
		offset += next + 1
	}
	return -1
}
// BodyLines is part of the public package API.
func (s *Skill) BodyLines() int {
	body := strings.TrimSuffix(s.Body, "\n")
	if body == "" { return 0 }
	return strings.Count(body, "\n") + 1
}
// NormalizeRef is part of the public package API.
func NormalizeRef(link string) (string, bool) {
	ref := strings.Trim(strings.TrimRight(strings.TrimSpace(link), ".,;:!?"), "<>\"'`")
	if ref == "" { return "", false }
	lower := strings.ToLower(ref)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "mailto:") ||
		strings.HasPrefix(lower, "#") || strings.HasPrefix(lower, "data:") || schemeRe.MatchString(ref) {
		return "", false
	}
	if idx := strings.IndexAny(ref, "?#"); idx >= 0 {
		ref = ref[:idx]
	}
	ref = strings.TrimRight(ref, ".,;:!?")
	if ref == "" || strings.HasPrefix(ref, "/") || filepath.IsAbs(ref) { return "", false }
	cleaned := strings.TrimPrefix(filepath.ToSlash(filepath.Clean(ref)), "./")
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", false
	}
	return cleaned, true
}
// ExtractReferences is part of the public package API.
func ExtractReferences(body string) []string {
	seen := map[string]struct{}{}
	var refs []string
	add := func(candidate string) {
		cleaned, ok := NormalizeRef(candidate)
		if !ok {
			return
		}
		if _, dup := seen[cleaned]; !dup {
			seen[cleaned] = struct{}{}
			refs = append(refs, cleaned)
		}
	}
	for _, match := range markdownLinkRe.FindAllStringSubmatch(body, -1) {
		add(match[1])
	}
	for _, match := range explicitRefRe.FindAllStringSubmatch(body, -1) {
		add(match[1])
	}
	return refs
}

// ScriptMode is part of the public package API.
const ScriptMode os.FileMode = 0o755

func templateMode(rel string) os.FileMode {
	slash := filepath.ToSlash(rel)
	if path.Dir(slash) == "scripts" || strings.HasPrefix(slash, "scripts/") {
		return ScriptMode
	}
	return 0o644
}
