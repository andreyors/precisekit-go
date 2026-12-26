// Package form is the application/x-www-form-urlencoded codec of URLSearchParams in Node.
package form

import (
	"iter"
	"strings"

	"github.com/andreyors/precisekit-go/internal/fit"
	"github.com/andreyors/precisekit-go/internal/jsdata"
)

// Pair is one decoded name and value.
type Pair struct{ Name, Value string }

// Parse splits s into pairs after dropping one leading "?". s must be valid UTF-8.
func Parse(s string) []Pair {
	s = strings.TrimPrefix(s, "?")
	if s == "" {
		return nil
	}
	pairs := make([]Pair, 0, strings.Count(s, "&")+1)
	for name, value := range All(s) {
		pairs = append(pairs, Pair{name, value})
	}
	return pairs
}

// All yields the decoded pairs of s, which must be valid UTF-8 and is taken as it is, a
// leading "?" included.
func All(s string) iter.Seq2[string, string] {
	return func(yield func(string, string) bool) {
		for part := range strings.SplitSeq(s, "&") {
			if part == "" {
				continue
			}
			name, value, _ := strings.Cut(part, "=")
			if !yield(decode(name), decode(value)) {
				return
			}
		}
	}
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

// safe marks the bytes that stand for themselves.
var safe = func() (table [256]bool) {
	for _, c := range []byte("*-._0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ") {
		table[c] = true
	}
	return table
}()

func encode(out *strings.Builder, s string) {
	const digits = "0123456789ABCDEF"
	s = jsdata.DecodeUTF8(s)
	done := 0
	for i := range len(s) {
		c := s[i]
		if safe[c] {
			continue
		}
		out.WriteString(s[done:i])
		done = i + 1
		if c == ' ' {
			out.WriteByte('+')
			continue
		}
		out.WriteByte('%')
		out.WriteByte(digits[c>>4])
		out.WriteByte(digits[c&15])
	}
	out.WriteString(s[done:])
}

// nibble is the value of a hexadecimal digit, or a number past 15.
func nibble(c byte) byte {
	switch {
	case c >= '0' && c <= '9':
		return c - '0'
	case c|0x20 >= 'a' && c|0x20 <= 'f':
		return c | 0x20 - 'a' + 10
	}
	return 16
}

// decode reads one name or value as URLSearchParams does: "+" is a space, a complete
// escape is its byte, a broken one stays as text and bytes that are not UTF-8 become
// U+FFFD. Unlike Node, literal characters are never cut to bytes on the way.
func decode(s string) string {
	first := 0
	for first < len(s) && s[first] != '%' && s[first] != '+' {
		first++
	}
	if first == len(s) {
		return s
	}
	var out strings.Builder
	out.Grow(len(s))
	out.WriteString(s[:first])
	escaped := false
	for i := first; i < len(s); i++ {
		switch c := s[i]; {
		case c == '+':
			out.WriteByte(' ')
			continue
		case c == '%' && i+2 < len(s):
			if high, low := nibble(s[i+1]), nibble(s[i+2]); high < 16 && low < 16 {
				out.WriteByte(high<<4 | low)
				escaped = true
				i += 2
				continue
			}
		}
		out.WriteByte(s[i])
	}
	if !escaped {
		return fit.String(&out)
	}
	return jsdata.DecodeUTF8(fit.String(&out))
}
