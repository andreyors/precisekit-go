package uni

import "testing"

func TestCase(t *testing.T) {
	check := func(t *testing.T, name string, fn func(string) string, cases [][2]string) {
		t.Helper()
		for _, c := range cases {
			if got := fn(c[0]); got != c[1] {
				t.Errorf("%s(%+q) = %+q, want %+q", name, c[0], got, c[1])
			}
		}
	}
	t.Run("given text, when lower-cased, then full mappings and the final sigma apply", func(t *testing.T) {
		check(t, "ToLower", ToLower, [][2]string{
			{"", ""}, {"ABC đĐ", "abc đđ"}, {"İ", "i\u0307"}, {"ẞ", "ß"}, {"A\xffB", "a\xffb"},
			{"ΟΔΟΣ", "οδος"}, {"ΟΔΟΣ ΚΑΙ", "οδος και"}, {"Σ", "σ"}, {"ΣΑ", "σα"}, {"1Σ", "1σ"},
			{"ΑΣ.", "ας."}, {"ΑΣ.Α", "ασ.α"}, {"Α.Σ", "α.ς"}, {"Α'Σ'", "α'ς'"}, {"Α Σ", "α σ"},
			{"\u0345Σ", "\u0345σ"}, {"ΑΣ\u0345", "ας\u0345"},
		})
	})
	t.Run("given text, when upper-cased, then full mappings apply", func(t *testing.T) {
		check(t, "ToUpper", ToUpper, [][2]string{
			{"", ""}, {"abc đ i", "ABC Đ I"}, {"ß", "SS"}, {"ﬁ", "FI"}, {"ŉ", "ʼN"}, {"ǰ", "J\u030c"}, {"a\xffb", "A\xffB"},
		})
	})
	t.Run("given a code point, when tested for space, then it follows ECMAScript", func(t *testing.T) {
		spaces := map[rune]bool{}
		for _, r := range "\t\n\v\f\r \u00a0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a\u2028\u2029\u202f\u205f\u3000\ufeff" {
			spaces[r] = true
		}
		for r := range rune(0x110000) {
			if IsSpace(r) != spaces[r] {
				t.Fatalf("IsSpace(%U) = %v", r, !spaces[r])
			}
		}
	})
}
