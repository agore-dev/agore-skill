package release

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

type failingTransport struct{}

func (failingTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("transport failed")
}

func noGhLookPath(string) (string, error) { return "", errors.New("no gh") }

func writeNotes(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "notes.md")
	if err := os.WriteFile(path, []byte("notes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestPublishLookPathFallback(t *testing.T) {
	dir := t.TempDir()
	// exec.LookPath on Windows only resolves executable extensions, so the stub
	// must be gh.exe there.
	ghName := "gh"
	if runtime.GOOS == "windows" {
		ghName = "gh.exe"
	}
	gh := filepath.Join(dir, ghName)
	if err := os.WriteFile(gh, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)

	called := false
	publisher := &GitHubPublisher{
		RunGh: func(context.Context, []string, io.Writer, io.Writer) error {
			called = true
			return nil
		},
	}
	if err := publisher.Publish(context.Background(), GitHubRequest{
		Repository: "owner/repo",
		Tag:        "demo/v1.0.0",
		NotesFile:  writeNotes(t),
	}); err != nil {
		t.Fatalf("Publish: %v", err)
	}
	if !called {
		t.Fatal("injected RunGh was not called")
	}
}

func TestPublishRESTErrorsBeforeUpload(t *testing.T) {
	publisher := &GitHubPublisher{
		LookPath: noGhLookPath,
		Token:    "token",
		APIBase:  "://bad",
	}
	err := publisher.Publish(context.Background(), GitHubRequest{
		Repository: "owner/repo",
		Tag:        "demo/v1.0.0",
		NotesFile:  writeNotes(t),
	})
	if err == nil {
		t.Fatal("expected release request construction error")
	}

	publisher = &GitHubPublisher{
		LookPath: noGhLookPath,
		Token:    "token",
		APIBase:  "http://example.invalid",
		Client:   &http.Client{Transport: failingTransport{}},
	}
	err = publisher.Publish(context.Background(), GitHubRequest{
		Repository: "owner/repo",
		Tag:        "demo/v1.0.0",
		NotesFile:  writeNotes(t),
	})
	if err == nil || !strings.Contains(err.Error(), "transport failed") {
		t.Fatalf("error = %v", err)
	}
}

func TestPublishRESTUsesDefaultClient(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/repos/owner/repo/releases" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":1,"upload_url":""}`))
	}))
	defer server.Close()

	publisher := &GitHubPublisher{
		LookPath: noGhLookPath,
		Token:    "token",
		APIBase:  server.URL,
		// Client nil exercises http.DefaultClient.
	}
	if err := publisher.Publish(context.Background(), GitHubRequest{
		Repository: "owner/repo",
		Tag:        "demo/v1.0.0",
		Title:      "demo",
		NotesFile:  writeNotes(t),
	}); err != nil {
		t.Fatalf("Publish: %v", err)
	}
}

func TestUploadAssetQueryAndErrors(t *testing.T) {
	dir := t.TempDir()
	asset := filepath.Join(dir, "asset.bin")
	if err := os.WriteFile(asset, []byte("asset"), 0o644); err != nil {
		t.Fatal(err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/uploads" {
			t.Errorf("path = %q", r.URL.Path)
		}
		if r.URL.Query().Get("foo") != "bar" || r.URL.Query().Get("name") != "asset.bin" {
			t.Errorf("query = %q", r.URL.RawQuery)
		}
		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()

	publisher := &GitHubPublisher{Token: "token"}
	if err := publisher.uploadAsset(context.Background(), server.Client(), server.URL+"/uploads?foo=bar{?name,label}", asset); err != nil {
		t.Fatalf("uploadAsset: %v", err)
	}

	if err := publisher.uploadAsset(context.Background(), http.DefaultClient, "://bad", asset); err == nil {
		t.Fatal("expected request construction error")
	}
	if err := publisher.uploadAsset(context.Background(), http.DefaultClient, "http://example.invalid/upload", t.TempDir()); err == nil {
		t.Fatal("expected copy error for a directory")
	}
	if err := publisher.uploadAsset(context.Background(), &http.Client{Transport: failingTransport{}}, "http://example.invalid/upload", asset); err == nil {
		t.Fatal("expected transport error")
	}
}
