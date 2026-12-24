package decimal_test

// Cases added to kill surviving mutants: each pins a limit or a branch the scenario tests
// did not separate.

import (
	"errors"
	"math"
	"math/big"
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/errs"
)

func newDec(t *testing.T, coefficient *big.Int, exponent int) decimal.Decimal {
	t.Helper()
	d, err := decimal.New(coefficient, exponent)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return d
}

func tenTo(n int64) *big.Int { return new(big.Int).Exp(big.NewInt(10), big.NewInt(n), nil) }

func TestMutationLimits(t *testing.T) {
	t.Run("given 10001 significant digits, when divided, then it is out of range", func(t *testing.T) {
		one := decimal.FromInt(1)
		if _, err := one.Quo(one, 10_001, decimal.HalfUp); !errors.Is(err, errs.ErrOutOfRange) {
			t.Errorf("Quo error = %v", err)
		}
	})
	t.Run("given coefficients beyond 64 bits, when asked for the exponent, then it counts their digits", func(t *testing.T) {
		for n := int64(20); n <= 400; n++ {
			below := new(big.Int).Sub(tenTo(n), big.NewInt(1))
			if got, at := newDec(t, below, 0).Exponent(), newDec(t, tenTo(n), 0).Exponent(); got != int(n)-1 || at != int(n) {
				t.Errorf("Exponent around 10^%d = %d, %d", n, got, at)
			}
		}
	})
	t.Run("given a long coefficient near the top, when built, then it overflows", func(t *testing.T) {
		nines := new(big.Int).Sub(tenTo(200), big.NewInt(1))
		if _, err := decimal.New(nines, decimal.MaxExponent-180); !errors.Is(err, errs.ErrOverflow) {
			t.Errorf("New error = %v", err)
		}
	})
	t.Run("given a leading digit exactly at the bottom, when built, then it is kept", func(t *testing.T) {
		if d := newDec(t, big.NewInt(10), -decimal.MaxExponent-1); d.IsZero() {
			t.Error("New(10, -300001) underflowed")
		}
	})
	t.Run("given zero, when inspected, then it has no sign, exponent or fraction", func(t *testing.T) {
		fromBig, err := decimal.FromBig(new(big.Int))
		for _, d := range []decimal.Decimal{decimal.FromInt(0), fromBig} {
			if err != nil || d.Signbit() || d.Exponent() != 0 || d.DecimalPlaces() != 0 {
				t.Errorf("zero: signbit %v, exponent %d, places %d, %v", d.Signbit(), d.Exponent(), d.DecimalPlaces(), err)
			}
		}
	})
	t.Run("given an integer stored with a negative exponent, when asked, then it has no places", func(t *testing.T) {
		if d := newDec(t, big.NewInt(100), -2); !d.IsInteger() || d.DecimalPlaces() != 0 {
			t.Errorf("DecimalPlaces = %d", d.DecimalPlaces())
		}
	})
	t.Run("given values of each shape, when truncated to an integer, then the fraction is dropped", func(t *testing.T) {
		for in, want := range map[string]int64{"10": 10, "7": 7, "1.5": 1, "-12.5": -12, "0.5": 0, "1234.5678": 1234} {
			if got := dec(t, in).BigInt(); got.Int64() != want {
				t.Errorf("BigInt(%s) = %v, want %d", in, got, want)
			}
		}
	})
}

