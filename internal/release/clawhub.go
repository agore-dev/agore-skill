package release

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	maxClawhubMultipartBytes = 4 << 20
	clawhubDefaultAPIBase    = "https://clawhub.ai"
)

// ClawhubRequest is part of the public package API.
type ClawhubRequest struct {
	Root, SkillDir                      string
	Exclude                             []string
	Version, Slug, Owner, ChangelogPath string
	Files                               []FileRef
}

// ClawhubPublisher is part of the public package API.
type ClawhubPublisher struct {
	Client  *http.Client
	APIBase string
	Token   string

	defaultClient *http.Client
}

// NewClawhubPublisher is part of the public package API.
func NewClawhubPublisher(token string) *ClawhubPublisher {
	client := newPublisherClient()
	return &ClawhubPublisher{Client: client, APIBase: clawhubDefaultAPIBase, Token: token, defaultClient: client}
}

// Publish is part of the public package API.
func (p *ClawhubPublisher) Publish(ctx context.Context, req ClawhubRequest) error {
	if strings.TrimSpace(req.SkillDir) == "" || strings.TrimSpace(req.Version) == "" {
		return fmt.Errorf("clawhub publisher: skill directory and version are required")
	}
	if strings.TrimSpace(p.Token) == "" {
		return fmt.Errorf("clawhub publisher: CLAWHUB_TOKEN is not set")
	}
	owner := ""
	if req.Owner != "" {
		normalized, err := normalizeClawhubOwner(req.Owner)
		if err != nil {
			return fmt.Errorf("clawhub publisher: %w", err)
		}
		owner = normalized
	}
	changelog := ""
	if req.ChangelogPath != "" {
		data, err := os.ReadFile(req.ChangelogPath)
		if err != nil {
			return fmt.Errorf("clawhub publisher: read changelog %s: %w", req.ChangelogPath, err)
		}
		changelog = string(data)
	}
	slug := strings.TrimSpace(req.Slug)
	if slug == "" {
		slug = filepath.Base(req.SkillDir)
	}
	fields := map[string]any{
		"slug": slug, "displayName": clawhubDisplayName(slug), "version": strings.TrimPrefix(req.Version, "v"),
		"changelog": changelog, "acceptLicenseTerms": true, "tags": []string{"latest"},
	}
	if owner != "" {
		fields["ownerHandle"] = owner
	}
	payload, err := json.Marshal(fields)
	if err != nil {
		return err
	}
	root := req.Root
	if root == "" {
		root = filepath.Dir(req.SkillDir)
	}
	var files []FileRef
	if len(req.Files) > 0 {
		files = req.Files
	} else {
		collected, err := collectBundleFilesFrom(root, req.SkillDir, filepath.Join(root, "dist"), req.Exclude)
		if err != nil {
			return fmt.Errorf("clawhub publisher: %w", err)
		}
		for _, entry := range collected {
			files = append(files, FileRef(entry))
		}
	}
	total := int64(len(payload)) + multipartOverhead(files)
	for _, file := range files {
		total += file.Size
	}
	if total > maxClawhubMultipartBytes {
		return fmt.Errorf("clawhub publisher: bundle is %d bytes, over the 4MB direct-publish limit", total)
	}
	pr, pw := io.Pipe()
	writer := multipart.NewWriter(pw)
	writeErr := make(chan error, 1)
	go func() {
		err := func() error {
			if err := writer.WriteField("payload", string(payload)); err != nil {
				return err
			}
			for _, file := range files {
				part, err := writer.CreateFormFile("files", file.RelPath)
				if err != nil {
					return err
				}
				f, err := os.Open(file.AbsPath)
				if err != nil {
					return err
				}
				_, copyErr := io.Copy(part, f)
				_ = f.Close()
				if copyErr != nil {
					return copyErr
				}
			}
			return writer.Close()
		}()
		if err != nil {
			_ = pw.CloseWithError(err)
		} else {
			_ = pw.Close()
		}
		writeErr <- err
	}()
	drain := func() error { return <-writeErr }
	rawBase := p.APIBase
	if strings.TrimSpace(rawBase) == "" {
		rawBase = clawhubDefaultAPIBase
	}
	base, err := validateAPIBase(rawBase, p.Client, p.defaultClient)
	if err != nil {
		_ = pr.Close()
		_ = drain()
		return fmt.Errorf("clawhub publisher: %w", err)
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/api/v1/skills", pr)
	if err != nil {
		_ = pr.Close()
		_ = drain()
		return err
	}
	httpReq.Header.Set("Authorization", "Bearer "+p.Token)
	httpReq.Header.Set("Content-Type", writer.FormDataContentType())
	client := p.httpClient()
	resp, err := client.Do(httpReq)
	_ = pr.Close()
	if err != nil {
		_ = drain()
		return fmt.Errorf("clawhub publisher: publish skill: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	encodeErr := <-writeErr
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return apiError("clawhub publisher: publish skill", resp, body)
	}
	return encodeErr
}

func (p *ClawhubPublisher) httpClient() *http.Client {
	return resolveClient(p.Client, p.defaultClient)
}

// multipartOverhead estimates boundary and part header bytes so the 4 MiB
// guard includes multipart encoding overhead.
func multipartOverhead(files []FileRef) int64 {
	// Boundary length is deterministic for the writer's random boundary; use a
	// conservative upper bound covering boundary lines and headers.
	const boundaryLine = 80
	overhead := int64(boundaryLine * (len(files) + 3))
	overhead += int64(len("Content-Disposition: form-data; name=\"payload\"\r\n\r\n"))
	for _, file := range files {
		overhead += int64(len(file.RelPath)) + int64(len("Content-Disposition: form-data; name=\"files\"; filename=\"\"\r\nContent-Type: application/octet-stream\r\n\r\n")) + int64(len(file.RelPath)) + 64
	}
	return overhead + 1024
}

var clawhubWordBoundary = regexp.MustCompile(`[-_]+`)

var clawhubOwnerPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)

// normalizeClawhubOwner defensively validates a public ClawhubRequest.Owner
// handle, trimming whitespace and an optional leading '@' like config.Validate.
func normalizeClawhubOwner(raw string) (string, error) {
	owner := strings.TrimPrefix(strings.TrimSpace(raw), "@")
	if owner == "" {
		return "", fmt.Errorf("invalid owner %q: handle must not be empty", raw)
	}
	if len(owner) > 64 || !clawhubOwnerPattern.MatchString(owner) {
		return "", fmt.Errorf("invalid owner %q: handle must match ^[A-Za-z0-9][A-Za-z0-9_-]*$ and be 1..64 characters", raw)
	}
	return owner, nil
}

func clawhubDisplayName(slug string) string {
	words := strings.Fields(clawhubWordBoundary.ReplaceAllString(strings.TrimSpace(slug), " "))
	for i, word := range words {
		words[i] = strings.ToUpper(word[:1]) + word[1:]
	}
	return strings.Join(words, " ")
}
