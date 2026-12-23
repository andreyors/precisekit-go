package uni

// Properties that hold for every string. Text is built from a pool of code points on both
// sides of the rules, mixed with the fuzz string itself.

import (
	"testing"
	"unicode/utf8"

	"github.com/andreyors/precisekit-go/internal/fuzztest"
)

var pool = []rune("aA1 .,':_\r\n\t\u00a0éÉ\u0301\u0308\u0323\u1100\u1161\u11a8\uac00\uac01\u200d\u200c\ufe0f\u00ad😀🏽🇹🇭\u05d0\u30a2\u3006\u0905\u094d\u0937ΣİﬃǅḊ\u212b\u0374\u0340\U00016fe4")

// mixed turns bytes into text that is rich in interesting code points.
func mixed(data []byte) string {
	out := make([]rune, len(data))
	for i, b := range data {
		out[i] = pool[int(b)%len(pool)]
	}
	return string(out)
}

func fuzzStrings(f *testing.F, check func(t *testing.T, s string)) {
	for _, s := range []string{"", "plain", "Ḋ\u0323 ΟΔΟΣ", "\xff\u0301", "\uac00\u11a8"} {
		f.Add(s, []byte(s))
	}
	f.Add("", []byte{0, 17, 18, 19, 20, 27, 28, 29, 30, 31, 32, 40, 41})
	reached := fuzztest.RequireKinds(f, "empty", "invalid UTF-8", "ASCII", "Unicode")
	f.Fuzz(func(t *testing.T, raw string, data []byte) {
		for _, s := range []string{raw, mixed(data), mixed(data) + raw} {
			switch {
			case s == "":
				reached("empty")
			case !utf8.ValidString(s):
				reached("invalid UTF-8")
			case len(s) == utf8.RuneCountInString(s):
				reached("ASCII")
			default:
				reached("Unicode")
			}
			check(t, s)
		}
	})
}

func FuzzNormalForms(f *testing.F) {
	fuzzStrings(f, func(t *testing.T, s string) {
		c, d := NFC(s), NFD(s)
		if NFC(c) != c || NFD(d) != d || NFC(d) != c || NFD(c) != d {
			t.Errorf("%+q: NFC %+q, NFD %+q", s, c, d)
		}
	})
}

func FuzzSegments(f *testing.F) {
	fuzzStrings(f, func(t *testing.T, s string) {
		for rest := s; rest != ""; {
			n := GraphemeLen(rest)
			if n <= 0 || n > len(rest) {
				t.Fatalf("GraphemeLen(%+q) = %d", rest, n)
			}
			rest = rest[n:]
		}
		joined := ""
		for word := range WordSegments(s) {
			if word == "" {
				t.Fatalf("%+q has an empty word segment", s)
			}
			joined += word
		}
		if joined != s {
			t.Errorf("%+q: the word segments join to %+q", s, joined)
		}
	})
}

func FuzzCaseIsStable(f *testing.F) {
	fuzzStrings(f, func(t *testing.T, s string) {
		lower, upper := ToLower(s), ToUpper(s)
		if ToLower(lower) != lower || ToUpper(upper) != upper {
			t.Errorf("%+q: lower %+q then %+q, upper %+q then %+q", s, lower, ToLower(lower), upper, ToUpper(upper))
		}
	})
}
