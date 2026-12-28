package uni

import (
	"testing"
	"unicode/utf8"
)

// general is GraphemeLen by the rules alone, with no shortcuts.
func general(s string) int {
	if s == "" {
		return 0
	}
	r, n := utf8.DecodeRuneInString(s)
	var state cluster
	state.add(property(graphemeTable, r))
	for n < len(s) {
		r, size := utf8.DecodeRuneInString(s[n:])
		next := property(graphemeTable, r)
		if state.breaksBefore(next) {
			break
		}
		state.add(next)
		n += size
	}
	return n
}

// sameClusters checks GraphemeLen against general at every byte offset of s, so that
// clusters that start inside a code point are covered too.
func sameClusters(t testing.TB, s string) {
	end, count := 0, 0
	for ; end < len(s); count++ {
		end += general(s[end:])
		if got, n := SkipGraphemes(s, count+1); got != end || n != count+1 {
			t.Fatalf("SkipGraphemes(%+q, %d) = %d, %d, want %d", s, count+1, got, n, end)
		}
	}
	if got, n := SkipGraphemes(s, count+1); got != end || n != count {
		t.Fatalf("SkipGraphemes(%+q, %d) = %d, %d, want %d, %d", s, count+1, got, n, end, count)
	}
	for i := 0; i <= len(s); i++ {
		if got, want := GraphemeLen(s[i:]), general(s[i:]); got != want {
			t.Fatalf("GraphemeLen(%+q) = %d, want %d", s[i:], got, want)
		}
	}
}

func TestGraphemeShortcuts(t *testing.T) {
	t.Run("given two Latin code points and one of every other kind, when split, then the rules agree", func(t *testing.T) {
		var low, kinds []string
		for r := range rune(0x300) {
			low = append(low, string(r))
		}
		seen := map[byte]bool{}
		for r := range rune(utf8.MaxRune + 1) {
			if value := property(graphemeTable, r); !seen[value] && utf8.ValidRune(r) {
				seen[value] = true
				kinds = append(kinds, string(r))
			}
		}
		// Bytes that are not UTF-8, or that only start a code point.
		kinds = append(kinds, "\x80", "\xbf", "\xc0", "\xc3", "\xcb", "\xcc", "\xe2\x80", "\xff")
		for _, a := range low {
			for _, list := range [][]string{low, kinds} {
				for _, b := range list {
					for _, s := range []string{a + b, b + a} {
						if got, want := GraphemeLen(s), general(s); got != want {
							t.Fatalf("GraphemeLen(%+q) = %d, want %d", s, got, want)
						}
					}
				}
			}
			for _, b := range kinds {
				sameClusters(t, a+b+a)
				sameClusters(t, a+"\u200d"+b)
			}
		}
	})
}

func FuzzGraphemeShortcuts(f *testing.F) {
	// Short, because sameClusters is quadratic.
	fuzzStrings(f, func(t *testing.T, s string) {
		s = s[:min(len(s), 64)]
		sameClusters(t, s)
		sameBoundaries(t, s)
	})
}

func TestLastBoundary(t *testing.T) {
	t.Run("given two code points of every kind, when looked back, then a cluster starts there whatever precedes", func(t *testing.T) {
		var kinds []string
		seen := map[byte]bool{}
		for r := range rune(utf8.MaxRune + 1) {
			if value := property(graphemeTable, r); !seen[value] && utf8.ValidRune(r) {
				seen[value] = true
				kinds = append(kinds, string(r))
			}
		}
		kinds = append(kinds, "\x80", "\xe2\x80", "\xff")
		for _, a := range kinds {
			for _, b := range kinds {
				for _, c := range kinds {
					sameBoundaries(t, a+b+c+a)
				}
			}
		}
	})
}

// sameBoundaries checks that what LastBoundary gives is where a cluster of s starts.
func sameBoundaries(t testing.TB, s string) {
	starts := map[int]bool{}
	for end := 0; end < len(s); end += general(s[end:]) {
		starts[end] = true
	}
	for i := range len(s) {
		got := LastBoundary(s, i)
		if got > i || !starts[got] && got != 0 {
			t.Fatalf("LastBoundary(%+q, %d) = %d", s, i, got)
		}
	}
}
