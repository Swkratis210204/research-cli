package tests

import (
	"testing"

	"github.com/Swkratis210204/research-cli/internal/output"
	"github.com/Swkratis210204/research-cli/internal/semantic"
)

func TestParseYear(t *testing.T) {
	lo, hi, err := semantic.ParseYear("2020")
	if err != nil || lo != 2020 || hi != 2020 {
		t.Errorf("single year: %d %d %v", lo, hi, err)
	}
	lo, hi, err = semantic.ParseYear("2020-2024")
	if err != nil || lo != 2020 || hi != 2024 {
		t.Errorf("range: %d %d %v", lo, hi, err)
	}
	for _, bad := range []string{"", "20", "2024-2020", "abcd", "2020-"} {
		if _, _, err := semantic.ParseYear(bad); err == nil {
			t.Errorf("ParseYear(%q) should fail", bad)
		}
	}
}

func TestOptionsValidate(t *testing.T) {
	ok := semantic.Options{Limit: 5, Sort: semantic.SortCitations, Year: "2020-2024"}
	if err := ok.Validate(false); err != nil {
		t.Errorf("valid options rejected: %v", err)
	}
	if err := (semantic.Options{Limit: 5, Sort: semantic.SortRelevance}).Validate(false); err == nil {
		t.Error("relevance should be rejected for refs/cite")
	}
	if err := (semantic.Options{Limit: 5, Sort: semantic.SortRelevance}).Validate(true); err != nil {
		t.Errorf("relevance should be allowed for search: %v", err)
	}
	if err := (semantic.Options{Limit: 0, Sort: semantic.SortYear}).Validate(true); err == nil {
		t.Error("limit 0 should be rejected")
	}
	if err := (semantic.Options{Limit: 1, Sort: "bogus"}).Validate(true); err == nil {
		t.Error("unknown sort should be rejected")
	}
}

func TestSortPapers(t *testing.T) {
	ps := []semantic.Paper{
		{Title: "a", Year: 2019, Citations: 5},
		{Title: "b", Year: 0, Citations: 50},
		{Title: "c", Year: 2023, Citations: 10},
	}
	semantic.SortPapers(ps, semantic.SortYear)
	if ps[0].Title != "c" || ps[2].Title != "b" {
		t.Errorf("year sort should be newest first, unknown year last: %v", ps)
	}
	semantic.SortPapers(ps, semantic.SortCitations)
	if ps[0].Title != "b" {
		t.Errorf("citation sort wrong: %v", ps)
	}
}

func TestFormatPaperList(t *testing.T) {
	out := output.FormatPaperList([]semantic.Paper{
		{Title: "T", Year: 2017, Authors: []string{"A", "B", "C", "D"}, Citations: 9, ArxivID: "1706.03762"},
	})
	for _, want := range []string{"1. T (2017)", "A, B, C, et al.", "cited by 9", "arXiv: 1706.03762"} {
		if !contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
