package git

import (
	"strings"
	"testing"
)

func TestValidateRefAndTagValidation(t *testing.T) {
	for _, bad := range []string{"", "-x", "a b", "a\tb", "a\nb", "a\x00b", "a..b", "a~1", "a^2", "a:b", "a?b", "a*b", "a[b"} {
		if err := ValidateRef(bad); err == nil {
			t.Errorf("ValidateRef(%q) accepted", bad)
		}
	}
	for _, good := range []string{"main", "origin/main", "feature/x-1", "v1.2.3-rc.1+build"} {
		if err := ValidateRef(good); err != nil {
			t.Errorf("ValidateRef(%q): %v", good, err)
		}
	}
	if err := validateTag("v1.2.3*"); err == nil {
		t.Error("pattern chars accepted in tag")
	}
	for _, bad := range []string{"", "-v1", "v 1", "v1\n"} {
		if err := validatePattern(bad); err == nil {
			t.Errorf("validatePattern(%q) accepted", bad)
		}
	}
	if err := validatePattern("demo/v*"); err != nil {
		t.Errorf("valid pattern rejected: %v", err)
	}
}

func TestStripCredentials(t *testing.T) {
	cases := map[string]string{
		"https://user:token@github.com/owner/repo.git": "https://github.com/owner/repo.git",
		"https://token@github.com/owner/repo.git":      "https://github.com/owner/repo.git",
		"https://github.com/owner/repo.git":            "https://github.com/owner/repo.git",
		"http://u:p@host:8080/x":                       "http://host:8080/x",
		"git@github.com:owner/repo.git":                "git@github.com:owner/repo.git",
		"tokenuser@github.com:owner/repo.git":          "github.com:owner/repo.git",
		"":                                             "",
		"://bad":                                       "://bad",
	}
	for input, want := range cases {
		if got := StripCredentials(input); got != want {
			t.Errorf("StripCredentials(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestRemoteURLStripsCredentials(t *testing.T) {
	root := initRepo(t)
	gitRun(t, root, "remote", "add", "origin", "https://user:secret@github.com/owner/repo.git")
	remote, err := RemoteURL(root)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(remote, "secret") || strings.Contains(remote, "user@") || remote != "https://github.com/owner/repo.git" {
		t.Fatalf("remote = %q", remote)
	}
}

func TestCommitHelpersAndInvalidChangelogTags(t *testing.T) {
	root := initRepo(t)
	head, err := HeadCommit(root)
	if err != nil || len(head) < 40 {
		t.Fatalf("head = %q, err=%v", head, err)
	}
	gitRun(t, root, "tag", "v1.0.0")
	tag, err := TagCommit(root, "v1.0.0")
	if err != nil || tag != head {
		t.Fatalf("tag = %q head=%q err=%v", tag, head, err)
	}
	if _, err := TagCommit(root, "-v1.0.0"); err == nil {
		t.Error("option-like tag accepted")
	}
	if resolved, err := RevParse(root, "v1.0.0"); err != nil || resolved != head {
		t.Fatalf("revparse = %q, %v", resolved, err)
	}
	if _, err := RevParse(root, "bad tag"); err == nil {
		t.Error("invalid rev accepted")
	}
	if _, err := ChangelogCommits(root, ".", "-bad", "v1.0.0"); err == nil {
		t.Error("dash-prefixed previous tag accepted")
	}
	if _, err := ChangelogCommits(root, ".", "v1.0.0", "--all"); err == nil {
		t.Error("option-like current tag accepted")
	}
	if tag := PreviousTag(root, "demo", ".", "-bad"); tag != "" {
		t.Errorf("invalid current tag returned %q", tag)
	}
	if tag := LatestTag(root, "-bad", true); tag != "v1.0.0" {
		t.Errorf("invalid skill should fall back to root tag: %q", tag)
	}
	if _, err := SkillTagPointsAt(root, "-bad"); err == nil {
		t.Error("invalid skill accepted")
	}
	if _, err := ChangedFiles(root, "-bad"); err == nil || !strings.Contains(err.Error(), "invalid base ref") {
		t.Fatalf("option-like base error = %v", err)
	}
	if tag := firstMatching(root, "-bad", "", ""); tag != "" {
		t.Errorf("malformed pattern returned %q", tag)
	}
}
