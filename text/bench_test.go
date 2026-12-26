package text_test

import (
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
func BenchmarkMask(b *testing.B) { each(b, func(s string) { _, _ = text.Mask(s, 2, 2, "*") }) }
func BenchmarkCountWords(b *testing.B) {
	each(b, func(s string) { _, _ = text.CountWords(s) })
}
func BenchmarkEscapeHTML(b *testing.B) { each(b, func(s string) { text.EscapeHTML(s) }) }
