package query

import (
	"slices"
	"testing"
	"unicode/utf8"

	"github.com/andreyors/precisekit-go/internal/fuzztest"
)

func FuzzRoundTrip(f *testing.F) {
	f.Add("a", "1 2&=", "?x", "+%20~*")
	f.Add("?", "", "é", "")
	f.Add("__proto__", "x", "b", "y")
	f.Add("a", "1", "a", "2")
	reached := fuzztest.RequireKinds(f, "unsafe", "same key", "two keys")
	f.Fuzz(func(t *testing.T, a, x, b, y string) {
		if !utf8.ValidString(a) || !utf8.ValidString(x) || !utf8.ValidString(b) || !utf8.ValidString(y) {
			return
		}
		text, err := Build(Field{a, x}, Field{b, y})
		if err != nil {
			reached("unsafe")
			return
		}
		got, err := Parse(text)
		if err != nil {
			t.Fatal(err)
		}
		ok := false
		if a == b {
			reached("same key")
			ok = len(got) == 1 && slices.Equal(got[a], []string{x, y})
		} else {
			reached("two keys")
			ok = len(got) == 2 && slices.Equal(got[a], []string{x}) && slices.Equal(got[b], []string{y})
		}
		if !ok {
			t.Fatalf("%q %q %q %q wrote %q and read %q", a, x, b, y, text, got)
		}
	})
}
