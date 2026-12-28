package text

// Properties that hold for every string. The seed corpus must reach every kind of input a
// target names.

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/andreyors/precisekit-go/internal/fuzztest"
	"github.com/andreyors/precisekit-go/internal/uni"
)

var seeds = []string{
	"", "hello World", "  XMLHttpRequest2\t\n", "Tiếng Việt Đặng", "e\u0301 👨‍👩‍👧 🇹🇭🇻🇳", "a\u00a0<b>&amp;'\"</b>",
	"İSTANBUL ΟΔΟΣ ǅ ﬃ", "xin chào, can't stop 3.14", "ไทย 中文", "\xff\u0301a", "1_000 __ 'x'", "ﬃ",
}

// kinds reports what a string holds.
func kinds(s string, reached func(string)) {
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
	if utf8.RuneCountInString(s) > len(graphemes(s)) {
		reached("cluster")
	}
}

func allKinds(f *testing.F) func(string) {
	for _, s := range seeds {
		f.Add(s)
	}
	return fuzztest.RequireKinds(f, "empty", "invalid UTF-8", "ASCII", "Unicode", "cluster")
}

func FuzzCleaningIsStable(f *testing.F) {
	reached := allKinds(f)
	f.Fuzz(func(t *testing.T, s string) {
		kinds(s, reached)
		for name, clean := range map[string]func(string) string{
			"Strip": Strip, "LStrip": LStrip, "RStrip": RStrip, "NormalizeWhitespace": NormalizeWhitespace,
			"RemoveDiacritics": RemoveDiacritics, "Slugify": Slugify,
		} {
			once := clean(s)
			if twice := clean(once); twice != once {
				t.Errorf("%s(%q) = %q, then %q", name, s, once, twice)
			}
		}
		if got := Strip(s); got != LStrip(RStrip(s)) || got != RStrip(LStrip(s)) {
			t.Errorf("Strip(%q) is not both ends", s)
		}
		slug := Slugify(s)
		if strings.Trim(slug, "-") != slug || strings.Contains(slug, "--") || slug != uni.ToLower(slug) {
			t.Errorf("Slugify(%q) = %q", s, slug)
		}
	})
}

func FuzzCaseKeepsLetters(f *testing.F) {
	reached := allKinds(f)
	f.Fuzz(func(t *testing.T, s string) {
		kinds(s, reached)
		parts := words(s)
		for name, got := range map[string]string{"KebabCase": KebabCase(s), "SnakeCase": SnakeCase(s), "TitleCase": TitleCase(s)} {
			separator := map[string]string{"KebabCase": "-", "SnakeCase": "_", "TitleCase": " "}[name]
			if len(parts) > 0 && len(strings.Split(got, separator)) != len(parts) {
				t.Errorf("%s(%q) = %q for the words %q", name, s, got, parts)
			}
		}
		if got := strings.ReplaceAll(TitleCase(s), " ", ""); got != PascalCase(s) {
			t.Errorf("PascalCase(%q) = %q, TitleCase joins to %q", s, PascalCase(s), got)
		}
		// Upper-casing, because a ligature such as ﬃ has no single capital.
		if uni.ToUpper(CamelCase(s)) != uni.ToUpper(PascalCase(s)) {
			t.Errorf("CamelCase(%q) = %q and PascalCase %q differ in more than case", s, CamelCase(s), PascalCase(s))
		}
	})
}

func FuzzEscapeRoundTrip(f *testing.F) {
	reached := allKinds(f)
	f.Fuzz(func(t *testing.T, s string) {
		kinds(s, reached)
		escaped := EscapeHTML(s)
		if strings.ContainsAny(escaped, `<>"'`) || UnescapeHTML(escaped) != s {
			t.Errorf("EscapeHTML(%q) = %q, back %q", s, escaped, UnescapeHTML(escaped))
		}
	})
}

