package release

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const publisherTimeout = 60 * time.Second

func newPublisherClient() *http.Client {
	transport := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           (&net.Dialer{Timeout: 15 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          50,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}
	return newPublisherClientWithTransport(transport)
}

func newPublisherClientWithTransport(transport http.RoundTripper) *http.Client {
	return &http.Client{
		Timeout:   publisherTimeout,
		Transport: transport,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return errors.New("redirects are disabled for release publishers")
		},
	}
}

func resolveClient(client, fallback *http.Client) *http.Client {
	if client != nil {
		return client
	}
	if fallback != nil {
		return fallback
	}
	return newPublisherClient()
}

func isLocalHost(host string) bool {
	host = strings.ToLower(strings.Trim(host, "[]"))
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}

// validateAPIBase requires HTTPS for publisher endpoints, allowing local test
// servers and explicitly injected clients.
func validateAPIBase(raw string, client, defaultClient *http.Client) (string, error) {
	base := strings.TrimRight(strings.TrimSpace(raw), "/")
	if base == "" {
		return "", errors.New("publisher API base is required")
	}
	parsed, err := url.Parse(base)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return "", fmt.Errorf("invalid publisher API base %q", raw)
	}
	if parsed.Scheme == "https" {
		return base, nil
	}
	if isLocalHost(parsed.Hostname()) {
		return base, nil
	}
	injected := client != nil && (defaultClient == nil || client != defaultClient)
	if parsed.Scheme == "http" && injected {
		return base, nil
	}
	return "", fmt.Errorf("publisher API base %q must use https://", base)
}
