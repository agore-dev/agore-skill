package release

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// GitHubRequest is a release to publish.
type GitHubRequest struct {
	Repository string
	Tag        string
	Title      string
	NotesFile  string
	Files      []string
}

// GitHubPublisher uploads a release through the GitHub REST API with a
// bearer token. The HTTP boundary is injectable for tests.
type GitHubPublisher struct {
	Client  *http.Client
	APIBase string
	Token   string
	Stdout  io.Writer
	Stderr  io.Writer
}

// NewGitHubPublisher returns a publisher configured for real use.
func NewGitHubPublisher(token string, stdout, stderr io.Writer) *GitHubPublisher {
	return &GitHubPublisher{
		Client:  http.DefaultClient,
		APIBase: "https://api.github.com",
		Token:   token,
		Stdout:  stdout,
		Stderr:  stderr,
	}
}

// Publish creates the GitHub release and uploads every file.
func (p *GitHubPublisher) Publish(ctx context.Context, req GitHubRequest) error {
	if strings.TrimSpace(req.Repository) == "" {
		return fmt.Errorf("github publisher: repository is required")
	}
	if req.Tag == "" {
		return fmt.Errorf("github publisher: tag is required")
	}
	if strings.TrimSpace(p.Token) == "" {
		return fmt.Errorf("github publisher: GITHUB_TOKEN is not set")
	}
	return p.publishREST(ctx, req)
}

type releaseResponse struct {
	ID        int64  `json:"id"`
	UploadURL string `json:"upload_url"`
}

func (p *GitHubPublisher) publishREST(ctx context.Context, req GitHubRequest) error {
	notes, err := os.ReadFile(req.NotesFile)
	if err != nil {
		return fmt.Errorf("read release notes %s: %w", req.NotesFile, err)
	}
	payload := map[string]any{
		"tag_name": req.Tag,
		"name":     req.Title,
		"body":     string(notes),
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encode release request: %w", err)
	}
	base := strings.TrimRight(p.APIBase, "/")
	releaseURL := fmt.Sprintf("%s/repos/%s/releases", base, req.Repository)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, releaseURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create release request: %w", err)
	}
	p.setHeaders(httpReq)
	httpReq.Header.Set("Content-Type", "application/json")

	client := p.Client
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(httpReq)
	if err != nil {
		return fmt.Errorf("create GitHub release: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	responseBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return apiError("create GitHub release", resp, responseBody)
	}
	var created releaseResponse
	if err := json.Unmarshal(responseBody, &created); err != nil {
		return fmt.Errorf("decode GitHub release response: %w", err)
	}
	for _, file := range req.Files {
		if err := p.uploadAsset(ctx, client, created.UploadURL, file); err != nil {
			return err
		}
	}
	return nil
}

func (p *GitHubPublisher) uploadAsset(ctx context.Context, client *http.Client, uploadURL, file string) error {
	if uploadURL == "" {
		return fmt.Errorf("upload asset %s: empty upload_url", file)
	}
	if idx := strings.IndexByte(uploadURL, '{'); idx >= 0 {
		uploadURL = uploadURL[:idx]
	}
	separator := "?"
	if strings.Contains(uploadURL, "?") {
		separator = "&"
	}
	uploadURL += separator + "name=" + url.QueryEscape(filepath.Base(file))

	f, err := os.Open(file)
	if err != nil {
		return fmt.Errorf("open asset %s: %w", file, err)
	}
	defer func() { _ = f.Close() }()

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	part, err := writer.CreateFormFile("file", filepath.Base(file))
	if err != nil {
		return fmt.Errorf("encode asset %s: %w", file, err)
	}
	if _, err := io.Copy(part, f); err != nil {
		return fmt.Errorf("encode asset %s: %w", file, err)
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("encode asset %s: %w", file, err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, uploadURL, &buf)
	if err != nil {
		return fmt.Errorf("create asset request %s: %w", file, err)
	}
	p.setHeaders(httpReq)
	httpReq.Header.Set("Content-Type", writer.FormDataContentType())
	resp, err := client.Do(httpReq)
	if err != nil {
		return fmt.Errorf("upload asset %s: %w", file, err)
	}
	defer func() { _ = resp.Body.Close() }()
	responseBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return apiError(fmt.Sprintf("upload asset %s", file), resp, responseBody)
	}
	return nil
}

func (p *GitHubPublisher) setHeaders(req *http.Request) {
	req.Header.Set("Authorization", "Bearer "+p.Token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
}
