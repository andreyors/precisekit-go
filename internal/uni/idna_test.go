package uni

import "testing"

func TestIDNAProperties(t *testing.T) {
	t.Run("given a code point, when asked for its combining class, then UnicodeData answers", func(t *testing.T) {
		for r, want := range map[rune]byte{'a': 0, 0x300: 230, 0x94D: 9, 0x1D16D: 226, 0x10FFFF: 0} {
			if got := CombiningClass(r); got != want {
				t.Errorf("CombiningClass(%U) = %d, want %d", r, got, want)
			}
		}
	})
	t.Run("given a code point, when asked whether it is a mark, then its category answers", func(t *testing.T) {
		if !IsMark(0x301) || IsMark('a') {
			t.Error("IsMark")
		}
	})
	t.Run("given a code point, when mapped for IDNA, then the table answers", func(t *testing.T) {
		for _, c := range []struct {
			r      rune
			status IDNAStatus
			to     string
		}{
			{'a', IDNAValid, ""}, {'-', IDNAValid, ""}, {'ß', IDNAValid, ""}, {'A', IDNAMapped, "a"},
			{0xFF21, IDNAMapped, "a"}, {0x3002, IDNAMapped, "."}, {0x00AD, IDNAIgnored, ""}, {0x200D, IDNAValid, ""},
			{0xFFFD, IDNADisallowed, ""}, {0x10FFFF, IDNADisallowed, ""},
		} {
			if status, to := IDNA(c.r); status != c.status || to != c.to {
				t.Errorf("IDNA(%U) = %d, %q; want %d, %q", c.r, status, to, c.status, c.to)
			}
		}
	})
	t.Run("given a code point, when asked for its direction and joining, then the database answers", func(t *testing.T) {
		for r, want := range map[rune]BidiClass{
			'a': BidiL, 0x5D0: BidiR, 0x627: BidiAL, 0x660: BidiAN, '1': BidiEN, '+': BidiES, ',': BidiCS,
			'#': BidiET, '!': BidiON, 0: BidiBN, 0x300: BidiNSM, ' ': BidiOther, 0x378: BidiOther,
		} {
			if got := Bidi(r); got != want {
				t.Errorf("Bidi(%U) = %d, want %d", r, got, want)
			}
		}
		for r, want := range map[rune]byte{'a': 'U', 0x640: 'C', 0x628: 'D', 0x627: 'R', 0xA872: 'L', 0x300: 'T'} {
			if got := Joining(r); got != want {
				t.Errorf("Joining(%U) = %q, want %q", r, got, want)
			}
		}
	})
}
