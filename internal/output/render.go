package output

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/Swkratis210204/research-cli/internal/arxiv"
	"github.com/Swkratis210204/research-cli/internal/semantic"
)

// threshold for abstract truncation in terminal
const abstractThreshold = 500

// truncateAbstract truncates the abstract if it exceeds the threshold
func TruncateAbstract(abstract string) string {
	runes := []rune(abstract)
	if len(runes) <= abstractThreshold {
		return abstract
	}
	return string(runes[:abstractThreshold]) + "...\n(use --fullab to read the full abstract)"
}

// slugify converts a title to a filename-safe string
// e.g. "Attention Is All You Need" -> "attention_is_all_you_need"
func slugify(title string) string {
	// lowercase
	s := strings.ToLower(title)
	// replace spaces with underscores
	s = strings.ReplaceAll(s, " ", "_")
	// remove any character that is not a letter, number or underscore
	reg := regexp.MustCompile(`[^\w]`)
	s = reg.ReplaceAllString(s, "")
	return s
}

// SavePaper saves a paper as a markdown file to the given path
// if bibtex is provided it is included in the file
// It returns the file path and whether a new file was written (false if it already existed).
func SavePaper(paper *arxiv.Paper, dir string, bibtex string) (string, bool, error) {
	// create the directory if it doesn't exist
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", false, fmt.Errorf("failed to create directory: %w", err)
	}

	// build the filename: <id>_<slugified_title>.md
	// legacy IDs contain "/" which is not valid in a filename
	safeID := strings.ReplaceAll(paper.ID, "/", "_")
	filename := fmt.Sprintf("%s_%s.md", safeID, slugify(paper.Title))
	fullPath := filepath.Join(dir, filename)

	// check if file already exists
	if _, err := os.Stat(fullPath); err == nil {
		return fullPath, false, nil
	}

	// build the markdown content
	content := fmt.Sprintf(`# %s

**Authors:** %s
**Published:** %s
**URL:** %s

## Abstract

%s
`,
		paper.Title,
		strings.Join(paper.Authors, ", "),
		paper.Published,
		paper.URL,
		paper.Abstract,
	)

	// append bibtex if provided
	if bibtex != "" {
		content += fmt.Sprintf("\n## Citation\n\n```bibtex\n%s\n```\n", bibtex)
	}

	// write the file
	if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
		return "", false, fmt.Errorf("failed to save paper: %w", err)
	}

	return fullPath, true, nil
}

// FormatPaperList renders a numbered list of Semantic Scholar results
func FormatPaperList(papers []semantic.Paper) string {
	var b strings.Builder
	for i, p := range papers {
		year := "n.d."
		if p.Year != 0 {
			year = fmt.Sprint(p.Year)
		}
		fmt.Fprintf(&b, "%d. %s (%s) — %s\n", i+1, p.Title, year, shortAuthors(p.Authors))
		meta := fmt.Sprintf("cited by %d", p.Citations)
		if p.Venue != "" {
			meta += " · " + p.Venue
		}
		fmt.Fprintf(&b, "   %s\n", meta)
		switch {
		case p.ArxivID != "":
			fmt.Fprintf(&b, "   arXiv: %s\n", p.ArxivID)
		case p.DOI != "":
			fmt.Fprintf(&b, "   DOI: %s\n", p.DOI)
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

// FormatPaperDetail renders one Semantic Scholar paper; the abstract is truncated unless full is true
func FormatPaperDetail(p *semantic.Paper, full bool) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Title:      %s\n", p.Title)
	fmt.Fprintf(&b, "Authors:    %s\n", strings.Join(p.Authors, ", "))
	if p.Year != 0 {
		fmt.Fprintf(&b, "Year:       %d\n", p.Year)
	}
	if p.Venue != "" {
		fmt.Fprintf(&b, "Venue:      %s\n", p.Venue)
	}
	fmt.Fprintf(&b, "Citations:  %d (%d influential)\n", p.Citations, p.Influential)
	if p.ArxivID != "" {
		fmt.Fprintf(&b, "arXiv:      %s\n", p.ArxivID)
	}
	if p.DOI != "" {
		fmt.Fprintf(&b, "DOI:        %s\n", p.DOI)
	}
	if p.OpenAccessPDF != "" {
		fmt.Fprintf(&b, "PDF:        %s\n", p.OpenAccessPDF)
	}
	if p.TLDR != "" {
		fmt.Fprintf(&b, "\nTL;DR:\n%s\n", p.TLDR)
	}
	if p.Abstract != "" {
		abstract := strings.Join(strings.Fields(p.Abstract), " ")
		if !full {
			abstract = TruncateAbstract(abstract)
		}
		fmt.Fprintf(&b, "\nAbstract:\n%s\n", abstract)
	}
	return strings.TrimRight(b.String(), "\n")
}

// shortAuthors lists up to three authors, then "et al."
func shortAuthors(a []string) string {
	switch {
	case len(a) == 0:
		return "unknown authors"
	case len(a) <= 3:
		return strings.Join(a, ", ")
	}
	return strings.Join(a[:3], ", ") + ", et al."
}
