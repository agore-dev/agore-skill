// Package skill provides the CLI implementation.
package skill

import (
	"errors"
	"fmt"
	"gopkg.in/yaml.v3"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

// FileName is the canonical marker and entry point of every skill.
const FileName = "SKILL.md"

// LowercaseFileName is the accepted lowercase spelling of the entry point.
const LowercaseFileName = "skill.md"

// File size and aggregate read limits.
const (
	MaxSkillFileBytes  = 2 << 20
	MaxSkillTotalBytes = 64 << 20
	MaxTextFileBytes   = 10 << 20
	MaxConfigBytes     = 1 << 20
	maxSkillNameLen    = 64
)

// ErrEntryFileNotFound reports a skill directory without SKILL.md or skill.md.
var ErrEntryFileNotFound = errors.New("skill entry file not found")

// IsEntryFileName reports whether name is a recognised skill entry point.
func IsEntryFileName(name string) bool { return name == FileName || name == LowercaseFileName }

var kebabNameRe = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// ValidateName is the single source of truth for skill names across lint,
// create, release, and git tag parsing. Names are lowercase ASCII kebab-case,
// 1-64 characters, with no leading/trailing or consecutive hyphens.
func ValidateName(name string) error {
	if errs := ValidateNameErrors(name); len(errs) > 0 {
		return errors.New(errs[0])
	}
	return nil
}

// ValidateNameErrors reports every naming rule violated by name.
func ValidateNameErrors(name string) []string {
	if name == "" {
		return []string{"skill name is required"}
	}
	var errs []string
	if count := utf8.RuneCountInString(name); count > maxSkillNameLen {
		errs = append(errs, fmt.Sprintf("skill name %q must be at most %d characters (got %d)", name, maxSkillNameLen, count))
	}
	if strings.ToLower(name) != name {
		errs = append(errs, fmt.Sprintf("skill name %q must be lowercase", name))
	}
	if strings.HasPrefix(name, "-") || strings.HasSuffix(name, "-") {
		errs = append(errs, fmt.Sprintf("skill name %q must not start or end with a hyphen", name))
	}
	if strings.Contains(name, "--") {
		errs = append(errs, fmt.Sprintf("skill name %q must not contain consecutive hyphens", name))
	}
	if !kebabNameRe.MatchString(strings.ToLower(name)) {
		errs = append(errs, fmt.Sprintf("skill name %q may contain only lowercase ASCII letters, numbers, and hyphens", name))
	}
	return errs
}

// FindEntryFile returns the entry file name inside dir. The canonical
// uppercase SKILL.md wins when both spellings exist. Symbolic links are never
// accepted as entry files.
func FindEntryFile(dir string) (string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", fmt.Errorf("%w: resolve %q: %v", ErrEntryFileNotFound, dir, err)
	}
	root, err := os.OpenRoot(abs)
	if err != nil {
		return "", fmt.Errorf("%w: %s not found in skill directory %q", ErrEntryFileNotFound, FileName, dir)
	}
	defer func() { _ = root.Close() }()
	for _, name := range []string{FileName, LowercaseFileName} {
		info, err := root.Lstat(name)
		if err == nil && info.Mode()&os.ModeSymlink == 0 && info.Mode().IsRegular() {
			return name, nil
		}
	}
	return "", fmt.Errorf("%w: %s not found in skill directory %q", ErrEntryFileNotFound, FileName, dir)
}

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
	FileName       string
	Raw            []byte
	Frontmatter    Frontmatter
	Body           string
	HasFrontmatter bool
	FrontmatterErr error
	EntryMissing   bool
	References     []string
	UnknownFields  []string
	FieldLines     map[string]int
}

