package arxiv

import (
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// client is shared by all requests so that a hung connection cannot block forever
var client = &http.Client{Timeout: 30 * time.Second}

// versionSuffix matches a trailing version such as "v2"
var versionSuffix = regexp.MustCompile(`v\d+$`)

// these are the XML structs that match the arxiv API response format
type feed struct {
	Entries []entry `xml:"entry"`
}

type entry struct {
	Title     string   `xml:"title"`
	Abstract  string   `xml:"summary"`
	Published string   `xml:"published"`
	Authors   []author `xml:"author"`
	ID        string   `xml:"id"`
}

type author struct {
	Name string `xml:"name"`
}

// get performs a GET request and returns the body, translating network and status errors
func get(url string) ([]byte, error) {
	resp, err := client.Get(url)
	if err != nil {
		msg := err.Error()
		if strings.Contains(msg, "no such host") ||
			strings.Contains(msg, "connection refused") ||
			strings.Contains(msg, "dial") {
			return nil, fmt.Errorf("no internet connection or arxiv is unreachable")
		}
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("arxiv returned an error (status %d), try again later", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}
	return body, nil
}

// FetchPaper calls the arxiv API and returns a Paper struct
func FetchPaper(id string) (*Paper, error) {
	body, err := get(fmt.Sprintf("https://export.arxiv.org/api/query?id_list=%s", id))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", id, err)
	}

	var f feed
	if err := xml.Unmarshal(body, &f); err != nil {
		return nil, fmt.Errorf("%s: failed to parse response: %w", id, err)
	}

	// arxiv reports some bad IDs as a 200 response with a single "Error" entry
	if len(f.Entries) == 0 || strings.Contains(f.Entries[0].ID, "/api/errors") {
		return nil, fmt.Errorf("no paper found for ID: %s", id)
	}

	e := f.Entries[0]

	authors := make([]string, len(e.Authors))
	for i, a := range e.Authors {
		authors[i] = a.Name
	}

	published := strings.TrimSpace(e.Published)
	if len(published) >= 10 {
		published = published[:10]
	}

	return &Paper{
		ID:        id,
		Title:     collapseSpace(e.Title),
		Authors:   authors,
		Abstract:  collapseSpace(e.Abstract),
		Published: published,
		URL:       fmt.Sprintf("https://arxiv.org/abs/%s", id),
	}, nil
}

// FetchBibtex fetches the bibtex citation for a paper from arxiv
func FetchBibtex(id string) (string, error) {
	body, err := get(fmt.Sprintf("https://arxiv.org/bibtex/%s", id))
	if err != nil {
		return "", fmt.Errorf("%s: %w", id, err)
	}
	bib := strings.TrimSpace(string(body))
	if !strings.HasPrefix(bib, "@") {
		return "", fmt.Errorf("%s: arxiv did not return a bibtex entry", id)
	}
	return bib, nil
}

// collapseSpace trims the string and replaces runs of whitespace (including the
// hard line breaks arxiv puts in abstracts) with a single space
func collapseSpace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// idPattern matches new-style (2305.12345) and legacy (hep-th/9901001) arxiv IDs
var idPattern = regexp.MustCompile(`^(\d{4}\.\d{4,5}|[a-z-]+(\.[A-Z]{2})?/\d{7})$`)

// ValidID reports whether id (without version suffix) is a well-formed arxiv ID
func ValidID(id string) bool {
	return idPattern.MatchString(id)
}

// StripVersion removes the version suffix from an arxiv ID
// e.g. "1706.03762v2" -> "1706.03762"
func StripVersion(id string) string {
	return versionSuffix.ReplaceAllString(id, "")
}
