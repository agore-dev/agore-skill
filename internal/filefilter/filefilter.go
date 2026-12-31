// Package filefilter provides the CLI implementation.
package filefilter

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// Filter is part of the public package API.
type Filter struct {
	root       string
	skillDir   string
	skillRel   string
	exclude    []*regexp.Regexp
	rootRules  []ignoreRule
	skillRules []ignoreRule
	dirRules   map[string][]ignoreRule
}

// Cache reuses compiled root-level ignore rules across skills in one root.
type Cache struct {
	root  string
	rules []ignoreRule
}

// NewCache loads root .gitignore rules once for reuse across skills.
func NewCache(root string) *Cache {
	root = filepath.Clean(root)
	return &Cache{root: root, rules: readIgnore(filepath.Join(root, ".gitignore"))}
}

type ignoreRule struct {
	re                *regexp.Regexp
	anchored, dirOnly bool
	hasSlash          bool
	negated           bool
}

// New is part of the public package API.
func New(root, skillDir string, exclude []string) *Filter {
	return NewWithRules(root, skillDir, exclude, nil)
}

// NewWithRules builds a filter, reusing cached root rules when provided.
func NewWithRules(root, skillDir string, exclude []string, cache *Cache) *Filter {
	skillDir = filepath.Clean(skillDir)
	if root == "" {
		root = skillDir
	}
	root = filepath.Clean(root)
	filter := &Filter{root: root, skillDir: skillDir, skillRel: ".", dirRules: map[string][]ignoreRule{}}
	if rel, err := filepath.Rel(root, skillDir); err == nil {
		filter.skillRel = filepath.ToSlash(filepath.Clean(rel))
	}
	for _, pattern := range exclude {
		if re, err := CompileGlob(pattern); err == nil && re != nil {
			filter.exclude = append(filter.exclude, re)
		}
	}
	if cache != nil && cache.root == root {
		filter.rootRules = cache.rules
	} else {
		filter.rootRules = readIgnore(filepath.Join(root, ".gitignore"))
	}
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
	if f.matchHierarchy(f.rootRules, relRoot, isDir) || f.matchHierarchy(f.skillRules, rel, isDir) {
		return true
	}
	for _, re := range f.exclude {
		if re.MatchString(rel) {
			return true
		}
	}
	return false
}

// matchHierarchy evaluates the base rules plus nested .gitignore files found in
// ancestor directories, letting later (more specific) rules override earlier.
func (f *Filter) matchHierarchy(base []ignoreRule, rel string, isDir bool) bool {
	// Nested .gitignore support is lazy so plain skills do not pay extra
	// filesystem calls.
	rules := append(append([]ignoreRule(nil), base...), f.nestedRules(rel)...)
	matched := false
	for _, rule := range rules {
		if rule.match(rel, isDir) {
			matched = !rule.negated
		}
	}
	if matched && isDir {
		for _, rule := range rules {
			if rule.negated && rule.mightMatchUnder(rel) {
				return false
			}
		}
	}
	return matched
}

func (f *Filter) nestedRules(rel string) []ignoreRule {
	if len(f.dirRules) == 0 {
		return nil
	}
	parts := strings.Split(rel, "/")
	var all []ignoreRule
	for i := 0; i < len(parts); i++ {
		dir := strings.Join(parts[:i], "/")
		if dir == "" {
			continue
		}
		all = append(all, f.dirRules[dir]...)
	}
	return all
}

// loadNestedIgnore loads .gitignore files for descendants of visited
// directories. WalkDir-driven callers invoke it for each directory.
func (f *Filter) loadNestedIgnore(relDir string) {
	relDir = cleanRel(relDir)
	if relDir == "" || relDir == "." {
		return
	}
	if _, loaded := f.dirRules[relDir]; loaded {
		return
	}
	// Root-relative path and skill-relative path may both carry .gitignore.
	for _, base := range []struct{ abs, rel string }{{f.root, f.relRoot(relDir)}, {f.skillDir, relDir}} {
		absDir := filepath.Join(base.abs, filepath.FromSlash(base.rel))
		rules := readIgnore(filepath.Join(absDir, ".gitignore"))
		if len(rules) > 0 {
			f.dirRules[relDir] = append(f.dirRules[relDir], rules...)
		}
	}
	if _, loaded := f.dirRules[relDir]; !loaded {
		f.dirRules[relDir] = nil
	}
}

