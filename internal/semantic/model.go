package semantic

// Paper holds the metadata for a paper from Semantic Scholar
type Paper struct {
	PaperID       string
	Title         string
	Authors       []string
	Year          int // 0 if unknown
	Venue         string
	Citations     int
	Influential   int
	ArxivID       string // empty if the paper is not on arxiv
	DOI           string // empty if unknown
	Abstract      string
	TLDR          string
	OpenAccessPDF string
}

// raw JSON shapes returned by the Graph API
type rawPaper struct {
	PaperID                  string                 `json:"paperId"`
	Title                    string                 `json:"title"`
	Year                     *int                   `json:"year"`
	Venue                    string                 `json:"venue"`
	CitationCount            int                    `json:"citationCount"`
	InfluentialCitationCount int                    `json:"influentialCitationCount"`
	ExternalIDs              map[string]interface{} `json:"externalIds"`
	Authors                  []struct {
		Name string `json:"name"`
	} `json:"authors"`
	Abstract *string `json:"abstract"`
	TLDR     *struct {
		Text string `json:"text"`
	} `json:"tldr"`
	OpenAccessPDF *struct {
		URL string `json:"url"`
	} `json:"openAccessPdf"`
}

func (r rawPaper) toPaper() Paper {
	p := Paper{
		PaperID:     r.PaperID,
		Title:       r.Title,
		Venue:       r.Venue,
		Citations:   r.CitationCount,
		Influential: r.InfluentialCitationCount,
	}
	if r.Year != nil {
		p.Year = *r.Year
	}
	for _, a := range r.Authors {
		p.Authors = append(p.Authors, a.Name)
	}
	if s, ok := r.ExternalIDs["ArXiv"].(string); ok {
		p.ArxivID = s
	}
	if s, ok := r.ExternalIDs["DOI"].(string); ok {
		p.DOI = s
	}
	if r.Abstract != nil {
		p.Abstract = *r.Abstract
	}
	if r.TLDR != nil {
		p.TLDR = r.TLDR.Text
	}
	if r.OpenAccessPDF != nil {
		p.OpenAccessPDF = r.OpenAccessPDF.URL
	}
	return p
}
