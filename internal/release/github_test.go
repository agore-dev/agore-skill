package release

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestGitHubPublisherUsesGhWhenAvailable(t *testing.T) {
	var gotArgs []string
	publisher := &GitHubPublisher{
		LookPath: func(name string) (string, error) {
			if name != "gh" {
				t.Errorf("LookPath(%q)", name)
			}
			return "/usr/bin/gh", nil
		},
		RunGh: func(ctx context.Context, args []string, stdout, stderr io.Writer) error {
			gotArgs = append([]string(nil), args...)
			return nil
		},
	}
	req := GitHubRequest{
		Repository: "owner/repo",
		Tag:        "demo-skill/v1.2.0",
		Title:      "demo-skill v1.2.0",
		NotesFile:  "/tmp/notes.md",
		Files:      []string{"/tmp/a.zip", "/tmp/a.tar.gz"},
	}
	if err := publisher.Publish(context.Background(), req); err != nil {
		t.Fatalf("Publish: %v", err)
	}
	want := []string{"release", "create", "demo-skill/v1.2.0", "/tmp/a.zip", "/tmp/a.tar.gz", "--title", "demo-skill v1.2.0", "--notes-file", "/tmp/notes.md"}
	if strings.Join(gotArgs, " ") != strings.Join(want, " ") {
		t.Errorf("args = %#v, want %#v", gotArgs, want)
	}
}

func TestGitHubPublisherGhFailure(t *testing.T) {
	publisher := &GitHubPublisher{
		LookPath: func(string) (string, error) { return "/usr/bin/gh", nil },
		RunGh: func(context.Context, []string, io.Writer, io.Writer) error {
			return errors.New("boom")
		},
	}
	err := publisher.Publish(context.Background(), GitHubRequest{Repository: "owner/repo", Tag: "v1.0.0"})
	if err == nil || !strings.Contains(err.Error(), "gh release create") {
		t.Fatalf("error = %v", err)
	}
}

func TestGitHubPublisherValidation(t *testing.T) {
	publisher := &GitHubPublisher{}
	if err := publisher.Publish(context.Background(), GitHubRequest{Tag: "v1.0.0"}); err == nil {
		t.Fatal("expected repository error")
	}
	if err := publisher.Publish(context.Background(), GitHubRequest{Repository: "owner/repo"}); err == nil {
		t.Fatal("expected tag error")
	}

	noGhNoToken := &GitHubPublisher{
		LookPath: func(string) (string, error) { return "", errors.New("not found") },
	}
	err := noGhNoToken.Publish(context.Background(), GitHubRequest{Repository: "owner/repo", Tag: "v1.0.0"})
	if err == nil || !strings.Contains(err.Error(), "GITHUB_TOKEN") {
		t.Fatalf("error = %v", err)
	}
}

