package jsdata

import (
	"math"
	"slices"
	"testing"
	"time"
)

func TestNumber(t *testing.T) {
	for in, want := range map[float64]string{
		0: "0", math.Copysign(0, -1): "0", 1: "1", -1.5: "-1.5", 1e21: "1e+21", 1e20: "100000000000000000000",
		1e-6: "0.000001", 1e-7: "1e-7", 5e-324: "5e-324", 1.25e300: "1.25e+300", math.Inf(1): "Infinity", math.Inf(-1): "-Infinity",
	} {
		t.Run("given "+want+", then the JavaScript form", func(t *testing.T) {
			if got := Number(in); got != want {
				t.Errorf("Number(%g) = %q, want %q", in, got, want)
			}
		})
	}
	t.Run("given NaN, then NaN", func(t *testing.T) {
		if got := Number(math.NaN()); got != "NaN" {
			t.Errorf("Number = %q", got)
		}
	})
}

func TestISO(t *testing.T) {
	t.Run("given years inside and outside four digits, then toISOString's form", func(t *testing.T) {
		for year, want := range map[int]string{0: "0000-01-02T03:04:05.006Z", 9999: "9999-01-02T03:04:05.006Z", 10000: "+010000-01-02T03:04:05.006Z", -1: "-000001-01-02T03:04:05.006Z", 1234567: "+1234567-01-02T03:04:05.006Z"} {
			if got := ISO(time.Date(year, 1, 2, 3, 4, 5, 6_999_999, time.UTC)); got != want {
				t.Errorf("ISO(year %d) = %q, want %q", year, got, want)
			}
		}
	})
}

func TestCompare(t *testing.T) {
	t.Run("given an astral character, then it sorts below U+E000 as in UTF-16", func(t *testing.T) {
		for _, c := range []struct {
			a, b string
			want int
		}{{"a", "b", -1}, {"b", "a", 1}, {"a", "a", 0}, {"a", "ab", -1}, {"ab", "a", 1}, {"", "", 0}, {"😀", "\ue000", -1}, {"\ue000", "😀", 1}, {"😀", "😁", -1}, {"😀", "\ud7ff", 1}, {"\U00010000", "\uffff", -1}, {"\uffff", "\ufffe", 1}} {
			if got := sign(Compare(c.a, c.b)); got != c.want {
				t.Errorf("Compare(%q, %q) = %d, want %d", c.a, c.b, got, c.want)
			}
		}
	})
}

func sign(n int) int { return max(-1, min(1, n)) }

func TestDecodeUTF8(t *testing.T) {
	// The expected values are what TextDecoder returns.
	t.Run("given ill-formed bytes, then one U+FFFD per maximal subpart", func(t *testing.T) {
		const r = "\ufffd"
		for in, want := range map[string]string{
			"ok é": "ok é", "\uffff": "\uffff", "\xff": r, "a\xc3": "a" + r, "\xc3(": r + "(", "\xc0\xaf": r + r, "\xc1\x80": r + r,
			"\xe2\x82": r, "\xe2\x82a": r + "a", "\xe0\x80\x80": r + r + r, "\xe0\xa0": r, "\xed\xa0\x80": r + r + r, "\xed\x9f": r,
			"\xf0\x80\x80": r + r + r, "\xf0\x90\x80": r, "\xf4\x90\x80": r + r + r, "\xf4\x8f\xbf": r, "\xf5\x80": r + r, "\x80\x80": r + r,
			"\xf1\x80\x80\x80": "\U00040000", "\xf1\x80\x80\x41": r + "A",
			"\xe2\xc0": r + r, "\xef\x80": r, "\xf0\x90\xc0": r + r,
		} {
			if got := DecodeUTF8(in); got != want {
				t.Errorf("DecodeUTF8(%q) = %q, want %q", in, got, want)
			}
		}
	})
}

func TestKeys(t *testing.T) {
	t.Run("given digits, then only a canonical number is an index, capped past the last one", func(t *testing.T) {
		for in, want := range map[string]int64{"0": 0, "9": 9, "10": 10, "4294967294": 4294967294, "4294967295": 4294967295, "99999999999999999999": 4294967295} {
			if got, ok := Index(in); !ok || got != want {
				t.Errorf("Index(%q) = %d, %v", in, got, ok)
			}
		}
		for _, in := range []string{"", "01", "-1", "1a", "/", ":"} {
			if _, ok := Index(in); ok {
				t.Errorf("Index(%q) is accepted", in)
			}
		}
	})
	t.Run("given mixed keys, then indexes come first by value and the rest by UTF-16 units", func(t *testing.T) {
		m := map[string]int{}
		want := []string{"0", "2", "10", "4294967294", "01", "4294967295", "4294967296", "a", "b", "\U0001f600", "\uffff"}
		for _, k := range want {
			m[k] = 0
		}
		for range 20 {
			if got := Keys(m); !slices.Equal(got, want) {
				t.Fatalf("Keys = %q", got)
			}
		}
	})
}

func TestKeysLastIndex(t *testing.T) {
	t.Run("given the last array index and a plain key, then the index comes first in every map order", func(t *testing.T) {
		for range 64 {
			if got := Keys(map[string]int{"4294967294": 0, "01": 0}); !slices.Equal(got, []string{"4294967294", "01"}) {
				t.Fatalf("Keys = %q", got)
			}
		}
	})
}
