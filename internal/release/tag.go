package release

import (
	"errors"
	"fmt"
	"github.com/agore-dev/agore-skill/internal/git"
	"github.com/agore-dev/agore-skill/internal/skill"
	"regexp"
	"slices"
	"strings"
)

var repoSlugRe = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)

// ParsedTag is part of the public package API.
type ParsedTag struct{ SkillName, Version string }

// IsSemver is part of the public package API.
func IsSemver(value string) bool { return git.IsSemver(value) }

// ValidateRepoSlug ensures a repository identifier is owner/name and cannot
// traverse paths.
func ValidateRepoSlug(slug string) error {
	if strings.Contains(slug, "..") || !repoSlugRe.MatchString(slug) {
		return fmt.Errorf("invalid repository slug %q: expected owner/repo", slug)
	}
	return nil
}

// ParseReleaseTag is part of the public package API.
func ParseReleaseTag(tag string, skillNames []string) (ParsedTag, error) {
	tag = strings.TrimSpace(tag)
	if tag == "" {
		return ParsedTag{}, errors.New("empty release tag")
	}
	if err := git.ValidateRef(tag); err != nil {
		return ParsedTag{}, fmt.Errorf("invalid release tag: %w", err)
	}
	if idx := strings.LastIndex(tag, "/"); idx >= 0 {
		name, version := tag[:idx], tag[idx+1:]
		if err := skill.ValidateName(name); err != nil {
			return ParsedTag{}, fmt.Errorf("invalid skill name %q in tag %q: %w", name, tag, err)
		}
		if !IsSemver(version) {
			return ParsedTag{}, fmt.Errorf("tag %q must end with a SemVer version such as v1.2.0", tag)
		}
		if len(skillNames) > 0 && !slices.Contains(skillNames, name) {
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

// RepoSlug is part of the public package API.
func RepoSlug(repository, fallback string) string {
	repo := strings.TrimSpace(repository)
	if repo != "" {
		repo = git.StripCredentials(repo)
		repo = strings.TrimSuffix(repo, ".git")
		for _, prefix := range []string{"https://github.com/", "http://github.com/", "git@github.com:", "ssh://git@github.com/", "ssh://github.com/"} {
			repo = strings.TrimPrefix(repo, prefix)
		}
		repo = strings.Trim(repo, "/")
		if ValidateRepoSlug(repo) == nil {
			return repo
		}
		return ""
	}
	repo = strings.Trim(strings.TrimSpace(fallback), "/")
	if ValidateRepoSlug(repo) != nil {
		return ""
	}
	return repo
}
