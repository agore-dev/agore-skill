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

const defaultGitHubAPIBase = "https://api.github.com"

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

	defaultClient *http.Client
}

// NewGitHubPublisher is part of the public package API.
func NewGitHubPublisher(token string) *GitHubPublisher {
	client := newPublisherClient()
	return &GitHubPublisher{Client: client, APIBase: defaultGitHubAPIBase, Token: token, defaultClient: client}
}

func (p *GitHubPublisher) httpClient() *http.Client {
	return resolveClient(p.Client, p.defaultClient)
}

// Publish is part of the public package API.
func (p *GitHubPublisher) Publish(ctx context.Context, req GitHubRequest) error {
	if strings.TrimSpace(req.Repository) == "" || strings.TrimSpace(req.Tag) == "" {
		return fmt.Errorf("github publisher: repository and tag are required")
	}
	if err := ValidateRepoSlug(req.Repository); err != nil {
		return fmt.Errorf("github publisher: %w", err)
	}
	if err := validateGitTag(req.Tag); err != nil {
		return fmt.Errorf("github publisher: %w", err)
	}
	if strings.TrimSpace(p.Token) == "" {
		return fmt.Errorf("github publisher: GITHUB_TOKEN is not set")
	}
	return p.publishREST(ctx, req)
}

func isPrereleaseTag(tag string) bool {
	tag = strings.TrimSpace(tag)
	if idx := strings.LastIndex(tag, "/"); idx >= 0 {
		tag = tag[idx+1:]
	}
	if idx := strings.IndexByte(tag, '+'); idx >= 0 {
		tag = tag[:idx]
	}
	return strings.Contains(tag, "-")
}

func validateGitTag(tag string) error {
	if tag == "" || strings.HasPrefix(tag, "-") || strings.ContainsAny(tag, " \t\r\n") {
		return fmt.Errorf("invalid git tag %q", tag)
	}
	for _, r := range tag {
		if r < 0x20 || r == 0x7f {
			return fmt.Errorf("invalid git tag %q", tag)
		}
	}
	return nil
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
	body, err := json.Marshal(map[string]any{
		"tag_name":   req.Tag,
		"name":       req.Title,
		"body":       string(notes),
		"prerelease": isPrereleaseTag(req.Tag),
	})
	if err != nil {
		return err
	}
	client := p.httpClient()
	rawBase := p.APIBase
	if strings.TrimSpace(rawBase) == "" {
		rawBase = defaultGitHubAPIBase
	}
	base, err := validateAPIBase(rawBase, p.Client, p.defaultClient)
	if err != nil {
		return fmt.Errorf("github publisher: %w", err)
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("%s/repos/%s/releases", base, req.Repository), bytes.NewReader(body))
	if err != nil {
		return err
	}
	p.setHeaders(httpReq)
	httpReq.Header.Set("Content-Type", "application/json")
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
	parsed, err := url.Parse(uploadURL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return fmt.Errorf("upload asset %s: invalid upload URL", file)
	}
	rawBase := p.APIBase
	if strings.TrimSpace(rawBase) == "" {
		rawBase = defaultGitHubAPIBase
	}
	base, err := validateAPIBase(rawBase, p.Client, p.defaultClient)
	if err != nil {
		return fmt.Errorf("github publisher: %w", err)
	}
	baseURL, err := url.Parse(base)
	if err != nil {
		return fmt.Errorf("github publisher: invalid API base")
	}
	defaultBase := strings.TrimRight(rawBase, "/") == defaultGitHubAPIBase
	httpsOK := parsed.Scheme == "https" || (parsed.Scheme == "http" && isLocalHost(parsed.Hostname()))
	if !httpsOK {
		return fmt.Errorf("upload asset %s: upload URL must use https", file)
	}
	if defaultBase {
		if !strings.EqualFold(parsed.Host, "uploads.github.com") {
			return fmt.Errorf("upload asset %s: unexpected upload host %q", file, parsed.Host)
		}
	} else if !strings.EqualFold(parsed.Host, baseURL.Host) {
		return fmt.Errorf("upload asset %s: upload host %q does not match API host %q", file, parsed.Host, baseURL.Host)
	}
	q := parsed.Query()
	q.Set("name", filepath.Base(file))
	parsed.RawQuery = q.Encode()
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
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, parsed.String(), f)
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

func apiError(action string, resp *http.Response, body []byte) error {
	detail := strings.TrimSpace(string(body))
	if resp.StatusCode == http.StatusTooManyRequests {
		if retryAfter := strings.TrimSpace(resp.Header.Get("Retry-After")); retryAfter != "" {
			return fmt.Errorf("%s: rate limited, retry after %ss: %s", action, retryAfter, detail)
		}
	}
	return fmt.Errorf("%s: %s: %s", action, resp.Status, detail)
}
