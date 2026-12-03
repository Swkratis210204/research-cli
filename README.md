# research-cli

> Version 1.1

A personal research assistant CLI built in Go. Find, read, cite, and save academic papers from arxiv and Semantic Scholar without leaving the terminal.

---

## Installation

```bash
go install github.com/Swkratis210204/research-cli@latest
```

Requires Go 1.27+

---

## Commands

| Command | Source | What it does |
| --- | --- | --- |
| `research arxiv <id>...` | arxiv | Fetch, cite and save papers by arxiv ID |
| `research search <query>` | Semantic Scholar | Find papers by topic or keywords |
| `research paper <id or title>` | Semantic Scholar | Details for one paper: TL;DR, citations, PDF link |
| `research refs <paper>` | Semantic Scholar | Older papers a paper builds on (its references) |
| `research cite <paper>` | Semantic Scholar | Newer papers that build on a paper (its citations) |

---

### `research arxiv <id>`

Fetch metadata and abstract for one or more arxiv papers by ID.

```bash
# fetch and print a single paper
research arxiv 1706.03762

# print full abstract
research arxiv 1706.03762 --fullab

# print bibtex citation
research arxiv 1706.03762 --bibtex

# fetch and print multiple papers
research arxiv 1706.03762 2305.12345

# print bibtex for multiple papers
research arxiv 1706.03762 2305.12345 --bibtex

# save single paper as markdown
research arxiv 1706.03762 --save ./papers

# save multiple papers concurrently
research arxiv 1706.03762 2305.12345 --save ./papers

# save multiple papers with bibtex included
research arxiv 1706.03762 2305.12345 --save ./papers --bibtex

# legacy IDs work too
research arxiv hep-th/9901001
```

#### Flags

| Flag | Description |
| --- | --- |
| `--bibtex` | Print or include bibtex citation |
| `--save <path>` | Save paper(s) as markdown to given folder |
| `--fullab` | Print the full abstract in terminal |

#### Saved file format

Each paper is saved as a separate markdown file named:
```
<id>_<slugified_title>.md
e.g. 1706.03762_attention_is_all_you_need.md
```

The file contains title, authors, published date, URL, full abstract, and optionally the bibtex citation.

---

### `research search <query>`

Search papers by topic or keywords and list the best matches with year, authors, citation count and arxiv ID (or DOI).

```bash
research search "graph neural networks"
research search "diffusion models" --year 2023-2026
research search "reinforcement learning" --sort citations --limit 5
```

Use an arxiv ID from the results with `research arxiv` to save the paper.

### `research paper <id or title>`

Show details for one paper: TL;DR, citation and influential-citation counts, venue, open-access PDF link and abstract. The argument can be an arxiv ID, a DOI, a Semantic Scholar ID or a title.

```bash
research paper 1706.03762
research paper 1706.03762 --fullab
research paper "Attention Is All You Need"
```

The abstract is truncated by default; `--fullab` prints it in full.

### `research refs <paper>` and `research cite <paper>`

`refs` lists the **older** papers a paper builds on. `cite` lists the **newer** papers that build on it. `<paper>` can be an arxiv ID, a DOI or a title.

```bash
research refs 1706.03762 --sort year --limit 5
research cite 1706.03762 --sort citations
```

#### Flags shared by `search`, `refs` and `cite`

| Flag | Description |
| --- | --- |
| `--limit N` | Number of results (default 10) |
| `--year 2020` or `--year 2020-2024` | Only papers published in that year or range |
| `--sort relevance\|citations\|year` | Order of results; `year` is newest first. `relevance` is the default for `search` and only available there; `refs` and `cite` default to `citations` |

> **Limitation:** for `refs` and `cite`, the API returns at most the first 1000 entries, and `--year`, `--sort` and `--limit` apply only to those. For very highly cited papers, `cite` results may be incomplete; the command prints a note when this happens.

#### Rate limits and API key

Semantic Scholar's free API is shared and rate limited. Requests are retried automatically, but if you see a rate-limit error, wait a moment or get a free API key from [semanticscholar.org/product/api](https://www.semanticscholar.org/product/api) and set it:

```bash
# bash / zsh
export SEMANTIC_SCHOLAR_API_KEY=your-key

# PowerShell
$env:SEMANTIC_SCHOLAR_API_KEY = "your-key"
```

---

## Notes

- **arxiv commands support multiple IDs** separated by spaces
- **Version suffixes** are stripped automatically — `1706.03762v2` is treated as `1706.03762`
- **Duplicate IDs** in the same command are skipped automatically
- **Existing files** are never overwritten — if a file already exists it is skipped
- **Save path** is created automatically if it does not exist
- **Abstracts** are truncated in the terminal by default — use `--fullab` to print in full or `--save` to get the full abstract in the file
- **Multiple papers** are fetched concurrently (at most 3 at a time) and printed in the order given
- **Errors** go to stderr and the command exits with a non-zero code if anything failed

---

## Tests

```bash
go test ./...
```

Tests live in the [tests/](tests/) folder.

---

## Roadmap

- `research explain <concept>` — LLM explanation via Ollama
- `research save <note>` — save a quick research note
- `research compare <id> --mine <path>` — compare a paper to your own work
- Ollama summarization of papers
- `research similar <paper>` — recommendations via Semantic Scholar

---

## Built with

- [Go](https://go.dev/)
- [Cobra](https://github.com/spf13/cobra)
- [arxiv API](https://arxiv.org/help/api)
- [Semantic Scholar API](https://www.semanticscholar.org/product/api)

---

## Author

Sokratis-Vissarion Giannoutsos — [github.com/Swkratis210204](https://github.com/Swkratis210204)

## Contributing & Issues

Found a bug or have a feature request? Open an issue on GitHub:
https://github.com/Swkratis210204/research-cli/issues

## License

MIT License — see [LICENSE](LICENSE) for details.
