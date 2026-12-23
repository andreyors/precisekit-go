package uni

import (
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
	return convert(s, specialLowerIndex, specialLowerData, unicode.ToLower, true)
}

// ToUpper returns s in full upper case, as String.prototype.toUpperCase does.
func ToUpper(s string) string {
	return convert(s, specialUpperIndex, specialUpperData, unicode.ToUpper, false)
}

func convert(s, index, data string, simple func(rune) rune, lower bool) string {
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		switch special, ok := mapped(index, data, r); {
		case r == utf8.RuneError && size == 1:
			out = append(out, s[i])
		case ok:
			out = append(out, special...)
		case lower && r == 'Σ' && finalSigma(s[:i], s[i+size:]):
			out = utf8.AppendRune(out, 'ς')
		default:
			out = utf8.AppendRune(out, simple(r))
		}
		i += size
	}
	return string(out)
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
	switch r {
	case '\t', '\n', '\v', '\f', '\r', '\u2028', '\u2029', '\ufeff':
		return true
	}
	return unicode.Is(unicode.Zs, r)
}
