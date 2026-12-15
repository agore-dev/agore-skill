package release

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type writeFailer struct{}

func (writeFailer) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func TestBuildBundleDefaultsRootAndReportsMultipleErrors(t *testing.T) {
	root, skillDir := writeFixtureSkill(t)
	bundle, err := BuildBundle(BuildOptions{
		SkillDir:   skillDir,
		SkillName:  "demo-skill",
		RelPath:    "skills/demo-skill",
		Version:    "v4.0.0",
		Exclude:    []string{"evals/**", "tests/**", "**/*_test.*"},
		LintConfig: testLintConfig(),
	})
	if err != nil {
		t.Fatalf("BuildBundle: %v", err)
	}
	if bundle.DistDir != filepath.Join(root, "skills", "dist") {
		t.Errorf("DistDir = %q", bundle.DistDir)
	}

	badRoot := t.TempDir()
	badDir := filepath.Join(badRoot, "skills", "bad-skill")
	if err := os.MkdirAll(badDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(badDir, "SKILL.md"), []byte("---\nname: Bad_Name\ndescription: \"\"\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = BuildBundle(BuildOptions{
		Root:       badRoot,
		SkillDir:   badDir,
		SkillName:  "bad-skill",
		RelPath:    "skills/bad-skill",
		Version:    "v1.0.0",
		LintConfig: testLintConfig(),
	})
	if err == nil || !strings.Contains(err.Error(), "; ") {
		t.Fatalf("expected multiple joined lint errors, got %v", err)
	}
}

func TestBuildBundleArchiveFailures(t *testing.T) {
	cases := []struct {
		name  string
		setup func(distDir, base string) error
	}{
		{
			name: "zip target is a directory",
			setup: func(distDir, base string) error {
				return os.MkdirAll(filepath.Join(distDir, base+".zip"), 0o755)
			},
		},
		{
			name: "tar target is a directory",
			setup: func(distDir, base string) error {
				return os.MkdirAll(filepath.Join(distDir, base+".tar.gz"), 0o755)
			},
		},
		{
			name: "checksums target is a directory",
			setup: func(distDir, base string) error {
				return os.MkdirAll(filepath.Join(distDir, base+"_checksums.txt"), 0o755)
			},
		},
		{
			name: "changelog target is a directory",
			setup: func(distDir, base string) error {
				return os.MkdirAll(filepath.Join(distDir, base+"_CHANGELOG.md"), 0o755)
			},
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			root, skillDir := writeFixtureSkill(t)
			version := "v9.0.0"
			distDir := filepath.Join(root, "dist")
			if err := os.MkdirAll(distDir, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := tc.setup(distDir, "demo-skill_"+version); err != nil {
				t.Fatal(err)
			}
			_, err := BuildBundle(BuildOptions{
				Root:       root,
				SkillDir:   skillDir,
				SkillName:  "demo-skill",
				RelPath:    "skills/demo-skill",
				Version:    version,
				DistDir:    distDir,
				Exclude:    []string{"evals/**", "tests/**", "**/*_test.*"},
				LintConfig: testLintConfig(),
			})
			if err == nil {
				t.Fatal("expected archive write error")
			}
		})
	}
}

func TestBuildBundleSkipsSymlinks(t *testing.T) {
	root, skillDir := writeFixtureSkill(t)
	link := filepath.Join(skillDir, "notes-link.md")
	if err := os.Symlink(filepath.Join(skillDir, "notes.txt"), link); err != nil {
		t.Skipf("symlinks unsupported: %v", err)
	}
	bundle, err := BuildBundle(BuildOptions{
		Root:       root,
		SkillDir:   skillDir,
		SkillName:  "demo-skill",
		RelPath:    "skills/demo-skill",
		Version:    "v5.0.0",
		DistDir:    filepath.Join(root, "dist"),
		Exclude:    []string{"evals/**", "tests/**", "**/*_test.*"},
		LintConfig: testLintConfig(),
	})
	if err != nil {
		t.Fatalf("BuildBundle: %v", err)
	}
	for _, name := range zipNames(t, bundle.ZipPath) {
		if strings.Contains(name, "notes-link") {
			t.Errorf("symlink was archived: %s", name)
		}
	}
}

func TestMatchExcludeGlobBranches(t *testing.T) {
	if !MatchExclude("assets/a.png", []string{"assets/[!b].png"}) {
		t.Error("negated character class did not match")
	}
	if MatchExclude("assets/b.png", []string{"assets/[!b].png"}) {
		t.Error("negated character class matched the excluded letter")
	}
	if !MatchExclude("file*.md", []string{`file\*.md`}) {
		t.Error("escaped wildcard did not match literally")
	}
	if MatchExclude("x", []string{"[z-a]"}) {
		t.Error("invalid regexp pattern should not match")
	}
	if !MatchExclude("docs/a.md", []string{"./docs/?.md"}) {
		t.Error("leading ./ and ? did not match")
	}
}

func TestCopyFileWriteError(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file.txt")
	if err := os.WriteFile(file, []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := copyFile(writeFailer{}, file); err == nil {
		t.Fatal("expected copy error")
	}
}

func TestChecksumAndHashErrors(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(dir, "archive.zip")
	if err := os.WriteFile(archive, []byte("archive"), 0o644); err != nil {
		t.Fatal(err)
	}
	targetDir := filepath.Join(dir, "target")
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := writeChecksums(targetDir, archive); err == nil {
		t.Fatal("expected checksums write error")
	}
	if _, err := fileSHA256(dir); err == nil {
		t.Fatal("expected hash read error for a directory")
	}
}

func TestWriteTarGzHeaderError(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file.txt")
	if err := os.WriteFile(file, []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := writeTarGz(filepath.Join(dir, "out.tar.gz"), "demo", []bundleEntry{
		{RelPath: "bad\x00name", AbsPath: file, Mode: 0o644},
	})
	if err == nil {
		t.Fatal("expected tar header error")
	}
}

func TestWriteChangelogWithCommits(t *testing.T) {
	root := t.TempDir()
	runGit(t, root, "init", "-b", "main")
	skillDir := filepath.Join(root, "skills", "demo")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatal(err)
	}
	guide := filepath.Join(skillDir, "guide.md")
	if err := os.WriteFile(guide, []byte("first\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, root, "add", ".")
	runGit(t, root, "commit", "-m", "first commit")
	runGit(t, root, "tag", "demo/v1.0.0")
	if err := os.WriteFile(guide, []byte("second\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, root, "add", ".")
	runGit(t, root, "commit", "-m", "second commit")
	runGit(t, root, "tag", "demo/v1.1.0")

	target := filepath.Join(t.TempDir(), "CHANGELOG.md")
	if err := writeChangelog(target, BuildOptions{
		Root:       root,
		SkillName:  "demo",
		RelPath:    "skills/demo",
		Version:    "v1.1.0",
		Tag:        "demo/v1.1.0",
		Repository: "owner/repo",
	}); err != nil {
		t.Fatalf("writeChangelog: %v", err)
	}
	content, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	text := string(content)
	if !strings.Contains(text, "- ") || !strings.Contains(text, "second commit") {
		t.Errorf("changelog missing commit list:\n%s", text)
	}
	if strings.Contains(text, "first commit") {
		t.Errorf("changelog included commits before the previous tag:\n%s", text)
	}
}
