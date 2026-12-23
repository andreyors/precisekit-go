package whatwg

import (
	"testing"

	"github.com/andreyors/precisekit-go/internal/fuzztest"
)

// A parsed URL serialises to text that parses back to the same serialisation and origin.
func FuzzSerialisationIsStable(f *testing.F) {
	for _, s := range []string{
		"https://user:pw@EXAMPLE.com:443/a/../b?q=1#x", "file:///C|/x", "http://[::ffff:1.2.3.4]:81", "mailto:a@b.co",
		"blob:https://x.y/z", "http://bücher.de/%2e%2e/é?é#é", "non-spec:/.//p", "http://0x7f.1/", "not a url",
	} {
		f.Add(s)
	}
	reached := fuzztest.RequireKinds(f, "parsed", "refused")
	f.Fuzz(func(t *testing.T, s string) {
		u, ok := Parse(s)
		if !ok {
			reached("refused")
			return
		}
		reached("parsed")
		again, ok := Parse(u.Href())
		if !ok || again.Href() != u.Href() || again.Origin() != u.Origin() {
			t.Errorf("Parse(%q) = %q, parsed again %v %+v", s, u.Href(), ok, again)
		}
	})
}
