package dectext

import (
	"math"
	"strings"
	"testing"
)

func TestSplit(t *testing.T) {
	t.Run("given a number, when split, then its parts come back", func(t *testing.T) {
		for in, want := range map[string]struct {
			neg             bool
			whole, fraction string
			exponent        int
		}{
			"0":                        {false, "0", "", 0},
			"9":                        {false, "9", "", 0},
			"-12.50":                   {true, "12", "50", 0},
			"+.5e+19":                  {false, "", "5", 19},
			"3.E-90":                   {false, "3", "", -90},
			"1e9999999999999999999999": {false, "1", "", 1 << 40},
		} {
			neg, whole, fraction, exponent, ok := Split(in)
			if !ok || neg != want.neg || whole != want.whole || fraction != want.fraction || exponent != want.exponent {
				t.Errorf("Split(%q) = %v %q %q %d %v; want %+v", in, neg, whole, fraction, exponent, ok, want)
			}
		}
	})
	t.Run("given other text, when split, then it is refused", func(t *testing.T) {
		for _, in := range []string{"", "-", ".", "e5", "1e", "1e+", "1x", " 1", "1.2.3", "+-1", "/", ":"} {
			if _, _, _, _, ok := Split(in); ok {
				t.Errorf("Split(%q) = ok", in)
			}
		}
	})
}

func TestFloat(t *testing.T) {
	t.Run("given digits and an exponent, when converted, then the nearest float64 comes back", func(t *testing.T) {
		// 2^53+1 lies halfway between two float64 values; any later digit settles it upwards.
		tie := "9007199254740993"
		for _, c := range []struct {
			digits string
			exp    int
			want   float64
		}{
			{"5", -1, 0.5},
			{tie, 0, 9007199254740992},
			{tie + strings.Repeat("0", 900) + "1", -901, 9007199254740994},
			{"1", 308, 1e308},
			{"1" + strings.Repeat("0", 20_000) + "1", -20_001, 1},
			{strings.Repeat("1", 1500), -1800, 1.1111111111111112e-301},
			{"1", -1 << 40, 0},
		} {
			if got, err := Float(c.digits, c.exp); err != nil || got != c.want {
				t.Errorf("Float(%.20s, %d) = %v, %v; want %v", c.digits, c.exp, got, err, c.want)
			}
		}
	})
	t.Run("given a value beyond the range, when converted, then it is an error", func(t *testing.T) {
		for _, exp := range []int{309, 1 << 40} {
			if got, err := Float("1", exp); err == nil || !math.IsInf(got, 1) {
				t.Errorf("Float(1, %d) = %v, %v", exp, got, err)
			}
		}
	})
}

func TestFloatPaddedTie(t *testing.T) {
	t.Run("given a tie padded with zeros to the longest exact length, when read, then it rounds to even", func(t *testing.T) {
		const tie = "9007199254740993" // 2^53+1, halfway between two float64 values
		pad := 799 - len(tie)
		got, err := Float(tie+strings.Repeat("0", pad), -pad)
		if err != nil || got != 1<<53 {
			t.Errorf("Float = %v, %v; want 2^53", got, err)
		}
	})
}
