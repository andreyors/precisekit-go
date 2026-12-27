package text_test

import (
	"testing"

	"github.com/andreyors/precisekit-go/internal/alloctest"
	"github.com/andreyors/precisekit-go/text"
)

// The figures of a row are those of the inputs of the benchmarks: ascii, accents, mixed and large.
func TestAllocsText(t *testing.T) {
	var cases []alloctest.Case
	for _, c := range []struct {
		name          string
		f             func(string)
		allocs, bytes [4]uint64
	}{
		{"CamelCase", func(s string) { text.CamelCase(s) }, [4]uint64{1, 9, 7, 1}, [4]uint64{80, 144, 128, 12288}},
		{"PascalCase", func(s string) { text.PascalCase(s) }, [4]uint64{1, 9, 9, 1}, [4]uint64{80, 144, 144, 12288}},
		{"KebabCase", func(s string) { text.KebabCase(s) }, [4]uint64{1, 1, 1, 1}, [4]uint64{80, 80, 80, 12288}},
		{"SnakeCase", func(s string) { text.SnakeCase(s) }, [4]uint64{1, 1, 1, 1}, [4]uint64{80, 80, 80, 12288}},
		{"TitleCase", func(s string) { text.TitleCase(s) }, [4]uint64{1, 9, 9, 1}, [4]uint64{80, 144, 144, 12288}},
		{"Title", func(s string) { text.Title(s) }, [4]uint64{1, 9, 9, 1}, [4]uint64{80, 144, 144, 12288}},
		{"Capitalize", func(s string) { text.Capitalize(s) }, [4]uint64{0, 0, 1, 0}, [4]uint64{0, 0, 8, 0}},
		{"Slugify", func(s string) { text.Slugify(s) }, [4]uint64{1, 5, 5, 3}, [4]uint64{80, 768, 832, 69632}},
		{"RemoveDiacritics", func(s string) { text.RemoveDiacritics(s) }, [4]uint64{0, 3, 3, 2}, [4]uint64{0, 640, 672, 59392}},
		{"NormalizeWhitespace", func(s string) { text.NormalizeWhitespace(s) }, [4]uint64{1, 1, 1, 1}, [4]uint64{80, 80, 80, 12288}},
		{"Strip", func(s string) { text.Strip(s) }, [4]uint64{0, 0, 0, 0}, [4]uint64{0, 0, 0, 0}},
		{"LStrip", func(s string) { text.LStrip(s) }, [4]uint64{0, 0, 0, 0}, [4]uint64{0, 0, 0, 0}},
		{"RStrip", func(s string) { text.RStrip(s) }, [4]uint64{0, 0, 0, 0}, [4]uint64{0, 0, 0, 0}},
		{"Reverse", func(s string) { text.Reverse(s) }, [4]uint64{2, 2, 2, 2}, [4]uint64{160, 160, 160, 24576}},
		{"FirstChar", func(s string) { text.FirstChar(s) }, [4]uint64{0, 0, 0, 0}, [4]uint64{0, 0, 0, 0}},
		{"LastChar", func(s string) { text.LastChar(s) }, [4]uint64{0, 0, 0, 0}, [4]uint64{0, 0, 0, 0}},
		{"Truncate", func(s string) { _, _ = text.Truncate(s, 20, "...", true) }, [4]uint64{1, 1, 1, 1}, [4]uint64{24, 24, 64, 24}},
		{"Shorten", func(s string) { _, _ = text.Shorten(s, 8, 8, "…") }, [4]uint64{1, 1, 1, 1}, [4]uint64{24, 24, 32, 24}},
		{"Mask", func(s string) { _, _ = text.Mask(s, 2, 2, "*") }, [4]uint64{1, 1, 1, 1}, [4]uint64{80, 64, 32, 10240}},
		{"CountWords", func(s string) { _, _ = text.CountWords(s) }, [4]uint64{0, 0, 0, 0}, [4]uint64{0, 0, 0, 0}},
		{"EscapeHTML", func(s string) { text.EscapeHTML(s) }, [4]uint64{0, 0, 0, 0}, [4]uint64{0, 0, 0, 0}},
	} {
		for i, in := range inputs {
			cases = append(cases, alloctest.Case{Name: c.name + "/" + in.name, Allocs: c.allocs[i], Bytes: c.bytes[i], Run: func() { c.f(in.s) }})
		}
	}
	alloctest.Check(t, cases...)
}

func TestAllocsUnescapeHTML(t *testing.T) {
	alloctest.Check(t,
		alloctest.Case{Name: "plain", Run: func() { text.UnescapeHTML(inputs[0].s) }},
		alloctest.Case{Name: "escaped", Allocs: 3, Bytes: 152, Run: func() { text.UnescapeHTML(escaped) }},
	)
}
