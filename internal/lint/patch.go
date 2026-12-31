package lint

import (
	"fmt"
	"github.com/agore-dev/agore-skill/internal/atomicfile"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// WritePatchAtomic applies a prepared file patch inside skillDir using an
// atomic same-directory rewrite. Mode-only patches rewrite the file content
// through a temporary file so hard links cannot leak permissions to external
// inodes.
func WritePatchAtomic(skillDir, rel string, patch FilePatch, oldMode fs.FileMode) error {
	abs, _, err := SafeSkillPath(skillDir, rel)
	if err != nil {
		return err
	}
	if patch.Content == nil {
		if patch.AddMode == 0 {
			return nil
		}
		data, err := os.ReadFile(abs)
		if err != nil {
			return err
		}
		return atomicfile.WriteFile(abs, data, oldMode|patch.AddMode)
	}
	return atomicfile.WriteFile(abs, patch.Content, oldMode|patch.AddMode)
}

// RenderPatchDiff renders a compact unified diff for a planned patch.
func RenderPatchDiff(skillRelPath, rel string, old []byte, oldMode fs.FileMode, patch FilePatch) string {
	name := filepath.ToSlash(rel)
	if skillRelPath != "" && skillRelPath != "." {
		name = filepath.ToSlash(filepath.Join(skillRelPath, rel))
	}
	textChanged := patch.Content != nil && string(old) != string(patch.Content)
	newMode := oldMode | patch.AddMode
	modeChanged := newMode.Perm() != oldMode.Perm()
	if !textChanged && !modeChanged {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "diff --git a/%s b/%s\n", name, name)
	if modeChanged {
		fmt.Fprintf(&b, "old mode 100%03o\nnew mode 100%03o\n", oldMode.Perm(), newMode.Perm())
	}
	if !textChanged {
		return b.String()
	}
	oldLines, newLines := splitTrim(string(old)), splitTrim(string(patch.Content))
	first := 0
	for first < len(oldLines) && first < len(newLines) && oldLines[first] == newLines[first] {
		first++
	}
	lastOld, lastNew := len(oldLines)-1, len(newLines)-1
	for lastOld >= first && lastNew >= first && oldLines[lastOld] == newLines[lastNew] {
		lastOld--
		lastNew--
	}
	start := max(0, first-3)
	oldEnd, newEnd := min(lastOld+4, len(oldLines)), min(lastNew+4, len(newLines))
	fmt.Fprintf(&b, "--- a/%s\n+++ b/%s\n@@ -%d,%d +%d,%d @@\n", name, name, start+1, oldEnd-start, start+1, newEnd-start)
	writeDiffLines(&b, " ", oldLines[start:first])
	writeDiffLines(&b, "-", oldLines[first:lastOld+1])
	writeDiffLines(&b, "+", newLines[first:lastNew+1])
	writeDiffLines(&b, " ", oldLines[lastOld+1:oldEnd])
	return b.String()
}

func writeDiffLines(b *strings.Builder, prefix string, lines []string) {
	for _, line := range lines {
		fmt.Fprintf(b, "%s%s\n", prefix, line)
	}
}

func splitTrim(text string) []string {
	if text == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(text, "\n"), "\n")
}
