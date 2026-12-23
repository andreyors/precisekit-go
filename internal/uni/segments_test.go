package uni

import (
	"bufio"
	"encoding/json"
	"os"
	"slices"
	"testing"
)

// segmented is one string and how Node's Intl.Segmenter splits it.
type segmented struct {
	Input     string   `json:"input"`
	Graphemes []string `json:"graphemes"`
	Words     []string `json:"words"`
	WordLike  []bool   `json:"wordLike"`
}

func TestSegmentsMatchNode(t *testing.T) {
	t.Run("given random mixtures recorded from Node, when split, then clusters, words and word status agree", func(t *testing.T) {
		f, err := os.Open("testdata/segments.jsonl")
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		lines := bufio.NewScanner(f)
		rows, failed := 0, 0
		for lines.Scan() {
			var row segmented
			if err := json.Unmarshal(lines.Bytes(), &row); err != nil {
				t.Fatal(err)
			}
			rows++
			clusters := split(row.Input)
			segments, like := words(row.Input)
			if slices.Equal(clusters, row.Graphemes) && slices.Equal(segments, row.Words) && slices.Equal(like, row.WordLike) {
				continue
			}
			if failed++; failed <= 25 {
				t.Errorf("%+q: clusters %+q want %+q; words %+q %v want %+q %v", row.Input, clusters, row.Graphemes, segments, like, row.Words, row.WordLike)
			}
		}
		if rows != 4000 || failed > 0 {
			t.Errorf("%d rows, %d failures", rows, failed)
		}
	})
}
