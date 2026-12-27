package dectext

import (
	"math/big"
	"strings"
	"testing"
)

// checkInt compares Int with SetString, and the room the result holds on to with its size.
func checkInt(t *testing.T, head, tail string) {
	t.Helper()
	want, ok := new(big.Int).SetString(head+tail, 10)
	if !ok {
		want = new(big.Int)
	}
	got := Int(head, tail)
	if got.Cmp(want) != 0 {
		t.Fatalf("Int(%.20q (%d), %.20q (%d)) is wrong", head, len(head), tail, len(tail))
	}
	if spare := cap(got.Bits()) - len(got.Bits()); spare > 6 {
		t.Fatalf("Int(%.20q (%d), %.20q (%d)) holds %d spare words", head, len(head), tail, len(tail), spare)
	}
}

func TestInt(t *testing.T) {
	t.Run("given digits in two parts around the halving lengths, when read, then they are one number", func(t *testing.T) {
		for _, n := range []int{0, 1, 19, 20, 1999, 2000, 2001, 3999, 4000, 4001, 8000, 8001, 33_000} {
			for _, digits := range []string{
				strings.Repeat("9", n),
				strings.Repeat("0", n),
				strings.Repeat("9081726354", n/10+1)[:n],
				"1" + strings.Repeat("0", n),
				strings.Repeat("0", n) + "1",
			} {
				for _, cut := range []int{0, 1, len(digits) / 2, len(digits) - 1, len(digits)} {
					cut = max(0, min(cut, len(digits)))
					checkInt(t, digits[:cut], digits[cut:])
				}
			}
		}
	})
}

func FuzzInt(f *testing.F) {
	f.Add("12", "34", uint16(1), uint16(0))
	f.Add("9", "0", uint16(2000), uint16(2001))
	f.Add("0", "1", uint16(5000), uint16(9000))
	f.Fuzz(func(t *testing.T, a, b string, m, n uint16) {
		// The fuzzed text becomes digits, repeated to reach the lengths that are halved.
		digits := func(s string, times uint16) string {
			d := []byte(s)
			for i, c := range d {
				d[i] = '0' + c%10
			}
			if len(d) == 0 {
				return ""
			}
			return strings.Repeat(string(d), 1+int(times)/len(d))
		}
		checkInt(t, digits(a, m), digits(b, n))
	})
}
