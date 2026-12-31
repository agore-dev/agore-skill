// Package release provides the CLI implementation.
package release

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"github.com/agore-dev/agore-skill/internal/atomicfile"
	"github.com/agore-dev/agore-skill/internal/config"
	"github.com/agore-dev/agore-skill/internal/filefilter"
	"github.com/agore-dev/agore-skill/internal/git"
	"github.com/agore-dev/agore-skill/internal/inspect"
	"github.com/agore-dev/agore-skill/internal/lint"
	"github.com/agore-dev/agore-skill/internal/skill"
	"github.com/agore-dev/agore-skill/internal/ui"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

var archiveTime = time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)

// BundleGit is the injectable git surface used by bundling.
type BundleGit interface {
	PreviousTag(root, skill, relPath, current string) string
	ChangelogCommits(root, skillRelPath, previousTag, currentTag string) ([]string, error)
	TagMatchesHEAD(root, tag string) (bool, error)
}

type defaultBundleGit struct{}

func (defaultBundleGit) PreviousTag(root, skill, relPath, current string) string {
	return git.PreviousTag(root, skill, relPath, current)
}
func (defaultBundleGit) ChangelogCommits(root, skillRelPath, previousTag, currentTag string) ([]string, error) {
	return git.ChangelogCommits(root, skillRelPath, previousTag, currentTag)
}
func (defaultBundleGit) TagMatchesHEAD(root, tag string) (bool, error) {
	tagCommit, err := git.TagCommit(root, tag)
	if err != nil {
		return false, err
	}
	head, err := git.HeadCommit(root)
	if err != nil {
		return false, err
	}
	return tagCommit == head, nil
}

// FileRef identifies a bundled file for downstream publishers.
type FileRef struct {
	RelPath string
	AbsPath string
	Mode    fs.FileMode
	Size    int64
}

// BuildOptions is part of the public package API.
type BuildOptions struct {
	Root, SkillDir, SkillName, RelPath, Version, Tag string
	Snapshot, Clean                                  bool
	DistDir, Repository, Project                     string
	Exclude                                          []string
	LintConfig                                       config.LintConfig
	Git                                              BundleGit
}

// Bundle is part of the public package API.
type Bundle struct {
	SkillName, Version, DistDir                    string
	ZipPath, TarPath, ChecksumsPath, ChangelogPath string
	Files                                          []FileRef
}

// BuildBundle is part of the public package API.
func BuildBundle(opts BuildOptions) (*Bundle, error) {
	if opts.SkillDir == "" {
		return nil, fmt.Errorf("bundle: skill directory is required")
	}
	if opts.SkillName == "" {
		opts.SkillName = filepath.Base(opts.SkillDir)
	}
	if err := skill.ValidateName(opts.SkillName); err != nil {
		return nil, fmt.Errorf("bundle: invalid skill name %q: %w", opts.SkillName, err)
	}
	if opts.Version == "" {
		return nil, fmt.Errorf("bundle: version is required")
	}
	if !IsSemver(opts.Version) {
		return nil, fmt.Errorf("bundle: invalid version %q", opts.Version)
	}
	if opts.Root == "" {
		opts.Root = filepath.Dir(opts.SkillDir)
	}
	if opts.DistDir == "" {
		opts.DistDir = filepath.Join(opts.Root, "dist")
	}
	if info, err := os.Stat(opts.SkillDir); err != nil || !info.IsDir() {
		if err != nil {
			return nil, fmt.Errorf("bundle: skill directory %s: %w", opts.SkillDir, err)
		}
		return nil, fmt.Errorf("bundle: skill directory %s is not a directory", opts.SkillDir)
	}
	gitOps := opts.Git
	if gitOps == nil {
		gitOps = defaultBundleGit{}
	}
	if !opts.Snapshot && strings.TrimSpace(opts.Tag) != "" {
		if err := validateGitTag(opts.Tag); err != nil {
			return nil, fmt.Errorf("bundle: %w", err)
		}
		matches, err := gitOps.TagMatchesHEAD(opts.Root, opts.Tag)
		if err != nil {
			return nil, fmt.Errorf("verify tag %s: %w", opts.Tag, err)
		}
		if !matches {
			return nil, fmt.Errorf("bundle: tag %s does not point at HEAD; check out the tag or pass --snapshot", opts.Tag)
		}
	}
	entries, err := collectBundleFilesFrom(opts.Root, opts.SkillDir, opts.DistDir, opts.Exclude)
	if err != nil {
		return nil, err
	}
	if err := lintGate(opts, entries); err != nil {
		return nil, err
	}
	if opts.Clean {
		if err := os.RemoveAll(opts.DistDir); err != nil {
			return nil, err
		}
	}
	if err := os.MkdirAll(opts.DistDir, 0o755); err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("bundle: no files to archive for %s", opts.SkillName)
	}
	base := opts.SkillName + "_" + opts.Version
	b := &Bundle{SkillName: opts.SkillName, Version: opts.Version, DistDir: opts.DistDir,
		ZipPath: filepath.Join(opts.DistDir, base+".zip"), TarPath: filepath.Join(opts.DistDir, base+".tar.gz"),
		ChecksumsPath: filepath.Join(opts.DistDir, base+"_checksums.txt"), ChangelogPath: filepath.Join(opts.DistDir, base+"_CHANGELOG.md")}
	for _, entry := range entries {
		b.Files = append(b.Files, FileRef(entry))
	}
	zipSum, tarSum, err := writeArchives(b.ZipPath, b.TarPath, opts.SkillName, entries)
	if err != nil {
		return nil, err
	}
	changelog, err := renderChangelog(opts, gitOps)
	if err != nil {
		return nil, err
	}
	if err := atomicfile.WriteFile(b.ChangelogPath, changelog, 0o644); err != nil {
		return nil, err
	}
	changelogSum := sha256.Sum256(changelog)
	if err := writeChecksums(b.ChecksumsPath, []checksumEntry{
		{name: filepath.Base(b.ZipPath), sum: zipSum},
		{name: filepath.Base(b.TarPath), sum: tarSum},
		{name: filepath.Base(b.ChangelogPath), sum: hex.EncodeToString(changelogSum[:])},
	}); err != nil {
		return nil, err
	}
	return b, nil
}

