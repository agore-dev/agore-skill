package fix

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// Safety errors returned while resolving a write target.
var (
	// ErrOutsideSkill reports a path that leaves the skill directory.
	ErrOutsideSkill = errors.New("fix: path escapes the skill directory")
	// ErrSymlink reports a symlinked file or directory in the write path.
	ErrSymlink = errors.New("fix: refusing to write through a symbolic link")
	// ErrReadOnly reports a file without any write permission bit.
	ErrReadOnly = errors.New("fix: refusing to modify a read-only file")
	// ErrNotRegular reports a path that is not a regular file.
	ErrNotRegular = errors.New("fix: refusing to modify a non-regular file")
)

// Target is a validated file inside a skill directory.
type Target struct {
	// Path is the absolute file path.
	Path string
	// Rel is the cleaned slash path relative to the skill directory.
	Rel string
	// Mode is the file's permission bits plus setuid, setgid and sticky.
	Mode fs.FileMode
}

// ResolveTarget validates that rel names a regular, non-symlinked file inside
// skillDir. Every directory component is checked with Lstat, so a symlinked
// parent cannot redirect a write outside the skill.
func ResolveTarget(skillDir, rel string) (Target, error) {
	if err := validateRelativeFile(rel); err != nil {
		return Target{}, err
	}
	cleaned := path.Clean(strings.TrimPrefix(rel, "./"))
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return Target{}, fmt.Errorf("%w: %s", ErrOutsideSkill, rel)
	}
	info, err := os.Lstat(skillDir)
	if err != nil {
		return Target{}, fmt.Errorf("fix: inspect skill directory %s: %w", skillDir, err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return Target{}, fmt.Errorf("%w: skill directory %s", ErrSymlink, skillDir)
	}
	if !info.IsDir() {
		return Target{}, fmt.Errorf("%w: skill directory %s", ErrNotRegular, skillDir)
	}

	current := skillDir
	parts := strings.Split(cleaned, "/")
	for _, part := range parts[:len(parts)-1] {
		current = filepath.Join(current, filepath.FromSlash(part))
		component, err := os.Lstat(current)
		if err != nil {
			return Target{}, fmt.Errorf("fix: inspect %s: %w", current, err)
		}
		if component.Mode()&os.ModeSymlink != 0 {
			return Target{}, fmt.Errorf("%w: directory %s", ErrSymlink, current)
		}
		if !component.IsDir() {
			return Target{}, fmt.Errorf("%w: directory %s", ErrNotRegular, current)
		}
	}

	filePath := filepath.Join(skillDir, filepath.FromSlash(cleaned))
	fileInfo, err := os.Lstat(filePath)
	if err != nil {
		return Target{}, fmt.Errorf("fix: inspect %s: %w", filePath, err)
	}
	if fileInfo.Mode()&os.ModeSymlink != 0 {
		return Target{}, fmt.Errorf("%w: file %s", ErrSymlink, filePath)
	}
	if !fileInfo.Mode().IsRegular() {
		return Target{}, fmt.Errorf("%w: file %s", ErrNotRegular, filePath)
	}
	return Target{Path: filePath, Rel: cleaned, Mode: preservedMode(fileInfo.Mode())}, nil
}

// preservedMode keeps the permission bits plus the special bits os.Chmod can
// restore. Type bits are not meaningful for a regular file.
func preservedMode(mode fs.FileMode) fs.FileMode {
	return mode & (fs.ModePerm | fs.ModeSetuid | fs.ModeSetgid | fs.ModeSticky)
}

// RequireWritable rejects files that carry no write permission bit. A read-only
// file signals intent, so the fixer never replaces it behind the author's back.
func RequireWritable(target Target) error {
	if target.Mode&0o222 == 0 {
		return fmt.Errorf("%w: %s", ErrReadOnly, target.Rel)
	}
	return nil
}

// WriteFile replaces path atomically: a temporary file in the same directory is
// written, synced, chmodded to mode, closed and renamed over the target. The
// temporary file is removed on every failure.
func WriteFile(filePath string, data []byte, mode fs.FileMode) (err error) {
	dir := filepath.Dir(filePath)
	tmp, err := os.CreateTemp(dir, ".agore-fix-*")
	if err != nil {
		return fmt.Errorf("fix: create temporary file in %s: %w", dir, err)
	}
	tmpName := tmp.Name()
	defer func() {
		if err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmpName)
		}
	}()

	if _, err = tmp.Write(data); err != nil {
		return fmt.Errorf("fix: write %s: %w", tmpName, err)
	}
	if err = tmp.Sync(); err != nil {
		return fmt.Errorf("fix: sync %s: %w", tmpName, err)
	}
	if err = tmp.Chmod(preservedMode(mode)); err != nil {
		return fmt.Errorf("fix: chmod %s: %w", tmpName, err)
	}
	if err = tmp.Close(); err != nil {
		return fmt.Errorf("fix: close %s: %w", tmpName, err)
	}
	if err = os.Rename(tmpName, filePath); err != nil {
		return fmt.Errorf("fix: replace %s: %w", filePath, err)
	}
	syncDirectory(dir)
	return nil
}

// syncDirectory flushes a rename to disk where the platform supports it. The
// best-effort call never turns a successful rename into a failure.
func syncDirectory(dir string) {
	handle, err := os.Open(dir)
	if err != nil {
		return
	}
	_ = handle.Sync()
	_ = handle.Close()
}

// ChmodFile applies permission bits, including setuid, setgid and sticky, to an
// existing file.
func ChmodFile(filePath string, mode fs.FileMode) error {
	if err := os.Chmod(filePath, preservedMode(mode)); err != nil {
		return fmt.Errorf("fix: chmod %s: %w", filePath, err)
	}
	return nil
}
