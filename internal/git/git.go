// Package git provides the CLI implementation.
package git

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	skillpkg "github.com/agore-dev/agore-skill/internal/skill"
)

const defaultTimeout = 30 * time.Second

var (
	semverRe    = regexp.MustCompile(`^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?(\+[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?$`)
	refRe       = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/@+-]*$`)
	strippedEnv = map[string]struct{}{
		"GITHUB_TOKEN": {}, "CLAWHUB_TOKEN": {}, "GIT_DIR": {}, "GIT_WORK_TREE": {}, "GIT_INDEX_FILE": {},
	}
)

// IsSemver is part of the public package API.
func IsSemver(value string) bool { return semverRe.MatchString(value) }

// ValidateRef rejects option-like, whitespace, control, and invalid git refs.
func ValidateRef(ref string) error {
	if ref == "" {
		return errors.New("git ref must not be empty")
	}
	if strings.HasPrefix(ref, "-") {
		return fmt.Errorf("git ref %q must not start with '-'", ref)
	}
	for _, r := range ref {
		if r < 0x20 || r == 0x7f {
			return fmt.Errorf("git ref %q contains control characters", ref)
		}
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
			return fmt.Errorf("git ref %q contains whitespace", ref)
		}
	}
	if !refRe.MatchString(ref) || strings.Contains(ref, "..") {
		return fmt.Errorf("git ref %q contains invalid characters", ref)
	}
	return nil
}

// validateTag validates an explicit tag name (stricter than patterns).
func validateTag(tag string) error {
	if err := ValidateRef(tag); err != nil {
		return err
	}
	if strings.ContainsAny(tag, "*?[") {
		return fmt.Errorf("git tag %q contains pattern characters", tag)
	}
	return nil
}

// validatePattern validates a tag --list pattern.
func validatePattern(pattern string) error {
	if pattern == "" {
		return errors.New("git tag pattern must not be empty")
	}
	if strings.HasPrefix(pattern, "-") {
		return fmt.Errorf("git tag pattern %q must not start with '-'", pattern)
	}
	for _, r := range pattern {
		if r < 0x20 || r == 0x7f || r == ' ' || r == '\t' || r == '\n' || r == '\r' {
			return fmt.Errorf("git tag pattern %q contains control or whitespace characters", pattern)
		}
	}
	return nil
}

type limitedBuffer struct {
	buf bytes.Buffer
	max int
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if b.max <= 0 {
		b.max = 1 << 20
	}
	remaining := b.max - b.buf.Len()
	if remaining > 0 {
		if len(p) > remaining {
			b.buf.Write(p[:remaining])
		} else {
			b.buf.Write(p)
		}
	}
	return len(p), nil
}

func cleanEnv() []string {
	env := make([]string, 0, len(os.Environ())+2)
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		if _, stripped := strippedEnv[key]; stripped {
			continue
		}
		env = append(env, entry)
	}
	env = append(env, "GIT_TERMINAL_PROMPT=0", "GIT_CONFIG_NOSYSTEM=1")
	return env
}

func run(root string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()
	return runContext(ctx, root, args...)
}

func runContext(ctx context.Context, root string, args ...string) (string, error) {
	gitArgs := []string{"-c", "core.fsmonitor=false", "-c", "diff.external=", "-c", "core.pager=cat", "-C", root}
	gitArgs = append(gitArgs, args...)
	cmd := exec.CommandContext(ctx, "git", gitArgs...)
	cmd.Env = cleanEnv()
	var stdout, stderr limitedBuffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			detail := strings.TrimSpace(stderr.buf.String())
			if detail == "" {
				detail = strings.TrimSpace(string(exitErr.Stderr))
			}
			if detail != "" {
				return stdout.buf.String(), fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, detail)
			}
		}
		if ctx.Err() != nil {
			return stdout.buf.String(), fmt.Errorf("git %s: %w", strings.Join(args, " "), ctx.Err())
		}
		return stdout.buf.String(), err
	}
	return stdout.buf.String(), nil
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
	if err != nil {
		return nil, fmt.Errorf("list tags: %w", err)
	}
	return lines(out), nil
}

func isReleaseTag(tag string) bool {
	idx := strings.LastIndex(tag, "/")
	if idx < 0 {
		return IsSemver(tag)
	}
	return skillpkg.ValidateName(tag[:idx]) == nil && IsSemver(tag[idx+1:])
}

func headTag(root, prefix string, releaseOnly bool) (string, error) {
	tags, err := TagsPointingAt(root)
	if err != nil {
		return "", err
	}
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
	if len(found) == 0 {
		return "", nil
	}
	sort.Strings(found)
	return found[0], nil
}

// DescribeTag is part of the public package API.
func DescribeTag(root string) (string, error) {
	tag, err := headTag(root, "", true)
	if err != nil {
		return "", err
	}
	if tag == "" {
		return "", errors.New("no exact tag on HEAD (use --tag or --snapshot)")
	}
	return tag, nil
}

// SkillTagPointsAt is part of the public package API.
func SkillTagPointsAt(root, skill string) (string, error) {
	if err := ValidateRef(skill); err != nil {
		return "", fmt.Errorf("invalid skill name for tag lookup: %w", err)
	}
	return headTag(root, skill+"/", false)
}

func firstMatching(root, pattern, prefix, skip string) string {
	if err := validatePattern(pattern); err != nil {
		return ""
	}
	out, err := run(root, "tag", "--list", "--sort=-v:refname", "--", pattern)
	if err != nil {
		return ""
	}
	for _, tag := range lines(out) {
		if tag != skip {
			if version, ok := trimTag(tag, prefix); ok && IsSemver(version) {
				return tag
			}
		}
	}
	return ""
}

// LatestTag is part of the public package API.
func LatestTag(root, skill string, rootSkill bool) string {
	if skillpkg.ValidateName(skill) == nil {
		if tag := firstMatching(root, skill+"/v*", skill+"/", ""); tag != "" {
			return tag
		}
	}
	if rootSkill {
		return firstMatching(root, "v*", "", "")
	}
	return ""
}

func trimTag(tag, prefix string) (string, bool) {
	if prefix == "" {
		return tag, !strings.Contains(tag, "/")
	}
	return strings.TrimPrefix(tag, prefix), strings.HasPrefix(tag, prefix)
}

func semverParts(v string) ([3]int, string) {
	v = strings.TrimPrefix(strings.SplitN(v, "+", 2)[0], "v")
	pre := ""
	if idx := strings.IndexByte(v, '-'); idx >= 0 {
		v, pre = v[:idx], v[idx+1:]
	}
	var nums [3]int
	for i, part := range strings.Split(v, ".") {
		if i < 3 {
			nums[i], _ = strconv.Atoi(part)
		}
	}
	return nums, pre
}

func compareSemver(a, b string) int {
	an, ap := semverParts(a)
	bn, bp := semverParts(b)
	for i := 0; i < 3; i++ {
		if an[i] != bn[i] {
			if an[i] < bn[i] {
				return -1
			}
			return 1
		}
	}
	if ap == bp {
		return 0
	}
	if ap == "" {
		return 1
	}
	if bp == "" {
		return -1
	}
	as, bs := strings.Split(ap, "."), strings.Split(bp, ".")
	for i := 0; i < len(as) && i < len(bs); i++ {
		if as[i] == bs[i] {
			continue
		}
		ai, aerr := strconv.Atoi(as[i])
		bi, berr := strconv.Atoi(bs[i])
		if aerr == nil && berr == nil {
			if ai < bi {
				return -1
			}
			return 1
		}
		if aerr == nil {
			return -1
		}
		if berr == nil {
			return 1
		}
		if as[i] < bs[i] {
			return -1
		}
		return 1
	}
	if len(as) != len(bs) {
		if len(as) < len(bs) {
			return -1
		}
		return 1
	}
	return 0
}

func previousMatching(root, pattern, prefix, current string) string {
	if err := validatePattern(pattern); err != nil {
		return ""
	}
	if current != "" {
		if err := validateTag(current); err != nil {
			return ""
		}
	}
	out, err := run(root, "tag", "--list", "--", pattern)
	if err != nil {
		return ""
	}
	var tags []string
	for _, tag := range lines(out) {
		if version, ok := trimTag(tag, prefix); ok && IsSemver(version) {
			tags = append(tags, tag)
		}
	}
	sort.Slice(tags, func(i, j int) bool {
		vi, _ := trimTag(tags[i], prefix)
		vj, _ := trimTag(tags[j], prefix)
		return compareSemver(vi, vj) < 0
	})
	if current == "" {
		return ""
	}
	curVersion, curOK := trimTag(current, prefix)
	if curOK && IsSemver(curVersion) {
		best := ""
		for _, tag := range tags {
			version, _ := trimTag(tag, prefix)
			if compareSemver(version, curVersion) < 0 {
				best = tag
			}
		}
		return best
	}
	for i, tag := range tags {
		if tag == current || tag == prefix+current {
			if i > 0 {
				return tags[i-1]
			}
			return ""
		}
	}
	return ""
}

// PreviousTag is part of the public package API.
func PreviousTag(root, skill, relPath, current string) string {
	if skillpkg.ValidateName(skill) == nil {
		if tag := previousMatching(root, skill+"/v*", skill+"/", current); tag != "" {
			return tag
		}
	}
	if relPath == "." {
		return previousMatching(root, "v*", "", current)
	}
	return ""
}

// ChangelogCommits is part of the public package API.
func ChangelogCommits(root, skillRelPath, previousTag, currentTag string) ([]string, error) {
	if previousTag != "" {
		if err := validateTag(previousTag); err != nil {
			return nil, fmt.Errorf("invalid previous tag: %w", err)
		}
	}
	if currentTag != "" {
		if err := validateTag(currentTag); err != nil {
			return nil, fmt.Errorf("invalid current tag: %w", err)
		}
	}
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
	if err != nil {
		return nil, fmt.Errorf("git log %s -- %s: %w", revision, rel, err)
	}
	return lines(out), nil
}

// IsCleanTree is part of the public package API.
func IsCleanTree(root string) (bool, error) {
	out, err := run(root, "status", "--porcelain")
	if err != nil {
		return false, fmt.Errorf("check git working tree: %w", err)
	}
	return strings.TrimSpace(out) == "", nil
}

// TagCommit resolves tag to its commit object hash.
func TagCommit(root, tag string) (string, error) {
	if err := validateTag(tag); err != nil {
		return "", err
	}
	out, err := run(root, "rev-parse", "--verify", tag+"^{commit}")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// HeadCommit returns the commit hash of HEAD.
func HeadCommit(root string) (string, error) {
	out, err := run(root, "rev-parse", "HEAD")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// RevParse resolves a validated revision to a full commit hash.
func RevParse(root, rev string) (string, error) {
	if err := validateTag(rev); err != nil {
		return "", err
	}
	out, err := run(root, "rev-parse", "--verify", rev)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// RemoteURL is part of the public package API. Credentials embedded in the
// remote URL are stripped before returning.
func RemoteURL(root string) (string, error) {
	out, err := run(root, "remote", "get-url", "origin")
	if err != nil {
		return "", fmt.Errorf("read git remote origin: %w", err)
	}
	return StripCredentials(strings.TrimSpace(out)), nil
}

// StripCredentials removes embedded userinfo (user or token) from a URL.
func StripCredentials(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if strings.Contains(raw, "://") {
		u, err := url.Parse(raw)
		if err == nil {
			if u.User != nil {
				host := u.Hostname()
				if port := u.Port(); port != "" {
					host += ":" + port
				}
				u.Host = host
				u.User = nil
			}
			return u.String()
		}
	}
	// scp-like syntax: user@host:path — redact any token-like userinfo while
	// keeping the familiar git@ form when the user is a plain SSH account.
	if at := strings.Index(raw, "@"); at >= 0 && !strings.Contains(raw[:at], "/") {
		user := raw[:at]
		rest := raw[at+1:]
		if strings.ContainsAny(user, ":") || strings.Contains(user, "token") {
			return rest
		}
	}
	return raw
}

// ChangedFiles is part of the public package API.
func ChangedFiles(root, base string) ([]string, error) {
	if base == "" {
		base = "main"
	}
	if err := ValidateRef(base); err != nil {
		return nil, fmt.Errorf("invalid base ref: %w", err)
	}
	out, err := run(root, "diff", "--name-only", base+"...HEAD", "--")
	if err != nil && !strings.HasPrefix(base, "origin/") {
		originBase := "origin/" + base
		if ValidateRef(originBase) == nil {
			if retry, retryErr := run(root, "diff", "--name-only", originBase+"...HEAD", "--"); retryErr == nil {
				out, err = retry, nil
			}
		}
	}
	if err != nil {
		return nil, fmt.Errorf("cannot compute changed skills from %s...HEAD: %s", base, strings.TrimSpace(out+" "+err.Error()))
	}
	files := lines(out)
	statusOut, statusErr := run(root, "status", "--porcelain")
	if statusErr != nil {
		return nil, fmt.Errorf("cannot inspect working tree in %s: %w", root, statusErr)
	}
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
		if len(line) < 4 {
			continue
		}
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
