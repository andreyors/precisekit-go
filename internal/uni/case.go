package uni

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	cased     = 1
	ignorable = 2
)

// ToLower returns s in full lower case, as String.prototype.toLowerCase does: it can
// change the number of code points, and a capital sigma that ends a word becomes ς.
func ToLower(s string) string {
	i := 0
	for i < len(s) && s[i] < utf8.RuneSelf && s[i]-'A' >= 26 {
		i++
	}
	if i == len(s) {
		return s
	}
	var out strings.Builder
	out.Grow(len(s))
	out.WriteString(s[:i])
	convert(&out, s, i, specialLowerIndex, specialLowerData, unicode.ToLower, 'A')
	return out.String()
}

// WriteLower writes to out what ToLower(s) makes of s from the byte i on, which must
// start a code point. What comes before i still counts for a final sigma.
func WriteLower(out *strings.Builder, s string, i int) {
	convert(out, s, i, specialLowerIndex, specialLowerData, unicode.ToLower, 'A')
}

// ToUpper returns s in full upper case, as String.prototype.toUpperCase does.
func ToUpper(s string) string {
	i := 0
	for i < len(s) && s[i] < utf8.RuneSelf && s[i]-'a' >= 26 {
		i++
	}
	if i == len(s) {
		return s
	}
	var out strings.Builder
	out.Grow(len(s))
	out.WriteString(s[:i])
	convert(&out, s, i, specialUpperIndex, specialUpperData, unicode.ToUpper, 'a')
	return out.String()
}

// convert writes s from the byte i on in the other case. from is the first ASCII letter
// that changes, 'A' when lowering.
func convert(out *strings.Builder, s string, i int, index, data string, simple func(rune) rune, from byte) {
	for i < len(s) {
		// No special mapping starts in ASCII.
		if c := s[i]; c < utf8.RuneSelf {
			if c-from < 26 {
				c ^= 0x20
			}
			out.WriteByte(c)
			i++
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		switch special, ok := mapped(index, data, r); {
		case r == utf8.RuneError && size == 1:
			out.WriteByte(s[i])
		case ok:
			out.WriteString(special)
		case from == 'A' && r == 'Σ' && finalSigma(s[:i], s[i+size:]):
			out.WriteRune('ς')
		default:
			out.WriteRune(simple(r))
		}
		i += size
	}
}

// finalSigma reports whether a cased letter precedes and none follows, not counting
// case-ignorable code points.
func finalSigma(before, after string) bool {
	found := false
	for before != "" {
		r, size := utf8.DecodeLastRuneInString(before)
		before = before[:len(before)-size]
		if value := property(casingTable, r); value&ignorable == 0 {
			found = value&cased != 0
			break
		}
	}
	for _, r := range after {
		if value := property(casingTable, r); value&ignorable == 0 {
			return found && value&cased == 0
		}
	}
	return found
}

// IsSpace reports whether r is ECMAScript white space or a line terminator: what
// String.prototype.trim removes and \s matches. Unlike unicode.IsSpace it includes
// U+FEFF and excludes U+0085.
func IsSpace(r rune) bool {
	if r < utf8.RuneSelf {
		return r == ' ' || uint32(r-'\t') <= '\r'-'\t'
	}
	switch r {
	case '\u2028', '\u2029', '\ufeff':
		return true
	}
	return unicode.Is(unicode.Zs, r)
}
