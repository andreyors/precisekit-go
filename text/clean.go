package text

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/andreyors/precisekit-go/internal/fit"
	"github.com/andreyors/precisekit-go/internal/uni"
)

// Strip removes white space, as ECMAScript defines it, from both ends. To strip a set of
// code points use strings.Trim. Like LStrip and RStrip, it returns a slice of text;
// strings.Clone keeps the result without the rest.
func Strip(text string) string { return strings.TrimFunc(text, uni.IsSpace) }

// LStrip removes white space from the beginning.
func LStrip(text string) string { return strings.TrimLeftFunc(text, uni.IsSpace) }

// RStrip removes white space from the end.
func RStrip(text string) string { return strings.TrimRightFunc(text, uni.IsSpace) }

// NormalizeWhitespace trims text and turns every run of white space into one space.
func NormalizeWhitespace(text string) string {
	var out strings.Builder
	for start := 0; start < len(text); {
		r, size := utf8.DecodeRuneInString(text[start:])
		if uni.IsSpace(r) {
			start += size
			continue
		}
		end := start + size
		for end < len(text) {
			r, size = utf8.DecodeRuneInString(text[end:])
			if uni.IsSpace(r) {
				break
			}
			end += size
		}
		if out.Len() > 0 {
			out.WriteByte(' ')
		} else {
			// A single field needs no copy.
			if strings.IndexFunc(text[end:], notSpace) < 0 {
				return text[start:end]
			}
			out.Grow(len(text) - start)
		}
		out.WriteString(text[start:end])
		start = end
	}
	return fit.String(&out)
}

func notSpace(r rune) bool { return !uni.IsSpace(r) }

// latinMarks holds the combining marks used by Latin, Greek and Cyrillic diacritics. Marks
// of other scripts are vowel signs, not accents.
var latinMarks = &unicode.RangeTable{R16: []unicode.Range16{
	{Lo: 0x0300, Hi: 0x036f, Stride: 1},
	{Lo: 0x1ab0, Hi: 0x1aff, Stride: 1},
	{Lo: 0x1dc0, Hi: 0x1dff, Stride: 1},
	{Lo: 0x20d0, Hi: 0x20ff, Stride: 1},
	{Lo: 0xfe20, Hi: 0xfe2f, Stride: 1},
}}

// transliteration covers the letters that do not decompose.
func transliteration(r rune) string {
	switch r {
	case 'đ', 'ð':
		return "d"
	case 'Đ', 'Ð':
		return "D"
	case 'ø':
		return "o"
	case 'Ø':
		return "O"
	case 'ł':
		return "l"
	case 'Ł':
		return "L"
	case 'ħ':
		return "h"
	case 'Ħ':
		return "H"
	case 'ı':
		return "i"
	case 'ß':
		return "ss"
	case 'ẞ':
		return "SS"
	case 'æ':
		return "ae"
	case 'Æ':
		return "AE"
	case 'œ':
		return "oe"
	case 'Œ':
		return "OE"
	case 'þ':
		return "th"
	case 'Þ':
		return "Th"
	}
	return ""
}

func isASCII(s string) bool {
	for i := range len(s) {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

func isLatinMark(r rune) bool { return r >= 0x300 && unicode.Is(latinMarks, r) }

// RemoveDiacritics strips Latin-style accents and transliterates letters such as đ, ø, ł
// and ß. Other scripts are left intact.
func RemoveDiacritics(text string) string {
	if isASCII(text) {
		return text
	}
	bare := uni.StripNFC(text, isLatinMark)
	var out strings.Builder
	done := 0
	for i, r := range bare {
		if to := transliteration(r); to != "" {
			if done == 0 {
				out.Grow(len(bare))
			}
			out.WriteString(bare[done:i])
			out.WriteString(to)
			done = i + utf8.RuneLen(r)
		}
	}
	if done == 0 {
		return bare
	}
	out.WriteString(bare[done:])
	return out.String()
}

// Slugify joins the letters, marks and numbers of text, without diacritics and in lower
// case, with hyphens. Non-Latin scripts are kept.
func Slugify(text string) string {
	plain := RemoveDiacritics(text)
	if !isASCII(plain) {
		plain = uni.ToLower(plain)
	}
	var out strings.Builder
	out.Grow(len(plain))
	gap := false
	for i := 0; i < len(plain); {
		r, size := rune(plain[i]), 1
		if r >= utf8.RuneSelf {
			r, size = utf8.DecodeRuneInString(plain[i:])
		}
		if kindOf(r) == separator {
			gap = out.Len() > 0
		} else {
			if gap {
				out.WriteByte('-')
				gap = false
			}
			if r >= 'A' && r <= 'Z' {
				// Only ASCII text can still hold capitals of ASCII.
				out.WriteByte(plain[i] + ('a' - 'A'))
			} else {
				out.WriteString(plain[i : i+size])
			}
		}
		i += size
	}
	return fit.String(&out)
}

var htmlEscapes = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#39;")

// EscapeHTML escapes & < > " ' so that text can be placed inside HTML content or
// attributes.
func EscapeHTML(text string) string { return htmlEscapes.Replace(text) }

// UnescapeHTML reverses EscapeHTML in one pass, so "&amp;lt;" becomes "&lt;". It knows
// only the entities EscapeHTML writes, and &#x27;.
func UnescapeHTML(text string) string {
	at := strings.IndexByte(text, '&')
	if at < 0 {
		return text
	}
	var out strings.Builder
	done := 0 // text[:done] is in out, unescaped
	for {
		char, size := entity(text[at:])
		if size == 0 {
			at++
		} else {
			if done == 0 {
				out.Grow(len(text))
			}
			out.WriteString(text[done:at])
			out.WriteByte(char)
			at += size
			done = at
		}
		// Entities and stray ampersands often follow one another: no search for those.
		if at < len(text) && text[at] == '&' {
			continue
		}
		next := strings.IndexByte(text[at:], '&')
		if next < 0 {
			break
		}
		at += next
	}
	if done == 0 {
		return text
	}
	out.WriteString(text[done:])
	return fit.String(&out)
}

// entity returns the character that the entity at the start of text stands for, and the
// length of the entity, which is 0 if UnescapeHTML knows none there.
func entity(text string) (byte, int) {
	switch {
	case len(text) < len("&lt;") || text[1] == '&':
		return 0, 0
	case strings.HasPrefix(text, "&amp;"):
		return '&', len("&amp;")
	case strings.HasPrefix(text, "&lt;"):
		return '<', len("&lt;")
	case strings.HasPrefix(text, "&gt;"):
		return '>', len("&gt;")
	case strings.HasPrefix(text, "&quot;"):
		return '"', len("&quot;")
	case strings.HasPrefix(text, "&#39;"):
		return '\'', len("&#39;")
	case strings.HasPrefix(text, "&#x27;"):
		return '\'', len("&#x27;")
	}
	return 0, 0
}
