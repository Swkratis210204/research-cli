package cmd

import (
	"fmt"
	"os"

	"github.com/Swkratis210204/research-cli/internal/output"
	"github.com/Swkratis210204/research-cli/internal/semantic"
	"github.com/spf13/cobra"
)

const scholarNotes = `
Flags:
  --limit N                          number of results (default 10)
  --year 2020 | 2020-2024            only papers published in that year or range
  --sort relevance|citations|year    order of results (year = newest first)

Set SEMANTIC_SCHOLAR_API_KEY to use a free API key and avoid rate limits.

Docs & issues: https://github.com/Swkratis210204/research-cli`

// addListFlags registers the flags shared by search, refs and cite
func addListFlags(c *cobra.Command, defaultSort string) {
	c.Flags().Int("limit", 10, "number of results")
	c.Flags().String("year", "", "only papers from this year (2020) or range (2020-2024)")
	c.Flags().String("sort", defaultSort, "sort by relevance, citations or year")
}

func readOptions(c *cobra.Command, allowRelevance bool) (semantic.Options, error) {
	limit, _ := c.Flags().GetInt("limit")
	year, _ := c.Flags().GetString("year")
	sortBy, _ := c.Flags().GetString("sort")
	o := semantic.Options{Limit: limit, Year: year, Sort: sortBy}
	return o, o.Validate(allowRelevance)
}

func printList(papers []semantic.Paper) {
	if len(papers) == 0 {
		fmt.Println("no papers found")
		return
	}
	fmt.Println(output.FormatPaperList(papers))
}

var searchCmd = &cobra.Command{
	Use:   "search <query>",
	Short: "Search papers on Semantic Scholar",
	Long: `Search papers by topic or keywords and list the best matches.

Examples:
  research search "graph neural networks"
  research search "diffusion models" --year 2023-2026
  research search "reinforcement learning" --sort citations --limit 5
` + scholarNotes,
	Args:         cobra.MinimumNArgs(1),
	SilenceUsage: true,
	RunE: func(c *cobra.Command, args []string) error {
		o, err := readOptions(c, true)
		if err != nil {
			return err
		}
		papers, err := semantic.Search(joinArgs(args), o)
		if err != nil {
			return err
		}
		printList(papers)
		return nil
	},
}

var refsCmd = &cobra.Command{
	Use:   "refs <paper>",
	Short: "List the papers a paper builds on (its references)",
	Long: `List the older papers a paper cites. <paper> can be an arxiv ID, a DOI or a title.

Examples:
  research refs 1706.03762
  research refs 1706.03762 --sort year --limit 5
` + scholarNotes,
	Args:         cobra.MinimumNArgs(1),
	SilenceUsage: true,
	RunE: func(c *cobra.Command, args []string) error {
		o, err := readOptions(c, false)
		if err != nil {
			return err
		}
		papers, partial, err := semantic.References(joinArgs(args), o)
		if err != nil {
			return err
		}
		printList(papers)
		warnPartial(partial, "references")
		return nil
	},
}

var citeCmd = &cobra.Command{
	Use:   "cite <paper>",
	Short: "List the papers that build on a paper (its citations)",
	Long: `List the newer papers that cite a paper. <paper> can be an arxiv ID, a DOI or a title.

Examples:
  research cite 1706.03762
  research cite 1706.03762 --year 2023 --sort citations
` + scholarNotes,
	Args:         cobra.MinimumNArgs(1),
	SilenceUsage: true,
	RunE: func(c *cobra.Command, args []string) error {
		o, err := readOptions(c, false)
		if err != nil {
			return err
		}
		papers, partial, err := semantic.Citations(joinArgs(args), o)
		if err != nil {
			return err
		}
		printList(papers)
		warnPartial(partial, "citations")
		return nil
	},
}

var paperCmd = &cobra.Command{
	Use:   "paper <id or title>",
	Short: "Show details for one paper from Semantic Scholar",
	Long: `Show TL;DR, citation counts, venue, PDF link and abstract for one paper.
<id or title> can be an arxiv ID, a DOI, a Semantic Scholar ID or a title.

Examples:
  research paper 1706.03762
  research paper 1706.03762 --fullab
  research paper "Attention Is All You Need"

Set SEMANTIC_SCHOLAR_API_KEY to use a free API key and avoid rate limits.

Docs & issues: https://github.com/Swkratis210204/research-cli`,
	Args:         cobra.MinimumNArgs(1),
	SilenceUsage: true,
	RunE: func(c *cobra.Command, args []string) error {
		full, _ := c.Flags().GetBool("fullab")
		p, err := semantic.GetPaper(joinArgs(args))
		if err != nil {
			return err
		}
		fmt.Println(output.FormatPaperDetail(p, full))
		return nil
	},
}

// warnPartial tells the user that --year and --sort only covered the first batch of a long list
func warnPartial(partial bool, what string) {
	if partial {
		fmt.Fprintf(os.Stderr, "note: this paper has more %s than the first 1000 examined; --year, --sort and --limit apply only to those, so results may be incomplete\n", what)
	}
}

// joinArgs lets queries and titles be typed without quotes
func joinArgs(args []string) string {
	s := ""
	for i, a := range args {
		if i > 0 {
			s += " "
		}
		s += a
	}
	return s
}

func init() {
	rootCmd.AddCommand(searchCmd, refsCmd, citeCmd, paperCmd)
	addListFlags(searchCmd, semantic.SortRelevance)
	addListFlags(refsCmd, semantic.SortCitations)
	addListFlags(citeCmd, semantic.SortCitations)
	paperCmd.Flags().Bool("fullab", false, "print the full abstract in terminal")
}
