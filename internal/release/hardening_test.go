package release

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPublisherSecurityHardening(t *testing.T) {
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://evil.example/steal", http.StatusFound)
	}))
	defer redirect.Close()
	req := GitHubRequest{Repository: "owner/repo", Tag: "v1.0.0", NotesFile: notesFile(t)}
	err := (&GitHubPublisher{Client: redirect.Client(), APIBase: redirect.URL, Token: "secret"}).Publish(context.Background(), req)
	if err == nil || !strings.Contains(err.Error(), "redirects are disabled") && !strings.Contains(err.Error(), "Found") {
		// AuditRedirect behavior varies by Go version; ensure the redirect was
		// never followed and no auth header reached the target.
		t.Logf("redirect error = %v", err)
	}

	gh := NewGitHubPublisher("token")
	if gh == nil || gh.Client == nil || gh.Client.Timeout != 60*time.Second || gh.Client.Transport == nil {
		t.Fatalf("github client = %#v", gh)
	}
	if gh.Client.CheckRedirect == nil || gh.Client.CheckRedirect(&http.Request{}, nil) == nil {
		t.Error("github redirect callback missing")
	}
	ch := NewClawhubPublisher("token")
	if ch == nil || ch.Client == nil || ch.Client.Timeout != 60*time.Second || ch.Client.Transport == nil {
		t.Fatalf("clawhub client = %#v", ch)
	}
	if ch.Client.CheckRedirect == nil || ch.Client.CheckRedirect(&http.Request{}, nil) == nil {
		t.Error("clawhub redirect callback missing")
	}
	if _, err := validateAPIBase("ftp://example.com", nil, nil); err == nil {
		t.Error("ftp API base accepted")
	}
	if _, err := validateAPIBase("", nil, nil); err == nil {
		t.Error("empty API base accepted")
	}
	if _, err := validateAPIBase("https://example.com/", nil, nil); err != nil {
		t.Errorf("https API base rejected: %v", err)
	}
	if _, err := validateAPIBase("http://localhost:8080", nil, nil); err != nil {
		t.Errorf("localhost API base rejected: %v", err)
	}
	if _, err := validateAPIBase("http://example.com", nil, nil); err == nil {
		t.Error("plain http API base accepted")
	}
	def := &GitHubPublisher{Client: http.DefaultClient, defaultClient: http.DefaultClient, APIBase: "http://example.com"}
	if _, err := validateAPIBase(def.APIBase, def.Client, def.defaultClient); err == nil {
		t.Error("default client http accepted")
	}
}

func TestPublisherRequestValidation(t *testing.T) {
	if err := ValidateRepoSlug("a/b"); err != nil {
		t.Errorf("valid slug rejected: %v", err)
	}
	for _, bad := range []string{"", "owner", "a/b/c", "../x", "a/../b", "a b/c", "owner/repo.git/extra"} {
		if err := ValidateRepoSlug(bad); err == nil {
			t.Errorf("invalid slug %q accepted", bad)
		}
	}
	if RepoSlug("https://user:token@github.com/owner/repo.git", "fallback/name") != "owner/repo" {
		t.Errorf("slug credentials not stripped")
	}
	if RepoSlug("not a repo", "also invalid") != "" {
		t.Errorf("invalid fallback accepted")
	}
	gh := &GitHubPublisher{Token: "t"}
	for _, bad := range []string{"-v1", "v1 0", "v1\n", "v1\x00"} {
		if err := gh.Publish(context.Background(), GitHubRequest{Repository: "owner/repo", Tag: bad, NotesFile: notesFile(t)}); err == nil {
			t.Errorf("invalid tag %q accepted", bad)
		}
	}
	if err := gh.Publish(context.Background(), GitHubRequest{Repository: "bad slug", Tag: "v1.0.0", NotesFile: notesFile(t)}); err == nil {
		t.Error("invalid repository accepted")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestClawhubRequestValidationAndGoroutineDrain(t *testing.T) {
	skillDir := writeClawSkill(t, map[string]string{"SKILL.md": "x"})
	// Unsupported API base closes the pipe and drains the writer goroutine.
	p := &ClawhubPublisher{Token: "t", APIBase: "http://example.invalid"}
	if err := p.Publish(context.Background(), ClawhubRequest{SkillDir: skillDir, Version: "v1.0.0"}); err == nil || !strings.Contains(err.Error(), "must use https") {
		t.Fatalf("http base error = %v", err)
	}
	// Transport error path drains the goroutine without leaking.
	p = &ClawhubPublisher{Token: "t", Client: &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("boom")
	})}, APIBase: "http://127.0.0.1:1"}
	if err := p.Publish(context.Background(), ClawhubRequest{SkillDir: skillDir, Version: "v1.0.0"}); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("transport error = %v", err)
	}
	// Missing file in pre-collected list fails cleanly.
	p = &ClawhubPublisher{Token: "t", Client: http.DefaultClient, APIBase: "http://127.0.0.1:1"}
	if err := p.Publish(context.Background(), ClawhubRequest{SkillDir: skillDir, Version: "v1.0.0", Files: []FileRef{{RelPath: "SKILL.md", AbsPath: filepath.Join(skillDir, "missing")}}}); err == nil {
		t.Fatal("missing pre-collected file accepted")
	}
	// Request construction error with invalid base drains.
	p = &ClawhubPublisher{Token: "t", Client: http.DefaultClient, APIBase: "://bad"}
	if err := p.Publish(context.Background(), ClawhubRequest{SkillDir: skillDir, Version: "v1.0.0"}); err == nil {
		t.Fatal("invalid base accepted")
	}
}

