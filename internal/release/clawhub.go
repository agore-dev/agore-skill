package release

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"mime/multipart"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// maxClawhubMultipartBytes is the ClawHub direct multipart publish limit.
// Larger skills must go through the clawhub CLI, which uses the registry's
// upload-URL flow instead.
const maxClawhubMultipartBytes = 4 << 20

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
	// ChangelogPath optionally names the bundle changelog; its contents are
	// forwarded to the registry (--changelog flag / payload changelog field).
	ChangelogPath string
}

// ClawhubPublisher publishes a skill bundle to the ClawHub registry. It
// prefers the external clawhub CLI (npm package clawhub) and falls back to a
// direct multipart POST against the registry HTTP API with a bearer token.
// Both paths are injectable for tests.
type ClawhubPublisher struct {
	LookPath   func(string) (string, error)
	RunClawhub func(ctx context.Context, args []string, stdout, stderr io.Writer) error
	Client     *http.Client
	APIBase    string
	Token      string
	Stdout     io.Writer
	Stderr     io.Writer
}

// NewClawhubPublisher returns a publisher configured for real use.
func NewClawhubPublisher(token string, stdout, stderr io.Writer) *ClawhubPublisher {
	return &ClawhubPublisher{
		LookPath: exec.LookPath,
		RunClawhub: func(ctx context.Context, args []string, stdout, stderr io.Writer) error {
			cmd := exec.CommandContext(ctx, "clawhub", args...)
			cmd.Stdout = stdout
			cmd.Stderr = stderr
			return cmd.Run()
		},
		Client:  http.DefaultClient,
		APIBase: "https://clawhub.ai",
		Token:   token,
		Stdout:  stdout,
		Stderr:  stderr,
	}
}

// Publish extracts the bundle zip into a temporary directory and publishes it
// with the clawhub CLI when available, otherwise with the registry HTTP API.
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

	changelog := ""
	if req.ChangelogPath != "" {
		data, err := os.ReadFile(req.ChangelogPath)
		if err != nil {
			return fmt.Errorf("clawhub publisher: read changelog %s: %w", req.ChangelogPath, err)
		}
		changelog = string(data)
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

	if _, err := lookPath("clawhub"); err == nil {
		args := []string{"skill", "publish", skillDir, "--version", version}
		if slug := strings.TrimSpace(req.Slug); slug != "" {
			args = append(args, "--slug", slug)
		}
		if changelog != "" {
			args = append(args, "--changelog", changelog)
		}
		if err := runClawhub(ctx, args, stdout, stderr); err != nil {
			return fmt.Errorf("clawhub skill publish %s: %w", version, err)
		}
		return nil
	}

	if p.Token == "" {
		return fmt.Errorf("clawhub publisher: clawhub CLI not found and CLAWHUB_TOKEN is not set; install the CLI with `npm i -g clawhub` (requires Node.js 22+) and run `clawhub login`, or set CLAWHUB_TOKEN")
	}
	return p.publishREST(ctx, req, skillDir, version, changelog)
}

// clawhubPublishPayload is the JSON payload part of the multipart publish
// request. It mirrors the fields the clawhub CLI sends for skill publishes.
type clawhubPublishPayload struct {
	Slug               string   `json:"slug"`
	DisplayName        string   `json:"displayName"`
	Version            string   `json:"version"`
	Changelog          string   `json:"changelog"`
	AcceptLicenseTerms bool     `json:"acceptLicenseTerms"`
	Tags               []string `json:"tags,omitempty"`
}

func (p *ClawhubPublisher) publishREST(ctx context.Context, req ClawhubRequest, skillDir, version, changelog string) error {
	slug := strings.TrimSpace(req.Slug)
	if slug == "" {
		slug = filepath.Base(skillDir)
	}
	payload, err := json.Marshal(clawhubPublishPayload{
		Slug:               slug,
		DisplayName:        clawhubDisplayName(slug),
		Version:            version,
		Changelog:          changelog,
		AcceptLicenseTerms: true,
		Tags:               []string{"latest"},
	})
	if err != nil {
		return fmt.Errorf("clawhub publisher: encode publish payload: %w", err)
	}

	files, err := collectClawhubFiles(skillDir)
	if err != nil {
		return err
	}
	total := int64(len(payload))
	for _, file := range files {
		total += file.Size
	}
	if total > maxClawhubMultipartBytes {
		return fmt.Errorf("clawhub publisher: bundle is %d bytes, over the 4MB direct-publish limit; install the clawhub CLI with `npm i -g clawhub` to publish larger skills through the upload-URL flow", total)
	}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("payload", string(payload)); err != nil {
		return fmt.Errorf("clawhub publisher: encode payload part: %w", err)
	}
	for _, file := range files {
		if err := writeClawhubFilePart(writer, file); err != nil {
			return err
		}
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("clawhub publisher: encode multipart body: %w", err)
	}

	base := strings.TrimRight(p.APIBase, "/")
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/api/v1/skills", &body)
	if err != nil {
		return fmt.Errorf("clawhub publisher: create publish request: %w", err)
	}
	httpReq.Header.Set("Authorization", "Bearer "+p.Token)
	httpReq.Header.Set("Content-Type", writer.FormDataContentType())

	client := p.Client
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(httpReq)
	if err != nil {
		return fmt.Errorf("clawhub publisher: publish skill: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	responseBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		detail := strings.TrimSpace(string(responseBody))
		if resp.StatusCode == http.StatusTooManyRequests {
			if retryAfter := strings.TrimSpace(resp.Header.Get("Retry-After")); retryAfter != "" {
				return fmt.Errorf("clawhub publisher: publish skill: rate limited, retry after %ss: %s", retryAfter, detail)
			}
		}
		return fmt.Errorf("clawhub publisher: publish skill: %s: %s", resp.Status, detail)
	}
	return nil
}

type clawhubFile struct {
	RelPath string
	AbsPath string
	Size    int64
}

func collectClawhubFiles(skillDir string) ([]clawhubFile, error) {
	var files []clawhubFile
	err := filepath.WalkDir(skillDir, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(skillDir, path)
		if err != nil {
			return err
		}
		files = append(files, clawhubFile{RelPath: filepath.ToSlash(rel), AbsPath: path, Size: info.Size()})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("clawhub publisher: collect skill files: %w", err)
	}
	sort.Slice(files, func(i, j int) bool { return files[i].RelPath < files[j].RelPath })
	return files, nil
}

func writeClawhubFilePart(writer *multipart.Writer, file clawhubFile) error {
	part, err := writer.CreateFormFile("files", file.RelPath)
	if err != nil {
		return fmt.Errorf("clawhub publisher: encode file %s: %w", file.RelPath, err)
	}
	f, err := os.Open(file.AbsPath)
	if err != nil {
		return fmt.Errorf("clawhub publisher: open file %s: %w", file.RelPath, err)
	}
	defer func() { _ = f.Close() }()
	if _, err := io.Copy(part, f); err != nil {
		return fmt.Errorf("clawhub publisher: encode file %s: %w", file.RelPath, err)
	}
	return nil
}

var clawhubWordBoundary = regexp.MustCompile(`[-_]+`)

// clawhubDisplayName mirrors the clawhub CLI's titleCase default for the
// registry display name: separators become spaces, word starts capitalize.
func clawhubDisplayName(slug string) string {
	words := strings.Fields(clawhubWordBoundary.ReplaceAllString(strings.TrimSpace(slug), " "))
	for i, word := range words {
		words[i] = strings.ToUpper(word[:1]) + word[1:]
	}
	return strings.Join(words, " ")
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
