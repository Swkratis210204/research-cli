package semantic

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"
)

const baseURL = "https://api.semanticscholar.org/graph/v1"

// APIKeyEnv is the optional environment variable holding a Semantic Scholar API key.
// Without a key the API is shared and rate limited.
const APIKeyEnv = "SEMANTIC_SCHOLAR_API_KEY"

// maxRetries is how many times a rate-limited (429) request is retried
const maxRetries = 5

// ErrNotFound is returned when the API answers 404
var ErrNotFound = errors.New("not found")

var client = &http.Client{Timeout: 30 * time.Second}

// getJSON performs a GET against the Graph API and decodes the JSON body into out.
// Rate-limited requests are retried with backoff.
func getJSON(path string, out interface{}) error {
	req, err := http.NewRequest(http.MethodGet, baseURL+path, nil)
	if err != nil {
		return err
	}
	if key := os.Getenv(APIKeyEnv); key != "" {
		req.Header.Set("x-api-key", key)
	}

	wait := 2 * time.Second
	for attempt := 0; ; attempt++ {
		resp, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("request failed (no internet connection or semantic scholar is unreachable): %w", err)
		}
		body, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			return fmt.Errorf("failed to read response: %w", readErr)
		}

		switch resp.StatusCode {
		case http.StatusOK:
			if err := json.Unmarshal(body, out); err != nil {
				return fmt.Errorf("failed to parse response: %w", err)
			}
			return nil
		case http.StatusNotFound:
			return ErrNotFound
		case http.StatusTooManyRequests:
			if attempt >= maxRetries {
				return fmt.Errorf("semantic scholar rate limit reached; wait a moment and retry, or set %s to a free API key", APIKeyEnv)
			}
			if s, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil && s > 0 && s <= 30 {
				wait = time.Duration(s) * time.Second
			}
			fmt.Fprintf(os.Stderr, "rate limited by semantic scholar, retrying in %s (%d/%d)...\n", wait, attempt+1, maxRetries)
			time.Sleep(wait)
			if wait < 8*time.Second {
				wait *= 2
			}
		default:
			return fmt.Errorf("semantic scholar returned an error (status %d), try again later", resp.StatusCode)
		}
	}
}
