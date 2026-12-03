package cmd

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/Swkratis210204/research-cli/internal/arxiv"
	"github.com/Swkratis210204/research-cli/internal/output"
	"github.com/spf13/cobra"
)

// maxConcurrent limits parallel requests; arxiv asks clients not to hammer the API
const maxConcurrent = 3

// requestGap is the pause between requests started by each worker slot
const requestGap = 500 * time.Millisecond

// arxivCmd is the "research arxiv" command
var arxivCmd = &cobra.Command{
	Use:   "arxiv [id]",
	Short: "Fetch a paper from arxiv by ID",
	Long: `Fetch metadata and abstract for one or more arxiv papers by ID.

Examples:
  research arxiv 1706.03762                                      fetch and print a single paper
  research arxiv 1706.03762 --fullab                             print full abstract
  research arxiv 1706.03762 --bibtex                             print bibtex citation
  research arxiv 1706.03762 2305.12345                           fetch and print multiple papers
  research arxiv 1706.03762 2305.12345 --bibtex                  print bibtex for multiple papers
  research arxiv 1706.03762 --save ./papers                      save single paper as markdown
  research arxiv 1706.03762 2305.12345 --save ./papers           save multiple papers concurrently
  research arxiv 1706.03762 2305.12345 --save ./papers --bibtex  save multiple papers with bibtex

Notes:
  - all commands support multiple IDs separated by spaces
  - legacy IDs such as hep-th/9901001 are supported
  - version suffixes are stripped automatically (e.g. 1706.03762v2 -> 1706.03762)
  - duplicate IDs in the same command are skipped
  - existing files are never overwritten

Docs & issues: https://github.com/Swkratis210204/research-cli`,
	Args:         cobra.MinimumNArgs(1), // at least one paper ID is required
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		// strip version suffix, validate each ID and drop duplicates
		seen := make(map[string]bool)
		ids := []string{}
		for _, raw := range args {
			id := arxiv.StripVersion(raw)
			if !arxiv.ValidID(id) {
				return fmt.Errorf("invalid arxiv ID: %s (expected format: YYMM.NNNNN or category/NNNNNNN)", id)
			}
			if seen[id] {
				fmt.Fprintf(os.Stderr, "skipping duplicate ID: %s\n", id)
				continue
			}
			seen[id] = true
			ids = append(ids, id)
		}

		// read flags
		bibtex, _ := cmd.Flags().GetBool("bibtex")
		savePath, _ := cmd.Flags().GetString("save")
		fullAbstract, _ := cmd.Flags().GetBool("fullab")

		// work is done concurrently, but results are stored by index so output stays in input order
		results := make([]string, len(ids))
		errs := make([]error, len(ids))

		var task func(id string) (string, error)
		switch {
		case bibtex && savePath == "":
			// --bibtex only: print bibtex for each ID
			task = arxiv.FetchBibtex
		case savePath != "":
			// --save: fetch and save each paper
			task = func(id string) (string, error) {
				p, err := arxiv.FetchPaper(id)
				if err != nil {
					return "", err
				}
				bib := ""
				if bibtex {
					bib, err = arxiv.FetchBibtex(id)
					if err != nil {
						fmt.Fprintf(os.Stderr, "warning: could not fetch bibtex for %s: %v\n", id, err)
					}
				}
				path, saved, err := output.SavePaper(p, savePath, bib)
				if err != nil {
					return "", fmt.Errorf("%s: %w", id, err)
				}
				if !saved {
					return "already exists, skipping: " + path, nil
				}
				return "saved: " + path, nil
			}
		default:
			// default: fetch and print to terminal
			task = func(id string) (string, error) {
				p, err := arxiv.FetchPaper(id)
				if err != nil {
					return "", err
				}
				abstract := p.Abstract
				if !fullAbstract {
					abstract = output.TruncateAbstract(abstract)
				}
				return fmt.Sprintf("Title:     %s\nAuthors:   %s\nPublished: %s\nURL:       %s\n\nAbstract:\n%s\n---",
					p.Title, strings.Join(p.Authors, ", "), p.Published, p.URL, abstract), nil
			}
		}

		var wg sync.WaitGroup
		sem := make(chan struct{}, maxConcurrent)
		for i, id := range ids {
			wg.Add(1)
			sem <- struct{}{}
			go func(i int, id string) {
				defer wg.Done()
				results[i], errs[i] = task(id)
				time.Sleep(requestGap)
				<-sem
			}(i, id)
		}
		wg.Wait()

		failed := 0
		for i := range ids {
			if errs[i] != nil {
				fmt.Fprintln(os.Stderr, "error:", errs[i])
				failed++
				continue
			}
			fmt.Println(results[i])
		}
		if failed > 0 {
			return fmt.Errorf("%d of %d papers failed", failed, len(ids))
		}
		return nil
	},
}

// init registers arxivCmd as a subcommand of rootCmd
func init() {
	rootCmd.AddCommand(arxivCmd)
	arxivCmd.Flags().Bool("bibtex", false, "print bibtex citation (or include it in saved files with --save)")
	arxivCmd.Flags().String("save", "", "save paper as markdown to given path")
	arxivCmd.Flags().Bool("fullab", false, "print the full abstract in terminal")
}
