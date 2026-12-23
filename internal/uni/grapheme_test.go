package uni

import (
	"slices"
	"strings"
	"testing"
)

// clusters splits a line of a segmentation test file: "÷ 0020 × 0308 ÷ 0041 ÷".
func clusters(t testing.TB, line string) (want []string) {
	for _, part := range strings.Split(strings.Trim(line, "÷ "), "÷") {
		want = append(want, fromHex(t, strings.ReplaceAll(part, "×", " ")))
	}
	return want
}

func split(s string) (got []string) {
	for s != "" {
		n := GraphemeLen(s)
		if n <= 0 {
			return append(got, "no progress: "+s)
		}
		got, s = append(got, s[:n]), s[n:]
	}
	return got
}

func TestRegionalIndicatorRuns(t *testing.T) {
	t.Run("given five regional indicators, when split, then they pair from the start", func(t *testing.T) {
		got := split("\U0001F1FA\U0001F1F8\U0001F1FA\U0001F1F8\U0001F1FA")
		want := []string{"\U0001F1FA\U0001F1F8", "\U0001F1FA\U0001F1F8", "\U0001F1FA"}
		if !slices.Equal(got, want) {
			t.Errorf("got %+q, want %+q", got, want)
		}
	})
}

func TestGraphemeConformance(t *testing.T) {
	t.Run("given the official test file, when split, then every cluster agrees", func(t *testing.T) {
		rows, failed := 0, 0
		lines(t, "GraphemeBreakTest.txt.gz", func(line string) {
			want := clusters(t, line)
			rows++
			if got := split(strings.Join(want, "")); !slices.Equal(got, want) {
				if failed++; failed < 5 {
					t.Errorf("%s: got %+q, want %+q", line, got, want)
				}
			}
		})
		if rows < 700 || failed > 0 {
			t.Errorf("%d rows, %d failures", rows, failed)
		}
	})
	t.Run("given an empty string or a stray byte, when split, then nothing is lost", func(t *testing.T) {
		if got := GraphemeLen(""); got != 0 {
			t.Errorf("GraphemeLen(\"\") = %d", got)
		}
		if got, want := split("a\xff\u0301"), []string{"a", "\xff\u0301"}; !slices.Equal(got, want) {
			t.Errorf("got %+q, want %+q", got, want)
		}
	})
}
