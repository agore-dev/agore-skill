package inspect

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/agore-dev/agore-skill/internal/config"
	"github.com/agore-dev/agore-skill/internal/skill"
)

type fakeInspectGit struct {
	latest   string
	commits  []string
	commitEr error
}

func (f fakeInspectGit) LatestTag(string, string, bool) string { return f.latest }
func (f fakeInspectGit) ChangelogCommits(string, string, string, string) ([]string, error) {
	return f.commits, f.commitEr
}

func TestSkipVersionAndInjectedGit(t *testing.T) {
	dir, s := makeSkillDir(t)
	report, err := AnalyzeWithOptions(s, Options{Root: dir, Exclude: config.Default().Skill.Exclude, SkipVersion: true})
	if err != nil {
		t.Fatal(err)
	}
	if report.LatestVersion != "" || report.UnreleasedCommits != 0 {
		t.Fatalf("version populated despite SkipVersion: %#v", report)
	}
	report, err = AnalyzeWithOptions(s, Options{Root: dir, Exclude: config.Default().Skill.Exclude, Git: fakeInspectGit{latest: "demo-skill/v1.2.0", commits: []string{"a", "b"}}})
	if err != nil {
		t.Fatal(err)
	}
	if report.LatestVersion != "v1.2.0" || report.UnreleasedCommits != 2 {
		t.Fatalf("version = %q %d", report.LatestVersion, report.UnreleasedCommits)
	}
	report, err = AnalyzeWithOptions(s, Options{Root: dir, Exclude: config.Default().Skill.Exclude, Git: fakeInspectGit{latest: "demo-skill/v1.2.0", commitEr: errors.New("boom")}})
	if err != nil {
		t.Fatal(err)
	}
	if report.LatestVersion != "v1.2.0" || report.UnreleasedCommits != 0 {
		t.Fatalf("commit error fallback = %#v", report)
	}
}

func TestAnalyzeWithPrecollectedFiles(t *testing.T) {
	dir, s := makeSkillDir(t)
	entries := []FileEntry{
		{RelPath: "references/guide.md", AbsPath: filepath.Join(dir, "references/guide.md"), Mode: 0o644, Size: 11},
		{RelPath: "assets/bin.dat", AbsPath: filepath.Join(dir, "assets/bin.dat"), Mode: 0o644, Size: 5},
	}
	if err := os.WriteFile(filepath.Join(dir, "assets/bin.dat"), []byte("a\x00b\x00c"), 0o644); err != nil {
		t.Fatal(err)
	}
	report, err := AnalyzeWithOptions(s, Options{Root: dir, Exclude: config.Default().Skill.Exclude, SkipVersion: true, Files: entries})
	if err != nil {
		t.Fatal(err)
	}
	var binary FileStat
	foundGuide := false
	for _, f := range report.Files {
		if f.RelPath == "assets/bin.dat" {
			binary = f
		}
		if f.RelPath == "references/guide.md" && f.Exists {
			foundGuide = true
		}
	}
	if !foundGuide || !binary.Exists || !binary.Binary || binary.Tokens != 0 {
		t.Errorf("pre-collected files missing: %#v", report.Files)
	}
}

func TestReadSkillFileLimitsAndErrors(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "file.txt")
	if err := os.WriteFile(path, []byte("#!/bin/sh\necho hi\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var total int64
	data, binary, shebang, err := readSkillFile(path, &total)
	if err != nil || binary || !shebang || !strings.HasPrefix(string(data), "#!") {
		t.Fatalf("read = %q binary=%v shebang=%v err=%v", data, binary, shebang, err)
	}
	total = skill.MaxSkillTotalBytes
	if _, _, _, err := readSkillFile(path, &total); !errors.Is(err, ErrSkillTooLarge) {
		t.Fatalf("aggregate limit error = %v", err)
	}
	if _, _, _, err := readSkillFile(filepath.Join(dir, "missing"), &total); err == nil {
		t.Error("missing file accepted")
	}
	// Entry files larger than 2 MiB are rejected.
	skillDir := filepath.Join(t.TempDir(), "big-skill")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatal(err)
	}
	big := append([]byte("---\nname: big-skill\n---\n"), make([]byte, skill.MaxSkillFileBytes)...)
	if err := os.WriteFile(filepath.Join(skillDir, skill.FileName), big, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := skill.Load(skillDir); err == nil || !strings.Contains(err.Error(), "limit") {
		t.Fatalf("oversized entry error = %v", err)
	}
}

func TestWalkSkipsSymlinkAndLoadsNestedIgnore(t *testing.T) {
	dir := t.TempDir()
	skillDir := filepath.Join(dir, "demo-skill")
	if err := os.MkdirAll(filepath.Join(skillDir, "references", "nested"), 0o755); err != nil {
		t.Fatal(err)
	}
	content := "---\nname: demo-skill\ndescription: Use when testing nested ignore files in inspect.\n---\n\nRead [a](references/nested/a.md).\n"
	if err := os.WriteFile(filepath.Join(skillDir, skill.FileName), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "references", "nested", ".gitignore"), []byte("*.skip\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "references", "nested", "drop.skip"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "references", "nested", "a.md"), []byte("ok\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(skillDir, "references", "nested", "a.md"), filepath.Join(skillDir, "references", "link.md")); err == nil {
		t.Log("symlink created")
	}
	s, err := skill.Load(skillDir)
	if err != nil {
		t.Fatal(err)
	}
	report, err := AnalyzeWithOptions(s, Options{Root: dir, Exclude: config.Default().Skill.Exclude, SkipVersion: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range report.Files {
		if strings.Contains(f.RelPath, "drop.skip") || strings.Contains(f.RelPath, "link.md") {
			t.Errorf("unexpected file %q in report", f.RelPath)
		}
	}
}

func TestCollectReferencesFallbackRead(t *testing.T) {
	dir := t.TempDir()
	skillDir := filepath.Join(dir, "demo-skill")
	if err := os.MkdirAll(filepath.Join(skillDir, "references"), 0o755); err != nil {
		t.Fatal(err)
	}
	content := "---\nname: demo-skill\ndescription: Use when testing reference fallback reads.\n---\n\nRead [a](references/a.md).\n"
	if err := os.WriteFile(filepath.Join(skillDir, skill.FileName), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "references", "a.md"), []byte("Next [b](b.md).\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "references", "b.md"), []byte("leaf\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := skill.Load(skillDir)
	if err != nil {
		t.Fatal(err)
	}
	existing := map[string]struct{}{"references/a.md": {}, "references/b.md": {}}
	refs := collectReferences(s, existing, map[string][]byte{"references/a.md": []byte("Next [b](b.md).\n")})
	if _, ok := refs["references/b.md"]; !ok {
		t.Fatalf("refs = %#v", refs)
	}
}
