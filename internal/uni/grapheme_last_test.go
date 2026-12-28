package uni

import (
	"strings"
	"testing"
)

// lastByRules is LastGraphemeLen as it was: every cluster from the start.
func lastByRules(s string) (size int) {
	for s != "" {
		size = general(s)
		s = s[size:]
	}
	return size
}

// sameLast checks LastGraphemeLen and anchor against lastByRules on every prefix and
// suffix of s, after a filler too that makes it long, and so covers cuts inside a code point.
func sameLast(t testing.TB, s string) {
	const filler = "0123456789 abcdefghijklmnopqrstuvwxyz " // longer than shortText
	for i := 0; i <= len(s); i++ {
		for _, part := range []string{s[:i], s[i:], filler + s[:i]} {
			want := lastByRules(part)
			if got := LastGraphemeLen(part); got != want {
				t.Fatalf("LastGraphemeLen(%+q) = %d, want %d", part, got, want)
			}
			if part == "" {
				continue
			}
			from := anchor(part)
			boundary := 0
			for boundary < from {
				boundary += general(part[boundary:])
			}
			if boundary != from || lastByRules(part[from:]) != want {
				t.Fatalf("anchor(%+q) = %d, want a boundary before the last %d bytes", part, from, want)
			}
		}
	}
}

func TestLastGrapheme(t *testing.T) {
	t.Run("given the official test file, when read from the end, then the last cluster agrees", func(t *testing.T) {
		var all []string
		lines(t, "GraphemeBreakTest.txt.gz", func(line string) {
			want := clusters(t, line)
			row := strings.Join(want, "")
			all = append(all, row)
			if got := LastGraphemeLen(row); got != len(want[len(want)-1]) {
				t.Errorf("%s: got %d", line, got)
			}
			sameLast(t, row)
		})
		if len(all) < 700 {
			t.Fatalf("%d rows", len(all))
		}
		// Rows after one another, for the rules that look back.
		for _, row := range all {
			sameLast(t, all[len(row)%len(all)]+row+row)
		}
	})
	t.Run("given runs that only their start decides, when read from the end, then they agree", func(t *testing.T) {
		starts := []string{"", "a", "\u0600", "\u0915", "\u0915\u094d", "😀", "😀\u0301", "\r", "\xf0\x9f\x87", "\xff"}
		units := []string{"🇹", "\u0301", "\u094d", "\u093c", "\u200d", "\u200d😀", "\u094d\u0915", "\u093c\u0915", "क\u094d", "\u1100", "\x80"}
		ends := []string{"", "🇭", "\u0915", "😀", "\u0301", "\u200d", "a", "\n"}
		for _, start := range starts {
			for _, unit := range units {
				for _, n := range []int{1, 2, 3, 8, 9} {
					for _, end := range ends {
						sameLast(t, start+strings.Repeat(unit, n)+end)
					}
				}
			}
		}
	})
	t.Run("given a last cluster longer than the search, when read from the end, then it agrees", func(t *testing.T) {
		for _, unit := range []string{"\u0301", "\u200d😀", "क\u094d"} {
			for n := maxBack/len(unit) - 2; n < maxBack/len(unit)+3; n++ {
				for _, s := range []string{"a " + strings.Repeat(unit, n), "a " + unit + "b" + strings.Repeat(unit, n)} {
					if got, want := LastGraphemeLen(s), lastByRules(s); got != want {
						t.Fatalf("LastGraphemeLen(%+q) = %d, want %d", s, got, want)
					}
				}
			}
		}
	})
}

func FuzzLastGrapheme(f *testing.F) {
	// Short, because sameLast is quadratic.
	fuzzStrings(f, func(t *testing.T, s string) { sameLast(t, s[:min(len(s), 96)]) })
}
