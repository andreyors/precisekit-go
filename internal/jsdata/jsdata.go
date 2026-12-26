// Package jsdata holds the JavaScript conversions the data packages must reproduce.
package jsdata

import (
	"math"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
	"unicode/utf8"
)

// Number formats f as JavaScript's String(f) does.
func Number(f float64) string {
	switch {
	case math.IsNaN(f):
		return "NaN"
	case math.IsInf(f, 1):
		return "Infinity"
	case math.IsInf(f, -1):
		return "-Infinity"
	case f == 0:
		return "0"
	}
	if abs := math.Abs(f); abs >= 1e-6 && abs < 1e21 {
		return strconv.FormatFloat(f, 'f', -1, 64)
	}
	mantissa, exponent, _ := strings.Cut(strconv.FormatFloat(f, 'e', -1, 64), "e")
	// Go writes at least two exponent digits.
	digits := strings.TrimLeft(exponent[1:], "0")
	return mantissa + "e" + exponent[:1] + digits
}

// ISO formats t as Date.prototype.toISOString does.
func ISO(t time.Time) string {
	t = t.UTC()
	year := t.Year()
	if year >= 0 && year <= 9999 {
		return t.Format("2006-01-02T15:04:05.000Z")
	}
	sign := "+"
	if year < 0 {
		sign, year = "-", -year
	}
	y := strconv.Itoa(year)
	return sign + strings.Repeat("0", max(0, 6-len(y))) + y + t.Format("-01-02T15:04:05.000Z")
}

// Compare orders strings by UTF-16 code units, the order of JavaScript's sort.
func Compare(a, b string) int {
	for a != "" && b != "" {
		// Bytes below RuneSelf are whole runes and whole code units.
		if x, y := a[0], b[0]; x < utf8.RuneSelf && y < utf8.RuneSelf {
			if x != y {
				return int(x) - int(y)
			}
			a, b = a[1:], b[1:]
			continue
		}
		x, n := utf8.DecodeRuneInString(a)
		y, m := utf8.DecodeRuneInString(b)
		if x != y {
			// Surrogate pairs sort by their first unit, below U+E000..U+FFFF.
			if unit(x) != unit(y) {
				return int(unit(x) - unit(y))
			}
			return int(x - y)
		}
		a, b = a[n:], b[m:]
	}
	return len(a) - len(b)
}

func unit(r rune) rune {
	if r > 0xffff {
		high, _ := utf16.EncodeRune(r)
		return high
	}
	return r
}

// DecodeUTF8 reads bytes as the Encoding Standard does: each maximal ill-formed subpart
// becomes one U+FFFD.
func DecodeUTF8(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	var out strings.Builder
	out.Grow(len(s))
	for i := 0; i < len(s); {
		if r, n := utf8.DecodeRuneInString(s[i:]); r != utf8.RuneError || n > 1 {
			out.WriteString(s[i : i+n])
			i += n
			continue
		}
		out.WriteRune(utf8.RuneError)
		i += subpart(s[i:])
	}
	return out.String()
}

// subpart is the length of the ill-formed sequence that starts s: a lead byte and the
// continuation bytes that could still have completed it.
func subpart(s string) int {
	lead := s[0]
	low, high := byte(0x80), byte(0xbf)
	need := 0
	switch {
	case lead >= 0xc2 && lead <= 0xdf:
		need = 1
	case lead >= 0xe0 && lead <= 0xef:
		need = 2
		if lead == 0xe0 {
			low = 0xa0
		}
		if lead == 0xed {
			high = 0x9f
		}
	case lead >= 0xf0 && lead <= 0xf4:
		need = 3
		if lead == 0xf0 {
			low = 0x90
		}
		if lead == 0xf4 {
			high = 0x8f
		}
	}
	n := 1
	for n <= need && n < len(s) && s[n] >= low && s[n] <= high {
		low, high = 0x80, 0xbf
		n++
	}
	return n
}
