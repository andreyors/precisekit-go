// Package form is the application/x-www-form-urlencoded codec of URLSearchParams in Node.
package form

import (
	"encoding/hex"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/andreyors/precisekit-go/internal/jsdata"
)

// Pair is one decoded name and value.
type Pair struct{ Name, Value string }

// Parse splits s into pairs after dropping one leading "?". s must be valid UTF-8.
func Parse(s string) []Pair {
	var pairs []Pair
	for part := range strings.SplitSeq(strings.TrimPrefix(s, "?"), "&") {
		if part == "" {
			continue
		}
		name, value, _ := strings.Cut(part, "=")
		pairs = append(pairs, Pair{decode(name), decode(value)})
	}
	return pairs
}

// Append writes "name=value" to out, after "&" if out is not empty.
func Append(out *strings.Builder, name, value string) {
	if out.Len() > 0 {
		out.WriteByte('&')
	}
	encode(out, name)
	out.WriteByte('=')
	encode(out, value)
}

const formSafe = "*-._0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

func encode(out *strings.Builder, s string) {
	const digits = "0123456789ABCDEF"
	s = jsdata.DecodeUTF8(s)
	for i := range len(s) {
		switch c := s[i]; {
		case c == ' ':
			out.WriteByte('+')
		case strings.IndexByte(formSafe, c) >= 0:
			out.WriteByte(c)
		default:
			out.Write([]byte{'%', digits[c>>4], digits[c&15]})
		}
	}
}

var percentHex = regexp.MustCompile(`%[0-9a-fA-F]{2}`)

func unescape(in []byte) []byte {
	out := make([]byte, 0, len(in))
	for i := 0; i < len(in); i++ {
		if in[i] == '%' && i+2 < len(in) {
			if b, err := hex.DecodeString(string(in[i+1 : i+3])); err == nil {
				out = append(out, b[0])
				i += 2
				continue
			}
		}
		out = append(out, in[i])
	}
	return out
}

// wellEscaped reports whether every "%" in s starts an escape.
func wellEscaped(s string) bool {
	_, err := url.PathUnescape(s)
	return err == nil
}

// decode reads one name or value as URLSearchParams in Node does, including its fallback:
// when an escape is broken or the bytes are not UTF-8, every literal character is first
// cut to the low byte of each of its UTF-16 code units.
func decode(s string) string {
	s = strings.ReplaceAll(s, "+", " ")
	if !percentHex.MatchString(s) {
		return s
	}
	out := unescape([]byte(s))
	if wellEscaped(s) && utf8.Valid(out) {
		return string(out)
	}
	units := utf16.Encode([]rune(s))
	low := make([]byte, len(units))
	for i, u := range units {
		low[i] = byte(u)
	}
	return jsdata.DecodeUTF8(string(unescape(low)))
}
