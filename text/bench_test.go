package text_test

import (
	"fmt"
	"strings"
	"testing"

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

// BenchmarkShortenLengths covers text of 0 bytes to 100 KB, and an end part that is most of
// a text of flags, the clusters that can only be split from their beginning.
func BenchmarkShortenLengths(b *testing.B) {
	for _, kind := range []struct{ name, unit string }{
		{"ascii", "a"}, {"thai", "ที่นี่ "}, {"emoji", "👩‍👩‍👧"}, {"flags", "🇹🇭"},
	} {
		for _, size := range []int{0, 1, 10, 100, 1000, 100000} {
			// Cut at size bytes, in the middle of a character where it falls there.
			s := strings.Repeat(kind.unit, size/len(kind.unit)+1)[:size]
			b.Run(fmt.Sprintf("%s/%d", kind.name, size), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					_, _ = text.Shorten(s, 8, 8, "…")
				}
			})
		}
	}
	for _, size := range []int{100, 1000, 100000} {
		for _, unit := range []string{"a", "🇹🇭"} {
			s := strings.Repeat(unit, size/len(unit))
			end := len(s) / len(unit) / 2
			b.Run(fmt.Sprintf("half/%s/%d", unit, size), func(b *testing.B) {
				for b.Loop() {
					_, _ = text.Shorten(s, 8, end, "…")
				}
			})
		}
	}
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
