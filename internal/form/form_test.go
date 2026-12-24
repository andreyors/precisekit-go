package form

import (
	"slices"
	"strings"
	"testing"
)

func TestCodec(t *testing.T) {
	// The expected values are what URLSearchParams in Node returns, except that Node cuts
	// literal characters to bytes beside a broken escape and this codec keeps them.
	for _, c := range []struct {
		in    string
		pairs []Pair
		out   string
	}{
		{"a=1&b=2", []Pair{{"a", "1"}, {"b", "2"}}, "a=1&b=2"},
		{"?a", []Pair{{"a", ""}}, "a="},
		{"??a=1", []Pair{{"?a", "1"}}, "%3Fa=1"},
		{"&&=&=x&y=", []Pair{{"", ""}, {"", "x"}, {"y", ""}}, "=&=x&y="},
		{"a=b=c", []Pair{{"a", "b=c"}}, "a=b%3Dc"},
		{"a+b=c+d", []Pair{{"a b", "c d"}}, "a+b=c+d"},
		{"%41=%zz", []Pair{{"A", "%zz"}}, "A=%25zz"},
		{"a=%4", []Pair{{"a", "%4"}}, "a=%254"},
		{"a=%", []Pair{{"a", "%"}}, "a=%25"},
		{"a=%C3%A9", []Pair{{"a", "\u00e9"}}, "a=%C3%A9"},
		{"a=%FF", []Pair{{"a", "\ufffd"}}, "a=%EF%BF%BD"},
		{"a=\u00e9%zz", []Pair{{"a", "\u00e9%zz"}}, "a=%C3%A9%25zz"},
		{"a=%41\u00e9", []Pair{{"a", "A\u00e9"}}, "a=A%C3%A9"},
		{"a=\u0141%zz%41", []Pair{{"a", "\u0141%zzA"}}, "a=%C5%81%25zzA"},
		{"a=%E2%82", []Pair{{"a", "\ufffd"}}, "a=%EF%BF%BD"},
		{"a=\U0001f600%", []Pair{{"a", "\U0001f600%"}}, "a=%F0%9F%98%80%25"},
		{"a=%+41\u0141", []Pair{{"a", "% 41\u0141"}}, "a=%25+41%C5%81"},
		{"a=%2B", []Pair{{"a", "+"}}, "a=%2B"},
		{"a=%41", []Pair{{"a", "A"}}, "a=A"},
		{"a=%4a%4A", []Pair{{"a", "JJ"}}, "a=JJ"},
		{"a=%41%4", []Pair{{"a", "A%4"}}, "a=A%254"},
		{"a=%41%", []Pair{{"a", "A%"}}, "a=A%25"},
		{"a=%41%g0%41", []Pair{{"a", "A%g0A"}}, "a=A%25g0A"},
		{"*-._ ~09azAZ@[`{/:=\u00ff", []Pair{{"*-._ ~09azAZ@[`{/:", "\u00ff"}}, "*-._+%7E09azAZ%40%5B%60%7B%2F%3A=%C3%BF"},
		{"a=%zz%41", []Pair{{"a", "%zzA"}}, "a=%25zzA"},
		{"a=%09%Ff%fF%0A", []Pair{{"a", "\u0009\ufffd\ufffd\u000a"}}, "a=%09%EF%BF%BD%EF%BF%BD%0A"},
		{"a=\u0141%41", []Pair{{"a", "\u0141A"}}, "a=%C5%81A"},
		{"a=\u0141", []Pair{{"a", "\u0141"}}, "a=%C5%81"},
		{"a=%zz%\u0141", []Pair{{"a", "%zz%\u0141"}}, "a=%25zz%25%C5%81"},
	} {
		t.Run("given "+c.in+", then these pairs and text", func(t *testing.T) {
			pairs := Parse(c.in)
			if !slices.Equal(pairs, c.pairs) {
				t.Errorf("Parse(%q) = %q, want %q", c.in, pairs, c.pairs)
			}
			var out strings.Builder
			for _, p := range c.pairs {
				Append(&out, p.Name, p.Value)
			}
			if out.String() != c.out {
				t.Errorf("Append = %q, want %q", out.String(), c.out)
			}
		})
	}
}
