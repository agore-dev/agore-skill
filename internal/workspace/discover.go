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
			info, err := os.Stat(candidate)
			if err != nil || !info.IsDir() || !hasSkillFile(candidate) {
				continue
			}
			abs, err := filepath.Abs(candidate)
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
	glob := pattern
	if !filepath.IsAbs(glob) {
		glob = filepath.Join(root, glob)
	}
	matches, err := filepath.Glob(glob)
	if err != nil {
		return nil, fmt.Errorf("invalid skill path pattern %q: %w", pattern, err)
	}
	return matches, nil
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
			path := want
			if !filepath.IsAbs(path) {
				path = filepath.Join(absRoot, path)
			}
			if info, statErr := os.Stat(path); statErr == nil && !info.IsDir() && skill.IsEntryFileName(filepath.Base(path)) {
				path = filepath.Dir(path)
			}
			// An explicitly named directory is selected even without an entry
			// file so lint can report the missing entry point instead of a
			// generic "target not found".
			if info, statErr := os.Stat(path); statErr == nil && info.IsDir() {
				if abs, absErr := filepath.Abs(path); absErr == nil {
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
	var filtered []Target
	for _, target := range targets {
		for _, file := range files {
			file = filepath.ToSlash(filepath.Clean(file))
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
