// Package filefilter provides the CLI implementation.
package filefilter

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// Filter is part of the public package API.
type Filter struct {
	skillRel   string
	exclude    []*regexp.Regexp
	rootRules  []ignoreRule
	skillRules []ignoreRule
}
type ignoreRule struct {
	re                *regexp.Regexp
	anchored, dirOnly bool
	hasSlash          bool
}

// New is part of the public package API.
func New(root, skillDir string, exclude []string) *Filter {
	skillDir = filepath.Clean(skillDir)
	if root == "" {
		root = skillDir
	}
	root = filepath.Clean(root)
	filter := &Filter{skillRel: "."}
	if rel, err := filepath.Rel(root, skillDir); err == nil {
		filter.skillRel = filepath.ToSlash(filepath.Clean(rel))
	}
	for _, pattern := range exclude {
		if re := compileGlob(pattern); re != nil {
			filter.exclude = append(filter.exclude, re)
		}
	}
	filter.rootRules = readIgnore(filepath.Join(root, ".gitignore"))
	if root != skillDir {
		filter.skillRules = readIgnore(filepath.Join(skillDir, ".gitignore"))
	}
	return filter
}
// Skip is part of the public package API.
func (f *Filter) Skip(rel string, isDir bool) bool {
	rel = cleanRel(rel)
	if rel == "" || rel == "." {
		return false
	}
	if strings.HasPrefix(path.Base(rel), ".") || rel == "agore.yaml" {
		return true
	}
	relRoot := f.relRoot(rel)
	if relRoot == "dist" || strings.HasPrefix(relRoot, "dist/") {
		return true
	}
	if matchRules(f.rootRules, relRoot, isDir) || matchRules(f.skillRules, rel, isDir) {
		return true
	}
	for _, re := range f.exclude {
		if re.MatchString(rel) {
			return true
		}
	}
	return false
}
func (f *Filter) relRoot(rel string) string {
	if f.skillRel == "." || f.skillRel == "" {
		return rel
	}
	return path.Clean(f.skillRel + "/" + rel)
}
func cleanRel(rel string) string {
	if rel == "" {
		return ""
	}
	return path.Clean(strings.TrimPrefix(filepath.ToSlash(rel), "./"))
}
func readIgnore(filename string) []ignoreRule {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil
	}
	var rules []ignoreRule
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "!") {
			continue
		}
		anchored, dirOnly := strings.HasPrefix(line, "/"), strings.HasSuffix(line, "/")
		pattern := filepath.ToSlash(strings.TrimPrefix(strings.TrimSuffix(line, "/"), "/"))
		if pattern == "" {
			continue
		}
		if re := compileGlob(pattern); re != nil {
			rules = append(rules, ignoreRule{re: re, anchored: anchored, dirOnly: dirOnly, hasSlash: strings.Contains(pattern, "/")})
		}
	}
	return rules
}
func matchRules(rules []ignoreRule, rel string, isDir bool) bool {
	for _, rule := range rules {
		if rule.match(rel, isDir) {
			return true
		}
	}
	return false
}
func (r ignoreRule) match(rel string, isDir bool) bool {
	if r.hasSlash || r.anchored {
		if r.re.MatchString(rel) {
			return !r.dirOnly || isDir
		}
		if r.dirOnly {
			parts := strings.Split(rel, "/")
			for i := 1; i < len(parts); i++ {
				if r.re.MatchString(strings.Join(parts[:i], "/")) {
					return true
				}
			}
		}
		return false
	}
	parts := strings.Split(rel, "/")
	if r.dirOnly {
		for i, segment := range parts {
			if r.re.MatchString(segment) && (i < len(parts)-1 || isDir) {
				return true
			}
		}
		return false
	}
	return r.re.MatchString(parts[len(parts)-1])
}
// MatchAny is part of the public package API.
func MatchAny(rel string, patterns []string) bool {
	rel = cleanRel(rel)
	for _, pattern := range patterns {
		if re := compileGlob(pattern); re != nil && re.MatchString(rel) {
			return true
		}
	}
	return false
}
func compileGlob(pattern string) *regexp.Regexp {
	pattern = strings.TrimPrefix(pattern, "./")
	if pattern == "" {
		return nil
	}
	var b strings.Builder
	b.WriteString("^")
	for i := 0; i < len(pattern); i++ {
		switch pattern[i] {
		case '*':
			if i+1 < len(pattern) && pattern[i+1] == '*' {
				i++
				if i+1 < len(pattern) && pattern[i+1] == '/' {
					i++
					b.WriteString("(?:.*/)?")
				} else {
					b.WriteString(".*")
				}
			} else {
				b.WriteString("[^/]*")
			}
		case '?':
			b.WriteString("[^/]")
		case '[':
			end := strings.IndexByte(pattern[i+1:], ']')
			if end < 0 {
				b.WriteString(`\[`)
				continue
			}
			class := pattern[i+1 : i+1+end]
			if strings.HasPrefix(class, "!") {
				class = "^" + class[1:]
			}
			b.WriteString("[" + class + "]")
			i += end + 1
		case '\\':
			if i+1 < len(pattern) {
				i++
				b.WriteString(regexp.QuoteMeta(string(pattern[i])))
			}
		default:
			b.WriteString(regexp.QuoteMeta(string(pattern[i])))
		}
	}
	b.WriteString("$")
	re, err := regexp.Compile(b.String())
	if err != nil {
		return nil
	}
	return re
}
