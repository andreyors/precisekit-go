package text

import (
	"strings"
	"unicode"

	"github.com/andreyors/precisekit-go/internal/uni"
)

// Strip removes white space, as ECMAScript defines it, from both ends. To strip a set of
// code points use strings.Trim.
func Strip(text string) string { return strings.TrimFunc(text, uni.IsSpace) }

// LStrip removes white space from the beginning.
func LStrip(text string) string { return strings.TrimLeftFunc(text, uni.IsSpace) }

// RStrip removes white space from the end.
func RStrip(text string) string { return strings.TrimRightFunc(text, uni.IsSpace) }

// NormalizeWhitespace trims text and turns every run of white space into one space.
func NormalizeWhitespace(text string) string {
	return strings.Join(strings.FieldsFunc(text, uni.IsSpace), " ")
}

// latinMarks holds the combining marks used by Latin, Greek and Cyrillic diacritics. Marks
// of other scripts are vowel signs, not accents.
var latinMarks = &unicode.RangeTable{R16: []unicode.Range16{
	{Lo: 0x0300, Hi: 0x036f, Stride: 1},
	{Lo: 0x1ab0, Hi: 0x1aff, Stride: 1},
	{Lo: 0x1dc0, Hi: 0x1dff, Stride: 1},
	{Lo: 0x20d0, Hi: 0x20ff, Stride: 1},
	{Lo: 0xfe20, Hi: 0xfe2f, Stride: 1},
}}

// transliterations covers the letters that do not decompose.
var transliterations = strings.NewReplacer(
	"đ", "d", "Đ", "D", "ð", "d", "Ð", "D", "ø", "o", "Ø", "O", "ł", "l", "Ł", "L",
	"ħ", "h", "Ħ", "H", "ı", "i", "ß", "ss", "ẞ", "SS", "æ", "ae", "Æ", "AE",
	"œ", "oe", "Œ", "OE", "þ", "th", "Þ", "Th",
)

// RemoveDiacritics strips Latin-style accents and transliterates letters such as đ, ø, ł
// and ß. Other scripts are left intact.
func RemoveDiacritics(text string) string {
	bare := strings.Map(func(r rune) rune {
		if unicode.Is(latinMarks, r) {
			return -1
		}
		return r
	}, uni.NFD(text))
	return transliterations.Replace(uni.NFC(bare))
}

// Slugify joins the letters, marks and numbers of text, without diacritics and in lower
// case, with hyphens. Non-Latin scripts are kept.
func Slugify(text string) string {
	slug := separators().ReplaceAllString(uni.ToLower(RemoveDiacritics(text)), "-")
	return strings.Trim(slug, "-")
}

var (
	htmlEscapes   = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#39;")
	htmlUnescapes = strings.NewReplacer("&amp;", "&", "&lt;", "<", "&gt;", ">", "&quot;", `"`, "&#39;", "'", "&#x27;", "'")
)

// EscapeHTML escapes & < > " ' so that text can be placed inside HTML content or
// attributes.
func EscapeHTML(text string) string { return htmlEscapes.Replace(text) }

// UnescapeHTML reverses EscapeHTML in one pass, so "&amp;lt;" becomes "&lt;". It knows
// only the entities EscapeHTML writes, and &#x27;.
func UnescapeHTML(text string) string { return htmlUnescapes.Replace(text) }