func TestGitHubPublisherREST(t *testing.T) {
	dir := t.TempDir()
	notes := filepath.Join(dir, "notes.md")
	if err := os.WriteFile(notes, []byte("## Notes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	zipFile := filepath.Join(dir, "demo.zip")
	if err := os.WriteFile(zipFile, []byte("zip-bytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	tarFile := filepath.Join(dir, "demo.tar.gz")
	if err := os.WriteFile(tarFile, []byte("tar-bytes"), 0o644); err != nil {
		t.Fatal(err)
	}

	var mu sync.Mutex
	var uploaded []string
	var releaseBody map[string]any
	var authHeaders []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		authHeaders = append(authHeaders, r.Header.Get("Authorization"))
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/repos/owner/repo/releases":
			if err := json.NewDecoder(r.Body).Decode(&releaseBody); err != nil {
				t.Errorf("decode release body: %v", err)
			}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":         7,
				"upload_url": "http://" + r.Host + "/uploads{?name,label}",
			})
		case r.Method == http.MethodPost && r.URL.Path == "/uploads":
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				t.Errorf("parse multipart: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			file, header, err := r.FormFile("file")
			if err != nil {
				t.Errorf("form file: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			defer func() { _ = file.Close() }()
			data, _ := io.ReadAll(file)
			uploaded = append(uploaded, r.URL.Query().Get("name")+":"+string(data)+":"+header.Filename)
			w.WriteHeader(http.StatusCreated)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.String())
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	publisher := &GitHubPublisher{
		LookPath: func(string) (string, error) { return "", errors.New("no gh") },
		Client:   server.Client(),
		APIBase:  server.URL,
		Token:    "token-123",
	}
	req := GitHubRequest{
		Repository: "owner/repo",
		Tag:        "demo/v1.2.0",
		Title:      "demo v1.2.0",
		NotesFile:  notes,
		Files:      []string{zipFile, tarFile},
	}
	if err := publisher.Publish(context.Background(), req); err != nil {
		t.Fatalf("Publish: %v", err)
	}
	if releaseBody["tag_name"] != "demo/v1.2.0" || releaseBody["name"] != "demo v1.2.0" || releaseBody["body"] != "## Notes\n" {
		t.Errorf("release body = %#v", releaseBody)
	}
	if len(uploaded) != 2 {
		t.Fatalf("uploaded = %#v", uploaded)
	}
	if uploaded[0] != "demo.zip:zip-bytes:demo.zip" || uploaded[1] != "demo.tar.gz:tar-bytes:demo.tar.gz" {
		t.Errorf("uploaded = %#v", uploaded)
	}
	for _, header := range authHeaders {
		if header != "Bearer token-123" {
			t.Errorf("authorization header = %q", header)
		}
	}
}

func TestGitHubPublisherRESTErrors(t *testing.T) {
	dir := t.TempDir()
	notes := filepath.Join(dir, "notes.md")
	if err := os.WriteFile(notes, []byte("notes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "asset.bin")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	baseReq := GitHubRequest{
		Repository: "owner/repo",
		Tag:        "v1.0.0",
		Title:      "title",
		NotesFile:  notes,
		Files:      []string{file},
	}
	noGh := func(string) (string, error) { return "", errors.New("no gh") }

	t.Run("missing notes", func(t *testing.T) {
		p := &GitHubPublisher{LookPath: noGh, APIBase: "http://example.invalid", Token: "t"}
		req := baseReq
		req.NotesFile = filepath.Join(dir, "absent.md")
		if err := p.Publish(context.Background(), req); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("release status error", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnprocessableEntity)
			_, _ = w.Write([]byte(`{"message":"bad"}`))
		}))
		defer server.Close()
		p := &GitHubPublisher{LookPath: noGh, Client: server.Client(), APIBase: server.URL, Token: "t"}
		err := p.Publish(context.Background(), baseReq)
		if err == nil || !strings.Contains(err.Error(), "422") {
			t.Fatalf("error = %v", err)
		}
	})

	t.Run("invalid JSON response", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte("not-json"))
		}))
		defer server.Close()
		p := &GitHubPublisher{LookPath: noGh, Client: server.Client(), APIBase: server.URL, Token: "t"}
		if err := p.Publish(context.Background(), baseReq); err == nil {
			t.Fatal("expected decode error")
		}
	})

	t.Run("empty upload url", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"id": 1})
		}))
		defer server.Close()
		p := &GitHubPublisher{LookPath: noGh, Client: server.Client(), APIBase: server.URL, Token: "t"}
		if err := p.Publish(context.Background(), baseReq); err == nil {
			t.Fatal("expected upload url error")
		}
	})

	t.Run("upload status error", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/repos/owner/repo/releases" {
				w.WriteHeader(http.StatusCreated)
				_ = json.NewEncoder(w).Encode(map[string]any{
					"id":         1,
					"upload_url": "http://" + r.Host + "/uploads{?name,label}",
				})
				return
			}
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte("upload failed"))
		}))
		defer server.Close()
		p := &GitHubPublisher{LookPath: noGh, Client: server.Client(), APIBase: server.URL, Token: "t"}
		err := p.Publish(context.Background(), baseReq)
		if err == nil || !strings.Contains(err.Error(), "500") {
			t.Fatalf("error = %v", err)
		}
	})
}

func TestGitHubPublisherUploadMissingAsset(t *testing.T) {
	p := &GitHubPublisher{Token: "t"}
	err := p.uploadAsset(context.Background(), http.DefaultClient, "http://example.invalid/upload", filepath.Join(t.TempDir(), "missing.bin"))
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestNewGitHubPublisher(t *testing.T) {
	p := NewGitHubPublisher("token", io.Discard, io.Discard)
	if p == nil || p.LookPath == nil || p.RunGh == nil || p.Client == nil || p.APIBase == "" || p.Token != "token" {
		t.Fatalf("publisher = %#v", p)
	}
}

func TestNewGitHubPublisherClosures(t *testing.T) {
	p := NewGitHubPublisher("token", io.Discard, io.Discard)
	if _, err := p.LookPath("definitely-not-a-real-binary"); err == nil {
		t.Error("expected LookPath error")
	}
	// This only runs the local gh binary with --version; it performs no API call.
	_ = p.RunGh(context.Background(), []string{"--version"}, io.Discard, io.Discard)
}
