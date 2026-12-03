package semantic

import (
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/Swkratis210204/research-cli/internal/arxiv"
)

// Sort orders
const (
	SortRelevance = "relevance"
	SortCitations = "citations"
	SortYear      = "year"
)

// Options are the shared flags of search, refs and cite
type Options struct {
	Limit int
	Year  string // "2020" or "2020-2024", empty for no filter
	Sort  string
}

const (
	listFields = "title,year,venue,citationCount,externalIds,authors"
	// search returns at most 100 results per request; relations at most 1000
	searchMax    = 100
	relationsMax = 1000
)

var yearPattern = regexp.MustCompile(`^(\d{4})(?:-(\d{4}))?$`)
var hexID = regexp.MustCompile(`^[0-9a-fA-F]{40}$`)

// ParseYear parses "2020" or "2020-2024" into an inclusive range
func ParseYear(s string) (lo, hi int, err error) {
	m := yearPattern.FindStringSubmatch(s)
	if m == nil {
		return 0, 0, fmt.Errorf("invalid --year %q (expected 2020 or 2020-2024)", s)
	}
	lo, _ = strconv.Atoi(m[1])
	hi = lo
	if m[2] != "" {
		hi, _ = strconv.Atoi(m[2])
	}
	if lo > hi {
		return 0, 0, fmt.Errorf("invalid --year %q (start is after end)", s)
	}
	return lo, hi, nil
}

// Validate checks the options; allowRelevance is true only for search
func (o Options) Validate(allowRelevance bool) error {
	if o.Limit < 1 {
		return fmt.Errorf("--limit must be at least 1")
	}
	if o.Year != "" {
		if _, _, err := ParseYear(o.Year); err != nil {
			return err
		}
	}
	switch o.Sort {
	case SortCitations, SortYear:
	case SortRelevance:
		if !allowRelevance {
			return fmt.Errorf("--sort relevance is only available for search (use citations or year)")
		}
	default:
		return fmt.Errorf("invalid --sort %q (expected relevance, citations or year)", o.Sort)
	}
	return nil
}

// SortPapers sorts in place; papers with an unknown year go last when sorting by year
func SortPapers(ps []Paper, by string) {
	switch by {
	case SortCitations:
		sort.SliceStable(ps, func(i, j int) bool { return ps[i].Citations > ps[j].Citations })
	case SortYear:
		sort.SliceStable(ps, func(i, j int) bool {
			if ps[i].Year == 0 || ps[j].Year == 0 {
				return ps[i].Year != 0 && ps[j].Year == 0
			}
			return ps[i].Year > ps[j].Year
		})
	}
}

// Search finds papers matching query
func Search(query string, o Options) ([]Paper, error) {
	// relevance order comes from the API; other orders need a larger pool to sort client-side
	fetch := o.Limit
	if o.Sort != SortRelevance {
		fetch = searchMax
	}
	if fetch > searchMax {
		fetch = searchMax
	}

	q := url.Values{}
	q.Set("query", query)
	q.Set("limit", strconv.Itoa(fetch))
	q.Set("fields", listFields)
	if o.Year != "" {
		q.Set("year", o.Year)
	}

	var res struct {
		Data []rawPaper `json:"data"`
	}
	if err := getJSON("/paper/search?"+q.Encode(), &res); err != nil {
		return nil, err
	}

	papers := make([]Paper, 0, len(res.Data))
	for _, r := range res.Data {
		papers = append(papers, r.toPaper())
	}
	SortPapers(papers, o.Sort)
	if len(papers) > o.Limit {
		papers = papers[:o.Limit]
	}
	return papers, nil
}

// ResolveID turns an arxiv ID, DOI, Semantic Scholar ID or paper title into an API paper ID
func ResolveID(arg string) (string, error) {
	arg = strings.TrimSpace(arg)
	if id := arxiv.StripVersion(arg); arxiv.ValidID(id) {
		return "ARXIV:" + id, nil
	}
	if strings.HasPrefix(arg, "10.") && strings.Contains(arg, "/") {
		return "DOI:" + arg, nil
	}
	if hexID.MatchString(arg) {
		return arg, nil
	}

	// otherwise treat it as a title
	q := url.Values{}
	q.Set("query", arg)
	q.Set("fields", "title")
	var res struct {
		Data []rawPaper `json:"data"`
	}
	if err := getJSON("/paper/search/match?"+q.Encode(), &res); err != nil {
		if err == ErrNotFound {
			return "", fmt.Errorf("no paper found matching %q", arg)
		}
		return "", err
	}
	if len(res.Data) == 0 {
		return "", fmt.Errorf("no paper found matching %q", arg)
	}
	return res.Data[0].PaperID, nil
}

// GetPaper returns the full details of one paper (arxiv ID, DOI, Semantic Scholar ID or title)
func GetPaper(arg string) (*Paper, error) {
	id, err := ResolveID(arg)
	if err != nil {
		return nil, err
	}
	fields := listFields + ",influentialCitationCount,abstract,tldr,openAccessPdf"
	var r rawPaper
	if err := getJSON("/paper/"+id+"?fields="+fields, &r); err != nil {
		if err == ErrNotFound {
			return nil, fmt.Errorf("no paper found for: %s", arg)
		}
		return nil, err
	}
	p := r.toPaper()
	return &p, nil
}

// References returns the papers the given paper cites (older work)
// The bool is true when there were more entries than the one batch examined.
func References(arg string, o Options) ([]Paper, bool, error) {
	return relations(arg, "references", "citedPaper", o)
}

// Citations returns the papers that cite the given paper (newer work).
// The bool is true when there were more citations than the one batch examined,
// so the year filter and sort only cover that batch.
func Citations(arg string, o Options) ([]Paper, bool, error) {
	return relations(arg, "citations", "citingPaper", o)
}

// relations fetches one batch (up to relationsMax), then filters by year and
// sorts client-side, because these endpoints support neither
func relations(arg, endpoint, key string, o Options) ([]Paper, bool, error) {
	id, err := ResolveID(arg)
	if err != nil {
		return nil, false, err
	}

	q := url.Values{}
	q.Set("limit", strconv.Itoa(relationsMax))
	q.Set("fields", listFields)
	var res struct {
		Next *int                  `json:"next"`
		Data []map[string]rawPaper `json:"data"`
	}
	if err := getJSON(fmt.Sprintf("/paper/%s/%s?%s", id, endpoint, q.Encode()), &res); err != nil {
		if err == ErrNotFound {
			return nil, false, fmt.Errorf("no paper found for: %s", arg)
		}
		return nil, false, err
	}

	lo, hi := 0, 0
	if o.Year != "" {
		lo, hi, _ = ParseYear(o.Year)
	}

	papers := make([]Paper, 0, len(res.Data))
	for _, item := range res.Data {
		r, ok := item[key]
		if !ok || r.Title == "" { // the API returns empty entries for unresolved references
			continue
		}
		p := r.toPaper()
		if o.Year != "" && (p.Year < lo || p.Year > hi) {
			continue
		}
		papers = append(papers, p)
	}
	SortPapers(papers, o.Sort)
	if len(papers) > o.Limit {
		papers = papers[:o.Limit]
	}
	return papers, res.Next != nil, nil
}
