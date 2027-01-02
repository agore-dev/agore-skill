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

func TestGitHubPublisherValidation(t *testing.T) {
	p := &GitHubPublisher{}
	if err := p.Publish(context.Background(), GitHubRequest{Tag: "v1.0.0"}); err == nil {
		t.Fatal("expected repository/tag error")
	}
	if err := p.Publish(context.Background(), GitHubRequest{Repository: "owner/repo"}); err == nil {
		t.Fatal("expected repository/tag error")
	}
	err := p.Publish(context.Background(), GitHubRequest{Repository: "owner/repo", Tag: "v1.0.0"})
	if err == nil || !strings.Contains(err.Error(), "GITHUB_TOKEN") {
		t.Fatalf("error = %v", err)
	}
	if np := NewGitHubPublisher("token"); np == nil || np.Client == nil || np.APIBase == "" || np.Token != "token" {
		t.Fatalf("publisher = %#v", np)
	}
}

func TestGitHubPublisherRawAssetUpload(t *testing.T) {
	dir := t.TempDir()
	notes := filepath.Join(dir, "notes.md")
	if err := os.WriteFile(notes, []byte("## Notes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	zipBytes := []byte("PK\x03\x04\x00\x00zip-raw-contents")
	zipFile := filepath.Join(dir, "demo.zip")
	if err := os.WriteFile(zipFile, zipBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	tarBytes := []byte("\x1f\x8b\x08\x00tar-raw-contents")
	tarFile := filepath.Join(dir, "demo.tar.gz")
	if err := os.WriteFile(tarFile, tarBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var uploaded = map[string][]byte{}
	var types = map[string]string{}
	var lengths = map[string]int64{}
	var auth []string
	var releaseBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		auth = append(auth, r.Header.Get("Authorization"))
		if r.Method == http.MethodPost && r.URL.Path == "/repos/owner/repo/releases" {
			if err := json.NewDecoder(r.Body).Decode(&releaseBody); err != nil {
				t.Errorf("decode body: %v", err)
			}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"id": 7, "upload_url": "http://" + r.Host + "/uploads{?name,label}"})
			return
		}
		if r.Method == http.MethodPost && r.URL.Path == "/uploads" {
			ct := r.Header.Get("Content-Type")
			if strings.HasPrefix(ct, "multipart/") {
				t.Errorf("asset uploaded as multipart: %q", ct)
			}
			data, err := io.ReadAll(r.Body)
			if err != nil {
				t.Errorf("read body: %v", err)
			}
			uploaded[r.URL.Query().Get("name")] = data
			types[r.URL.Query().Get("name")] = ct
			lengths[r.URL.Query().Get("name")] = r.ContentLength
			w.WriteHeader(http.StatusCreated)
			return
		}
		t.Errorf("unexpected request %s %s", r.Method, r.URL.String())
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()
	p := &GitHubPublisher{Client: server.Client(), APIBase: server.URL, Token: "token-123"}
	err := p.Publish(context.Background(), GitHubRequest{
		Repository: "owner/repo", Tag: "demo/v1.2.0", Title: "demo v1.2.0", NotesFile: notes, Files: []string{zipFile, tarFile},
	})
	if err != nil {
		t.Fatalf("Publish: %v", err)
	}
	if releaseBody["tag_name"] != "demo/v1.2.0" || releaseBody["name"] != "demo v1.2.0" || releaseBody["body"] != "## Notes\n" {
		t.Errorf("release body = %#v", releaseBody)
	}
	if string(uploaded["demo.zip"]) != string(zipBytes) || string(uploaded["demo.tar.gz"]) != string(tarBytes) {
		t.Errorf("uploaded bytes corrupted: zip=%q tar=%q", uploaded["demo.zip"], uploaded["demo.tar.gz"])
	}
	if types["demo.zip"] != "application/octet-stream" || types["demo.tar.gz"] != "application/octet-stream" {
		t.Errorf("content types = %#v", types)
	}
	if lengths["demo.zip"] != int64(len(zipBytes)) || lengths["demo.tar.gz"] != int64(len(tarBytes)) {
		t.Errorf("content lengths = %#v", lengths)
	}
	for _, h := range auth {
		if h != "Bearer token-123" {
			t.Errorf("authorization = %q", h)
		}
	}
}

type failingTransport struct{}

func (failingTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("transport failed")
}

func notesFile(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "notes.md")
	if err := os.WriteFile(path, []byte("notes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestGitHubPublisherErrors(t *testing.T) {
	dir := t.TempDir()
	asset := filepath.Join(dir, "asset.bin")
	if err := os.WriteFile(asset, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	base := GitHubRequest{Repository: "owner/repo", Tag: "v1.0.0", Title: "title", NotesFile: notesFile(t), Files: []string{asset}}
	t.Run("missing notes", func(t *testing.T) {
		req := base
		req.NotesFile = filepath.Join(dir, "absent.md")
		if err := (&GitHubPublisher{APIBase: "http://example.invalid", Token: "t"}).Publish(context.Background(), req); err == nil {
			t.Fatal("expected notes error")
		}
	})
	t.Run("release status error", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(422)
			_, _ = w.Write([]byte(`{"message":"bad"}`))
		}))
		defer server.Close()
		err := (&GitHubPublisher{Client: server.Client(), APIBase: server.URL, Token: "t"}).Publish(context.Background(), base)
		if err == nil || !strings.Contains(err.Error(), "422") {
			t.Fatalf("error = %v", err)
		}
	})
	t.Run("invalid json", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(201); _, _ = w.Write([]byte("not-json")) }))
		defer server.Close()
		if err := (&GitHubPublisher{Client: server.Client(), APIBase: server.URL, Token: "t"}).Publish(context.Background(), base); err == nil {
			t.Fatal("expected decode error")
		}
	})
	t.Run("empty upload url", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(201)
			_ = json.NewEncoder(w).Encode(map[string]any{"id": 1})
		}))
		defer server.Close()
		if err := (&GitHubPublisher{Client: server.Client(), APIBase: server.URL, Token: "t"}).Publish(context.Background(), base); err == nil {
			t.Fatal("expected upload url error")
		}
	})
	t.Run("upload status and transport errors", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/repos/owner/repo/releases" {
				w.WriteHeader(201)
				_ = json.NewEncoder(w).Encode(map[string]any{"id": 1, "upload_url": "http://" + r.Host + "/uploads{?name,label}"})
				return
			}
			w.WriteHeader(500)
			_, _ = w.Write([]byte("upload failed"))
		}))
		defer server.Close()
		err := (&GitHubPublisher{Client: server.Client(), APIBase: server.URL, Token: "t"}).Publish(context.Background(), base)
		if err == nil || !strings.Contains(err.Error(), "500") {
			t.Fatalf("status error = %v", err)
		}
		err = (&GitHubPublisher{Client: &http.Client{Transport: failingTransport{}}, APIBase: "http://example.invalid", Token: "t"}).Publish(context.Background(), base)
		if err == nil || !strings.Contains(err.Error(), "transport failed") {
			t.Fatalf("transport error = %v", err)
		}
	})
	t.Run("upload asset edge cases", func(t *testing.T) {
		p := &GitHubPublisher{Token: "t"}
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Query().Get("name") != "asset.bin" || r.URL.Query().Get("foo") != "bar" {
				t.Errorf("query = %q", r.URL.RawQuery)
			}
			w.WriteHeader(201)
		}))
		defer server.Close()
		hostP := &GitHubPublisher{Token: "t", APIBase: server.URL}
		if err := hostP.uploadAsset(context.Background(), server.Client(), server.URL+"/uploads?foo=bar{?name,label}", filepath.Join(dir, "missing")); err == nil {
			t.Error("expected open error")
		}
		if err := hostP.uploadAsset(context.Background(), server.Client(), server.URL+"/uploads", dir); err == nil {
			t.Error("expected non-regular error")
		}
		if err := hostP.uploadAsset(context.Background(), server.Client(), "://bad", asset); err == nil {
			t.Error("expected request error")
		}
		if err := hostP.uploadAsset(context.Background(), server.Client(), "https://evil.example/upload", asset); err == nil || !strings.Contains(err.Error(), "does not match") {
			t.Errorf("host mismatch error = %v", err)
		}
		if err := hostP.uploadAsset(context.Background(), server.Client(), server.URL+"/uploads?foo=bar{?name,label}", asset); err != nil {
			t.Errorf("uploadAsset query: %v", err)
		}
		// Default API host only accepts uploads.github.com over https.
		def := &GitHubPublisher{Token: "t", APIBase: "https://api.github.com"}
		if err := def.uploadAsset(context.Background(), server.Client(), "https://evil.example/upload", asset); err == nil || !strings.Contains(err.Error(), "unexpected upload host") {
			t.Errorf("default host error = %v", err)
		}
		if err := def.uploadAsset(context.Background(), server.Client(), "http://uploads.github.com/upload", asset); err == nil || !strings.Contains(err.Error(), "https") {
			t.Errorf("plain http upload error = %v", err)
		}
		if err := (&GitHubPublisher{Token: "t", APIBase: "http://api.github.com"}).Publish(context.Background(), GitHubRequest{Repository: "owner/repo", Tag: "v1.0.0", NotesFile: notesFile(t)}); err == nil || !strings.Contains(err.Error(), "must use https") {
			t.Errorf("http api base error = %v", err)
		}
		if err := p.Publish(context.Background(), GitHubRequest{Repository: "owner/../repo", Tag: "v1.0.0", NotesFile: notesFile(t)}); err == nil || !strings.Contains(err.Error(), "invalid repository slug") {
			t.Errorf("slug error = %v", err)
		}
	})
}

