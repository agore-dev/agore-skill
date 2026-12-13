package release

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/agore-dev/agore-skill/internal/config"
	"github.com/agore-dev/agore-skill/internal/filefilter"
	"github.com/agore-dev/agore-skill/internal/inspect"
	"github.com/agore-dev/agore-skill/internal/lint"
	"github.com/agore-dev/agore-skill/internal/skill"
)

var archiveTime = time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)

// BuildOptions describes one local skill bundle.
type BuildOptions struct {
	Root       string
	SkillDir   string
	SkillName  string
	RelPath    string
	Version    string
	Tag        string
	Snapshot   bool
	DistDir    string
	Exclude    []string
	LintConfig config.LintConfig
	Repository string
	Project    string
}

// Bundle lists the artifacts produced by BuildBundle.
type Bundle struct {
	SkillName     string
	Version       string
	DistDir       string
	ZipPath       string
	TarPath       string
	ChecksumsPath string
	ChangelogPath string
}

// BuildBundle runs the lint gate and writes the zip, tar.gz, checksums and
// changelog for one skill. It never writes to the skill directory.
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

	s, err := skill.Load(opts.SkillDir)
	if err != nil {
		return nil, fmt.Errorf("lint gate: %w", err)
	}
	s.Root = opts.Root
	if opts.RelPath != "" {
		s.RelPath = opts.RelPath
	}
	report, err := inspect.AnalyzeWithOptions(s, inspect.Options{Root: opts.Root, Exclude: opts.Exclude})
	if err != nil {
		return nil, fmt.Errorf("lint gate: %w", err)
	}
	diagnostics := lint.Lint(s, report, opts.LintConfig)
	var violations []lint.Diagnostic
	for _, diagnostic := range diagnostics {
		if diagnostic.Severity == lint.SeverityError {
			violations = append(violations, diagnostic)
		}
	}
	if len(violations) > 0 {
		var detail strings.Builder
		fixable := false
		for i, diagnostic := range violations {
			if i > 0 {
				detail.WriteString("; ")
			}
			detail.WriteString(diagnostic.RuleID)
			if diagnostic.File != "" {
				detail.WriteString(" " + diagnostic.File)
			}
			detail.WriteString(": " + diagnostic.Message)
			if diagnostic.Fix != nil {
				fixable = true
			}
		}
		message := fmt.Sprintf("lint gate failed for %s (%d error(s)): %s", opts.SkillName, len(violations), detail.String())
		if fixable {
			message += "; run agore-skill lint --fix and commit the changes"
		}
		return nil, errors.New(message)
	}

	if err := os.MkdirAll(opts.DistDir, 0o755); err != nil {
		return nil, fmt.Errorf("create dist directory: %w", err)
	}
	files, err := collectBundleFilesFrom(opts.Root, opts.SkillDir, opts.DistDir, opts.Exclude)
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("bundle: no files to archive for %s", opts.SkillName)
	}

	base := fmt.Sprintf("%s_%s", opts.SkillName, opts.Version)
	bundle := &Bundle{
		SkillName:     opts.SkillName,
		Version:       opts.Version,
		DistDir:       opts.DistDir,
		ZipPath:       filepath.Join(opts.DistDir, base+".zip"),
		TarPath:       filepath.Join(opts.DistDir, base+".tar.gz"),
		ChecksumsPath: filepath.Join(opts.DistDir, base+"_checksums.txt"),
		ChangelogPath: filepath.Join(opts.DistDir, base+"_CHANGELOG.md"),
	}
	if err := writeZip(bundle.ZipPath, opts.SkillName, files); err != nil {
		return nil, err
	}
	if err := writeTarGz(bundle.TarPath, opts.SkillName, files); err != nil {
		return nil, err
	}
	if err := writeChecksums(bundle.ChecksumsPath, bundle.ZipPath, bundle.TarPath); err != nil {
		return nil, err
	}
	if err := writeChangelog(bundle.ChangelogPath, opts); err != nil {
		return nil, err
	}
	return bundle, nil
}

type bundleEntry struct {
	RelPath string
	AbsPath string
	Mode    fs.FileMode
}

func collectBundleFiles(skillDir, distDir string, exclude []string) ([]bundleEntry, error) {
	return collectBundleFilesFrom(skillDir, skillDir, distDir, exclude)
}

