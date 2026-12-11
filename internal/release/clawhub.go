package release

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ClawhubRequest is a bundle to publish to the ClawHub registry.
type ClawhubRequest struct {
	// ZipPath is the bundle zip built by BuildBundle; it contains the skill
	// under a single top-level directory.
	ZipPath string
	// Version is the release version (vX.Y.Z); the leading v is stripped
	// because the registry expects bare SemVer.
	Version string
	// Slug optionally overrides the registry skill slug.
	Slug string
}

// ClawhubPublisher publishes a skill bundle to the ClawHub registry through
// the external clawhub CLI (npm package clawhub). The exec seam is injectable
// for tests.
type ClawhubPublisher struct {
	LookPath   func(string) (string, error)
	RunClawhub func(ctx context.Context, args []string, stdout, stderr io.Writer) error
	Stdout     io.Writer
	Stderr     io.Writer
}

// NewClawhubPublisher returns a publisher configured for real use.
func NewClawhubPublisher(stdout, stderr io.Writer) *ClawhubPublisher {
	return &ClawhubPublisher{
		LookPath: exec.LookPath,
		RunClawhub: func(ctx context.Context, args []string, stdout, stderr io.Writer) error {
			cmd := exec.CommandContext(ctx, "clawhub", args...)
			cmd.Stdout = stdout
			cmd.Stderr = stderr
			return cmd.Run()
		},
		Stdout: stdout,
		Stderr: stderr,
	}
}

// Publish extracts the bundle zip into a temporary directory and runs
// clawhub skill publish on it.
func (p *ClawhubPublisher) Publish(ctx context.Context, req ClawhubRequest) error {
	if strings.TrimSpace(req.ZipPath) == "" {
		return fmt.Errorf("clawhub publisher: bundle zip path is required")
	}
	if strings.TrimSpace(req.Version) == "" {
		return fmt.Errorf("clawhub publisher: version is required")
	}
	lookPath := p.LookPath
	if lookPath == nil {
		lookPath = exec.LookPath
	}
	runClawhub := p.RunClawhub
	if runClawhub == nil {
		runClawhub = func(ctx context.Context, args []string, stdout, stderr io.Writer) error {
			cmd := exec.CommandContext(ctx, "clawhub", args...)
			cmd.Stdout = stdout
			cmd.Stderr = stderr
			return cmd.Run()
		}
	}
	stdout := p.Stdout
	if stdout == nil {
		stdout = io.Discard
	}
	stderr := p.Stderr
	if stderr == nil {
		stderr = io.Discard
	}

	if _, err := lookPath("clawhub"); err != nil {
		return fmt.Errorf("clawhub publisher: clawhub CLI not found; install it with `npm i -g clawhub` (requires Node.js 22+) and authenticate with `clawhub login`")
	}

	tmp, err := os.MkdirTemp("", "agore-skill-clawhub-")
	if err != nil {
		return fmt.Errorf("clawhub publisher: create temp directory: %w", err)
	}
	defer func() { _ = os.RemoveAll(tmp) }()

	skillDir, err := extractSkillZip(req.ZipPath, tmp)
	if err != nil {
		return fmt.Errorf("clawhub publisher: extract %s: %w", req.ZipPath, err)
	}

	version := strings.TrimPrefix(req.Version, "v")
	args := []string{"skill", "publish", skillDir, "--version", version}
	if slug := strings.TrimSpace(req.Slug); slug != "" {
		args = append(args, "--slug", slug)
	}
	if err := runClawhub(ctx, args, stdout, stderr); err != nil {
		return fmt.Errorf("clawhub skill publish %s: %w", version, err)
	}
	return nil
}

// extractSkillZip unpacks a bundle zip into destDir and returns the single
// top-level skill directory it contains.
func extractSkillZip(zipPath, destDir string) (string, error) {
	reader, err := zip.OpenReader(zipPath)
	if err != nil {
		return "", fmt.Errorf("open zip: %w", err)
	}
	defer func() { _ = reader.Close() }()

	top := ""
	for _, file := range reader.File {
		name := strings.TrimSuffix(file.Name, "/")
		if name == "" {
			continue
		}
		segment, _, _ := strings.Cut(name, "/")
		if top == "" {
			top = segment
		} else if segment != top {
			return "", fmt.Errorf("zip contains multiple top-level entries %q and %q", top, segment)
		}
		if err := extractZipEntry(file, destDir); err != nil {
			return "", err
		}
	}
	if top == "" {
		return "", fmt.Errorf("zip is empty")
	}
	return filepath.Join(destDir, top), nil
}

func extractZipEntry(file *zip.File, destDir string) error {
	name := filepath.FromSlash(file.Name)
	if filepath.IsAbs(name) || name == ".." || strings.HasPrefix(name, ".."+string(filepath.Separator)) {
		return fmt.Errorf("zip entry %q escapes the target directory", file.Name)
	}
	target := filepath.Join(destDir, name)
	if file.FileInfo().IsDir() {
		return os.MkdirAll(target, 0o755)
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	source, err := file.Open()
	if err != nil {
		return fmt.Errorf("open zip entry %s: %w", file.Name, err)
	}
	defer func() { _ = source.Close() }()
	mode := file.FileInfo().Mode().Perm()
	if mode == 0 {
		mode = 0o644
	}
	out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return fmt.Errorf("create %s: %w", target, err)
	}
	if _, err := io.Copy(out, source); err != nil {
		_ = out.Close()
		return fmt.Errorf("write %s: %w", target, err)
	}
	if err := out.Close(); err != nil {
		return fmt.Errorf("write %s: %w", target, err)
	}
	return nil
}