func FuzzCharacters(f *testing.F) {
	for i, s := range seeds {
		f.Add(s, i, i/2, i%3 == 0)
	}
	reached := fuzztest.RequireKinds(f, "empty", "invalid UTF-8", "ASCII", "Unicode", "cluster", "cut", "kept")
	f.Fuzz(func(t *testing.T, s string, n, m int, preserveWords bool) {
		kinds(s, reached)
		chars := graphemes(s)
		if strings.Join(chars, "") != s || slices.Contains(chars, "") {
			t.Fatalf("graphemes(%q) = %q", s, chars)
		}
		if FirstChar(s) != append(chars, "")[0] || LastChar(s) != append([]string{""}, chars...)[len(chars)] {
			t.Errorf("FirstChar and LastChar of %q = %q, %q", s, FirstChar(s), LastChar(s))
		}
		reversed := slices.Clone(chars)
		slices.Reverse(reversed)
		if Reverse(s) != strings.Join(reversed, "") {
			t.Errorf("Reverse(%q) = %q", s, Reverse(s))
		}

		limit := len(seeds)
		n, m = max(n%limit, -n%limit), max(m%limit, -m%limit)
		short, err := Truncate(s, n, "...", preserveWords)
		if err != nil || len(graphemes(short)) > n && short != s {
			t.Errorf("Truncate(%q, %d) = %q, %v", s, n, short, err)
		}
		if len(chars) <= n {
			reached("kept")
			if short != s {
				t.Errorf("Truncate(%q, %d) = %q, want it unchanged", s, n, short)
			}
		} else {
			reached("cut")
		}
		shortened, err := Shorten(s, n, m, "…")
		start, end := strings.Join(chars[:min(n, len(chars))], ""), strings.Join(chars[len(chars)-min(m, len(chars)):], "")
		if err != nil || !strings.HasPrefix(shortened, start) || !strings.HasSuffix(shortened, end) {
			t.Errorf("Shorten(%q, %d, %d) = %q, %v", s, n, m, shortened, err)
		}
		masked, err := Mask(s, 0, 0, "*")
		if err != nil || masked != strings.Repeat("*", len(chars)) {
			t.Errorf("Mask(%q) = %q, %v", s, masked, err)
		}
		if shown, err := Mask(s, n, m, "*"); err != nil || !strings.HasPrefix(shown, start) || !strings.HasSuffix(shown, end) {
			t.Errorf("Mask(%q, %d, %d) = %q, %v", s, n, m, shown, err)
		}
	})
}

func FuzzCountWords(f *testing.F) {
	for i, s := range seeds {
		f.Add(s, seeds[(i+1)%len(seeds)])
	}
	reached := fuzztest.RequireKinds(f, "counted", "refused")
	f.Fuzz(func(t *testing.T, a, b string) {
		first, errA := CountWords(a)
		second, errB := CountWords(b)
		joined, err := CountWords(a + "\n" + b)
		if errA != nil || errB != nil {
			reached("refused")
			if err == nil {
				t.Errorf("CountWords(%q, %q) counted a refused script", a, b)
			}
			return
		}
		reached("counted")
		if err != nil || joined != first+second {
			t.Errorf("CountWords(%q) + CountWords(%q) = %d + %d, joined %d, %v", a, b, first, second, joined, err)
		}
	})
}

// replaced is how UnescapeHTML was first written, kept as its reference.
var replaced = strings.NewReplacer("&amp;", "&", "&lt;", "<", "&gt;", ">", "&quot;", `"`, "&#39;", "'", "&#x27;", "'")

func FuzzUnescapeHTML(f *testing.F) {
	for _, s := range []string{
		"&amp;&lt;&gt;&quot;&#39;&#x27;", "&amp;lt;", "&&amp;&", "a&am", "&AMP; &#X27; &apos;",
		"Tom &amp; Jerry", "é&lt;é", "👩‍👩‍👧 &gt;", "\xff&quot;\xfe", "&\xffamp;",
	} {
		f.Add(s)
	}
	reached := allKinds(f)
	f.Fuzz(func(t *testing.T, s string) {
		kinds(s, reached)
		if got, want := UnescapeHTML(s), replaced.Replace(s); got != want {
			t.Errorf("UnescapeHTML(%q) = %q, want %q", s, got, want)
		}
	})
}

// Random text rarely spells an entity, so this one is made of their parts.
func TestUnescapeHTMLMatchesReference(t *testing.T) {
	parts := []string{
		"&", "&", "&", "amp", "lt", "gt", "quot", "#39", "#x27", ";", ";", "&amp;", "&lt;", "&gt;", "&quot;",
		"&#39;", "&#x27;", "a", " ", "é", "ไ", "🇹🇭", "\xff", "\xc3",
	}
	random := rand.New(rand.NewPCG(1, 2))
	var in strings.Builder
	for range 100_000 {
		in.Reset()
		for range random.IntN(16) {
			in.WriteString(parts[random.IntN(len(parts))])
		}
		s := in.String()
		if got, want := UnescapeHTML(s), replaced.Replace(s); got != want {
			t.Fatalf("UnescapeHTML(%q) = %q, want %q", s, got, want)
		}
	}
}
