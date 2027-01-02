// Package workspace provides the CLI implementation.
package workspace

import (
	"fmt"
	"github.com/agore-dev/agore-skill/internal/git"
	"github.com/agore-dev/agore-skill/internal/skill"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// SkillFile is the canonical marker file that turns a directory into a skill.
const SkillFile = skill.FileName

// Target is part of the public package API.
type Target struct {
	Name    string
	Dir     string
	RelPath string
}

// Discover expands the configured path patterns and returns every directory
// that directly contains SKILL.md or skill.md, in deterministic order.
// Unmatched glob patterns are not errors, and matching directories without an
// entry file are skipped.
func Discover(root string, patterns []string) ([]Target, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve workspace root: %w", err)
	}
	if canonical, evalErr := filepath.EvalSymlinks(absRoot); evalErr == nil {
		absRoot = canonical
	}
	if len(patterns) == 0 {
		patterns = []string{".", "skills/*"}
	}
	seen := map[string]struct{}{}
	var targets []Target
	for _, pattern := range patterns {
		candidates, err := expand(absRoot, pattern)
		if err != nil {
			return nil, err
		}
		for _, candidate := range candidates {
			info, err := os.Lstat(candidate)
			if err != nil || info.Mode()&os.ModeSymlink != 0 || !info.IsDir() || !hasSkillFile(candidate) {
				continue
			}
			abs, err := resolveWithinRoot(absRoot, candidate)
			if err != nil {
				continue
			}
			if _, dup := seen[abs]; dup {
				continue
			}
			seen[abs] = struct{}{}
			rel, err := filepath.Rel(absRoot, abs)
			if err != nil {
				rel = abs
			}
			targets = append(targets, Target{Name: filepath.Base(abs), Dir: abs, RelPath: filepath.ToSlash(filepath.Clean(rel))})
		}
	}
	sort.Slice(targets, func(i, j int) bool {
		if targets[i].RelPath == "." || targets[j].RelPath == "." {
			return targets[i].RelPath == "." && targets[j].RelPath != "."
		}
		if targets[i].RelPath == targets[j].RelPath {
			return targets[i].Dir < targets[j].Dir
		}
		return targets[i].RelPath < targets[j].RelPath
	})
	return targets, nil
}

func expand(root, pattern string) ([]string, error) {
	if pattern == "" {
		return nil, nil
	}
	if strings.HasPrefix(pattern, "~") {
		return nil, fmt.Errorf("unsupported home-relative skill path %q", pattern)
	}
	if filepath.IsAbs(pattern) {
		return nil, fmt.Errorf("skill path pattern %q must be relative to the workspace root", pattern)
	}
	for _, segment := range strings.FieldsFunc(filepath.ToSlash(pattern), func(r rune) bool { return r == '/' }) {
		if segment == ".." {
			return nil, fmt.Errorf("skill path pattern %q must not contain '..' path segments", pattern)
		}
	}
	glob := filepath.Join(root, pattern)
	matches, err := filepath.Glob(glob)
	if err != nil {
		return nil, fmt.Errorf("invalid skill path pattern %q: %w", pattern, err)
	}
	var safe []string
	for _, match := range matches {
		info, err := os.Lstat(match)
		if err != nil || info.Mode()&os.ModeSymlink != 0 {
			continue
		}
		resolved, err := resolveWithinRoot(root, match)
		if err != nil {
			return nil, err
		}
		safe = append(safe, resolved)
	}
	return safe, nil
}

// resolveWithinRoot verifies candidate stays inside root and traverses no
// symbolic links, returning its canonical path.
func resolveWithinRoot(absRoot, candidate string) (string, error) {
	abs, err := filepath.Abs(candidate)
	if err != nil {
		return "", err
	}
	if rel, err := filepath.Rel(absRoot, abs); err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", fmt.Errorf("path %q escapes workspace root %q", candidate, absRoot)
	}
	canonical, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", err
	}
	if rel, err := filepath.Rel(absRoot, canonical); err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", fmt.Errorf("path %q resolves outside workspace root %q", candidate, absRoot)
	}
	for cur := abs; ; cur = filepath.Dir(cur) {
		info, err := os.Lstat(cur)
		if err != nil {
			return "", err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("refusing symbolic link path %q", cur)
		}
		if cur == absRoot {
			break
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return "", fmt.Errorf("path %q escapes workspace root %q", candidate, absRoot)
		}
	}
	return canonical, nil
}

