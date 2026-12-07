// Package skill parses SKILL.md files and renders the built-in scaffolds.
package skill

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// FileName is the marker and entry point of every skill.
const FileName = "SKILL.md"

// Frontmatter is the YAML header of a SKILL.md file.
type Frontmatter struct {
	Name          string            `yaml:"name"`
	Description   string            `yaml:"description"`
	License       string            `yaml:"license,omitempty"`
	Compatibility string            `yaml:"compatibility,omitempty"`
	AllowedTools  string            `yaml:"allowed-tools,omitempty"`
	Metadata      map[string]string `yaml:"metadata,omitempty"`
}

// Skill is a parsed SKILL.md together with its location and local references.
type Skill struct {
	// Root is the workspace root the skill was discovered from. It may be set
	// after Load by the caller.
	Root string
	// Dir is the absolute skill directory.
	Dir string
	// RelPath is the skill directory relative to Root, slash separated.
	RelPath string
	// Path is the SKILL.md path.
	Path string
	// Raw is the complete SKILL.md contents.
	Raw []byte
	// Frontmatter is the parsed YAML header.
	Frontmatter Frontmatter
	// Body is the Markdown content following the frontmatter.
	Body string
	// HasFrontmatter is true only when the block was found and parsed.
	HasFrontmatter bool
	// FrontmatterErr records a malformed or invalid frontmatter block.
	FrontmatterErr error
	// References are cleaned, de-duplicated paths relative to Dir.
	References []string
	// UnknownFields lists frontmatter top-level keys outside the
	// agentskills.io schema, sorted for deterministic diagnostics.
	UnknownFields []string
}