// LoadNestedIgnore makes nested .gitignore rules under relDir available.
func (f *Filter) LoadNestedIgnore(relDir string) { f.loadNestedIgnore(relDir) }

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
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		negated := strings.HasPrefix(line, "!")
		if negated {
			line = strings.TrimPrefix(line, "!")
			if line == "" {
				continue
			}
		}
		anchored, dirOnly := strings.HasPrefix(line, "/"), strings.HasSuffix(line, "/")
		pattern := filepath.ToSlash(strings.TrimPrefix(strings.TrimSuffix(line, "/"), "/"))
		if pattern == "" {
			continue
		}
		re, err := CompileGlob(pattern)
		if err != nil || re == nil {
			continue
		}
		rules = append(rules, ignoreRule{re: re, anchored: anchored, dirOnly: dirOnly, hasSlash: strings.Contains(pattern, "/"), negated: negated})
	}
	return rules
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

func (r ignoreRule) mightMatchUnder(dir string) bool {
	if r.re.MatchString(dir) {
		return true
	}
	return r.re.MatchString(dir+"/x") || r.re.MatchString(dir+"/nested/x")
}

// MatchAny is part of the public package API.
func MatchAny(rel string, patterns []string) bool {
	rel = cleanRel(rel)
	for _, pattern := range patterns {
		if re, err := CompileGlob(pattern); err == nil && re != nil && re.MatchString(rel) {
			return true
		}
	}
	return false
}

// ValidatePattern reports whether pattern is a valid glob pattern.
func ValidatePattern(pattern string) error {
	trimmed := strings.TrimPrefix(pattern, "./")
	if strings.TrimSpace(pattern) == "" {
		return fmt.Errorf("empty pattern")
	}
	_, err := CompileGlob(trimmed)
	return err
}

// CompileGlob compiles a gitignore-style glob pattern. Invalid patterns return
// an error instead of silently matching nothing.
func CompileGlob(pattern string) (*regexp.Regexp, error) {
	pattern = strings.TrimPrefix(pattern, "./")
	if pattern == "" {
		return nil, nil
	}
	var b strings.Builder
	b.WriteString("^")
	trailingDirGlob := strings.HasSuffix(pattern, "/**")
	body := pattern
	if trailingDirGlob {
		body = strings.TrimSuffix(pattern, "/**")
	}
	for i := 0; i < len(body); i++ {
		switch body[i] {
		case '*':
			if i+1 < len(body) && body[i+1] == '*' {
				i++
				if i+1 < len(body) && body[i+1] == '/' {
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
			end := strings.IndexByte(body[i+1:], ']')
			if end < 0 {
				return nil, fmt.Errorf("unterminated character class in %q", pattern)
			}
			class := body[i+1 : i+1+end]
			if class == "" {
				return nil, fmt.Errorf("empty character class in %q", pattern)
			}
			if strings.HasPrefix(class, "!") {
				class = "^" + class[1:]
			}
			b.WriteString("[" + class + "]")
			i += end + 1
		case '\\':
			if i+1 < len(body) {
				i++
				b.WriteString(regexp.QuoteMeta(string(body[i])))
			} else {
				return nil, fmt.Errorf("trailing escape in %q", pattern)
			}
		default:
			b.WriteString(regexp.QuoteMeta(string(body[i])))
		}
	}
	if trailingDirGlob {
		b.WriteString("(?:/.*)?$")
	} else {
		b.WriteString("$")
	}
	re, err := regexp.Compile(b.String())
	if err != nil {
		return nil, fmt.Errorf("invalid pattern %q: %w", pattern, err)
	}
	return re, nil
}

func compileGlob(pattern string) *regexp.Regexp {
	re, err := CompileGlob(pattern)
	if err != nil {
		return nil
	}
	return re
}