func TestMutationPow(t *testing.T) {
	// Each case truncates the working product just below a rounding tie, so the answer is
	// only right if the two bounds are compared and the width grows until they agree.
	t.Run("given powers next to a tie, when rounded, then they match the original", func(t *testing.T) {
		for _, c := range []struct {
			base, exponent int64
			precision      int
			coefficient    int64
			powerOfTen     int
		}{
			{40774041, -25, 1, 6, -191}, {12996902, -9, 2, 95, -66}, {73405069, -28, 2, 58, -222},
			{49150154, 24, 2, 40, 183}, {35051201, 7, 1, 7, 52}, {56552036, 18, 1, 4, 139},
		} {
			got, err := decimal.FromInt(c.base).Pow(decimal.FromInt(c.exponent), c.precision)
			if want := newDec(t, big.NewInt(c.coefficient), c.powerOfTen); err != nil || got.Cmp(want) != 0 {
				t.Errorf("Pow(%d, %d, %d) = %.20s, %v; want %de%d", c.base, c.exponent, c.precision, got, err, c.coefficient, c.powerOfTen)
			}
		}
	})
	t.Run("given an exponent of one and a huge base, when rounded, then the base is not squared", func(t *testing.T) {
		if got, err := dec(t, "1e200000").Pow(decimal.FromInt(1), 5); err != nil || got.Exponent() != 200_000 {
			t.Errorf("Pow error = %v", err)
		}
	})
	t.Run("given a long base whose power underflows, when rounded, then it is zero and its reciprocal overflows", func(t *testing.T) {
		base := dec(t, "1.2345678901234567890123456789e-10")
		if got, err := base.Pow(decimal.FromInt(100_000), 5); err != nil || !got.IsZero() {
			t.Errorf("Pow = %.20s, %v; want 0", got, err)
		}
		if _, err := base.Pow(decimal.FromInt(-100_000), 5); !errors.Is(err, errs.ErrOverflow) {
			t.Errorf("reciprocal error = %v", err)
		}
	})
	t.Run("given a base with trailing zeros, when raised exactly, then only its digits count against the limit", func(t *testing.T) {
		one := newDec(t, tenTo(1000), -1000)
		if got, err := one.Pow(decimal.FromInt(5000), 0); err != nil || got.String() != "1" {
			t.Errorf("Pow = %.20s, %v; want 1", got, err)
		}
	})
	t.Run("given exact powers at the size limits, when raised, then only those within are built", func(t *testing.T) {
		for _, c := range []struct {
			base  string
			times int64
			want  error
		}{
			// 17 has 5 bits, so 2^22 bits of coefficient allow 2^20 of them; 0.1 and 1.5 stop at
			// an exponent of 4*MaxExponent first.
			{"1.7", 1_048_576, nil}, {"1.7", 1_048_577, errs.ErrOverflow},
			{"1.5", 1_200_000, nil}, {"1.5", 1_200_001, errs.ErrOverflow},
		} {
			if _, err := dec(t, c.base).Pow(decimal.FromInt(c.times), 0); !errors.Is(err, c.want) {
				t.Errorf("Pow(%s, %d) error = %v, want %v", c.base, c.times, err, c.want)
			}
		}
	})
	t.Run("given a power just above a tie past 10000 digits, when rounded, then it rounds up", func(t *testing.T) {
		// base is the smallest 25000-place number whose fourth power exceeds 1 + 5e-10000.
		// Cutting base^2 to the working width takes the product below the tie.
		fourth := new(big.Int).Add(tenTo(100_000), new(big.Int).Mul(big.NewInt(5), tenTo(90_000)))
		root := fourth.Sqrt(fourth.Sqrt(fourth))
		base := newDec(t, root.Add(root, big.NewInt(1)), -25_000)
		got, err := base.Pow(decimal.FromInt(4), 10_000)
		if want := "1." + strings.Repeat("0", 9998) + "1"; err != nil || got.String() != want {
			t.Errorf("Pow = %.20s (%d characters), %v; want 1+1e-9999", got, len(got.String()), err)
		}
	})
	t.Run("given an exponent with more digits than the precision, when raised, then it rounds correctly", func(t *testing.T) {
		got, err := dec(t, "1.0000000001").Pow(dec(t, "10000000000"), 1)
		if err != nil || got.String() != "3" {
			t.Errorf("Pow = %.20s, %v; want 3", got, err)
		}
	})
	t.Run("given a truncated power past the width limit, when its reciprocal is rounded, then it matches the original", func(t *testing.T) {
		got, err := decimal.FromInt(3).Pow(decimal.FromInt(-100_000), 5)
		if want := newDec(t, big.NewInt(74_908), -47_717); err != nil || got.Cmp(want) != 0 {
			t.Errorf("Pow exponent = %d, %v; want 7.4908e-47713", got.Exponent(), err)
		}
	})
	t.Run("given an exponent of 1e21, when raised, then its length as text is that of the exponential form", func(t *testing.T) {
		// floor(1.5^(1e-21) * 10^600) + 1, from the series of ln 1.5 and exp.
		scale := tenTo(700)
		logarithm := new(big.Int)
		for k, power := int64(1), new(big.Int).Quo(scale, big.NewInt(5)); power.Sign() > 0; k, power = k+2, power.Quo(power, big.NewInt(25)) {
			logarithm.Add(logarithm, new(big.Int).Quo(power, big.NewInt(k)))
		}
		x := logarithm.Lsh(logarithm, 1).Quo(logarithm, tenTo(21))
		base := new(big.Int).Set(scale)
		for k, term := int64(1), new(big.Int).Set(scale); term.Sign() != 0; k++ {
			term.Mul(term, x).Quo(term, scale).Quo(term, big.NewInt(k))
			base.Add(base, term)
		}
		base.Quo(base, tenTo(100)).Add(base, big.NewInt(1))
		got, err := newDec(t, base, -600).Pow(newDec(t, big.NewInt(1), 21), 1)
		if err != nil || got.String() != "2" {
			t.Errorf("Pow = %v, %v; want 2", got, err)
		}
	})
	t.Run("given reciprocals next to the tie 1.5, when rounded, then those above it round up", func(t *testing.T) {
		// base is the 900-place number below 1/sqrt(1.5 + offset*1e-769). Every offset puts
		// 1/base^2 above 1.5, by amounts that different working widths can tell from it.
		for _, offset := range []int64{1815, 1794, 1682, 1528, 198} {
			tie := new(big.Int).Mul(big.NewInt(15), tenTo(768))
			root := new(big.Int).Quo(tenTo(2569), tie.Add(tie, big.NewInt(offset)))
			got, err := newDec(t, root.Sqrt(root), -900).Pow(decimal.FromInt(-2), 1)
			if err != nil || got.String() != "2" {
				t.Errorf("Pow at offset %d = %v, %v; want 2", offset, got, err)
			}
		}
	})
	t.Run("given a reciprocal just above a tie, when the digits that show it are far down, then it rounds up", func(t *testing.T) {
		// 1/base^-2 is above 2.00…05 by about 1e-999, far past the precision.
		for precision, want := range map[int]string{
			40: "2." + strings.Repeat("0", 38) + "1",
			41: "2." + strings.Repeat("0", 39) + "1",
		} {
			tie := new(big.Int).Add(new(big.Int).Mul(big.NewInt(2), tenTo(int64(precision))), big.NewInt(5))
			root := new(big.Int).Quo(tenTo(int64(2000+precision)), tie)
			got, err := newDec(t, root.Sqrt(root), -1000).Pow(decimal.FromInt(-2), precision)
			if err != nil || got.String() != want {
				t.Errorf("Pow at %d = %v, %v; want %s", precision, got, err, want)
			}
		}
	})
	t.Run("given an exact power far below the smallest magnitude, when raised past the work limit, then it is a signed zero", func(t *testing.T) {
		for _, c := range []struct {
			base     string
			times    int64
			negative bool
		}{{"0.1", 1_200_001, false}, {"-0.1", 1_200_001, true}, {"0.5", 10_000_000, false}} {
			got, err := dec(t, c.base).Pow(decimal.FromInt(c.times), 0)
			if err != nil || !got.IsZero() || got.Signbit() != c.negative {
				t.Errorf("Pow(%s, %d) = %.20s, %v; want zero, negative %v", c.base, c.times, got, err, c.negative)
			}
		}
	})
	t.Run("given an in-range exact power past the work limit, when refused, then the error does not call it too large", func(t *testing.T) {
		_, err := dec(t, "1.7").Pow(decimal.FromInt(1_048_577), 0)
		if !errors.Is(err, errs.ErrOverflow) || strings.Contains(err.Error(), "exceeds the supported magnitude") {
			t.Errorf("Pow error = %v", err)
		}
	})
	t.Run("given exact powers either side of the largest magnitude, when past the work limit, then only the outside one is called too large", func(t *testing.T) {
		for _, c := range []struct {
			base     string
			times    int64
			tooLarge bool
		}{{"1.1", 7_247_646, false}, {"1.7", 1_301_815, true}} {
			_, err := dec(t, c.base).Pow(decimal.FromInt(c.times), 0)
			if !errors.Is(err, errs.ErrOverflow) || strings.Contains(err.Error(), "exceeds the supported magnitude") != c.tooLarge {
				t.Errorf("Pow(%s, %d) error = %v", c.base, c.times, err)
			}
		}
	})
	t.Run("given an exact power just inside the smallest magnitude, when past the work limit, then it is refused, not zeroed", func(t *testing.T) {
		// Both lead at exactly 1e-300000, where a float64 logarithm lands a hair below.
		for _, c := range []struct {
			base  string
			times int64
		}{{"0.25118864315095802", 500_000}, {"0.31622776601683794", 600_000}} {
			got, err := dec(t, c.base).Pow(decimal.FromInt(c.times), 0)
			if !errors.Is(err, errs.ErrOverflow) {
				t.Errorf("Pow(%s, %d) = zero %v, %v; want the work limit", c.base, c.times, got.IsZero(), err)
			}
		}
	})
	t.Run("given a base just below 1, when its tiny exact power is past the work limit, then it is zero", func(t *testing.T) {
		for _, c := range []struct{ base, times string }{
			{"0.9999999999999999", "1e22"}, {"0.99999999999999999999", "1e27"}, {"-0.9999999999999999", "1e22"},
		} {
			got, err := dec(t, c.base).Pow(dec(t, c.times), 0)
			if err != nil || !got.IsZero() || got.Signbit() {
				t.Errorf("Pow(%s, %s) = %.20s, %v; want zero", c.base, c.times, got, err)
			}
		}
	})
	t.Run("given a base next to 1 past the work limit, when its size decides the error, then it is judged from the difference to 1", func(t *testing.T) {
		for _, c := range []struct {
			base, times string
			workLimit   bool
		}{
			{"0.9999999999999999", "5e21", true},     // about 1e-217147, in range
			{"1.0000000000000000001", "1e22", true},  // about 1e434, in range
			{"1.0000000000000000001", "1e26", false}, // about 1e4342945, too large
		} {
			_, err := dec(t, c.base).Pow(dec(t, c.times), 0)
			if !errors.Is(err, errs.ErrOverflow) || strings.Contains(err.Error(), "pass a precision") != c.workLimit {
				t.Errorf("Pow(%s, %s) error = %v", c.base, c.times, err)
			}
		}
	})
}

