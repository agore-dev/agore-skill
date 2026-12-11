package release

import (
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
)

type capturedPublish struct {
	auth        string
	payload     map[string]any
	fileNames   []string
	fileContent map[string]string
}

// clawhubStubServer records one multipart publish and answers with the given
// status, body and headers, mimicking the ClawHub v1 API (plain-text errors).
func clawhubStubServer(t *testing.T, status int, body string, headers map[string]string) (*httptest.Server, *capturedPublish) {
	t.Helper()
	captured := &capturedPublish{fileContent: map[string]string{}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %q", r.Method)
		}
		if r.URL.Path != "/api/v1/skills" {
			t.Errorf("path = %q", r.URL.Path)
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
				// Part.FileName() would strip directories via filepath.Base;
				// the registry expects the raw skill-relative path here.
				_, fileParams, err := mime.ParseMediaType(part.Header.Get("Content-Disposition"))
				if err != nil {
					t.Errorf("file part disposition: %v", err)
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

func noClawhubLookPath(string) (string, error) { return "", errors.New("no clawhub") }

func TestClawhubPublisherRESTPublish(t *testing.T) {
	server, captured := clawhubStubServer(t, http.StatusOK, `{"ok":true,"skillId":"sk1","versionId":"v1"}`, nil)
	zipPath := writeBundleZip(t, map[string]string{
		"demo-skill/SKILL.md":            "---\nname: demo-skill\n---\n",
		"demo-skill/references/guide.md": "# Guide\n",
	})
	changelog := filepath.Join(t.TempDir(), "CHANGELOG.md")
	if err := os.WriteFile(changelog, []byte("# demo-skill v1.2.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	publisher := &ClawhubPublisher{
		LookPath: noClawhubLookPath,
		Client:   server.Client(),
		APIBase:  server.URL,
		Token:    "clh_test",
		RunClawhub: func(context.Context, []string, io.Writer, io.Writer) error {
			t.Error("RunClawhub must not run when the CLI is missing")
			return nil
		},
	}
	req := ClawhubRequest{ZipPath: zipPath, Version: "v1.2.0", ChangelogPath: changelog}
	if err := publisher.Publish(context.Background(), req); err != nil {
		t.Fatalf("Publish: %v", err)
	}

	if captured.auth != "Bearer clh_test" {
		t.Errorf("authorization = %q", captured.auth)
	}
	wantPayload := map[string]any{
		"slug":               "demo-skill",
		"displayName":        "Demo Skill",
		"version":            "1.2.0",
		"changelog":          "# demo-skill v1.2.0\n",
		"acceptLicenseTerms": true,
		"tags":               []any{"latest"},
	}
	wantJSON, _ := json.Marshal(wantPayload)
	gotJSON, _ := json.Marshal(captured.payload)
	if string(gotJSON) != string(wantJSON) {
		t.Errorf("payload = %s, want %s", gotJSON, wantJSON)
	}
	if strings.Join(captured.fileNames, ",") != "SKILL.md,references/guide.md" {
		t.Errorf("file parts = %#v", captured.fileNames)
	}
	if captured.fileContent["SKILL.md"] != "---\nname: demo-skill\n---\n" {
		t.Errorf("SKILL.md content = %q", captured.fileContent["SKILL.md"])
	}
	if captured.fileContent["references/guide.md"] != "# Guide\n" {
		t.Errorf("guide.md content = %q", captured.fileContent["references/guide.md"])
	}
}

func TestClawhubPublisherRESTSlugOverride(t *testing.T) {
	server, captured := clawhubStubServer(t, http.StatusOK, `{"ok":true}`, nil)
	zipPath := writeBundleZip(t, map[string]string{"demo-skill/SKILL.md": "x"})
	publisher := &ClawhubPublisher{
		LookPath: noClawhubLookPath,
		Client:   server.Client(),
		APIBase:  server.URL,
		Token:    "clh_test",
	}
	req := ClawhubRequest{ZipPath: zipPath, Version: "v2.0.0", Slug: "acme-skill"}
	if err := publisher.Publish(context.Background(), req); err != nil {
		t.Fatalf("Publish: %v", err)
	}
	if captured.payload["slug"] != "acme-skill" || captured.payload["displayName"] != "Acme Skill" {
		t.Errorf("payload = %#v", captured.payload)
	}
}

func TestClawhubPublisherRESTErrors(t *testing.T) {
	zipPath := writeBundleZip(t, map[string]string{"demo-skill/SKILL.md": "x"})
	req := ClawhubRequest{ZipPath: zipPath, Version: "v1.0.0"}

	t.Run("401 invalid token surfaces server text", func(t *testing.T) {
		server, _ := clawhubStubServer(t, http.StatusUnauthorized, "Invalid or expired token; run clawhub login", nil)
		p := &ClawhubPublisher{LookPath: noClawhubLookPath, Client: server.Client(), APIBase: server.URL, Token: "bad"}
		err := p.Publish(context.Background(), req)
		if err == nil || !strings.Contains(err.Error(), "401") || !strings.Contains(err.Error(), "Invalid or expired token") {
			t.Fatalf("error = %v", err)
		}
	})

	t.Run("409 version conflict", func(t *testing.T) {
		server, _ := clawhubStubServer(t, http.StatusConflict, "Version 1.0.0 is already published", nil)
		p := &ClawhubPublisher{LookPath: noClawhubLookPath, Client: server.Client(), APIBase: server.URL, Token: "t"}
		err := p.Publish(context.Background(), req)
		if err == nil || !strings.Contains(err.Error(), "409") || !strings.Contains(err.Error(), "already published") {
			t.Fatalf("error = %v", err)
		}
	})

	t.Run("429 rate limit surfaces Retry-After", func(t *testing.T) {
		server, _ := clawhubStubServer(t, http.StatusTooManyRequests, "Rate limit exceeded", map[string]string{"Retry-After": "17"})
		p := &ClawhubPublisher{LookPath: noClawhubLookPath, Client: server.Client(), APIBase: server.URL, Token: "t"}
		err := p.Publish(context.Background(), req)
		if err == nil || !strings.Contains(err.Error(), "retry after 17s") || !strings.Contains(err.Error(), "Rate limit exceeded") {
			t.Fatalf("error = %v", err)
		}
	})

	t.Run("transport error", func(t *testing.T) {
		p := &ClawhubPublisher{
			LookPath: noClawhubLookPath,
			Client:   &http.Client{Transport: failingTransport{}},
			APIBase:  "http://example.invalid",
			Token:    "t",
		}
		err := p.Publish(context.Background(), req)
		if err == nil || !strings.Contains(err.Error(), "transport failed") {
			t.Fatalf("error = %v", err)
		}
	})
}

func TestClawhubPublisherRESTPayloadTooLarge(t *testing.T) {
	server, _ := clawhubStubServer(t, http.StatusOK, `{"ok":true}`, nil)
	zipPath := writeBundleZip(t, map[string]string{
		"demo-skill/SKILL.md":       "x",
		"demo-skill/assets/big.bin": strings.Repeat("0", maxClawhubMultipartBytes),
	})
	p := &ClawhubPublisher{LookPath: noClawhubLookPath, Client: server.Client(), APIBase: server.URL, Token: "t"}
	err := p.Publish(context.Background(), ClawhubRequest{ZipPath: zipPath, Version: "v1.0.0"})
	if err == nil || !strings.Contains(err.Error(), "4MB direct-publish limit") || !strings.Contains(err.Error(), "npm i -g clawhub") {
		t.Fatalf("error = %v", err)
	}
}

func TestClawhubPublisherPrefersCLIOverREST(t *testing.T) {
	zipPath := writeBundleZip(t, map[string]string{"demo-skill/SKILL.md": "x"})
	called := false
	publisher := &ClawhubPublisher{
		LookPath: clawhubLookPathFound,
		// A failing transport proves the REST path stays untouched when the
		// CLI is present, even with a token configured.
		Client:  &http.Client{Transport: failingTransport{}},
		APIBase: "http://example.invalid",
		Token:   "clh_test",
		RunClawhub: func(context.Context, []string, io.Writer, io.Writer) error {
			called = true
			return nil
		},
	}
	if err := publisher.Publish(context.Background(), ClawhubRequest{ZipPath: zipPath, Version: "v1.0.0"}); err != nil {
		t.Fatalf("Publish: %v", err)
	}
	if !called {
		t.Fatal("CLI path was not used")
	}
}

func TestClawhubDisplayName(t *testing.T) {
	cases := map[string]string{
		"demo-skill":     "Demo Skill",
		"my_cool_skill":  "My Cool Skill",
		"plain":          "Plain",
		"  spaced--out ": "Spaced Out",
	}
	for slug, want := range cases {
		if got := clawhubDisplayName(slug); got != want {
			t.Errorf("clawhubDisplayName(%q) = %q, want %q", slug, got, want)
		}
	}
}
