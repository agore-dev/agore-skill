package release

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type capturedPublish struct {
	auth        string
	payload     map[string]any
	fileNames   []string
	fileContent map[string]string
}

func clawhubServer(t *testing.T, status int, body string, headers map[string]string) (*httptest.Server, *capturedPublish) {
	t.Helper()
	captured := &capturedPublish{fileContent: map[string]string{}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v1/skills" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		captured.auth = r.Header.Get("Authorization")
		mediaType, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || !strings.HasPrefix(mediaType, "multipart/") {
			t.Errorf("content type = %q", r.Header.Get("Content-Type"))
			w.WriteHeader(http.StatusUnsupportedMediaType)
			return
		}
		reader := multipart.NewReader(r.Body, params["boundary"])
		for {
			part, err := reader.NextPart()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				t.Errorf("next part: %v", err)
				break
			}
			data, _ := io.ReadAll(part)
			switch part.FormName() {
			case "payload":
				if err := json.Unmarshal(data, &captured.payload); err != nil {
					t.Errorf("payload JSON: %v", err)
				}
			case "files":
				_, fileParams, err := mime.ParseMediaType(part.Header.Get("Content-Disposition"))
				if err != nil {
					t.Errorf("disposition: %v", err)
					continue
				}
				name := fileParams["filename"]
				captured.fileNames = append(captured.fileNames, name)
				captured.fileContent[name] = string(data)
			default:
				t.Errorf("unexpected part %q", part.FormName())
			}
		}
		for key, value := range headers {
			w.Header().Set(key, value)
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return server, captured
}

func writeClawSkill(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "demo-skill")
	for rel, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestClawhubPublisherStreamsFilteredSkillDir(t *testing.T) {
	server, captured := clawhubServer(t, http.StatusOK, `{"ok":true}`, nil)
	skillDir := writeClawSkill(t, map[string]string{
		"SKILL.md": "---\nname: demo-skill\n---\n", "references/guide.md": "# Guide\n",
		"evals/case.yaml": "case: 1\n", "tests/check_test.go": "package tests\n", "agore.yaml": "version: 1\n",
	})
	changelog := filepath.Join(t.TempDir(), "CHANGELOG.md")
	if err := os.WriteFile(changelog, []byte("# demo-skill v1.2.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	p := &ClawhubPublisher{Client: server.Client(), APIBase: server.URL, Token: "clh_test"}
	err := p.Publish(context.Background(), ClawhubRequest{
		Root: filepath.Dir(skillDir), SkillDir: skillDir, Exclude: []string{"evals/**", "tests/**", "**/*_test.*"},
		Version: "v1.2.0", ChangelogPath: changelog,
	})
	if err != nil {
		t.Fatal(err)
	}
	if captured.auth != "Bearer clh_test" {
		t.Errorf("auth = %q", captured.auth)
	}
	wantJSON, _ := json.Marshal(map[string]any{
		"slug": "demo-skill", "displayName": "Demo Skill", "version": "1.2.0",
		"changelog": "# demo-skill v1.2.0\n", "acceptLicenseTerms": true, "tags": []any{"latest"},
	})
	gotJSON, _ := json.Marshal(captured.payload)
	if string(gotJSON) != string(wantJSON) {
		t.Errorf("payload = %s want %s", gotJSON, wantJSON)
	}
	if strings.Join(captured.fileNames, ",") != "SKILL.md,references/guide.md" {
		t.Errorf("files = %#v", captured.fileNames)
	}
	if captured.fileContent["SKILL.md"] != "---\nname: demo-skill\n---\n" || captured.fileContent["references/guide.md"] != "# Guide\n" {
		t.Errorf("contents = %#v", captured.fileContent)
	}
}

func TestClawhubNoZipExtractionAndSlugOverride(t *testing.T) {
	server, captured := clawhubServer(t, http.StatusOK, `{"ok":true}`, nil)
	parent := t.TempDir()
	skillDir := filepath.Join(parent, "demo-skill")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	// A zip with a traversal entry inside the skill dir must stay a plain uploaded file.
	zipPath := filepath.Join(skillDir, "evil.zip")
	zf, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(zf)
	w, _ := zw.Create("../escape.txt")
	_, _ = w.Write([]byte("evil"))
	_ = zw.Close()
	_ = zf.Close()
	p := &ClawhubPublisher{Client: server.Client(), APIBase: server.URL, Token: "t"}
	if err := p.Publish(context.Background(), ClawhubRequest{Root: parent, SkillDir: skillDir, Version: "v2.0.0", Slug: "acme-skill"}); err != nil {
		t.Fatal(err)
	}
	if captured.payload["slug"] != "acme-skill" || captured.payload["displayName"] != "Acme Skill" {
		t.Errorf("payload = %#v", captured.payload)
	}
	if _, err := os.Stat(filepath.Join(parent, "escape.txt")); !os.IsNotExist(err) {
		t.Fatal("zip entry was extracted outside the skill directory")
	}
	if len(captured.fileNames) != 2 || !strings.Contains(strings.Join(captured.fileNames, ","), "evil.zip") {
		t.Errorf("zip was not streamed as raw file: %#v", captured.fileNames)
	}
}

func TestClawhubOwnerHandlePayload(t *testing.T) {
	cases := []struct {
		owner string
		want  string
	}{
		{"", ""},
		{"agore-dev", "agore-dev"},
		{"@agore-dev", "agore-dev"},
		{"  @agore-dev  ", "agore-dev"},
	}
	for _, tc := range cases {
		t.Run("owner="+tc.owner, func(t *testing.T) {
			server, captured := clawhubServer(t, http.StatusOK, `{"ok":true}`, nil)
			skillDir := writeClawSkill(t, map[string]string{"SKILL.md": "---\nname: demo-skill\n---\n"})
			p := &ClawhubPublisher{Client: server.Client(), APIBase: server.URL, Token: "t"}
			if err := p.Publish(context.Background(), ClawhubRequest{SkillDir: skillDir, Version: "v1.0.0", Owner: tc.owner}); err != nil {
				t.Fatal(err)
			}
			got, ok := captured.payload["ownerHandle"]
			if tc.want == "" {
				if ok {
					t.Fatalf("payload unexpectedly includes ownerHandle: %#v", captured.payload)
				}
				return
			}
			if !ok || got != tc.want {
				t.Fatalf("payload ownerHandle = %#v (present=%v), want %q", got, ok, tc.want)
			}
		})
	}
	skillDir := writeClawSkill(t, map[string]string{"SKILL.md": "x"})
	for _, owner := range []string{"@", "   ", "agore/dev", "..", "agore dev", "-bad", "bad!", strings.Repeat("a", 65), "agore\x00dev", "@@agore-dev"} {
		err := (&ClawhubPublisher{Token: "t", APIBase: "http://example.invalid"}).Publish(context.Background(), ClawhubRequest{SkillDir: skillDir, Version: "v1.0.0", Owner: owner})
		if err == nil || !strings.Contains(err.Error(), "invalid owner") {
			t.Errorf("owner %q error = %v", owner, err)
		}
	}
}

func TestClawhubPublisherErrors(t *testing.T) {
	skillDir := writeClawSkill(t, map[string]string{"SKILL.md": "x"})
	req := ClawhubRequest{SkillDir: skillDir, Version: "v1.0.0"}
	if err := (&ClawhubPublisher{Token: "t"}).Publish(context.Background(), ClawhubRequest{Version: "v1.0.0"}); err == nil {
		t.Fatal("expected skill directory error")
	}
	if err := (&ClawhubPublisher{Token: "t"}).Publish(context.Background(), ClawhubRequest{SkillDir: skillDir}); err == nil {
		t.Fatal("expected version error")
	}
	if err := (&ClawhubPublisher{}).Publish(context.Background(), req); err == nil || !strings.Contains(err.Error(), "CLAWHUB_TOKEN") {
		t.Fatalf("token error = %v", err)
	}
	badChangelog := req
	badChangelog.ChangelogPath = filepath.Join(t.TempDir(), "absent.md")
	if err := (&ClawhubPublisher{Token: "t"}).Publish(context.Background(), badChangelog); err == nil || !strings.Contains(err.Error(), "read changelog") {
		t.Fatalf("changelog error = %v", err)
	}
	if err := (&ClawhubPublisher{Token: "t", APIBase: "http://example.invalid"}).Publish(context.Background(), ClawhubRequest{SkillDir: filepath.Join(t.TempDir(), "missing"), Version: "v1.0.0"}); err == nil {
		t.Fatal("expected missing skill directory error")
	}
	t.Run("401", func(t *testing.T) {
		server, _ := clawhubServer(t, http.StatusUnauthorized, "Invalid or expired token; run clawhub login", nil)
		err := (&ClawhubPublisher{Client: server.Client(), APIBase: server.URL, Token: "bad"}).Publish(context.Background(), req)
		if err == nil || !strings.Contains(err.Error(), "401") || !strings.Contains(err.Error(), "Invalid or expired token") {
			t.Fatalf("error = %v", err)
		}
	})
	t.Run("409", func(t *testing.T) {
		server, _ := clawhubServer(t, http.StatusConflict, "Version 1.0.0 is already published", nil)
		err := (&ClawhubPublisher{Client: server.Client(), APIBase: server.URL, Token: "t"}).Publish(context.Background(), req)
		if err == nil || !strings.Contains(err.Error(), "409") || !strings.Contains(err.Error(), "already published") {
			t.Fatalf("error = %v", err)
		}
	})
	t.Run("429", func(t *testing.T) {
		server, _ := clawhubServer(t, http.StatusTooManyRequests, "Rate limit exceeded", map[string]string{"Retry-After": "17"})
		err := (&ClawhubPublisher{Client: server.Client(), APIBase: server.URL, Token: "t"}).Publish(context.Background(), req)
		if err == nil || !strings.Contains(err.Error(), "retry after 17s") || !strings.Contains(err.Error(), "Rate limit exceeded") {
			t.Fatalf("error = %v", err)
		}
	})
	t.Run("transport", func(t *testing.T) {
		p := &ClawhubPublisher{Client: &http.Client{Transport: failingTransport{}}, APIBase: "http://example.invalid", Token: "t"}
		err := p.Publish(context.Background(), req)
		if err == nil || !strings.Contains(err.Error(), "transport failed") {
			t.Fatalf("error = %v", err)
		}
	})
	t.Run("bad api base", func(t *testing.T) {
		p := &ClawhubPublisher{Client: http.DefaultClient, APIBase: "://bad", Token: "t"}
		if err := p.Publish(context.Background(), req); err == nil {
			t.Fatal("expected request error")
		}
	})
	t.Run("too large", func(t *testing.T) {
		big := writeClawSkill(t, map[string]string{"SKILL.md": "x", "assets/big.bin": strings.Repeat("0", maxClawhubMultipartBytes)})
		server, _ := clawhubServer(t, http.StatusOK, `{"ok":true}`, nil)
		err := (&ClawhubPublisher{Client: server.Client(), APIBase: server.URL, Token: "t"}).Publish(context.Background(), ClawhubRequest{Root: filepath.Dir(big), SkillDir: big, Version: "v1.0.0"})
		if err == nil || !strings.Contains(err.Error(), "4MB direct-publish limit") {
			t.Fatalf("size error = %v", err)
		}
	})
	t.Run("default api base and nil client", func(t *testing.T) {
		p := &ClawhubPublisher{Token: "t"}
		bad := &ClawhubRequest{SkillDir: skillDir, Version: "v1.0.0"}
		_ = bad
		if p.APIBase != "" {
			t.Errorf("unexpected APIBase %q", p.APIBase)
		}
		if n := NewClawhubPublisher("token"); n == nil || n.Client == nil || n.APIBase == "" || n.Token != "token" {
			t.Fatalf("publisher = %#v", n)
		}
		server, _ := clawhubServer(t, http.StatusOK, `{"ok":true}`, nil)
		p = &ClawhubPublisher{Token: "t", Client: server.Client(), APIBase: server.URL}
		if err := p.Publish(context.Background(), req); err != nil {
			t.Fatal(err)
		}
	})
}

type earlyResponseTransport struct{}

func (earlyResponseTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: http.StatusRequestEntityTooLarge, Status: "413 Request Entity Too Large", Body: io.NopCloser(strings.NewReader("too large")), Header: make(http.Header), Request: req}, nil
}

func TestClawhubEarly413DoesNotDeadlock(t *testing.T) {
	skillDir := writeClawSkill(t, map[string]string{"SKILL.md": strings.Repeat("x", 1024)})
	p := &ClawhubPublisher{Client: &http.Client{Transport: earlyResponseTransport{}}, APIBase: "http://example.invalid", Token: "t"}
	done := make(chan error, 1)
	go func() { done <- p.Publish(context.Background(), ClawhubRequest{SkillDir: skillDir, Version: "v1.0.0"}) }()
	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "413") {
			t.Fatalf("error = %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Publish deadlocked on early HTTP response")
	}
}

func TestClawhubDisplayName(t *testing.T) {
	cases := map[string]string{"demo-skill": "Demo Skill", "my_cool_skill": "My Cool Skill", "plain": "Plain", "  spaced--out ": "Spaced Out"}
	for slug, want := range cases {
		if got := clawhubDisplayName(slug); got != want {
			t.Errorf("clawhubDisplayName(%q) = %q, want %q", slug, got, want)
		}
	}
}
