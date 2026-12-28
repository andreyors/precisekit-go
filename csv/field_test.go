package csv

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// fieldEnd is the old byte-by-byte answer of fieldLen.
func fieldEnd(s string, delimiter rune) int {
	for i, r := range s {
		if r == delimiter || r == '\n' || r == '\r' || r == '"' {
			return i
		}
	}
	return len(s)
}

var delimiters = []rune{',', ';', '\t', 0x7f, 'é', '¦', '€'}

// TestFieldLenBoundaries puts every terminator at and around each place where a search for
// it may be split, alone and before another one.
func TestFieldLenBoundaries(t *testing.T) {
	var places []int
	for _, edge := range []int{0, 64, 128, 256, 512, 1024, 2048, 4096, 8192, 12288} {
		for at := max(0, edge-2); at <= edge+2; at++ {
			places = append(places, at)
		}
	}
	long := strings.Repeat("a", 16400)
	for _, delimiter := range delimiters {
		for _, end := range []string{"", string(delimiter), "\n", "\r", `"`} {
			for _, at := range places {
				for _, tail := range []string{"", "b", "bb,\n\r\"", long[:5000] + string(delimiter)} {
					s := long[:at] + end + tail
					if got, want := fieldLen(s, delimiter), fieldEnd(s, delimiter); got != want {
						t.Fatalf("delimiter %q, end %q at %d, %d more bytes: got %d, want %d", delimiter, end, at, len(tail), got, want)
					}
				}
			}
		}
	}
}

func TestFieldLenRandom(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2))
	for range 20000 {
		delimiter := delimiters[random.IntN(len(delimiters))]
		ends := []string{string(delimiter), "\n", "\r", `"`, ";", "é"}
		var b strings.Builder
		for range random.IntN(8) {
			b.WriteString(strings.Repeat("a", random.IntN(2+random.IntN(9000))))
			b.WriteString(ends[random.IntN(len(ends))])
		}
		s := b.String()
		s = s[random.IntN(1+min(len(s), 100)):]
		if got, want := fieldLen(s, delimiter), fieldEnd(s, delimiter); got != want {
			t.Fatalf("delimiter %q, %q: got %d, want %d", delimiter, s, got, want)
		}
	}
}

func TestParseLongFields(t *testing.T) {
	x := strings.Repeat("x", 100_000)
	rows, err := Parse(x+","+x+"\r\n"+x, ParseOptions{})
	if err != nil || len(rows) != 2 || !slices.Equal(rows[0], []string{x, x}) || !slices.Equal(rows[1], []string{x}) {
		t.Fatalf("%d rows, %v", len(rows), err)
	}
	const want = `unexpected '"' at byte 100002`
	if _, err := Parse("a,"+x+`"`, ParseOptions{}); err == nil || !strings.HasSuffix(err.Error(), want) {
		t.Fatalf("got %v, want %s", err, want)
	}
}
