// Package release provides the CLI implementation.
package release

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"github.com/agore-dev/agore-skill/internal/config"
	"github.com/agore-dev/agore-skill/internal/filefilter"
	"github.com/agore-dev/agore-skill/internal/git"
	"github.com/agore-dev/agore-skill/internal/inspect"
	"github.com/agore-dev/agore-skill/internal/lint"
	"github.com/agore-dev/agore-skill/internal/skill"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

var archiveTime = time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)

// BuildOptions is part of the public package API.
type BuildOptions struct {
	Root, SkillDir, SkillName, RelPath, Version, Tag string
	Snapshot, Clean                                  bool
	DistDir, Repository, Project                     string
	Exclude                                          []string
	LintConfig                                       config.LintConfig
}

// Bundle is part of the public package API.
type Bundle struct {
	SkillName, Version, DistDir                    string
	ZipPath, TarPath, ChecksumsPath, ChangelogPath string
}

// BuildBundle is part of the public package API.
func BuildBundle(opts BuildOptions) (*Bundle, error) {
	if opts.SkillDir == "" {
		return nil, fmt.Errorf("bundle: skill directory is required")
	}
	if opts.SkillName == "" {
		opts.SkillName = filepath.Base(opts.SkillDir)
	}
	if strings.ContainsAny(opts.SkillName, `/\`) {
		return nil, fmt.Errorf("bundle: invalid skill name %q", opts.SkillName)
	}
	if opts.Version == "" {
		return nil, fmt.Errorf("bundle: version is required")
	}
	if opts.Root == "" {
		opts.Root = filepath.Dir(opts.SkillDir)
	}
	if opts.DistDir == "" {
		opts.DistDir = filepath.Join(opts.Root, "dist")
	}
	if err := lintGate(opts); err != nil {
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
	files, err := collectBundleFilesFrom(opts.Root, opts.SkillDir, opts.DistDir, opts.Exclude)
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("bundle: no files to archive for %s", opts.SkillName)
	}
	base := opts.SkillName + "_" + opts.Version
	b := &Bundle{SkillName: opts.SkillName, Version: opts.Version, DistDir: opts.DistDir,
		ZipPath: filepath.Join(opts.DistDir, base+".zip"), TarPath: filepath.Join(opts.DistDir, base+".tar.gz"),
		ChecksumsPath: filepath.Join(opts.DistDir, base+"_checksums.txt"), ChangelogPath: filepath.Join(opts.DistDir, base+"_CHANGELOG.md")}
	if err := writeArchives(b.ZipPath, b.TarPath, opts.SkillName, files); err != nil {
		return nil, err
	}
	if err := writeChecksums(b.ChecksumsPath, b.ZipPath, b.TarPath); err != nil {
		return nil, err
	}
	return b, writeChangelog(b.ChangelogPath, opts)
}
func lintGate(opts BuildOptions) error {
	s, err := skill.Load(opts.SkillDir)
	if err != nil {
		return fmt.Errorf("lint gate: %w", err)
	}
	s.Root = opts.Root
	if opts.RelPath != "" {
		s.RelPath = opts.RelPath
	}
	report, err := inspect.AnalyzeWithOptions(s, inspect.Options{Root: opts.Root, Exclude: opts.Exclude})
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
			if (absErr == nil && abs == absDist) || (p != skillDir && filter.Skip(rel, true)) {
				return filepath.SkipDir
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
func writeArchives(zipPath, tarPath, top string, files []bundleEntry) error {
	zf, err := os.Create(zipPath)
	if err != nil {
		return err
	}
	defer func() { _ = zf.Close() }()
	tf, err := os.Create(tarPath)
	if err != nil {
		return err
	}
	defer func() { _ = tf.Close() }()
	zw, gz := zip.NewWriter(zf), gzip.NewWriter(tf)
	gz.Name = top
	tw := tar.NewWriter(gz)
	for _, f := range files {
		zh := &zip.FileHeader{Name: top + "/" + f.RelPath, Method: zip.Deflate, Modified: archiveTime}
		zh.SetMode(f.Mode)
		zwriter, err := zw.CreateHeader(zh)
		if err != nil {
			return err
		}
		if err := tw.WriteHeader(&tar.Header{Name: top + "/" + f.RelPath, Mode: int64(f.Mode.Perm()), Size: f.Size, ModTime: archiveTime, Typeflag: tar.TypeReg}); err != nil {
			return err
		}
		src, err := os.Open(f.AbsPath)
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(io.MultiWriter(zwriter, tw), src)
		_ = src.Close()
		if copyErr != nil {
			return copyErr
		}
	}
	if err := tw.Close(); err != nil {
		return err
	}
	if err := gz.Close(); err != nil {
		return err
	}
	return zw.Close()
}
func writeChecksums(target string, archives ...string) error {
	var b strings.Builder
	for _, archive := range archives {
		data, err := os.ReadFile(archive)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		fmt.Fprintf(&b, "%s  %s\n", hex.EncodeToString(sum[:]), filepath.Base(archive))
	}
	return os.WriteFile(target, []byte(b.String()), 0o644)
}
func writeChangelog(target string, opts BuildOptions) error {
	slug := RepoSlug(opts.Repository, opts.Project)
	if slug == "" {
		slug = "owner/repo"
	}
	installTag := opts.Tag
	if installTag == "" {
		installTag = opts.Version
	}
	logTag := opts.Tag
	if opts.Snapshot {
		logTag = ""
	}
	previous := git.PreviousTag(opts.Root, opts.SkillName, opts.RelPath, logTag)
	commits, _ := git.ChangelogCommits(opts.Root, opts.RelPath, previous, logTag)
	var b strings.Builder
	fmt.Fprintf(&b, "# %s %s\n\n## Install via skills.sh\n\n```bash\nnpx skills add %s@%s --skill %s\n```\n\n## Changes\n\n", opts.SkillName, opts.Version, slug, installTag, opts.SkillName)
	if len(commits) == 0 {
		b.WriteString("_No changes recorded for this skill._\n")
	}
	for _, commit := range commits {
		fmt.Fprintf(&b, "- %s\n", commit)
	}
	return os.WriteFile(target, []byte(b.String()), 0o644)
}
func apiError(action string, resp *http.Response, body []byte) error {
	detail := strings.TrimSpace(string(body))
	if resp.StatusCode == http.StatusTooManyRequests {
		if retryAfter := strings.TrimSpace(resp.Header.Get("Retry-After")); retryAfter != "" {
			return fmt.Errorf("%s: rate limited, retry after %ss: %s", action, retryAfter, detail)
		}
	}
	return fmt.Errorf("%s: %s: %s", action, resp.Status, detail)
}