func lintGate(opts BuildOptions, entries []bundleEntry) error {
	s, err := skill.Load(opts.SkillDir)
	if err != nil {
		return fmt.Errorf("lint gate: %w", err)
	}
	s.Root = opts.Root
	if opts.RelPath != "" {
		s.RelPath = opts.RelPath
	}
	fileEntries := make([]inspect.FileEntry, 0, len(entries))
	for _, entry := range entries {
		fileEntries = append(fileEntries, inspect.FileEntry{RelPath: entry.RelPath, AbsPath: entry.AbsPath, Mode: entry.Mode, Size: entry.Size})
	}
	report, err := inspect.AnalyzeWithOptions(s, inspect.Options{Root: opts.Root, Exclude: opts.Exclude, SkipVersion: true, Files: fileEntries})
	if err != nil {
		return fmt.Errorf("lint gate: %w", err)
	}
	name := strings.TrimSpace(s.Frontmatter.Name)
	if name == "" {
		name = opts.SkillName
	}
	resolved := opts.LintConfig.ForSkill(name, s.RelPath)
	var bad []string
	for _, d := range lint.Lint(s, report, opts.LintConfig) {
		if d.Severity == lint.SeverityError || (resolved.Strict && d.Severity == lint.SeverityWarning) {
			bad = append(bad, strings.TrimSpace(d.RuleID+" "+d.File+": "+d.Message))
		}
	}
	if len(bad) > 0 {
		return fmt.Errorf("lint gate failed for %s (%d violation(s)): %s", opts.SkillName, len(bad), strings.Join(bad, "; "))
	}
	return nil
}

type bundleEntry struct {
	RelPath, AbsPath string
	Mode             fs.FileMode
	Size             int64
}

