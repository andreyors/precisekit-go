package text

import (
	"math"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/internal/fuzztest"
)

// shortenByCounting is Shorten by counting every character from the front, which is what
// Shorten must agree with for lengths that are not negative.
func shortenByCounting(text string, startLength, endLength int, separator string) string {
	_, length := skip(text, 0, math.MaxInt)
	if startLength >= length {
		return text
	}
	if _, n := skip(separator, 0, math.MaxInt); n >= length-startLength-endLength {
		return text
	}
	head, _ := skip(text, 0, startLength)
	tail, _ := skip(text, head, length-startLength-endLength)
	return text[:head] + separator + text[tail:]
}

// shortenPieces join into clusters that depend on what precedes them, and into bytes that
// are not UTF-8.
var shortenPieces = []string{
	"a", " ", "\r", "\n", "\x00", "é", "\u0301", "\u200d", "👩", "👍🏽", "🏽", "\ufe0f", "🇹", "🇭",
	"ก", "\u0e34", "\u0e33", "क", "\u094d", "ष", "\u093c", "\u1100", "\u1161", "\u11a8", "\uac00",
	"\u0600", "\u0903", "中", "\x80", "\xc3", "\xe2\x80", "\xf0\x9f", "\xff",
}

func checkShorten(t *testing.T, s string, startLength, endLength int, separator string) {
	t.Helper()
	got, err := Shorten(s, startLength, endLength, separator)
	if want := shortenByCounting(s, startLength, endLength, separator); got != want || err != nil {
		t.Fatalf("Shorten(%+q, %d, %d, %+q) = %+q, %v, want %+q", s, startLength, endLength, separator, got, err, want)
	}
}

func TestShortenAgreesWithCounting(t *testing.T) {
	t.Run("given random clusters of every length, when shortened, then the result is that of counting them", func(t *testing.T) {
		random := rand.New(rand.NewPCG(1, 2))
		// A few pieces at a time, so that long runs of one kind occur.
		write := func(out *strings.Builder, size int) {
			pieces := make([]string, 1+random.IntN(4))
			for i := range pieces {
				pieces[i] = shortenPieces[random.IntN(len(shortenPieces))]
			}
			for out.Len() < size {
				out.WriteString(pieces[random.IntN(len(pieces))])
			}
		}
		for range 20000 {
			var out strings.Builder
			size := random.IntN(600)
			for out.Len() < size {
				write(&out, out.Len()+random.IntN(size-out.Len()+1))
			}
			s := out.String()
			_, length := skip(s, 0, math.MaxInt)
			checkShorten(t, s, random.IntN(length+3), random.IntN(length+3), "…")
			checkShorten(t, s, random.IntN(4), random.IntN(20), shortenPieces[random.IntN(len(shortenPieces))])
			checkShorten(t, s, random.IntN(20), random.IntN(4), "")
		}
	})
}

func FuzzShorten(f *testing.F) {
	for i, s := range seeds {
		f.Add(s, i%5, i%7, i%3*100, "…")
	}
	f.Add("🇹🇭", 1, 40, 200, "")
	reached := fuzztest.RequireKinds(f, "empty", "invalid UTF-8", "ASCII", "Unicode", "cluster")
	f.Fuzz(func(t *testing.T, s string, startLength, endLength, repeat int, separator string) {
		kinds(s, reached)
		// Long text is read from both ends.
		long := strings.Repeat(s, min(max(repeat%300, -(repeat%300)), 2048/max(len(s), 1)))
		for _, text := range []string{s, long + s} {
			limit := len(text) + 2
			checkShorten(t, text, max(startLength%limit, -(startLength%limit)), max(endLength%limit, -(endLength%limit)), separator)
			checkShorten(t, text, max(startLength%16, -(startLength%16)), max(endLength%64, -(endLength%64)), separator)
		}
	})
}