// An exact power that is too long to build is sorted into zero, too large or "pass a
// precision" by a float64 estimate of its decimal logarithm. These inputs put the estimate
// exactly on, or right next to, the edges.
func TestExactPowerEstimateEdges(t *testing.T) {
	const tooLong, tooLarge = "an exact power may not need more than", "result exceeds the supported magnitude"
	// nearOne is 1 + x, whose logarithm the estimate takes from x itself.
	nearOne := func(x float64) decimal.Decimal {
		d, err := decimal.FromFloat(x)
		if err != nil {
			t.Fatal(err)
		}
		if d, err = d.Add(decimal.FromInt(1)); err != nil {
			t.Fatal(err)
		}
		return d
	}
	long, err := decimal.Parse("15.84837724192007107")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name  string
		base  decimal.Decimal
		times int64
		want  string
	}{
		{"given an estimate exactly on the lower edge", nearOne(-0x1.ee186e5c531fap-02), 1 << 20, tooLong},
		{"given an estimate exactly on the upper edge", nearOne(0x1.8f7b0eaa2fa49p-02), 1 << 21, tooLarge},
		{"given an estimate between the largest magnitude and the upper edge", nearOne(math.Expm1(300001.0 / (1 << 20) * math.Ln10)), 1 << 20, tooLong},
		{"given a base whose 18th digit would move the estimate below the edge", long, 250004, tooLarge},
	} {
		t.Run(c.name+", when raised exactly, then the error says which", func(t *testing.T) {
			got, err := c.base.Pow(decimal.FromInt(c.times), 0)
			if !errors.Is(err, errs.ErrOverflow) || !strings.Contains(err.Error(), c.want) {
				t.Errorf("Pow = %.20s, %v; want an error saying %q", got, err, c.want)
			}
		})
	}
}