var (
	markdownLinkRe = regexp.MustCompile(`\[[^\]]*\]\(([^)#\s]+)`)
	explicitRefRe  = regexp.MustCompile("(?:^|[\\s`\"'(\\[])((?:\\./)?(?:references|scripts|assets)/[a-zA-Z0-9._/-]+)")
	schemeRe       = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*:`)
	allowedFields  = map[string]struct{}{"name": {}, "description": {}, "license": {}, "compatibility": {}, "allowed-tools": {}, "metadata": {}}
)

// Load reads and parses the entry file in dir, preferring SKILL.md over
// skill.md. When neither exists it returns a shell marked EntryMissing together
// with ErrEntryFileNotFound.
func Load(dir string) (*Skill, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("resolve skill directory %s: %w", dir, err)
	}
	name, err := FindEntryFile(abs)
	if err != nil {
		s := ParseFile(filepath.Join(abs, FileName))
		s.Dir, s.RelPath, s.FileName, s.EntryMissing = abs, filepath.ToSlash(filepath.Base(abs)), "", true
		return s, err
	}
	s := ParseFile(filepath.Join(abs, name))
	s.Dir, s.RelPath = abs, filepath.ToSlash(filepath.Base(abs))
	data, readErr := readEntryFile(abs, name)
	if readErr != nil {
		return s, fmt.Errorf("read %s: %w", s.Path, readErr)
	}
	parsed := ParseContent(data)
	parsed.Root, parsed.Dir, parsed.RelPath, parsed.Path, parsed.FileName = s.Root, abs, s.RelPath, s.Path, name
	return parsed, nil
}

func readEntryFile(absDir, name string) ([]byte, error) {
	root, err := os.OpenRoot(absDir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	info, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s must be a regular file, not a symlink or special file", name)
	}
	if info.Size() > MaxSkillFileBytes {
		return nil, fmt.Errorf("%s exceeds the %d-byte limit", name, MaxSkillFileBytes)
	}
	f, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, MaxSkillFileBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > MaxSkillFileBytes {
		return nil, fmt.Errorf("%s exceeds the %d-byte limit", name, MaxSkillFileBytes)
	}
	return data, nil
}

// ParseFile builds a skill shell for an explicit entry file path.
func ParseFile(skillPath string) *Skill {
	return &Skill{Path: skillPath, FileName: filepath.Base(skillPath), Dir: filepath.Dir(skillPath)}
}

// EntryFileName returns the actual entry file name, falling back to the
// canonical SKILL.md for skills built without a file path.
func (s *Skill) EntryFileName() string {
	if s != nil && s.FileName != "" {
		return s.FileName
	}
	return FileName
}

// ParseContent is part of the public package API.
func ParseContent(content []byte) *Skill {
	s := &Skill{Raw: content, FieldLines: map[string]int{}}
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
		s.FieldLines = fieldLines(&doc)
	}
	s.References = ExtractReferences(s.Body)
	return s
}

func fieldLines(doc *yaml.Node) map[string]int {
	lines := map[string]int{}
	if doc == nil || doc.Kind != yaml.DocumentNode || len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return lines
	}
	m := doc.Content[0]
	for i := 0; i+1 < len(m.Content); i += 2 {
		key := m.Content[i]
		if key.Kind == yaml.ScalarNode && key.Value != "" {
			// The frontmatter starts on line 2 of the entry file.
			lines[key.Value] = key.Line + 1
		}
	}
	return lines
}

func unknownFields(doc *yaml.Node) []string {
	if doc == nil || doc.Kind != yaml.DocumentNode || len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return nil
	}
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
		if strings.TrimSpace(line) == "---" {
			return offset
		}
		if next < 0 {
			return -1
		}
		offset += next + 1
	}
	return -1
}

// BodyLines is part of the public package API.
func (s *Skill) BodyLines() int {
	body := strings.TrimSuffix(s.Body, "\n")
	if body == "" {
		return 0
	}
	return strings.Count(body, "\n") + 1
}

// NormalizeRef is part of the public package API.
func NormalizeRef(link string) (string, bool) {
	ref := strings.Trim(strings.TrimRight(strings.TrimSpace(link), ".,;:!?"), "<>\"'`")
	if ref == "" {
		return "", false
	}
	lower := strings.ToLower(ref)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "mailto:") ||
		strings.HasPrefix(lower, "#") || strings.HasPrefix(lower, "data:") || schemeRe.MatchString(ref) {
		return "", false
	}
	if idx := strings.IndexAny(ref, "?#"); idx >= 0 {
		ref = ref[:idx]
	}
	ref = strings.TrimRight(ref, ".,;:!?")
	if ref == "" || strings.HasPrefix(ref, "/") || filepath.IsAbs(ref) {
		return "", false
	}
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

func templateMode(rel string) os.FileMode {
	slash := filepath.ToSlash(rel)
	if path.Dir(slash) == "scripts" || strings.HasPrefix(slash, "scripts/") {
		return ScriptMode
	}
	return 0o644
}