func hasSkillFile(dir string) bool {
	_, err := skill.FindEntryFile(dir)
	return err == nil
}

// Select is part of the public package API.
func Select(root string, patterns []string, explicit []string) ([]Target, error) {
	all, err := Discover(root, patterns)
	if err != nil || len(explicit) == 0 {
		return all, err
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if canonical, evalErr := filepath.EvalSymlinks(absRoot); evalErr == nil {
		absRoot = canonical
	}
	seen := map[string]struct{}{}
	var selected []Target
	for _, want := range explicit {
		want = strings.TrimSpace(want)
		if want == "" {
			continue
		}
		var match *Target
		for i := range all {
			if all[i].Name == want || all[i].RelPath == filepath.ToSlash(filepath.Clean(want)) {
				match = &all[i]
				break
			}
		}
		if match == nil {
			if strings.HasPrefix(want, "~") {
				return nil, fmt.Errorf("unsupported home-relative skill path %q", want)
			}
			for _, segment := range strings.FieldsFunc(filepath.ToSlash(want), func(r rune) bool { return r == '/' }) {
				if segment == ".." {
					return nil, fmt.Errorf("skill target %q must not contain '..' path segments", want)
				}
			}
			path := want
			if !filepath.IsAbs(path) {
				path = filepath.Join(absRoot, path)
			}
			if _, err := resolveWithinRoot(absRoot, path); err != nil {
				return nil, fmt.Errorf("skill target %q: %w", want, err)
			}
			if info, statErr := os.Lstat(path); statErr == nil && !info.IsDir() && skill.IsEntryFileName(filepath.Base(path)) {
				path = filepath.Dir(path)
			}
			// An explicitly named directory is selected even without an entry
			// file so lint can report the missing entry point instead of a
			// generic "target not found".
			if info, statErr := os.Lstat(path); statErr == nil && info.IsDir() {
				abs, absErr := resolveWithinRoot(absRoot, path)
				if absErr == nil {
					rel, _ := filepath.Rel(absRoot, abs)
					match = &Target{Name: filepath.Base(abs), Dir: abs, RelPath: filepath.ToSlash(filepath.Clean(rel))}
				}
			}
		}
		if match == nil {
			return nil, fmt.Errorf("skill target %q not found (use a skill name or a directory containing %s or %s)", want, skill.FileName, skill.LowercaseFileName)
		}
		if _, dup := seen[match.Dir]; !dup {
			seen[match.Dir] = struct{}{}
			selected = append(selected, *match)
		}
	}
	return selected, nil
}

// ChangedFiles is part of the public package API.
func ChangedFiles(root, base string) ([]string, error) { return git.ChangedFiles(root, base) }

// FilterChanged is part of the public package API.
func FilterChanged(targets []Target, files []string) []Target {
	if len(files) == 0 {
		return nil
	}
	cleaned := make([]string, 0, len(files))
	for _, file := range files {
		cleaned = append(cleaned, filepath.ToSlash(filepath.Clean(file)))
	}
	var filtered []Target
	for _, target := range targets {
		for _, file := range cleaned {
			if target.RelPath == "." {
				if file == "agore.yaml" || file == "README.md" || file == "README.zh.md" || file == "README.zh-CN.md" || strings.HasPrefix(file, ".github/") {
					continue
				}
				filtered = append(filtered, target)
				break
			}
			if file == target.RelPath || strings.HasPrefix(file, target.RelPath+"/") {
				filtered = append(filtered, target)
				break
			}
		}
	}
	return filtered
}