var (
	markdownLinkRe = regexp.MustCompile(`\[[^\]]*\]\(([^)#\s]+)`)
	explicitRefRe  = regexp.MustCompile("(?:^|[\\s`\"'(\\[])((?:\\./)?(?:references|scripts|assets)/[a-zA-Z0-9._/-]+)")
	schemeRe       = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*:`)
	allowedFields  = map[string]struct{}{
		"name":          {},
		"description":   {},
		"license":       {},
		"compatibility": {},
		"allowed-tools": {},
		"metadata":      {},
	}
)

// Load reads and parses <dir>/SKILL.md.
func Load(dir string) (*Skill, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("resolve skill directory %s: %w", dir, err)
	}
	s := ParseFile(filepath.Join(abs, FileName))
	s.Dir = abs
	s.RelPath = filepath.ToSlash(filepath.Base(abs))
	data, readErr := os.ReadFile(s.Path)
	if readErr != nil {
		if errors.Is(readErr, fs.ErrNotExist) {
			return s, fmt.Errorf("read %s: %w", s.Path, readErr)
		}
		return s, fmt.Errorf("read %s: %w", s.Path, readErr)
	}
	parsed := ParseContent(data)
	parsed.Root = s.Root
	parsed.Dir = abs
	parsed.RelPath = s.RelPath
	parsed.Path = s.Path
	return parsed, nil
}

// ParseFile builds a skill shell for an explicit SKILL.md path.
func ParseFile(skillPath string) *Skill {
	return &Skill{Path: skillPath, Dir: filepath.Dir(skillPath)}
}

// ParseContent parses a complete SKILL.md document.
func ParseContent(content []byte) *Skill {
	s := &Skill{Raw: content}
	raw := string(content)
	raw = strings.TrimPrefix(raw, "\ufeff")
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	s.Body = normalized

	if !strings.HasPrefix(normalized, "---\n") {
		s.FrontmatterErr = errors.New("missing frontmatter opening delimiter")
		s.References = ExtractReferences(normalized)
		return s
	}

	rest := normalized[len("---\n"):]
	end := findClosingDelimiter(rest)
	if end < 0 {
		s.FrontmatterErr = errors.New("missing frontmatter closing delimiter")
		s.References = ExtractReferences(normalized)
		return s
	}
	header := rest[:end]
	body := rest[end:]
	s.Body = body
	if idx := strings.Index(body, "\n"); idx >= 0 {
		body = body[idx+1:]
	} else {
		body = ""
	}
	s.Body = body

	if err := yaml.Unmarshal([]byte(header), &s.Frontmatter); err != nil {
		s.FrontmatterErr = fmt.Errorf("parse frontmatter: %w", err)
	} else {
		s.HasFrontmatter = true
		s.UnknownFields = unknownFields(header)
	}
	s.References = ExtractReferences(s.Body)
	return s
}

func unknownFields(header string) []string {
	var raw map[string]any
	if err := yaml.Unmarshal([]byte(header), &raw); err != nil {
		return nil
	}
	var unknown []string
	for key := range raw {
		if _, ok := allowedFields[key]; !ok {
			unknown = append(unknown, key)
		}
	}
	sort.Strings(unknown)
	return unknown
}

// findClosingDelimiter returns the byte offset of the line break that ends the
// frontmatter, or -1. Input has already been LF-normalized.
func findClosingDelimiter(rest string) int {
	offset := 0
	for {
		next := strings.IndexByte(rest[offset:], '\n')
		line := ""
		if next < 0 {
			line = rest[offset:]
		} else {
			line = rest[offset : offset+next]
		}
		if strings.TrimSpace(line) == "---" {
			return offset
		}
		if next < 0 {
			return -1
		}
		offset += next + 1
	}
}

// BodyLines counts the lines of the Markdown body, ignoring one trailing
// newline and returning 0 for an empty body.
func (s *Skill) BodyLines() int {
	body := strings.TrimSuffix(s.Body, "\n")
	if body == "" {
		return 0
	}
	return strings.Count(body, "\n") + 1
}

// ExtractReferences extracts local Markdown links and explicit references/,
// scripts/ and assets/ paths. External URLs, mail links, anchors, absolute
// paths and paths escaping the skill directory are ignored.
func ExtractReferences(body string) []string {
	seen := make(map[string]struct{})
	var refs []string
	add := func(candidate string) {
		candidate = strings.TrimSpace(candidate)
		candidate = strings.TrimRight(candidate, ".,;:!?")
		candidate = strings.Trim(candidate, "<>\"'`")
		if candidate == "" {
			return
		}
		lower := strings.ToLower(candidate)
		if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") ||
			strings.HasPrefix(lower, "mailto:") || strings.HasPrefix(lower, "#") ||
			strings.HasPrefix(lower, "data:") || schemeRe.MatchString(candidate) {
			return
		}
		if idx := strings.IndexAny(candidate, "?#"); idx >= 0 {
			candidate = candidate[:idx]
		}
		if candidate == "" || isAbsoluteReference(candidate) {
			return
		}
		cleaned := filepath.ToSlash(filepath.Clean(candidate))
		if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
			return
		}
		if _, ok := seen[cleaned]; ok {
			return
		}
		seen[cleaned] = struct{}{}
		refs = append(refs, cleaned)
	}

	for _, match := range markdownLinkRe.FindAllStringSubmatch(body, -1) {
		add(match[1])
	}
	for _, match := range explicitRefRe.FindAllStringSubmatch(body, -1) {
		add(match[1])
	}
	return refs
}

// isAbsoluteReference reports whether a reference points outside the skill
// directory. A leading slash is absolute on every platform; filepath.IsAbs
// additionally catches native Windows drive and UNC paths.
func isAbsoluteReference(ref string) bool {
	return strings.HasPrefix(ref, "/") || filepath.IsAbs(ref)
}

// ScriptMode is the mode used for generated scripts.
const ScriptMode os.FileMode = 0o755

// templateMode decides the on-disk mode for a rendered template file.
func templateMode(rel string) os.FileMode {
	if path.Dir(filepath.ToSlash(rel)) == "scripts" || strings.HasPrefix(filepath.ToSlash(rel), "scripts/") {
		return ScriptMode
	}
	return 0o644
}
