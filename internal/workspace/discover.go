// Package workspace discovers skill directories and maps git changes to them.
package workspace

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/agore-dev/agore-skill/internal/skill"
)

// SkillFile is the canonical marker file that turns a directory into a skill.
const SkillFile = skill.FileName

// Target is one discovered skill directory.
type Target struct {
	// Name is the skill directory's base name.
	Name string
	// Dir is the absolute, cleaned skill directory.
	Dir string
	// RelPath is the directory relative to the workspace root, slash separated.
	// It is "." when the workspace root itself is the skill.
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

	seen := make(map[string]struct{})
	var targets []Target
	for _, pattern := range patterns {
		candidates, err := expand(absRoot, pattern)
		if err != nil {
			return nil, err
		}
		for _, candidate := range candidates {
			info, err := os.Stat(candidate)
			if err != nil || !info.IsDir() {
				continue
			}
			if !hasSkillFile(candidate) {
				continue
			}
			abs, err := filepath.Abs(candidate)
			if err != nil {
				continue
			}
			if _, ok := seen[abs]; ok {
				continue
			}
			seen[abs] = struct{}{}
			rel, err := filepath.Rel(absRoot, abs)
			if err != nil {
				rel = abs
			}
			rel = filepath.ToSlash(filepath.Clean(rel))
			targets = append(targets, Target{
				Name:    filepath.Base(abs),
				Dir:     abs,
				RelPath: rel,
			})
		}
	}

	sort.Slice(targets, func(i, j int) bool {
		if targets[i].RelPath == targets[j].RelPath {
			return targets[i].Dir < targets[j].Dir
		}
		if targets[i].RelPath == "." {
			return true
		}
		if targets[j].RelPath == "." {
			return false
		}
		return targets[i].RelPath < targets[j].RelPath
	})
	return targets, nil
}

func expand(root, pattern string) ([]string, error) {
	if pattern == "" {
		return nil, nil
	}
	// filepath.Glob does not expand a leading ~; treat it literally.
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

// Select resolves explicit command-line targets (skill names or paths). With no
// explicit targets every discovered skill is returned.
func Select(root string, patterns []string, explicit []string) ([]Target, error) {
	all, err := Discover(root, patterns)
	if err != nil {
		return nil, err
	}
	if len(explicit) == 0 {
		return all, nil
	}

	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve workspace root: %w", err)
	}

	seen := make(map[string]struct{})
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
			// Allow an arbitrary path that was not covered by skill.paths.
			path := want
			if !filepath.IsAbs(path) {
				path = filepath.Join(absRoot, path)
			}
			info, statErr := os.Stat(path)
			if statErr == nil && !info.IsDir() && skill.IsEntryFileName(filepath.Base(path)) {
				path = filepath.Dir(path)
				info, statErr = os.Stat(path)
			}
			// An explicitly named directory is selected even without an entry
			// file so lint can report the missing entry point instead of a
			// generic "target not found".
			if statErr == nil && info.IsDir() {
				abs, absErr := filepath.Abs(path)
				if absErr != nil {
					return nil, fmt.Errorf("resolve skill path %q: %w", want, absErr)
				}
				rel, relErr := filepath.Rel(absRoot, abs)
				if relErr != nil {
					rel = abs
				}
				match = &Target{Name: filepath.Base(abs), Dir: abs, RelPath: filepath.ToSlash(filepath.Clean(rel))}
			}
		}
		if match == nil {
			return nil, fmt.Errorf("skill target %q not found (use a skill name or a directory containing %s or %s)", want, skill.FileName, skill.LowercaseFileName)
		}
		if _, ok := seen[match.Dir]; ok {
			continue
		}
		seen[match.Dir] = struct{}{}
		selected = append(selected, *match)
	}
	return selected, nil
}

// ChangedFiles runs `git diff --name-only <base>...HEAD` and returns repo-relative
// slash paths. It returns a descriptive error (never a panic) when the base or
// HEAD cannot be resolved, for example in a repository without commits.
func ChangedFiles(root, base string) ([]string, error) {
	if base == "" {
		base = "main"
	}
	cmd := exec.Command("git", "-C", root, "diff", "--name-only", base+"...HEAD")
	out, err := cmd.Output()
	if err != nil {
		var exitErr *exec.ExitError
		detail := strings.TrimSpace(string(out))
		if errors.As(err, &exitErr) && len(exitErr.Stderr) > 0 {
			detail = strings.TrimSpace(string(exitErr.Stderr))
		}
		if detail == "" {
			detail = err.Error()
		}
		return nil, fmt.Errorf("cannot compute changed skills from %s...HEAD: %s", base, detail)
	}
	files := splitLines(string(out))
	seen := make(map[string]struct{}, len(files))
	for _, file := range files {
		seen[file] = struct{}{}
	}

	statusCmd := exec.Command("git", "-C", root, "status", "--porcelain")
	statusOut, statusErr := statusCmd.Output()
	if statusErr != nil {
		return nil, fmt.Errorf("cannot inspect working tree in %s: %w", root, statusErr)
	}
	for _, path := range porcelainChangedPaths(string(statusOut)) {
		if _, ok := seen[path]; ok {
			continue
		}
		seen[path] = struct{}{}
		files = append(files, path)
	}
	return files, nil
}

// porcelainChangedPaths extracts working-tree, index and untracked paths from
// `git status --porcelain` output. Renames use the destination path.
func porcelainChangedPaths(out string) []string {
	var paths []string
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimRight(line, "\r")
		if len(line) < 4 {
			continue
		}
		entry := strings.TrimSpace(line[3:])
		if entry == "" {
			continue
		}
		if idx := strings.LastIndex(entry, " -> "); idx >= 0 {
			entry = strings.TrimSpace(entry[idx+4:])
		}
		if unquoted, err := strconv.Unquote(entry); err == nil {
			entry = unquoted
		}
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		paths = append(paths, filepath.ToSlash(entry))
	}
	return paths
}

// FilterChanged keeps targets that contain at least one changed file.
func FilterChanged(targets []Target, files []string) []Target {
	if len(files) == 0 {
		return nil
	}
	var filtered []Target
	for _, target := range targets {
		for _, file := range files {
			file = filepath.ToSlash(filepath.Clean(file))
			if target.RelPath == "." {
				filtered = append(filtered, target)
				break
			}
			prefix := target.RelPath + "/"
			if file == target.RelPath || strings.HasPrefix(file, prefix) {
				filtered = append(filtered, target)
				break
			}
		}
	}
	return filtered
}

func splitLines(out string) []string {
	var lines []string
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			lines = append(lines, filepath.ToSlash(line))
		}
	}
	return lines
}
