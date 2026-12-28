package text_test

import (
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/andreyors/precisekit-go/text"
)

var inputs = []struct{ name, s string }{
	{"ascii", "  The quickBrown XMLHttpRequest jumps over_the lazy-dog, 42 times!  "},
	{"accents", "Crème brûlée à la façade — Đặng Thị Ngọc Ánh đi Zürich"},
	{"mixed", "Привет Мир 👩‍👩‍👧 नमस्ते ΟΔΟΣ Straße"},
	{"large", strings.Repeat("The quickBrown fox, crème brûlée! ", 300)},
}

// escaped is what EscapeHTML writes for a short piece of markup.
const escaped = "&lt;a href=&quot;/x?a=1&amp;b=2&quot;&gt;Tom&#39;s page&lt;/a&gt;"

func each(b *testing.B, f func(string)) {
	for _, in := range inputs {
		b.Run(in.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				f(in.s)
			}
		})
	}
}

func BenchmarkCamelCase(b *testing.B) { each(b, func(s string) { text.CamelCase(s) }) }
func BenchmarkTitle(b *testing.B)     { each(b, func(s string) { text.Title(s) }) }
func BenchmarkCapitalize(b *testing.B) {
	each(b, func(s string) { text.Capitalize(s) })
}
func BenchmarkSlugify(b *testing.B) { each(b, func(s string) { text.Slugify(s) }) }
func BenchmarkRemoveDiacritics(b *testing.B) {
	each(b, func(s string) { text.RemoveDiacritics(s) })
}

// BenchmarkRemoveDiacriticsSizes covers text with nothing to strip, text with accents, and
// an accent that only follows long inert text.
func BenchmarkRemoveDiacriticsSizes(b *testing.B) {
	for _, c := range []struct{ name, unit, tail string }{
		{"ascii", "The quick brown fox. ", ""},
		{"cjk", "汉字是世界上最古老的文字之一。", ""},
		{"thai", "กินข้าวกับปลา", ""},
		{"thaiNoTone", "กระทรวงการคลัง", ""},
		{"emoji", "👩‍👩‍👧 ok ", ""},
		{"flags", "🇹🇭🇻🇳", ""},
		{"accents", "Crème brûlée đi Zürich ", ""},
		{"cjkThenAccent", "汉字是世界上最古老的文字之一。", "é"},
	} {
		for _, size := range []int{0, 1, 10, 100, 100_000} {
			// Whole code points, about size bytes: at least one unless size is 0.
			s := strings.Repeat(c.unit, size/len(c.unit)+1)
			n := min(size, len(s))
			for n < len(s) && !utf8.RuneStart(s[n]) {
				n++
			}
			s = s[:n] + c.tail
			b.Run(c.name+"/"+strconv.Itoa(size), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					text.RemoveDiacritics(s)
				}
			})
		}
	}
}
func BenchmarkNormalizeWhitespace(b *testing.B) {
	each(b, func(s string) { text.NormalizeWhitespace(s) })
}
func BenchmarkReverse(b *testing.B)  { each(b, func(s string) { text.Reverse(s) }) }
func BenchmarkLastChar(b *testing.B) { each(b, func(s string) { text.LastChar(s) }) }
func BenchmarkTruncate(b *testing.B) {
	each(b, func(s string) { _, _ = text.Truncate(s, 20, "...", true) })
}
func BenchmarkShorten(b *testing.B) {
	each(b, func(s string) { _, _ = text.Shorten(s, 8, 8, "…") })
}
func BenchmarkMask(b *testing.B) { each(b, func(s string) { _, _ = text.Mask(s, 2, 2, "*") }) }
func BenchmarkCountWords(b *testing.B) {
	each(b, func(s string) { _, _ = text.CountWords(s) })
}
func BenchmarkEscapeHTML(b *testing.B) { each(b, func(s string) { text.EscapeHTML(s) }) }
func BenchmarkPascalCase(b *testing.B) { each(b, func(s string) { text.PascalCase(s) }) }
func BenchmarkKebabCase(b *testing.B)  { each(b, func(s string) { text.KebabCase(s) }) }
func BenchmarkSnakeCase(b *testing.B)  { each(b, func(s string) { text.SnakeCase(s) }) }
func BenchmarkTitleCase(b *testing.B)  { each(b, func(s string) { text.TitleCase(s) }) }
func BenchmarkStrip(b *testing.B)      { each(b, func(s string) { text.Strip(s) }) }
func BenchmarkLStrip(b *testing.B)     { each(b, func(s string) { text.LStrip(s) }) }
func BenchmarkRStrip(b *testing.B)     { each(b, func(s string) { text.RStrip(s) }) }
func BenchmarkFirstChar(b *testing.B)  { each(b, func(s string) { text.FirstChar(s) }) }
func BenchmarkUnescapeHTML(b *testing.B) {
	for _, c := range []struct{ name, s string }{
		{"plain", inputs[0].s},
		{"escaped", escaped},
	} {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				text.UnescapeHTML(c.s)
			}
		})
	}
}
