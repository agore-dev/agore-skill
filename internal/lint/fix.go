// Package lint provides the CLI implementation.
package lint

import (
	"errors"
	"fmt"
	"github.com/agore-dev/agore-skill/internal/skill"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strings"
)

// FilePatch is part of the public package API.
type FilePatch struct {
	File    string
	Content []byte
	AddMode fs.FileMode
	Rules   []string
}

// FixFor is part of the public package API.
func FixFor(d Diagnostic, s *skill.Skill) (*FilePatch, error) {
	for _, rule := range registry {
		if rule.id == d.RuleID && rule.fix != nil {
			return rule.fix(FixContext{Skill: s, Diagnostic: d})
		}
	}
	return nil, nil
}

// ApplyFixes is part of the public package API.
func ApplyFixes(s *skill.Skill, diagnostics []Diagnostic) ([]FilePatch, error) {
	if s == nil {
		return nil, nil
	}
	ordered := append([]Diagnostic(nil), diagnostics...)
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].RuleID != ordered[j].RuleID {
			return ordered[i].RuleID < ordered[j].RuleID
		}
		return ordered[i].File < ordered[j].File
	})
	work := *s
	if work.Raw == nil {
		work.Raw = rawSkillContent(s)
	}
	byFile := map[string]*FilePatch{}
	for _, d := range ordered {
		patch, err := FixFor(d, &work)
		if err != nil {
			return nil, err
		}
		if patch == nil {
			continue
		}
		if patch.File == "" {
			patch.File = work.EntryFileName()
		}
		if patch.Content != nil && isEntryFile(&work, patch.File) {
			parsed := skill.ParseContent(patch.Content)
			if !parsed.HasFrontmatter || parsed.FrontmatterErr != nil {
				return nil, fmt.Errorf("fix for %s would produce invalid %s", d.RuleID, patch.File)
			}
			parsed.Root, parsed.Dir, parsed.RelPath, parsed.Path, parsed.FileName = work.Root, work.Dir, work.RelPath, work.Path, work.FileName
			work = *parsed
		}
		m := byFile[patch.File]
		if m == nil {
			m = &FilePatch{File: patch.File}
			byFile[patch.File] = m
		}
		if patch.Content != nil {
			m.Content = patch.Content
		}
		m.AddMode |= patch.AddMode
		m.Rules = append(m.Rules, d.RuleID)
	}
	files := make([]string, 0, len(byFile))
	for file := range byFile {
		files = append(files, file)
	}
	sort.Strings(files)
	patches := make([]FilePatch, 0, len(files))
	for _, file := range files {
		patches = append(patches, *byFile[file])
	}
	return patches, nil
}
func isEntryFile(s *skill.Skill, file string) bool {
	return filepath.ToSlash(file) == s.EntryFileName()
}
func rawSkillContent(s *skill.Skill) []byte {
	if s == nil {
		return nil
	}
	if s.Raw != nil {
		return s.Raw
	}
	if s.Path == "" {
		return nil
	}
	data, _ := os.ReadFile(s.Path)
	return data
}
func splitFrontmatter(raw []byte) (fmLines []string, body []byte, ok bool) {
	data := string(raw)
	bom := ""
	if strings.HasPrefix(data, "\ufeff") {
		bom, data = "\ufeff", data[3:]
	}
	firstEnd := strings.IndexByte(data, '\n')
	if firstEnd < 0 || strings.TrimSpace(strings.TrimSuffix(data[:firstEnd], "\r")) != "---" {
		return nil, nil, false
	}
	fmLines = []string{bom + data[:firstEnd+1]}
	for offset := firstEnd + 1; offset < len(data); {
		next := strings.IndexByte(data[offset:], '\n')
		end := len(data)
		if next >= 0 {
			end = offset + next + 1
		}
		line := data[offset:end]
		fmLines = append(fmLines, line)
		if strings.TrimSpace(trimLineEOL(line)) == "---" {
			return fmLines, []byte(data[end:]), true
		}
		offset = end
	}
	return nil, nil, false
}
func trimLineEOL(line string) string { return strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r") }
func joinFrontmatter(fmLines []string, body []byte) []byte {
	return append([]byte(strings.Join(fmLines, "")), body...)
}
func topLevelKeyLine(line, key string) bool {
	if strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") || !strings.HasPrefix(line, key) {
		return false
	}
	return strings.HasPrefix(strings.TrimLeft(line[len(key):], " \t"), ":")
}
func keysContain(fmLines []string, key string) bool {
	for _, line := range fmLines[1 : len(fmLines)-1] {
		if topLevelKeyLine(trimLineEOL(line), key) {
			return true
		}
	}
	return false
}
func fixSpec001(ctx FixContext) (*FilePatch, error) {
	s := ctx.Skill
	if s == nil || !s.HasFrontmatter || !slices.Contains(s.UnknownFields, "allowed_tools") {
		return nil, nil
	}
	fmLines, body, ok := splitFrontmatter(rawSkillContent(s))
	if !ok || keysContain(fmLines, "allowed-tools") {
		return nil, nil
	}
	for i := 1; i < len(fmLines)-1; i++ {
		if !topLevelKeyLine(trimLineEOL(fmLines[i]), "allowed_tools") {
			continue
		}
		fmLines[i] = "allowed-tools" + fmLines[i][len("allowed_tools"):]
		updated := joinFrontmatter(fmLines, body)
		parsed := skill.ParseContent(updated)
		if !parsed.HasFrontmatter || parsed.FrontmatterErr != nil || slices.Contains(parsed.UnknownFields, "allowed_tools") {
			return nil, errors.New("fix for SPEC-001 did not produce valid frontmatter")
		}
		return &FilePatch{File: s.EntryFileName(), Content: updated}, nil
	}
	return nil, nil
}
func fixSpec002(ctx FixContext) (*FilePatch, error) {
	s := ctx.Skill
	if s == nil || !s.HasFrontmatter || s.Dir == "" {
		return nil, nil
	}
	name, dirName := s.Frontmatter.Name, filepath.Base(s.Dir)
	replacement, ok := nameLowercaseCandidate(name, dirName)
	if !ok {
		return nil, nil
	}
	fmLines, body, ok := splitFrontmatter(rawSkillContent(s))
	if !ok {
		return nil, nil
	}
	for i := 1; i < len(fmLines)-1; i++ {
		if !topLevelKeyLine(trimLineEOL(fmLines[i]), "name") {
			continue
		}
		line, ok := replaceScalarValue(fmLines[i], replacement)
		if !ok {
			return nil, nil
		}
		fmLines[i] = line
		updated := joinFrontmatter(fmLines, body)
		parsed := skill.ParseContent(updated)
		if !parsed.HasFrontmatter || parsed.FrontmatterErr != nil || parsed.Frontmatter.Name != replacement || !spec002Valid(parsed.Frontmatter.Name, dirName) {
			return nil, errors.New("fix for SPEC-002 did not produce a valid skill name")
		}
		return &FilePatch{File: s.EntryFileName(), Content: updated}, nil
	}
	return nil, nil
}

