package release

import (
	"fmt"
	"net/http"
	"strings"
)

// apiError renders a failed API response as an error: the action, the HTTP
// status and the plain-text body, with the Retry-After header surfaced on
// rate-limit responses.
func apiError(action string, resp *http.Response, body []byte) error {
	detail := strings.TrimSpace(string(body))
	if resp.StatusCode == http.StatusTooManyRequests {
		if retryAfter := strings.TrimSpace(resp.Header.Get("Retry-After")); retryAfter != "" {
			return fmt.Errorf("%s: rate limited, retry after %ss: %s", action, retryAfter, detail)
		}
	}
	return fmt.Errorf("%s: %s: %s", action, resp.Status, detail)
}
