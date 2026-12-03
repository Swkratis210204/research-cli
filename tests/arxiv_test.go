package tests

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/Swkratis210204/research-cli/internal/arxiv"
	"github.com/Swkratis210204/research-cli/internal/output"
)

func TestStripVersion(t *testing.T) {
	cases := map[string]string{
		"1706.03762":       "1706.03762",
		"1706.03762v2":     "1706.03762",
		"hep-th/9901001":   "hep-th/9901001",
		"hep-th/9901001v3": "hep-th/9901001",
	}
	for in, want := range cases {
		if got := arxiv.StripVersion(in); got != want {
			t.Errorf("StripVersion(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestValidID(t *testing.T) {
	valid := []string{"1706.03762", "2305.1234", "hep-th/9901001", "math.GT/0309136"}
	invalid := []string{"", "abc", "1706.037", "1706.037621", "hep-th/99", "1706.03762v2"}
	for _, id := range valid {
		if !arxiv.ValidID(id) {
			t.Errorf("ValidID(%q) = false, want true", id)
		}
	}
	for _, id := range invalid {
		if arxiv.ValidID(id) {
			t.Errorf("ValidID(%q) = true, want false", id)
		}
	}
}

func TestTruncateAbstractRuneSafe(t *testing.T) {
	long := strings.Repeat("é", 600)
	if got := output.TruncateAbstract(long); !utf8.ValidString(got) {
		t.Error("truncation produced invalid UTF-8")
	}
	if short := "short"; output.TruncateAbstract(short) != short {
		t.Error("short abstract should be unchanged")
	}
}

func TestSavePaperFilenameAndNoOverwrite(t *testing.T) {
	dir := t.TempDir()
	p := &arxiv.Paper{ID: "hep-th/9901001", Title: "Attention Is All You Need!", Abstract: "x"}

	path, saved, err := output.SavePaper(p, dir, "")
	if err != nil || !saved {
		t.Fatalf("first save: saved=%v err=%v", saved, err)
	}
	if want := filepath.Join(dir, "hep-th_9901001_attention_is_all_you_need.md"); path != want {
		t.Errorf("path = %q, want %q", path, want)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("file missing: %v", err)
	}

	if _, saved, _ := output.SavePaper(p, dir, ""); saved {
		t.Error("second save should skip existing file")
	}
}