var nameLineRe = regexp.MustCompile(`^(name[ \t]*:[ \t]*)(.*)$`)

func replaceScalarValue(line, repl string) (string, bool) {
	content := trimLineEOL(line)
	m := nameLineRe.FindStringSubmatch(content)
	if m == nil {
		return "", false
	}
	prefix, rest := m[1], m[2]
	if rest == "" {
		return "", false
	}
	if rest[0] == '\'' || rest[0] == '"' {
		quote := rest[0]
		end := strings.IndexByte(rest[1:], quote)
		if end < 0 {
			return "", false
		}
		end++
		tail := rest[end+1:]
		if trimmed := strings.TrimSpace(tail); trimmed != "" && !strings.HasPrefix(trimmed, "#") {
			return "", false
		}
		return prefix + string(quote) + repl + string(quote) + tail + line[len(content):], true
	}
	end := strings.IndexAny(rest, " \t")
	value, tail := rest, ""
	if end >= 0 {
		value, tail = rest[:end], rest[end:]
	}
	if value == "" || strings.HasPrefix(value, "#") {
		return "", false
	}
	if trimmed := strings.TrimSpace(tail); trimmed != "" && !strings.HasPrefix(trimmed, "#") {
		return "", false
	}
	return prefix + repl + tail + line[len(content):], true
}
func fixSec002(ctx FixContext) (*FilePatch, error) {
	if runtime.GOOS == "windows" || ctx.Skill == nil || ctx.Skill.Dir == "" {
		return nil, nil
	}
	raw := filepath.ToSlash(strings.TrimPrefix(ctx.Diagnostic.File, "./"))
	if strings.Contains(raw, `\`) {
		return nil, nil
	}
	rel := path.Clean(raw)
	if rel == "" || rel == "." || rel == ".." || strings.HasPrefix(rel, "/") || strings.HasPrefix(rel, "../") {
		return nil, nil
	}
	filePath := filepath.Join(ctx.Skill.Dir, filepath.FromSlash(rel))
	info, err := os.Lstat(filePath)
	if err != nil || info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() || info.Mode().Perm()&0o111 != 0 {
		return nil, nil
	}
	data, err := os.ReadFile(filePath)
	if err != nil || !strings.HasPrefix(string(data), "#!") {
		return nil, nil
	}
	return &FilePatch{File: rel, AddMode: 0o111}, nil
}
