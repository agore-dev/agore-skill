// Package release parses independent skill tags and builds release bundles.
package release

import (
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
)

// SemVer is deliberately strict: vMAJOR.MINOR.PATCH with optional prerelease
// and build metadata, and no leading zeroes in numeric identifiers.
var semverRe = regexp.MustCompile(`^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?(\+[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?$`)

var skillNameRe = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// ParsedTag is a validated independent release tag.
type ParsedTag struct {
	SkillName string
	Version   string
}

// IsSemver reports whether value has the exact vX.Y.Z shape (plus optional
// prerelease/build metadata).
func IsSemver(value string) bool {
	return semverRe.MatchString(value)
}

// ParseReleaseTag parses either <skill>/vX.Y.Z or, for a repository containing
// exactly one skill, plain vX.Y.Z.
func ParseReleaseTag(tag string, skillNames []string) (ParsedTag, error) {
	tag = strings.TrimSpace(tag)
	if tag == "" {
		return ParsedTag{}, errors.New("empty release tag")
	}
	if idx := strings.LastIndex(tag, "/"); idx >= 0 {
		name := tag[:idx]
		version := tag[idx+1:]
		if !skillNameRe.MatchString(name) {
			return ParsedTag{}, fmt.Errorf("invalid skill name %q in tag %q", name, tag)
		}
		if !IsSemver(version) {
			return ParsedTag{}, fmt.Errorf("tag %q must end with a SemVer version such as v1.2.0", tag)
		}
		if len(skillNames) > 0 && !contains(skillNames, name) {
			return ParsedTag{}, fmt.Errorf("tag %q references unknown skill %q", tag, name)
		}
		return ParsedTag{SkillName: name, Version: version}, nil
	}

	if !IsSemver(tag) {
		return ParsedTag{}, fmt.Errorf("tag %q is not <skill>/vX.Y.Z or vX.Y.Z", tag)
	}
	switch len(skillNames) {
	case 0:
		return ParsedTag{}, fmt.Errorf("plain tag %q requires a workspace with exactly one skill", tag)
	case 1:
		return ParsedTag{SkillName: skillNames[0], Version: tag}, nil
	default:
		return ParsedTag{}, fmt.Errorf("plain tag %q is ambiguous in a workspace with %d skills; use <skill>/%s", tag, len(skillNames), tag)
	}
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

// PreviousTag returns the newest independent tag for skill other than current.
// A missing git repository, missing tags or a git failure yield an empty tag and
// no error so that snapshot changelog generation stays best effort.
func PreviousTag(root, skillName, current string) (string, error) {
	cmd := exec.Command("git", "-C", root, "tag", "--list", skillName+"/v*", "--sort=-v:refname")
	out, err := cmd.Output()
	if err != nil {
		return "", nil
	}
	var tags []string
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || line == current {
			continue
		}
		parsed, parseErr := ParseReleaseTag(line, []string{skillName})
		if parseErr != nil {
			continue
		}
		tags = append(tags, parsed.Version)
	}
	if len(tags) == 0 {
		return "", nil
	}
	// `git tag --sort=-v:refname` already sorts newest first; keep that order.
	return skillName + "/" + tags[0], nil
}

// ChangelogCommits returns one-line commits touching the skill directory
// between previousTag and currentTag. Empty bounds fall back to HEAD.
func ChangelogCommits(root, skillRelPath, previousTag, currentTag string) ([]string, error) {
	var revision string
	switch {
	case previousTag != "" && currentTag != "":
		revision = previousTag + ".." + currentTag
	case previousTag != "":
		revision = previousTag + "..HEAD"
	case currentTag != "":
		revision = currentTag
	default:
		revision = "HEAD"
	}
	rel := strings.TrimSpace(skillRelPath)
	if rel == "" {
		rel = "."
	}
	cmd := exec.Command("git", "-C", root, "log", revision, "--oneline", "--", rel)
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git log %s -- %s: %w", revision, rel, err)
	}
	var commits []string
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			commits = append(commits, line)
		}
	}
	return commits, nil
}

// RepoSlug converts an https or ssh GitHub remote into owner/repo.
func RepoSlug(repository, fallback string) string {
	repo := strings.TrimSpace(repository)
	repo = strings.TrimSuffix(repo, ".git")
	switch {
	case strings.HasPrefix(repo, "https://github.com/"):
		repo = strings.TrimPrefix(repo, "https://github.com/")
	case strings.HasPrefix(repo, "http://github.com/"):
		repo = strings.TrimPrefix(repo, "http://github.com/")
	case strings.HasPrefix(repo, "git@github.com:"):
		repo = strings.TrimPrefix(repo, "git@github.com:")
	case strings.HasPrefix(repo, "ssh://git@github.com/"):
		repo = strings.TrimPrefix(repo, "ssh://git@github.com/")
	}
	repo = strings.Trim(repo, "/")
	if repo == "" {
		return strings.Trim(fallback, "/")
	}
	return repo
}
