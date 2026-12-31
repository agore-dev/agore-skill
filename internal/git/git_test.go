package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func gitRun(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com", "GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}
func initRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	gitRun(t, root, "init", "-b", "main")
	if err := os.WriteFile(filepath.Join(root, "file.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitRun(t, root, "add", ".")
	gitRun(t, root, "commit", "-m", "initial")
	return root
}
func TestIsSemver(t *testing.T) {
	for _, v := range []string{"v0.0.0", "v1.2.3", "v10.20.30", "v1.2.3-rc.1", "v1.2.3+build.1", "v1.2.3-alpha.1+build.2"} {
		if !IsSemver(v) {
			t.Errorf("IsSemver(%q) = false", v)
		}
	}
	for _, v := range []string{"1.2.3", "v1.2", "v1.2.3.4", "v01.2.3", "v1.02.3", "v1.2.03", "v1.2.3-", "v1.2.3+", "v", ""} {
		if IsSemver(v) {
			t.Errorf("IsSemver(%q) = true", v)
		}
	}
}
func TestCompareSemver(t *testing.T) {
	for _, tc := range []struct {
		a, b string
		want int
	}{
		{"v1.0.0", "v2.0.0", -1}, {"v2.0.0", "v1.0.0", 1}, {"v1.2.0", "v1.10.0", -1},
		{"v1.0.0-rc.1", "v1.0.0", -1}, {"v1.0.0", "v1.0.0-rc.1", 1}, {"v1.0.0+build", "v1.0.0", 0},
		{"v1.0.0-alpha", "v1.0.0-beta", -1}, {"v1.0.0-alpha.beta", "v1.0.0-alpha.1", 1}, {"v1.0.0-alpha.1", "v1.0.0-alpha", 1},
	} {
		if got := compareSemver(tc.a, tc.b); got != tc.want {
			t.Errorf("compare(%s,%s)=%d want %d", tc.a, tc.b, got, tc.want)
		}
	}
}
func TestTagsAndPreviousTag(t *testing.T) {
	root := initRepo(t)
	if tag, err := DescribeTag(root); err == nil || tag != "" {
		t.Fatalf("no tag DescribeTag = %q, %v", tag, err)
	}
	gitRun(t, root, "tag", "not-semver")
	if _, err := DescribeTag(root); err == nil {
		t.Fatal("expected error with only non-semver tag")
	}
	gitRun(t, root, "tag", "v9.0.0")
	gitRun(t, root, "tag", "demo-skill/v1.0.0")
	gitRun(t, root, "tag", "demo-skill/v2.0.0")
	if tag, err := DescribeTag(root); err != nil || tag != "demo-skill/v1.0.0" {
		t.Fatalf("DescribeTag = %q, %v", tag, err)
	}
	if tag, err := SkillTagPointsAt(root, "demo-skill"); err != nil || tag != "demo-skill/v1.0.0" {
		t.Fatalf("SkillTagPointsAt = %q, %v", tag, err)
	}
	if tag, err := SkillTagPointsAt(root, "other"); err != nil || tag != "" {
		t.Fatalf("missing SkillTagPointsAt = %q, %v", tag, err)
	}
	tags, err := TagsPointingAt(root)
	if err != nil || len(tags) != 4 {
		t.Fatalf("tags = %#v, %v", tags, err)
	}
	if tag := LatestTag(root, "demo-skill", true); tag != "demo-skill/v2.0.0" {
		t.Errorf("LatestTag skill = %q", tag)
	}
	if tag := PreviousTag(root, "demo-skill", ".", "demo-skill/v2.0.0"); tag != "demo-skill/v1.0.0" {
		t.Errorf("PreviousTag skill = %q", tag)
	}
	if tag := PreviousTag(root, "demo-skill", "skills/demo-skill", "demo-skill/v1.0.1"); tag != "demo-skill/v1.0.0" {
		t.Errorf("PreviousTag patch ordering = %q", tag)
	}
	if tag := PreviousTag(root, "missing", "skills/missing", "missing/v1.0.0"); tag != "" {
		t.Errorf("multi-skill fell back to root v*: %q", tag)
	}
	if tag := LatestTag(root, "missing", false); tag != "" {
		t.Errorf("LatestTag missing = %q", tag)
	}
	if tag := PreviousTag(t.TempDir(), "demo", ".", ""); tag != "" {
		t.Errorf("PreviousTag outside repo = %q", tag)
	}
	plainRoot := initRepo(t)
	gitRun(t, plainRoot, "tag", "v1.0.0")
	if err := os.WriteFile(filepath.Join(plainRoot, "file.txt"), []byte("y"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitRun(t, plainRoot, "add", ".")
	gitRun(t, plainRoot, "commit", "-m", "second")
	gitRun(t, plainRoot, "tag", "v1.1.0")
	if tag := LatestTag(plainRoot, "root-skill", true); tag != "v1.1.0" {
		t.Errorf("plain LatestTag = %q", tag)
	}
	if tag := PreviousTag(plainRoot, "root-skill", ".", "v1.1.0"); tag != "v1.0.0" {
		t.Errorf("plain PreviousTag (S7) = %q", tag)
	}
}
func TestChangelogAndTreeStatus(t *testing.T) {
	root := initRepo(t)
	if err := os.MkdirAll(filepath.Join(root, "skills", "demo"), 0o755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(root, "skills", "demo", "a.md")
	if err := os.WriteFile(file, []byte("one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitRun(t, root, "add", ".")
	gitRun(t, root, "commit", "-m", "skill first")
	gitRun(t, root, "tag", "demo/v1.0.0")
	if err := os.WriteFile(file, []byte("two\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitRun(t, root, "add", ".")
	gitRun(t, root, "commit", "-m", "skill second")
	gitRun(t, root, "tag", "demo/v1.1.0")
	commits, err := ChangelogCommits(root, "skills/demo", "demo/v1.0.0", "demo/v1.1.0")
	if err != nil || len(commits) != 1 || !strings.Contains(commits[0], "skill second") {
		t.Fatalf("commits = %#v, %v", commits, err)
	}
	all, err := ChangelogCommits(root, "skills/demo", "", "")
	if err != nil || len(all) != 2 {
		t.Fatalf("all = %#v, %v", all, err)
	}
	if _, err := ChangelogCommits(t.TempDir(), ".", "", ""); err == nil {
		t.Fatal("expected error outside repo")
	}
	if clean, err := IsCleanTree(root); err != nil || !clean {
		t.Fatalf("clean = %v, %v", clean, err)
	}
	if err := os.WriteFile(filepath.Join(root, "dirty.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if clean, err := IsCleanTree(root); err != nil || clean {
		t.Fatalf("dirty = %v, %v", clean, err)
	}
	gitRun(t, root, "remote", "add", "origin", "https://github.com/owner/repo.git")
	if remote, err := RemoteURL(root); err != nil || remote != "https://github.com/owner/repo.git" {
		t.Fatalf("remote = %q, %v", remote, err)
	}
	if _, err := RemoteURL(t.TempDir()); err == nil {
		t.Fatal("expected remote error")
	}
	if _, err := IsCleanTree(t.TempDir()); err == nil {
		t.Fatal("expected clean check error")
	}
	if _, err := TagsPointingAt(t.TempDir()); err == nil {
		t.Fatal("expected tags error")
	}
}
func TestChangedFilesWithOriginFallback(t *testing.T) {
	base := t.TempDir()
	gitRun(t, base, "init", "-b", "main")
	if err := os.MkdirAll(filepath.Join(base, "skills", "alpha"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, "skills", "alpha", "SKILL.md"), []byte("base\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitRun(t, base, "add", ".")
	gitRun(t, base, "commit", "-m", "base")
	root := filepath.Join(t.TempDir(), "clone")
	gitRun(t, t.TempDir(), "clone", base, root)
	gitRun(t, root, "checkout", "-b", "feature")
	gitRun(t, root, "branch", "-D", "main")
	if err := os.WriteFile(filepath.Join(root, "skills", "alpha", "extra.md"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitRun(t, root, "add", ".")
	gitRun(t, root, "commit", "-m", "feature change")
	files, err := ChangedFiles(root, "main")
	if err != nil {
		t.Fatalf("ChangedFiles fallback: %v", err)
	}
	if !reflect.DeepEqual(files, []string{"skills/alpha/extra.md"}) {
		t.Fatalf("files = %#v", files)
	}
	if err := os.WriteFile(filepath.Join(root, "skills", "alpha", "untracked.md"), []byte("u"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitRun(t, root, "mv", "skills/alpha/extra.md", "skills/alpha/renamed.md")
	gitRun(t, root, "add", "skills/alpha/renamed.md")
	files, err = ChangedFiles(root, "main")
	if err != nil || !contains(files, "skills/alpha/untracked.md") || !contains(files, "skills/alpha/renamed.md") {
		t.Fatalf("working tree files = %#v, %v", files, err)
	}
	if _, err := ChangedFiles(t.TempDir(), "main"); err == nil {
		t.Fatal("expected changed files error")
	}
	if _, err := ChangedFiles(t.TempDir(), ""); err == nil {
		t.Fatal("expected default base error")
	}
}
func contains(values []string, want string) bool {
	for _, v := range values {
		if v == want {
			return true
		}
	}
	return false
}
func TestPorcelainChangedPaths(t *testing.T) {
	out := strings.Join([]string{" M skills/a/SKILL.md", "?? skills/a/new.md", "A  skills/a/staged.md", "R  skills/a/old.md -> skills/a/renamed.md", `?? "skills/a/quoted name.md"`, "M", ""}, "\n")
	want := []string{"skills/a/SKILL.md", "skills/a/new.md", "skills/a/staged.md", "skills/a/renamed.md", "skills/a/quoted name.md"}
	if got := PorcelainChangedPaths(out); !reflect.DeepEqual(got, want) {
		t.Fatalf("paths = %#v, want %#v", got, want)
	}
}
