package release

import (
	"archive/zip"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeBundleZip(t *testing.T, entries map[string]string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "demo-skill_v1.2.0.zip")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for name, content := range entries {
		writer, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := writer.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestClawhubPublisherValidation(t *testing.T) {
	publisher := &ClawhubPublisher{}
	if err := publisher.Publish(context.Background(), ClawhubRequest{Version: "v1.0.0"}); err == nil {
		t.Fatal("expected zip path error")
	}
	if err := publisher.Publish(context.Background(), ClawhubRequest{ZipPath: "/tmp/a.zip"}); err == nil {
		t.Fatal("expected version error")
	}

	publisher = &ClawhubPublisher{Token: "t"}
	err := publisher.Publish(context.Background(), ClawhubRequest{
		ZipPath: filepath.Join(t.TempDir(), "missing.zip"),
		Version: "v1.0.0",
	})
	if err == nil || !strings.Contains(err.Error(), "extract") {
		t.Fatalf("error = %v", err)
	}
}

func TestClawhubPublisherMissingToken(t *testing.T) {
	zipPath := writeBundleZip(t, map[string]string{"demo-skill/SKILL.md": "x"})
	publisher := &ClawhubPublisher{}
	err := publisher.Publish(context.Background(), ClawhubRequest{ZipPath: zipPath, Version: "v1.0.0"})
	if err == nil || !strings.Contains(err.Error(), "CLAWHUB_TOKEN") {
		t.Fatalf("error = %v", err)
	}
}

func TestClawhubPublisherMissingChangelog(t *testing.T) {
	zipPath := writeBundleZip(t, map[string]string{"demo-skill/SKILL.md": "x"})
	publisher := &ClawhubPublisher{Token: "t"}
	req := ClawhubRequest{
		ZipPath:       zipPath,
		Version:       "v1.0.0",
		ChangelogPath: filepath.Join(t.TempDir(), "absent.md"),
	}
	err := publisher.Publish(context.Background(), req)
	if err == nil || !strings.Contains(err.Error(), "read changelog") {
		t.Fatalf("error = %v", err)
	}
}

func TestClawhubPublisherRejectsMalformedZip(t *testing.T) {
	empty := writeBundleZip(t, map[string]string{})
	publisher := &ClawhubPublisher{Token: "t"}
	err := publisher.Publish(context.Background(), ClawhubRequest{ZipPath: empty, Version: "v1.0.0"})
	if err == nil || !strings.Contains(err.Error(), "empty") {
		t.Fatalf("error = %v", err)
	}

	multi := writeBundleZip(t, map[string]string{
		"one/SKILL.md": "x",
		"two/SKILL.md": "x",
	})
	err = publisher.Publish(context.Background(), ClawhubRequest{ZipPath: multi, Version: "v1.0.0"})
	if err == nil || !strings.Contains(err.Error(), "multiple top-level") {
		t.Fatalf("error = %v", err)
	}
}

func TestExtractZipEntryRejectsTraversal(t *testing.T) {
	zipPath := writeBundleZip(t, map[string]string{"../evil.txt": "x"})
	publisher := &ClawhubPublisher{Token: "t"}
	err := publisher.Publish(context.Background(), ClawhubRequest{ZipPath: zipPath, Version: "v1.0.0"})
	if err == nil || !strings.Contains(err.Error(), "escapes") {
		t.Fatalf("error = %v", err)
	}
}
