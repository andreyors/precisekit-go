package text

// The shortcut of RemoveDiacritics for inert text, held against the rules it skips.

import (
	"math/rand/v2"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/andreyors/precisekit-go/internal/uni"
)

// removeDiacriticsByRules is RemoveDiacritics without its shortcuts.
func removeDiacriticsByRules(text string) string {
	if isASCII(text) {
		return text
	}
	bare := uni.StripNFC(text, isLatinMark)
	var out strings.Builder
	for _, r := range bare {
		if to := transliteration(r); to != "" {
			out.WriteString(to)
		} else {
			out.WriteRune(r)
		}
	}
	return out.String()
}

func matchesRules(t *testing.T, s string) {
	t.Helper()
	if got, want := RemoveDiacritics(s), removeDiacriticsByRules(s); got != want {
		t.Fatalf("RemoveDiacritics(%+q) = %+q, want %+q", s, got, want)
	}
}

// These fail when new Unicode tables give a code point of the inert blocks a decomposition,
// a combining class or a composition.
func TestInertRunes(t *testing.T) {
	t.Run("given every code point, then an inert one stands alone and composes with nothing before it", func(t *testing.T) {
		for r := rune(0); r <= unicode.MaxRune; r++ {
			if !utf8.ValidRune(r) {
				continue
			}
			s := string(r)
			// What composes with a preceding code point is a later part of a decomposition.
			for i, part := range uni.NFD(s) {
				if i > 0 && isInertRune(part) {
					t.Fatalf("inert %U composes into %U", part, r)
				}
			}
			if !isInertRune(r) {
				continue
			}
			if isLatinMark(r) || transliteration(r) != "" {
				t.Fatalf("%U is inert but stripped or transliterated", r)
			}
			// A combining class above 1 sorts after U+0334 (class 1), and one from 1 to 106
			// sorts before U+0E48 (class 107).
			for _, context := range []string{s, s + "\u0334", "\u0e48" + s} {
				if got := uni.NFD(context); got != context {
					t.Fatalf("inert %U decomposes or reorders: NFD(%+q) = %+q", r, context, got)
				}
			}
		}
	})
	t.Run("given every code point in several contexts, then the result is that of the rules", func(t *testing.T) {
		for r := rune(0); r <= unicode.MaxRune; r++ {
			// A context with any other code point is left to the rules.
			if r >= utf8.RuneSelf && !isInertRune(r) {
				continue
			}
			s := string(r)
			for _, context := range []string{
				s, "a" + s, "é" + s, s + "\u0301", s + s, "中" + s + "中", "ก" + s + "\u0e38\u0e48",
				"\u0e48" + s + "\u0e38", "\u1100" + s + "\u1161", "가" + s + "\u11a8", "\xff" + s + "\u0301",
			} {
				matchesRules(t, context)
			}
		}
	})
	t.Run("given random mixtures of inert and other text, then the result is that of the rules", func(t *testing.T) {
		pieces := []string{
			"", "a", " ", "é", "e", "đ", "ß", "\u0301", "\u0323", "\u0334", "中", "。", "！", "ก", "ิ", "ุ", "ำ", "ฺ", "่",
			"👩", "\u200d", "\ufe0f", "🇹", "🇭", "\U0001f3fd", "か", "\u3099", "\u302a", "\u1100", "\u1161", "가", "\u11a8",
			"豈", "\ufffd", "\xff", "\xe4", "\xb8", "\x80", "\xed\xa0\x80",
		}
		for range 50_000 {
			var s strings.Builder
			// Mostly inert pieces, so that the shortcut is taken often.
			for range rand.IntN(12) {
				if rand.IntN(2) == 0 {
					s.WriteString("中👩ก")
				}
				s.WriteString(pieces[rand.IntN(len(pieces))])
			}
			matchesRules(t, s.String())
		}
	})
}

func FuzzRemoveDiacriticsMatchesRules(f *testing.F) {
	reached := allKinds(f)
	f.Add("汉字，！\u200d👩\ufe0fกิน")
	f.Fuzz(func(t *testing.T, s string) {
		kinds(s, reached)
		matchesRules(t, s)
	})
}
