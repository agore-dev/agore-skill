// Package git provides the CLI implementation.
package git
import (
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
)
var (
	semverRe    = regexp.MustCompile(`^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?(\+[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?$`)
	skillNameRe = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
)
// IsSemver is part of the public package API.
func IsSemver(value string) bool { return semverRe.MatchString(value) }
func run(root string, args ...string) (string, error) {
	out, err := exec.Command("git", append([]string{"-C", root}, args...)...).Output()
	return string(out), err
}
func lines(out string) []string {
	var values []string
	for _, line := range strings.Split(out, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			values = append(values, line)
		}
	}
	return values
}
// TagsPointingAt is part of the public package API.
func TagsPointingAt(root string) ([]string, error) {
	out, err := run(root, "tag", "--points-at", "HEAD")
	if err != nil { return nil, fmt.Errorf("list tags: %w", err) }
	return lines(out), nil
}
func isReleaseTag(tag string) bool {
	idx := strings.LastIndex(tag, "/")
	if idx < 0 { return IsSemver(tag) }
	return skillNameRe.MatchString(tag[:idx]) && IsSemver(tag[idx+1:])
}
func headTag(root, prefix string, releaseOnly bool) (string, error) {
	tags, err := TagsPointingAt(root)
	if err != nil { return "", err }
	var found []string
	for _, tag := range tags {
		if prefix != "" {
			if strings.HasPrefix(tag, prefix) && IsSemver(strings.TrimPrefix(tag, prefix)) {
				found = append(found, tag)
			}
		} else if releaseOnly && isReleaseTag(tag) {
			found = append(found, tag)
		}
	}
	if len(found) == 0 { return "", nil }
	sort.Strings(found)
	return found[0], nil
}
// DescribeTag is part of the public package API.
func DescribeTag(root string) (string, error) {
	tag, err := headTag(root, "", true)
	if err != nil { return "", err }
	if tag == "" { return "", errors.New("no exact tag on HEAD (use --tag or --snapshot)") }
	return tag, nil
}
// SkillTagPointsAt is part of the public package API.
func SkillTagPointsAt(root, skill string) (string, error) { return headTag(root, skill+"/", false) }
func firstMatching(root, pattern, prefix, skip string) string {
	out, err := run(root, "tag", "--list", pattern, "--sort=-v:refname")
	if err != nil { return "" }
	for _, tag := range lines(out) {
		if tag != skip {
			if version, ok := trimTag(tag, prefix); ok && IsSemver(version) { return tag }
		}
	}
	return ""
}
// LatestTag is part of the public package API.
func LatestTag(root, skill string, rootSkill bool) string {
	if tag := firstMatching(root, skill+"/v*", skill+"/", ""); tag != "" { return tag }
	if rootSkill { return firstMatching(root, "v*", "", "") }
	return ""
}
func trimTag(tag, prefix string) (string, bool) {
	if prefix == "" { return tag, !strings.Contains(tag, "/") }
	return strings.TrimPrefix(tag, prefix), strings.HasPrefix(tag, prefix)
}
func semverParts(v string) ([3]int, string) {
	v = strings.TrimPrefix(strings.SplitN(v, "+", 2)[0], "v")
	pre := ""
	if idx := strings.IndexByte(v, '-'); idx >= 0 { v, pre = v[:idx], v[idx+1:] }
	var nums [3]int
	for i, part := range strings.Split(v, ".") { if i < 3 { nums[i], _ = strconv.Atoi(part) } }
	return nums, pre
}
func compareSemver(a, b string) int {
	an, ap := semverParts(a)
	bn, bp := semverParts(b)
	for i := 0; i < 3; i++ {
		if an[i] != bn[i] { if an[i] < bn[i] { return -1 }; return 1 }
	}
	if ap == bp { return 0 }
	if ap == "" { return 1 }
	if bp == "" { return -1 }
	as, bs := strings.Split(ap, "."), strings.Split(bp, ".")
	for i := 0; i < len(as) && i < len(bs); i++ {
		if as[i] == bs[i] { continue }
		ai, aerr := strconv.Atoi(as[i]); bi, berr := strconv.Atoi(bs[i])
		if aerr == nil && berr == nil { if ai < bi { return -1 }; return 1 }
		if aerr == nil { return -1 }
		if berr == nil { return 1 }
		if as[i] < bs[i] { return -1 }
		return 1
	}
	if len(as) != len(bs) { if len(as) < len(bs) { return -1 }; return 1 }
	return 0
}
func previousMatching(root, pattern, prefix, current string) string {
	out, err := run(root, "tag", "--list", pattern)
	if err != nil { return "" }
	var tags []string
	for _, tag := range lines(out) {
		if version, ok := trimTag(tag, prefix); ok && IsSemver(version) { tags = append(tags, tag) }
	}
	sort.Slice(tags, func(i, j int) bool {
		vi, _ := trimTag(tags[i], prefix)
		vj, _ := trimTag(tags[j], prefix)
		return compareSemver(vi, vj) < 0
	})
	if current == "" { return "" }
	curVersion, curOK := trimTag(current, prefix)
	if curOK && IsSemver(curVersion) {
		best := ""
		for _, tag := range tags {
			version, _ := trimTag(tag, prefix)
			if compareSemver(version, curVersion) < 0 { best = tag }
		}
		return best
	}
	for i, tag := range tags {
		if tag == current || tag == prefix+current {
			if i > 0 { return tags[i-1] }
			return ""
		}
	}
	return ""
}
// PreviousTag is part of the public package API.
func PreviousTag(root, skill, relPath, current string) string {
	if tag := previousMatching(root, skill+"/v*", skill+"/", current); tag != "" { return tag }
	if relPath == "." { return previousMatching(root, "v*", "", current) }
	return ""
}
// ChangelogCommits is part of the public package API.
func ChangelogCommits(root, skillRelPath, previousTag, currentTag string) ([]string, error) {
	revision := "HEAD"
	if previousTag != "" && currentTag != "" {
		revision = previousTag + ".." + currentTag
	} else if previousTag != "" {
		revision = previousTag + "..HEAD"
	} else if currentTag != "" {
		revision = currentTag
	}
	rel := strings.TrimSpace(skillRelPath)
	if rel == "" {
		rel = "."
	}
	out, err := run(root, "log", revision, "--oneline", "--", rel)
	if err != nil { return nil, fmt.Errorf("git log %s -- %s: %w", revision, rel, err) }
	return lines(out), nil
}
// IsCleanTree is part of the public package API.
func IsCleanTree(root string) (bool, error) {
	out, err := run(root, "status", "--porcelain")
	if err != nil { return false, fmt.Errorf("check git working tree: %w", err) }
	return strings.TrimSpace(out) == "", nil
}
// RemoteURL is part of the public package API.
func RemoteURL(root string) (string, error) {
	out, err := run(root, "remote", "get-url", "origin")
	if err != nil { return "", fmt.Errorf("read git remote origin: %w", err) }
	return strings.TrimSpace(out), nil
}
// ChangedFiles is part of the public package API.
func ChangedFiles(root, base string) ([]string, error) {
	if base == "" {
		base = "main"
	}
	out, err := run(root, "diff", "--name-only", base+"...HEAD")
	if err != nil && !strings.HasPrefix(base, "origin/") {
		if retry, retryErr := run(root, "diff", "--name-only", "origin/"+base+"...HEAD"); retryErr == nil {
			out, err = retry, nil
		}
	}
	if err != nil { return nil, fmt.Errorf("cannot compute changed skills from %s...HEAD: %s", base, strings.TrimSpace(out+" "+err.Error())) }
	files := lines(out)
	statusOut, statusErr := run(root, "status", "--porcelain")
	if statusErr != nil { return nil, fmt.Errorf("cannot inspect working tree in %s: %w", root, statusErr) }
	seen := map[string]struct{}{}
	for _, file := range files {
		seen[file] = struct{}{}
	}
	for _, path := range PorcelainChangedPaths(statusOut) {
		if _, ok := seen[path]; !ok {
			seen[path] = struct{}{}
			files = append(files, path)
		}
	}
	return files, nil
}
// PorcelainChangedPaths is part of the public package API.
func PorcelainChangedPaths(out string) []string {
	var paths []string
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimRight(line, "\r")
		if len(line) < 4 { continue }
		entry := strings.TrimSpace(line[3:])
		if idx := strings.LastIndex(entry, " -> "); idx >= 0 {
			entry = strings.TrimSpace(entry[idx+4:])
		}
		if unquoted, err := strconv.Unquote(entry); err == nil {
			entry = unquoted
		}
		if entry = strings.TrimSpace(entry); entry != "" {
			paths = append(paths, strings.ReplaceAll(entry, `\`, "/"))
		}
	}
	return paths
}