func collectBundleFilesFrom(root, skillDir, distDir string, exclude []string) ([]bundleEntry, error) {
	var files []bundleEntry
	absDist, _ := filepath.Abs(distDir)
	filter := filefilter.New(root, skillDir, exclude)
	err := filepath.WalkDir(skillDir, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			abs, absErr := filepath.Abs(path)
			if absErr == nil && abs == absDist {
				return filepath.SkipDir
			}
			if path != skillDir {
				rel, relErr := filepath.Rel(skillDir, path)
				if relErr != nil {
					return relErr
				}
				if filter.Skip(filepath.ToSlash(rel), true) {
					return filepath.SkipDir
				}
			}
			return nil
		}
		rel, err := filepath.Rel(skillDir, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if filter.Skip(rel, false) {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		files = append(files, bundleEntry{RelPath: rel, AbsPath: path, Mode: info.Mode().Perm()})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("collect skill files: %w", err)
	}
	sort.Slice(files, func(i, j int) bool { return files[i].RelPath < files[j].RelPath })
	return files, nil
}

// MatchExclude reports whether rel matches any exclude pattern. Patterns follow
// the common glob dialect: * stays within a path segment, ** crosses segments.
func MatchExclude(rel string, patterns []string) bool {
	return filefilter.MatchAny(rel, patterns)
}

func writeZip(target, top string, files []bundleEntry) (err error) {
	f, err := os.Create(target)
	if err != nil {
		return fmt.Errorf("create %s: %w", target, err)
	}
	defer func() {
		if closeErr := f.Close(); err == nil && closeErr != nil {
			err = closeErr
		}
	}()
	zw := zip.NewWriter(f)
	for _, file := range files {
		header := &zip.FileHeader{Name: top + "/" + file.RelPath, Method: zip.Deflate, Modified: archiveTime}
		header.SetMode(file.Mode)
		writer, err := zw.CreateHeader(header)
		if err != nil {
			return fmt.Errorf("zip header %s: %w", file.RelPath, err)
		}
		if err := copyFile(writer, file.AbsPath); err != nil {
			return err
		}
	}
	if err := zw.Close(); err != nil {
		return fmt.Errorf("finalize zip %s: %w", target, err)
	}
	return nil
}

func writeTarGz(target, top string, files []bundleEntry) (err error) {
	f, err := os.Create(target)
	if err != nil {
		return fmt.Errorf("create %s: %w", target, err)
	}
	defer func() {
		if closeErr := f.Close(); err == nil && closeErr != nil {
			err = closeErr
		}
	}()
	gz := gzip.NewWriter(f)
	gz.Name = top
	tw := tar.NewWriter(gz)
	for _, file := range files {
		info, err := os.Stat(file.AbsPath)
		if err != nil {
			return fmt.Errorf("stat %s: %w", file.RelPath, err)
		}
		header := &tar.Header{
			Name:     top + "/" + file.RelPath,
			Mode:     int64(file.Mode.Perm()),
			Size:     info.Size(),
			ModTime:  archiveTime,
			Typeflag: tar.TypeReg,
		}
		if err := tw.WriteHeader(header); err != nil {
			return fmt.Errorf("tar header %s: %w", file.RelPath, err)
		}
		if err := copyFile(tw, file.AbsPath); err != nil {
			return err
		}
	}
	if err := tw.Close(); err != nil {
		return fmt.Errorf("finalize tar %s: %w", target, err)
	}
	if err := gz.Close(); err != nil {
		return fmt.Errorf("finalize gzip %s: %w", target, err)
	}
	return nil
}

func copyFile(w io.Writer, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	defer func() { _ = f.Close() }()
	if _, err := io.Copy(w, f); err != nil {
		return fmt.Errorf("copy %s: %w", path, err)
	}
	return nil
}

func writeChecksums(target string, archives ...string) error {
	var b strings.Builder
	for _, archive := range archives {
		sum, err := fileSHA256(archive)
		if err != nil {
			return err
		}
		fmt.Fprintf(&b, "%s  %s\n", sum, filepath.Base(archive))
	}
	if err := os.WriteFile(target, []byte(b.String()), 0o644); err != nil {
		return fmt.Errorf("write checksums %s: %w", target, err)
	}
	return nil
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("open %s: %w", path, err)
	}
	defer func() { _ = f.Close() }()
	hash := sha256.New()
	if _, err := io.Copy(hash, f); err != nil {
		return "", fmt.Errorf("hash %s: %w", path, err)
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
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
	previous, _ := PreviousTag(opts.Root, opts.SkillName, logTag)
	commits, _ := ChangelogCommits(opts.Root, opts.RelPath, previous, logTag)

	var b strings.Builder
	fmt.Fprintf(&b, "# %s %s\n\n", opts.SkillName, opts.Version)
	b.WriteString("## Install via skills.sh\n\n")
	b.WriteString("```bash\n")
	fmt.Fprintf(&b, "npx skills add %s@%s --skill %s\n", slug, installTag, opts.SkillName)
	b.WriteString("```\n\n")
	b.WriteString("## Changes\n\n")
	if len(commits) == 0 {
		b.WriteString("_No changes recorded for this skill._\n")
	} else {
		for _, commit := range commits {
			fmt.Fprintf(&b, "- %s\n", commit)
		}
	}
	if err := os.WriteFile(target, []byte(b.String()), 0o644); err != nil {
		return fmt.Errorf("write changelog %s: %w", target, err)
	}
	return nil
}
