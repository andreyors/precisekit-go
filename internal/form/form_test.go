package form

import (
	"slices"
	"strings"
	"testing"
)

type pair struct{ name, value string }

// parse collects what All yields after dropping one leading "?".
func parse(s string) (pairs []pair) {
	for name, value := range All(strings.TrimPrefix(s, "?")) {
		pairs = append(pairs, pair{name, value})
	}
	return pairs
}

func TestCodec(t *testing.T) {
	// The expected values are what URLSearchParams in Node returns, except that Node cuts
	// literal characters to bytes beside a broken escape and this codec keeps them.
	for _, c := range []struct {
		in    string
		pairs []pair
		out   string
	}{
		{"a=1&b=2", []pair{{"a", "1"}, {"b", "2"}}, "a=1&b=2"},
		{"?a", []pair{{"a", ""}}, "a="},
		{"??a=1", []pair{{"?a", "1"}}, "%3Fa=1"},
		{"&&=&=x&y=", []pair{{"", ""}, {"", "x"}, {"y", ""}}, "=&=x&y="},
		{"a=b=c", []pair{{"a", "b=c"}}, "a=b%3Dc"},
		{"a+b=c+d", []pair{{"a b", "c d"}}, "a+b=c+d"},
		{"%41=%zz", []pair{{"A", "%zz"}}, "A=%25zz"},
		{"a=%4", []pair{{"a", "%4"}}, "a=%254"},
		{"a=%", []pair{{"a", "%"}}, "a=%25"},
		{"a=%C3%A9", []pair{{"a", "\u00e9"}}, "a=%C3%A9"},
		{"a=%FF", []pair{{"a", "\ufffd"}}, "a=%EF%BF%BD"},
		{"a=\u00e9%zz", []pair{{"a", "\u00e9%zz"}}, "a=%C3%A9%25zz"},
		{"a=%41\u00e9", []pair{{"a", "A\u00e9"}}, "a=A%C3%A9"},
		{"a=\u0141%zz%41", []pair{{"a", "\u0141%zzA"}}, "a=%C5%81%25zzA"},
		{"a=%E2%82", []pair{{"a", "\ufffd"}}, "a=%EF%BF%BD"},
		{"a=\U0001f600%", []pair{{"a", "\U0001f600%"}}, "a=%F0%9F%98%80%25"},
		{"a=%+41\u0141", []pair{{"a", "% 41\u0141"}}, "a=%25+41%C5%81"},
		{"a=%2B", []pair{{"a", "+"}}, "a=%2B"},
		{"a=%41", []pair{{"a", "A"}}, "a=A"},
		{"a=%4a%4A", []pair{{"a", "JJ"}}, "a=JJ"},
		{"a=%41%4", []pair{{"a", "A%4"}}, "a=A%254"},
		{"a=%41%", []pair{{"a", "A%"}}, "a=A%25"},
		{"a=%41%g0%41", []pair{{"a", "A%g0A"}}, "a=A%25g0A"},
		{"*-._ ~09azAZ@[`{/:=\u00ff", []pair{{"*-._ ~09azAZ@[`{/:", "\u00ff"}}, "*-._+%7E09azAZ%40%5B%60%7B%2F%3A=%C3%BF"},
		{"a=%zz%41", []pair{{"a", "%zzA"}}, "a=%25zzA"},
		{"a=%09%Ff%fF%0A", []pair{{"a", "\u0009\ufffd\ufffd\u000a"}}, "a=%09%EF%BF%BD%EF%BF%BD%0A"},
		{"a=\u0141%41", []pair{{"a", "\u0141A"}}, "a=%C5%81A"},
		{"a=\u0141", []pair{{"a", "\u0141"}}, "a=%C5%81"},
		{"a=%zz%\u0141", []pair{{"a", "%zz%\u0141"}}, "a=%25zz%25%C5%81"},
	} {
		t.Run("given "+c.in+", then these pairs and text", func(t *testing.T) {
			pairs := parse(c.in)
			if !slices.Equal(pairs, c.pairs) {
				t.Errorf("parse(%q) = %q, want %q", c.in, pairs, c.pairs)
			}
			var out strings.Builder
			for _, p := range c.pairs {
				Append(&out, p.name, p.value)
			}
			if out.String() != c.out {
				t.Errorf("Append = %q, want %q", out.String(), c.out)
			}
		})
	}
}