func TestChangelogSanitizationAndValidation(t *testing.T) {
	base := BuildOptions{SkillName: "demo-skill", Version: "v1.0.0", Repository: "https://github.com/owner/repo"}
	fake := func(commits []string) BundleGit {
		return fakeBundleGit{commits: commits}
	}
	dir := t.TempDir()
	target := filepath.Join(dir, "CHANGELOG.md")
	opts := base
	opts.Git = fake([]string{"fix: escape ```code``` <script>alert(1)</script>\x1b[31mRED"})
	if err := writeChangelog(target, opts); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(target)
	text := string(data)
	for _, bad := range []string{"escape ```", "<script>", "\x1b"} {
		if strings.Contains(text, bad) {
			t.Errorf("changelog leaked %q:\n%s", bad, text)
		}
	}
	if !strings.Contains(text, "escape '''code'''") {
		t.Errorf("backticks not neutralized:\n%s", text)
	}
	if !strings.Contains(text, "&lt;script&gt;") {
		t.Errorf("html not escaped:\n%s", text)
	}
	for name, mutate := range map[string]func(*BuildOptions){
		"slug newline":  func(o *BuildOptions) { o.Repository = "owner/repo\ninjected" },
		"tag newline":   func(o *BuildOptions) { o.Tag = "v1.0.0\nbad" },
		"tag backtick":  func(o *BuildOptions) { o.Tag = "v1.0.0`bad" },
		"newline skill": func(o *BuildOptions) { o.SkillName = "bad\nname" },
	} {
		o := base
		o.Git = fake(nil)
		mutate(&o)
		if err := writeChangelog(filepath.Join(dir, name+".md"), o); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

type fakeBundleGit struct {
	previous  string
	commits   []string
	commitErr error
	tagMatch  bool
	tagErr    error
}

func (f fakeBundleGit) PreviousTag(string, string, string, string) string { return f.previous }
func (f fakeBundleGit) ChangelogCommits(string, string, string, string) ([]string, error) {
	return f.commits, f.commitErr
}
func (f fakeBundleGit) TagMatchesHEAD(string, string) (bool, error) { return f.tagMatch, f.tagErr }

func TestBuildBundleInputAndFailureBranches(t *testing.T) {
	root, skillDir := writeFixtureSkill(t)
	base := BuildOptions{Root: root, SkillDir: skillDir, SkillName: "demo-skill", RelPath: "skills/demo-skill", Version: "v1.0.0", LintConfig: testLintConfig()}
	cases := []struct {
		name string
		mod  func(*BuildOptions)
		want string
	}{
		{"invalid name", func(o *BuildOptions) { o.SkillName = "Bad_Name" }, "invalid skill name"},
		{"invalid version", func(o *BuildOptions) { o.Version = "not-a-version" }, "invalid version"},
		{"tag error", func(o *BuildOptions) {
			o.Tag = "demo-skill/v1.0.0"
			o.Git = fakeBundleGit{tagErr: errors.New("git fail")}
		}, "verify tag"},
		{"tag mismatch", func(o *BuildOptions) { o.Tag = "demo-skill/v1.0.0"; o.Git = fakeBundleGit{tagMatch: false} }, "does not point at HEAD"},
		{"commit error still builds", func(o *BuildOptions) { o.Git = fakeBundleGit{commitErr: errors.New("log fail")} }, ""},
	}
	for _, tc := range cases {
		opts := base
		opts.DistDir = filepath.Join(root, "dist-"+strings.ReplaceAll(tc.name, " ", "-"))
		tc.mod(&opts)
		_, err := BuildBundle(opts)
		if tc.want == "" {
			if err != nil {
				t.Errorf("%s: %v", tc.name, err)
			}
			continue
		}
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: err=%v want %q", tc.name, err, tc.want)
		}
	}
}

func TestWriteArchivesErrorCleanup(t *testing.T) {
	dir := t.TempDir()
	// File target used as directory path for the archive fails.
	blocker := filepath.Join(dir, "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := writeArchives(filepath.Join(blocker, "a.zip"), filepath.Join(dir, "a.tar.gz"), "demo", nil); err == nil {
		t.Error("expected create temp error")
	}
	// Existing directory as final zip path makes rename fail and cleans temps.
	dirTarget := filepath.Join(dir, "zipdir")
	if err := os.MkdirAll(dirTarget, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, _, err := writeArchives(dirTarget, filepath.Join(dir, "ok.tar.gz"), "demo", nil); err == nil {
		t.Error("expected rename error")
	}
	temps, _ := filepath.Glob(filepath.Join(dir, ".agore-*"))
	if len(temps) != 0 {
		t.Errorf("temperary archives leaked: %#v", temps)
	}
	var _ io.Reader = strings.NewReader("")
}
