package numeric

import (
	"errors"
	"math"
	"math/big"
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/errs"
)

func TestToNumber(t *testing.T) {
	t.Run("given decimal text, when converted, then it is the nearest float64", func(t *testing.T) {
		for in, want := range map[string]float64{
			"12.5": 12.5, "-0": math.Copysign(0, -1), "5e-324": math.SmallestNonzeroFloat64, "9007199254740991": 1<<53 - 1, "0e999999999": 0, "1" + strings.Repeat("0", 20_000) + "e-20000": 1,
		} {
			got, err := ToNumber(in)
			if err != nil || math.Float64bits(got) != math.Float64bits(want) {
				t.Errorf("ToNumber(%.30q) = %v, %v; want %v", in, got, err, want)
			}
		}
	})
	t.Run("given text it cannot convert, when converted, then each has its error", func(t *testing.T) {
		for in, want := range map[string]error{
			" 1": errs.ErrInvalidFormat, "1 ": errs.ErrInvalidFormat, "": errs.ErrInvalidFormat, "0x1": errs.ErrInvalidFormat,
			"1e400": errs.ErrInvalidArgValue, "-1e999999999": errs.ErrInvalidArgValue, "9007199254740992": errs.ErrOutOfRange, "-1e21": errs.ErrOutOfRange,
			"1e-400": errs.ErrUnderflow, "-1e-999999999": errs.ErrUnderflow, "0.001e-321": errs.ErrUnderflow,
		} {
			if _, err := ToNumber(in); !errors.Is(err, want) {
				t.Errorf("ToNumber(%q) error = %v, want %v", in, err, want)
			}
		}
	})
}

func TestSafeConversions(t *testing.T) {
	t.Run("given padded text, when converted safely, then the space is ignored", func(t *testing.T) {
		f, okF := SafeToNumber("\ufeff 12.5\u00a0")
		i, okI := SafeToInteger("\t+0005\n")
		b, okB := SafeToBigInt(" -123456789012345678901234567890 ")
		s, okS := SafeToDecimalString(" 1.50e1 ")
		if !okF || f != 12.5 || !okI || i != 5 || !okB || b.String() != "-123456789012345678901234567890" || !okS || s != "15" {
			t.Errorf("got %v %v, %v %v, %v %v, %q %v", f, okF, i, okI, b, okB, s, okS)
		}
	})
	t.Run("given text it cannot stand for, when converted safely, then it reports false", func(t *testing.T) {
		for _, in := range []string{"", "  ", "\u008512", "abc", "1e400", "1e-400", "9007199254740992"} {
			if f, ok := SafeToNumber(in); ok {
				t.Errorf("SafeToNumber(%q) = %v, true", in, f)
			}
		}
		for _, in := range []string{"", "1.0", "1e3", "1_000", "9007199254740992", "-9007199254740992", "99999999999999999999"} {
			if i, ok := SafeToInteger(in); ok {
				t.Errorf("SafeToInteger(%q) = %v, true", in, i)
			}
		}
		for _, in := range []string{"", "1.0", "0x1", "1_000", "+-1"} {
			if b, ok := SafeToBigInt(in); ok {
				t.Errorf("SafeToBigInt(%q) = %v, true", in, b)
			}
		}
		for _, in := range []string{"", "abc", "1e400000"} {
			if s, ok := SafeToDecimalString(in); ok {
				t.Errorf("SafeToDecimalString(%q) = %q, true", in, s)
			}
		}
	})
	t.Run("given a zero mantissa, when converted safely, then an exponent digit is not an underflow", func(t *testing.T) {
		if f, ok := SafeToNumber("0e5"); !ok || f != 0 {
			t.Errorf("SafeToNumber = %v, %v", f, ok)
		}
	})
}

func TestLongText(t *testing.T) {
	zeros := strings.Repeat("0", 600_100)
	t.Run("given text longer than decimal.Parse reads, when converted to a float64, then its value decides", func(t *testing.T) {
		for _, in := range []string{zeros + "1", "1." + zeros, "0." + zeros + "1e600101"} {
			if got, err := ToNumber(in); err != nil || got != 1 {
				t.Errorf("ToNumber(%.10q...) = %v, %v; want 1", in, got, err)
			}
			if got, ok := SafeToNumber(in); !ok || got != 1 {
				t.Errorf("SafeToNumber(%.10q...) = %v, %v; want 1", in, got, ok)
			}
		}
	})
}

func TestSafeToBigIntLong(t *testing.T) {
	t.Run("given text long enough to be halved, when read, then every digit counts", func(t *testing.T) {
		got, ok := SafeToBigInt("-" + strings.Repeat("9", 100_001))
		want := new(big.Int).Exp(big.NewInt(10), big.NewInt(100_001), nil)
		if !ok || got.Cmp(want.Sub(big.NewInt(1), want)) != 0 {
			t.Errorf("SafeToBigInt = %v; want -(10^100001-1)", ok)
		}
	})
}

func TestSafeToBigIntZeros(t *testing.T) {
	t.Run("given leading and inner zeros around the halving lengths, when read, then the value is exact", func(t *testing.T) {
		for _, n := range []int{1, 19, 20, 1999, 2000, 2001, 4001, 8001, 20_011} {
			for _, digits := range []string{
				strings.Repeat("0", n),
				strings.Repeat("0", n) + "1",
				"1" + strings.Repeat("0", n),
				"1" + strings.Repeat("0", n) + "1",
				strings.Repeat("9081726354", n/10+1)[:n],
			} {
				for _, sign := range []string{"", "+", "-"} {
					want, _ := new(big.Int).SetString(sign+digits, 10)
					if got, ok := SafeToBigInt(sign + digits); !ok || got.Cmp(want) != 0 {
						t.Fatalf("SafeToBigInt(%s%.20s..., %d digits) is wrong", sign, digits, len(digits))
					}
				}
			}
		}
	})
}

// Reading digit by digit took about 17 s for this on the machine where halving took 2 s.
func BenchmarkSafeToBigIntLong(b *testing.B) {
	text := strings.Repeat("9", 4_000_000)
	for b.Loop() {
		SafeToBigInt(text)
	}
}