func collectBundleFilesFrom(root, skillDir, distDir string, exclude []string) ([]bundleEntry, error) {
	var files []bundleEntry
	absDist, _ := filepath.Abs(distDir)
	filter := filefilter.New(root, skillDir, exclude)
	err := filepath.WalkDir(skillDir, func(p string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(skillDir, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if entry.IsDir() {
			abs, absErr := filepath.Abs(p)
			if absErr == nil && abs == absDist {
				return filepath.SkipDir
			}
			if p != skillDir {
				filter.LoadNestedIgnore(rel)
				if filter.Skip(rel, true) {
					return filepath.SkipDir
				}
			}
			return nil
		}
		if filter.Skip(rel, false) {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if info.Mode().IsRegular() {
			files = append(files, bundleEntry{RelPath: rel, AbsPath: p, Mode: info.Mode().Perm(), Size: info.Size()})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(files, func(i, j int) bool { return files[i].RelPath < files[j].RelPath })
	return files, nil
}

// MatchExclude is part of the public package API.
func MatchExclude(rel string, patterns []string) bool { return filefilter.MatchAny(rel, patterns) }

func writeArchives(zipPath, tarPath, top string, files []bundleEntry) (zipSum, tarSum string, err error) {
	ztmp, err := os.CreateTemp(filepath.Dir(zipPath), ".agore-zip-*")
	if err != nil {
		return "", "", err
	}
	ttmp, err := os.CreateTemp(filepath.Dir(tarPath), ".agore-tar-*")
	if err != nil {
		_ = ztmp.Close()
		_ = os.Remove(ztmp.Name())
		return "", "", err
	}
	zipTmpName, tarTmpName := ztmp.Name(), ttmp.Name()
	cleanup := func() {
		_ = ztmp.Close()
		_ = ttmp.Close()
		_ = os.Remove(zipTmpName)
		_ = os.Remove(tarTmpName)
	}
	zipHash := sha256.New()
	tarHash := sha256.New()
	zw := zip.NewWriter(io.MultiWriter(ztmp, zipHash))
	gz := gzip.NewWriter(io.MultiWriter(ttmp, tarHash))
	gz.Name = top
	tw := tar.NewWriter(gz)
	for _, f := range files {
		zh := &zip.FileHeader{Name: top + "/" + f.RelPath, Method: zip.Deflate, Modified: archiveTime}
		zh.SetMode(f.Mode)
		zwriter, createErr := zw.CreateHeader(zh)
		if createErr != nil {
			cleanup()
			return "", "", createErr
		}
		if headerErr := tw.WriteHeader(&tar.Header{Name: top + "/" + f.RelPath, Mode: int64(f.Mode.Perm()), Size: f.Size, ModTime: archiveTime, Typeflag: tar.TypeReg}); headerErr != nil {
			cleanup()
			return "", "", headerErr
		}
		src, openErr := os.Open(f.AbsPath)
		if openErr != nil {
			cleanup()
			return "", "", openErr
		}
		_, copyErr := io.Copy(io.MultiWriter(zwriter, tw), src)
		_ = src.Close()
		if copyErr != nil {
			cleanup()
			return "", "", copyErr
		}
	}
	if closeErr := tw.Close(); closeErr != nil {
		cleanup()
		return "", "", closeErr
	}
	if closeErr := gz.Close(); closeErr != nil {
		cleanup()
		return "", "", closeErr
	}
	if closeErr := zw.Close(); closeErr != nil {
		cleanup()
		return "", "", closeErr
	}
	if syncErr := ztmp.Sync(); syncErr != nil {
		cleanup()
		return "", "", syncErr
	}
	if closeErr := ztmp.Close(); closeErr != nil {
		_ = ttmp.Close()
		_ = os.Remove(zipTmpName)
		_ = os.Remove(tarTmpName)
		return "", "", closeErr
	}
	if syncErr := ttmp.Sync(); syncErr != nil {
		_ = os.Remove(tarTmpName)
		_ = os.Remove(zipTmpName)
		return "", "", syncErr
	}
	if closeErr := ttmp.Close(); closeErr != nil {
		_ = os.Remove(zipTmpName)
		_ = os.Remove(tarTmpName)
		return "", "", closeErr
	}
	if renameErr := os.Rename(zipTmpName, zipPath); renameErr != nil {
		_ = os.Remove(zipTmpName)
		_ = os.Remove(tarTmpName)
		return "", "", renameErr
	}
	if renameErr := os.Rename(tarTmpName, tarPath); renameErr != nil {
		_ = os.Remove(zipPath)
		_ = os.Remove(tarTmpName)
		return "", "", renameErr
	}
	return hex.EncodeToString(zipHash.Sum(nil)), hex.EncodeToString(tarHash.Sum(nil)), nil
}

type checksumEntry struct {
	name, sum string
}

func writeChecksums(target string, entries []checksumEntry) error {
	var b strings.Builder
	for _, entry := range entries {
		fmt.Fprintf(&b, "%s  %s\n", entry.sum, entry.name)
	}
	return atomicfile.WriteFile(target, []byte(b.String()), 0o644)
}

func writeChangelog(target string, opts BuildOptions) error {
	gitOps := opts.Git
	if gitOps == nil {
		gitOps = defaultBundleGit{}
	}
	content, err := renderChangelog(opts, gitOps)
	if err != nil {
		return err
	}
	return atomicfile.WriteFile(target, content, 0o644)
}

func renderChangelog(opts BuildOptions, gitOps BundleGit) ([]byte, error) {
	slug := RepoSlug(opts.Repository, opts.Project)
	if slug == "" {
		slug = "owner/repo"
	}
	installTag := opts.Tag
	if installTag == "" {
		installTag = opts.Version
	}
	for label, value := range map[string]string{"slug": slug, "repository": opts.Repository, "install tag": installTag, "skill name": opts.SkillName} {
		if strings.ContainsAny(value, "\n\r`") {
			return nil, fmt.Errorf("changelog: %s %q contains disallowed characters", label, value)
		}
	}
	logTag := opts.Tag
	if opts.Snapshot {
		logTag = ""
	}
	previous := gitOps.PreviousTag(opts.Root, opts.SkillName, opts.RelPath, logTag)
	commits, _ := gitOps.ChangelogCommits(opts.Root, opts.RelPath, previous, logTag)
	var b strings.Builder
	fmt.Fprintf(&b, "# %s %s\n\n## Install via skills.sh\n\n```bash\nnpx skills add %s@%s --skill %s\n```\n\n## Changes\n\n", opts.SkillName, opts.Version, slug, installTag, opts.SkillName)
	if len(commits) == 0 {
		b.WriteString("_No changes recorded for this skill._\n")
	}
	for _, commit := range commits {
		fmt.Fprintf(&b, "- %s\n", sanitizeCommit(commit))
	}
	return []byte(b.String()), nil
}

func sanitizeCommit(commit string) string {
	cleaned := ui.SanitizeText(commit)
	cleaned = strings.ReplaceAll(cleaned, "```", "'''")
	cleaned = strings.ReplaceAll(cleaned, "`", "'")
	cleaned = strings.ReplaceAll(cleaned, "&", "&amp;")
	cleaned = strings.ReplaceAll(cleaned, "<", "&lt;")
	cleaned = strings.ReplaceAll(cleaned, ">", "&gt;")
	return strings.TrimSpace(cleaned)
}