func TestMutationPowWidth(t *testing.T) {
	t.Run("given the documented width and work limits, when read, then they are 100000 digits and 500000", func(t *testing.T) {
		if decimal.MaxPowWidth != 100_000 || decimal.MaxPowWork != 500_000 {
			t.Errorf("MaxPowWidth, MaxPowWork = %d, %d", decimal.MaxPowWidth, decimal.MaxPowWork)
		}
	})
	t.Run("given a base that cuts down to one digit, when its reciprocal is rounded, then the bound stays above it", func(t *testing.T) {
		got, err := dec(t, "2."+strings.Repeat("0", 40)+"1").Pow(decimal.FromInt(-1), 5)
		if err != nil || got.String() != "0.5" {
			t.Errorf("Pow = %v, %v; want 0.5", got, err)
		}
	})
}

func TestMutationPowLongBase(t *testing.T) {
	t.Run("given a long base whose cut ends in zeros, when raised, then it is rounded and not refused", func(t *testing.T) {
		base := newDec(t, new(big.Int).Add(tenTo(200_000), big.NewInt(1)), 0)
		got, err := base.Pow(decimal.FromInt(1), 5)
		if want := newDec(t, big.NewInt(1), 200_000); err != nil || got.Cmp(want) != 0 {
			t.Errorf("Pow exponent = %d, %v; want 1e200000", got.Exponent(), err)
		}
	})
}
