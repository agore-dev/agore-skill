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
const maxClawhubMultipartBytes = 4 << 20
// ClawhubRequest is part of the public package API.
type ClawhubRequest struct {
	Root, SkillDir               string
	Exclude                      []string
	Version, Slug, ChangelogPath string
}
// ClawhubPublisher is part of the public package API.
type ClawhubPublisher struct {
	Client  *http.Client
	APIBase string
	Token   string
}
// NewClawhubPublisher is part of the public package API.
func NewClawhubPublisher(token string) *ClawhubPublisher {
	return &ClawhubPublisher{Client: http.DefaultClient, APIBase: "https://clawhub.ai", Token: token}
}
// Publish is part of the public package API.
func (p *ClawhubPublisher) Publish(ctx context.Context, req ClawhubRequest) error {
	if strings.TrimSpace(req.SkillDir) == "" || strings.TrimSpace(req.Version) == "" {
		return fmt.Errorf("clawhub publisher: skill directory and version are required")
	}
	if strings.TrimSpace(p.Token) == "" {
		return fmt.Errorf("clawhub publisher: CLAWHUB_TOKEN is not set")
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
	payload, err := json.Marshal(map[string]any{
		"slug": slug, "displayName": clawhubDisplayName(slug), "version": strings.TrimPrefix(req.Version, "v"),
		"changelog": changelog, "acceptLicenseTerms": true, "tags": []string{"latest"},
	})
	if err != nil {
		return err
	}
	root := req.Root
	if root == "" {
		root = filepath.Dir(req.SkillDir)
	}
	files, err := collectBundleFilesFrom(root, req.SkillDir, filepath.Join(root, "dist"), req.Exclude)
	if err != nil {
		return fmt.Errorf("clawhub publisher: %w", err)
	}
	total := int64(len(payload))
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
	base := strings.TrimRight(p.APIBase, "/")
	if base == "" {
		base = "https://clawhub.ai"
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/api/v1/skills", pr)
	if err != nil {
		_ = pr.Close()
		return err
	}
	httpReq.Header.Set("Authorization", "Bearer "+p.Token)
	httpReq.Header.Set("Content-Type", writer.FormDataContentType())
	client := p.Client
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(httpReq)
	_ = pr.Close()
	if err != nil {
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
var clawhubWordBoundary = regexp.MustCompile(`[-_]+`)
func clawhubDisplayName(slug string) string {
	words := strings.Fields(clawhubWordBoundary.ReplaceAllString(strings.TrimSpace(slug), " "))
	for i, word := range words {
		words[i] = strings.ToUpper(word[:1]) + word[1:]
	}
	return strings.Join(words, " ")
}
