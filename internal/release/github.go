package release

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// GitHubRequest is part of the public package API.
type GitHubRequest struct {
	Repository, Tag, Title, NotesFile string
	Files                             []string
}
// GitHubPublisher is part of the public package API.
type GitHubPublisher struct {
	Client  *http.Client
	APIBase string
	Token   string
}

// NewGitHubPublisher is part of the public package API.
func NewGitHubPublisher(token string) *GitHubPublisher {
	return &GitHubPublisher{Client: http.DefaultClient, APIBase: "https://api.github.com", Token: token}
}
// Publish is part of the public package API.
func (p *GitHubPublisher) Publish(ctx context.Context, req GitHubRequest) error {
	if strings.TrimSpace(req.Repository) == "" || req.Tag == "" {
		return fmt.Errorf("github publisher: repository and tag are required")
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
	body, err := json.Marshal(map[string]any{"tag_name": req.Tag, "name": req.Title, "body": string(notes)})
	if err != nil {
		return err
	}
	base := strings.TrimRight(p.APIBase, "/")
	if base == "" {
		base = "https://api.github.com"
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("%s/repos/%s/releases", base, req.Repository), bytes.NewReader(body))
	if err != nil {
		return err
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
		return err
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
	sep := "?"
	if strings.Contains(uploadURL, "?") {
		sep = "&"
	}
	uploadURL += sep + "name=" + url.QueryEscape(filepath.Base(file))
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("upload asset %s: not a regular file", file)
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, uploadURL, f)
	if err != nil {
		return err
	}
	p.setHeaders(httpReq)
	httpReq.ContentLength = info.Size()
	httpReq.Header.Set("Content-Length", strconv.FormatInt(info.Size(), 10))
	httpReq.Header.Set("Content-Type", "application/octet-stream")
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