func TestGitHubPublisherPrereleaseFlag(t *testing.T) {
	dir := t.TempDir()
	notes := filepath.Join(dir, "notes.md")
	if err := os.WriteFile(notes, []byte("notes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		tag  string
		want bool
	}{
		{"v0.5.0", false},
		{"demo-skill/v1.2.3", false},
		{"v1.2.3+build-1", false},
		{"v0.5.0-rc.1", true},
		{"clean-code/v1.3.3-rc.1", true},
		{"demo-skill/v1.2.3-rc.1+build.5", true},
	} {
		t.Run(tc.tag, func(t *testing.T) {
			var body map[string]any
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodPost && r.URL.Path == "/repos/owner/repo/releases" {
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
						t.Errorf("decode body: %v", err)
					}
					w.WriteHeader(http.StatusCreated)
					_ = json.NewEncoder(w).Encode(map[string]any{"id": 1})
					return
				}
				t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				w.WriteHeader(http.StatusNotFound)
			}))
			defer server.Close()
			p := &GitHubPublisher{Client: server.Client(), APIBase: server.URL, Token: "token"}
			if err := p.Publish(context.Background(), GitHubRequest{Repository: "owner/repo", Tag: tc.tag, Title: tc.tag, NotesFile: notes}); err != nil {
				t.Fatalf("Publish: %v", err)
			}
			got, ok := body["prerelease"].(bool)
			if !ok || got != tc.want {
				t.Fatalf("prerelease = %#v, want %v (body=%#v)", body["prerelease"], tc.want, body)
			}
		})
	}
	if !isPrereleaseTag("v1.0.0-rc.1") || isPrereleaseTag("v1.0.0") || isPrereleaseTag("v1.0.0+meta") {
		t.Error("isPrereleaseTag mismatch")
	}
}
