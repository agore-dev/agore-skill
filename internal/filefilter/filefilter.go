// Package filefilter implements the layered skill file filter shared by
// inspect and release: hidden paths, the workspace-root dist directory, the
// agore.yaml config file, .gitignore rules and configured exclude globs.
package filefilter

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// Filter decides whether a skill-relative path is excluded.
type Filter struct {
	root       string
	skillDir   string
	skillRel   string
	exclude    []string
	rootRules  []ignoreRule
	skillRules []ignoreRule
}

type ignoreRule struct {
	pattern  string
	dirOnly  bool
	anchored bool
}

// New builds a filter for skillDir. root is the workspace root (used for the
// root .gitignore and the root dist/ rule); an empty root falls back to
// skillDir. exclude holds domain exclusion globs such as evals/**.
func New(root, skillDir string, exclude []string) *Filter {
	skillDir = filepath.Clean(skillDir)
	if root == "" {
		root = skillDir
	}
	root = filepath.Clean(root)

	filter := &Filter{root: root, skillDir: skillDir, exclude: exclude}
	if rel, err := filepath.Rel(root, skillDir); err == nil {
		filter.skillRel = filepath.ToSlash(filepath.Clean(rel))
	} else {
		filter.skillRel = "."
	}
	filter.rootRules = readIgnore(filepath.Join(root, ".gitignore"))
	if filepath.Clean(root) != filepath.Clean(skillDir) {
		filter.skillRules = readIgnore(filepath.Join(skillDir, ".gitignore"))
	}
	return filter
}

// Skip reports whether rel (slash separated, relative to the skill directory)
// is excluded. isDir distinguishes a directory entry from a file entry so
// directory-only .gitignore rules can skip the whole subtree.
func (f *Filter) Skip(rel string, isDir bool) bool {
	rel = cleanRel(rel)
	if rel == "" || rel == "." {
		return false
	}
	if strings.HasPrefix(path.Base(rel), ".") {
		return true
	}
	if rel == "agore.yaml" {
		return true
	}

	relRoot := f.relRoot(rel)
	// dist/ is always excluded at the workspace root.
	if relRoot == "dist" || strings.HasPrefix(relRoot, "dist/") {
		return true
	}

	if matchRules(f.rootRules, relRoot, isDir) {
		return true
	}
	if matchRules(f.skillRules, rel, isDir) {
		return true
	}
	return MatchAny(rel, f.exclude)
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
	rel = filepath.ToSlash(rel)
	rel = strings.TrimPrefix(rel, "./")
	return path.Clean(rel)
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
		anchored := strings.HasPrefix(line, "/")
		dirOnly := strings.HasSuffix(line, "/")
		if dirOnly {
			line = strings.TrimSuffix(line, "/")
		}
		line = strings.TrimPrefix(line, "/")
		if line == "" {
			continue
		}
		rules = append(rules, ignoreRule{pattern: filepath.ToSlash(line), dirOnly: dirOnly, anchored: anchored})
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
	if strings.Contains(r.pattern, "/") || r.anchored {
		if globMatch(r.pattern, rel) {
			return !r.dirOnly || isDir
		}
		if r.dirOnly {
			parts := strings.Split(rel, "/")
			for i := 1; i < len(parts); i++ {
				if globMatch(r.pattern, strings.Join(parts[:i], "/")) {
					return true
				}
			}
		}
		return false
	}
	parts := strings.Split(rel, "/")
	if r.dirOnly {
		for i, segment := range parts {
			if globMatch(r.pattern, segment) && (i < len(parts)-1 || isDir) {
				return true
			}
		}
		return false
	}
	return globMatch(r.pattern, parts[len(parts)-1])
}

// MatchAny reports whether rel matches any exclude pattern. Patterns follow the
// common glob dialect: * stays within a path segment, ** crosses segments.
func MatchAny(rel string, patterns []string) bool {
	rel = cleanRel(rel)
	for _, pattern := range patterns {
		if pattern == "" {
			continue
		}
		if globMatch(pattern, rel) {
			return true
		}
	}
	return false
}

func globMatch(pattern, rel string) bool {
	re, err := globToRegexp(pattern)
	if err != nil {
		return false
	}
	return re.MatchString(rel)
}

func globToRegexp(pattern string) (*regexp.Regexp, error) {
	// Patterns use slash separators on every platform. Do not pass them through
	// filepath.ToSlash: on Windows that would also rewrite the backslash escape
	// before a glob metacharacter (for example `file\*.md`).
	pattern = strings.TrimPrefix(pattern, "./")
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
	return regexp.Compile(b.String())
}
