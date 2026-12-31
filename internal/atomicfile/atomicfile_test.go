package atomicfile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "file.txt")
	if err := WriteFile(path, []byte("hello"), 0o755); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "hello" {
		t.Fatalf("data = %q err=%v", data, err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o755 {
		t.Fatalf("mode = %v err=%v", info.Mode().Perm(), err)
	}
	if err := WriteFile(path, []byte("replaced"), 0o644); err != nil {
		t.Fatal(err)
	}
	data, _ = os.ReadFile(path)
	if string(data) != "replaced" {
		t.Fatalf("replaced = %q", data)
	}
	entries, _ := os.ReadDir(filepath.Dir(path))
	if len(entries) != 1 || entries[0].Name() != "file.txt" {
		t.Fatalf("temporary files leaked: %#v", entries)
	}
	blocker := filepath.Join(dir, "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := WriteFile(filepath.Join(blocker, "x.txt"), []byte("x"), 0o644); err == nil {
		t.Fatal("expected directory creation error")
	}
	// Renaming onto an existing directory fails and cleans up the temp file.
	if err := WriteFile(dir, []byte("x"), 0o644); err == nil {
		t.Fatal("expected rename onto directory error")
	}
	entries, _ = os.ReadDir(dir)
	if len(entries) != 2 {
		t.Fatalf("temp leaked after error: %#v", entries)
	}
}
