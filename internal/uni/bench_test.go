package uni_test

import (
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/internal/uni"
)

var inputs = []struct{ name, s string }{
	{"ascii", "The quick brown fox jumps over the lazy dog, 42 times!"},
	{"accents", "Crème brûlée à la façade — Đặng Thị Ngọc Ánh đi Zürich"},
	{"mixed", "Привет Мир 👩‍👩‍👧 नमस्ते ΟΔΟΣ Straße"},
	{"large", strings.Repeat("The quick brown fox, crème brûlée! ", 300)},
}

func each(b *testing.B, f func(string)) {
	for _, in := range inputs {
		b.Run(in.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(in.s)))
			for b.Loop() {
				f(in.s)
			}
		})
	}
}

func BenchmarkToLower(b *testing.B) { each(b, func(s string) { uni.ToLower(s) }) }
func BenchmarkToUpper(b *testing.B) { each(b, func(s string) { uni.ToUpper(s) }) }
func BenchmarkNFC(b *testing.B)     { each(b, func(s string) { uni.NFC(s) }) }
func BenchmarkNFD(b *testing.B)     { each(b, func(s string) { uni.NFD(s) }) }
func BenchmarkGraphemes(b *testing.B) {
	each(b, func(s string) {
		for s != "" {
			s = s[uni.GraphemeLen(s):]
		}
	})
}
func BenchmarkWordSegments(b *testing.B) {
	each(b, func(s string) {
		for range uni.WordSegments(s) {
		}
	})
}
