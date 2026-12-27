package decimal_test

import (
	"errors"
	"math"
	"math/big"
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/errs"
)

func dec(t *testing.T, s string) decimal.Decimal {
	t.Helper()
	d, err := decimal.Parse(s)
	if err != nil {
		t.Fatalf("Parse(%q): %v", s, err)
	}
	return d
}

func TestParseAndString(t *testing.T) {
	t.Run("given plain or exponent notation, when parsed, then it prints plain", func(t *testing.T) {
		for in, want := range map[string]string{
			"12.50": "12.5", "-.5": "-0.5", "+007": "7", "1.": "1", "1e3": "1000", "-1E-3": "-0.001", "-0": "0", "0e99999999999999999999": "0",
		} {
			if got := dec(t, in).String(); got != want {
				t.Errorf("Parse(%q) = %q, want %q", in, got, want)
			}
		}
	})
	t.Run("given text that is not a number, when parsed, then it is an invalid number", func(t *testing.T) {
		for _, in := range []string{"", " 1", "1 ", "1,5", "0x10", "1e", ".", "+", "--1", "1.2.3", "Infinity", "NaN", "1_000"} {
			if _, err := decimal.Parse(in); !errors.Is(err, errs.ErrInvalidFormat) {
				t.Errorf("Parse(%q) error = %v, want errs.ErrInvalidFormat", in, err)
			}
		}
	})
	t.Run("given magnitudes at the limits, when parsed, then only those inside are accepted", func(t *testing.T) {
		for in, want := range map[string]error{
			"1e300000": nil, "9.9e300000": nil, "1e-300000": nil, "10e299999": nil,
			"1e300001": errs.ErrOverflow, "10e300000": errs.ErrOverflow, "1e-300001": errs.ErrUnderflow, "0.1e-300000": errs.ErrUnderflow,
			strings.Repeat("0", 600_100) + "1": errs.ErrOverflow, strings.Repeat("0", 600_099) + "1": nil,
		} {
			if _, err := decimal.Parse(in); !errors.Is(err, want) {
				t.Errorf("Parse(%.20q) error = %v, want %v", in, err, want)
			}
		}
	})
}

func TestConstructors(t *testing.T) {
	t.Run("given integers, when converted, then value and sign are kept", func(t *testing.T) {
		n := big.NewInt(-42)
		b, err := decimal.FromBig(n)
		if err != nil || b.String() != "-42" || n.Int64() != -42 || decimal.FromInt(math.MinInt64).String() != "-9223372036854775808" {
			t.Errorf("FromBig = %v, %v; FromInt = %v", b, err, decimal.FromInt(math.MinInt64))
		}
		d, err := decimal.New(n, -2)
		if err != nil || d.String() != "-0.42" || d.BigInt().Sign() != 0 || d.Exponent() != -1 || d.DecimalPlaces() != 2 {
			t.Errorf("New = %v, %v", d, err)
		}
	})
	t.Run("given values past the limits, when converted, then they overflow or vanish", func(t *testing.T) {
		limit := new(big.Int).Lsh(big.NewInt(1), decimal.MaxBigBits)
		if _, err := decimal.FromBig(limit); !errors.Is(err, errs.ErrOverflow) {
			t.Errorf("FromBig(2^%d) error = %v", decimal.MaxBigBits, err)
		}
		if _, err := decimal.FromBig(limit.Sub(limit, big.NewInt(1))); err != nil {
			t.Errorf("FromBig(2^%d-1) error = %v", decimal.MaxBigBits, err)
		}
		if _, err := decimal.New(big.NewInt(1), math.MaxInt); !errors.Is(err, errs.ErrOverflow) {
			t.Errorf("New(1, MaxInt) error = %v", err)
		}
		if d, err := decimal.New(big.NewInt(-1), math.MinInt); err != nil || !d.IsZero() || !d.Signbit() {
			t.Errorf("New(-1, MinInt) = %v, %v; want -0", d, err)
		}
	})
	t.Run("given a float64, when converted, then its shortest decimal is used", func(t *testing.T) {
		d, err := decimal.FromFloat(0.1)
		zero, errZero := decimal.FromFloat(math.Copysign(0, -1))
		if err != nil || d.String() != "0.1" || errZero != nil || !zero.Signbit() || zero.Sign() != 0 {
			t.Errorf("FromFloat = %v, %v; %v, %v", d, err, zero, errZero)
		}
		for _, f := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
			if _, err := decimal.FromFloat(f); !errors.Is(err, errs.ErrInvalidNumber) {
				t.Errorf("FromFloat(%v) error = %v", f, err)
			}
		}
	})
}

func TestFloat64(t *testing.T) {
	t.Run("given a value in range, when converted, then it is the nearest float64", func(t *testing.T) {
		for in, want := range map[string]float64{"0.1": 0.1, "-2.5": -2.5, "-0": 0, "1." + strings.Repeat("0", 900) + "1": 1, "1.7976931348623157e308": math.MaxFloat64} {
			got, err := dec(t, in).Float64()
			if err != nil || math.Float64bits(got) != math.Float64bits(want) {
				t.Errorf("Float64(%.20s) = %v, %v; want %v", in, got, err, want)
			}
		}
	})
	t.Run("given a value outside the range, when converted, then it is an error", func(t *testing.T) {
		for in, want := range map[string]error{"2e308": errs.ErrOverflow, "-1e300000": errs.ErrOverflow, "1e-400": errs.ErrUnderflow, "-1e-300000": errs.ErrUnderflow} {
			if _, err := dec(t, in).Float64(); !errors.Is(err, want) {
				t.Errorf("Float64(%s) error = %v, want %v", in, err, want)
			}
		}
	})
}

func TestArithmetic(t *testing.T) {
	t.Run("given two decimals, when combined, then the result is exact", func(t *testing.T) {
		a, b := dec(t, "0.1"), dec(t, "-0.03")
		for name, c := range map[string]struct {
			op   func(decimal.Decimal) (decimal.Decimal, error)
			want string
		}{"add": {a.Add, "0.07"}, "sub": {a.Sub, "0.13"}, "mul": {a.Mul, "-0.003"}, "rem": {a.Rem, "0.01"}} {
			if got, err := c.op(b); err != nil || got.String() != c.want {
				t.Errorf("%s = %v, %v; want %s", name, got, err, c.want)
			}
		}
		if a.String() != "0.1" || b.String() != "-0.03" {
			t.Errorf("operands changed to %v, %v", a, b)
		}
		if a.Neg().String() != "-0.1" || b.Abs().String() != "0.03" || a.Cmp(b) != 1 || b.Cmp(a) != -1 || a.Cmp(a) != 0 {
			t.Errorf("Neg, Abs or Cmp is wrong")
		}
	})
	t.Run("given signed zeros, when combined, then the sign follows the original", func(t *testing.T) {
		zero, minus, one := dec(t, "0"), dec(t, "-0"), dec(t, "1")
		check := func(name string, d decimal.Decimal, err error, negative bool) {
			if err != nil || !d.IsZero() || d.Signbit() != negative {
				t.Errorf("%s = %v signbit %v, %v; want signbit %v", name, d, d.Signbit(), err, negative)
			}
		}
		d, err := minus.Add(minus)
		check("-0 + -0", d, err, true)
		d, err = minus.Add(zero)
		check("-0 + 0", d, err, false)
		d, err = minus.Sub(zero)
		check("-0 - 0", d, err, true)
		d, err = minus.Mul(one)
		check("-0 * 1", d, err, true)
		d, err = minus.Rem(one)
		check("-0 %% 1", d, err, true)
		d, err = one.Neg().Rem(one)
		check("-1 %% 1", d, err, true)
		if minus.Cmp(zero) != 0 {
			t.Error("-0 != 0")
		}
	})
	t.Run("given a zero divisor, when taking the remainder, then it is a division by zero", func(t *testing.T) {
		if _, err := dec(t, "1").Rem(dec(t, "-0")); !errors.Is(err, errs.ErrDivisionByZero) {
			t.Errorf("Rem error = %v", err)
		}
	})
	t.Run("given a product past the limits, when multiplied, then it overflows or vanishes", func(t *testing.T) {
		if _, err := dec(t, "1e300000").Mul(dec(t, "10")); !errors.Is(err, errs.ErrOverflow) {
			t.Errorf("Mul error = %v", err)
		}
		if _, err := dec(t, "9e300000").Add(dec(t, "9e300000")); !errors.Is(err, errs.ErrOverflow) {
			t.Errorf("Add error = %v", err)
		}
		if d, err := dec(t, "-1e-300000").Mul(dec(t, "0.1")); err != nil || !d.IsZero() || !d.Signbit() {
			t.Errorf("Mul = %v, %v; want -0", d, err)
		}
	})
}

func TestRound(t *testing.T) {
	t.Run("given 2.5 and -2.5, when rounded in each mode, then the ties resolve as named", func(t *testing.T) {
		for name, want := range map[string][2]string{
			"half-up": {"3", "-3"}, "half-down": {"2", "-2"}, "half-even": {"2", "-2"}, "up": {"3", "-3"}, "down": {"2", "-2"}, "ceil": {"3", "-2"}, "floor": {"2", "-3"},
		} {
			mode, err := decimal.ParseRoundingMode(name)
			if err != nil {
				t.Fatalf("ParseRoundingMode(%q): %v", name, err)
			}
			for i, in := range []string{"2.5", "-2.5"} {
				if got, err := dec(t, in).Round(0, mode); err != nil || got.String() != want[i] {
					t.Errorf("Round(%s, %s) = %v, %v; want %s", in, name, got, err, want[i])
				}
			}
		}
	})
	t.Run("given digits far below the last place, when rounded up, then one unit appears", func(t *testing.T) {
		if got, err := dec(t, "1e-9000").Round(2, decimal.Up); err != nil || got.String() != "0.01" {
			t.Errorf("Round = %v, %v", got, err)
		}
		if got, err := dec(t, "-0.001").Round(2, decimal.HalfUp); err != nil || !got.IsZero() || !got.Signbit() {
			t.Errorf("Round = %v, %v; want -0", got, err)
		}
	})
	t.Run("given places or a mode out of range, when rounded, then it is out of range", func(t *testing.T) {
		one := dec(t, "1")
		for _, c := range []struct {
			places int
			mode   decimal.RoundingMode
		}{{-1, decimal.HalfUp}, {decimal.MaxExponent + 1, decimal.HalfUp}, {0, decimal.Floor + 1}} {
			if _, err := one.Round(c.places, c.mode); !errors.Is(err, errs.ErrOutOfRange) {
				t.Errorf("Round(%d, %d) error = %v", c.places, c.mode, err)
			}
		}
		if _, err := decimal.ParseRoundingMode("nearest"); !errors.Is(err, errs.ErrOutOfRange) {
			t.Errorf("ParseRoundingMode error = %v", err)
		}
	})
}

func TestQuo(t *testing.T) {
	t.Run("given a quotient, when divided, then it keeps the asked significant digits", func(t *testing.T) {
		for _, c := range []struct {
			a, b      string
			precision int
			mode      decimal.RoundingMode
			want      string
		}{
			{"1", "3", 5, decimal.HalfUp, "0.33333"}, {"-2", "3", 3, decimal.HalfUp, "-0.667"}, {"1", "8", 40, decimal.HalfUp, "0.125"},
			{"1", "8", 2, decimal.HalfEven, "0.12"}, {"-1", "8", 2, decimal.Floor, "-0.13"}, {"250001", "100000", 1, decimal.HalfDown, "3"},
			{"123456", "1", 2, decimal.Down, "120000"},
		} {
			got, err := dec(t, c.a).Quo(dec(t, c.b), c.precision, c.mode)
			if err != nil || got.String() != c.want {
				t.Errorf("Quo(%s, %s, %d, %d) = %v, %v; want %s", c.a, c.b, c.precision, c.mode, got, err, c.want)
			}
		}
	})
	t.Run("given a zero, when divided, then the zero keeps the sign of the quotient", func(t *testing.T) {
		if got, err := dec(t, "-0").Quo(dec(t, "7"), 3, decimal.HalfUp); err != nil || !got.IsZero() || !got.Signbit() {
			t.Errorf("Quo = %v, %v; want -0", got, err)
		}
	})
	t.Run("given bad arguments, when divided, then each has its error", func(t *testing.T) {
		one, zero := dec(t, "1"), dec(t, "0")
		for name, c := range map[string]struct {
			b         decimal.Decimal
			precision int
			mode      decimal.RoundingMode
			want      error
		}{
			"precision 0": {one, 0, decimal.HalfUp, errs.ErrOutOfRange}, "precision too high": {one, decimal.MaxPrecision + 1, decimal.HalfUp, errs.ErrOutOfRange},
			"mode": {one, 1, 7, errs.ErrOutOfRange}, "zero divisor": {zero, 1, decimal.HalfUp, errs.ErrDivisionByZero},
		} {
			if _, err := one.Quo(c.b, c.precision, c.mode); !errors.Is(err, c.want) {
				t.Errorf("%s: error = %v, want %v", name, err, c.want)
			}
		}
		if _, err := one.Quo(one, decimal.MaxPrecision, decimal.HalfUp); err != nil {
			t.Errorf("maximum precision: %v", err)
		}
	})
}

func TestSqrt(t *testing.T) {
	t.Run("given a non-negative value, when rooted, then it is rounded half-up", func(t *testing.T) {
		for _, c := range []struct {
			in        string
			precision int
			want      string
		}{{"4", 40, "2"}, {"2", 10, "1.414213562"}, {"6.25", 1, "3"}, {"1e-300000", 40, "1e-150000"}, {"99999999999999999999999999", 3, "10000000000000"}} {
			got, err := dec(t, c.in).Sqrt(c.precision)
			want := dec(t, c.want)
			if err != nil || got.Cmp(want) != 0 {
				t.Errorf("Sqrt(%s, %d) = %.40s, %v; want %s", c.in, c.precision, got, err, c.want)
			}
		}
		if got, err := dec(t, "-0").Sqrt(5); err != nil || !got.Signbit() {
			t.Errorf("Sqrt(-0) = %v, %v", got, err)
		}
	})
	t.Run("given a negative value or a bad precision, when rooted, then it is out of range", func(t *testing.T) {
		if _, err := dec(t, "-1").Sqrt(5); !errors.Is(err, errs.ErrOutOfRange) {
			t.Errorf("Sqrt(-1) error = %v", err)
		}
		if _, err := dec(t, "4").Sqrt(0); !errors.Is(err, errs.ErrOutOfRange) {
			t.Errorf("Sqrt precision 0 error = %v", err)
		}
	})
}

func TestPow(t *testing.T) {
	t.Run("given an integer exponent, when raised, then it is exact or rounded as asked", func(t *testing.T) {
		for _, c := range []struct {
			base, exponent string
			precision      int
			want           string
		}{
			{"1.5", "3", 0, "3.375"}, {"1.5", "3", 2, "3.4"}, {"-2", "3", 0, "-8"}, {"2", "-2", 40, "0.25"}, {"3", "-1", 4, "0.3333"}, {"0", "0", 5, "1"}, {"0", "5", 5, "0"},
		} {
			got, err := dec(t, c.base).Pow(dec(t, c.exponent), c.precision)
			if err != nil || got.String() != c.want {
				t.Errorf("Pow(%s, %s, %d) = %v, %v; want %s", c.base, c.exponent, c.precision, got, err, c.want)
			}
		}
	})
	t.Run("given a tie only digits far beyond the working limit can decide, when raised, then it is refused", func(t *testing.T) {
		// 1/base^2 is above 2.00…05 by about 10^-places.
		tie := new(big.Int).Add(new(big.Int).Mul(big.NewInt(2), tenTo(41)), big.NewInt(5))
		for places, want := range map[int]error{40_000: nil, 110_000: errs.ErrPrecisionLoss} {
			root := new(big.Int).Quo(tenTo(int64(2*places+41)), tie)
			got, err := newDec(t, root.Sqrt(root), -places).Pow(decimal.FromInt(-2), 41)
			if !errors.Is(err, want) || want == nil && got.String() != "2."+strings.Repeat("0", 39)+"1" {
				t.Errorf("Pow at %d places = %.50s, %v; want %v", places, got, err, want)
			}
		}
	})
	t.Run("given an exponent above 2^53, when raised, then every digit of it counts", func(t *testing.T) {
		for _, c := range []struct {
			base, exponent string
			precision      int
			want           string
		}{
			{"-1.0000000000000001", "9007199254740993", 20, "-2.4613744796429866134"},
			{"-1.0000000000000001", "9007199254740992", 20, "2.4613744796429863673"},
			{"-1", "9007199254740993", 0, "-1"}, {"-1", "1000000000000000000000001", 5, "-1"},
		} {
			got, err := dec(t, c.base).Pow(dec(t, c.exponent), c.precision)
			if err != nil || got.String() != c.want {
				t.Errorf("Pow(%s, %s, %d) = %v, %v; want %s", c.base, c.exponent, c.precision, got, err, c.want)
			}
		}
	})
	t.Run("given a power that underflows, when its reciprocal is taken, then it overflows", func(t *testing.T) {
		for _, c := range [][2]string{{"0.1", "-300001"}, {"-0.1", "-300001"}, {"1e-200000", "-2"}} {
			if got, err := dec(t, c[0]).Pow(dec(t, c[1]), 5); !errors.Is(err, errs.ErrOverflow) {
				t.Errorf("Pow(%s, %s, 5) = %.20v, %v; want an overflow", c[0], c[1], got, err)
			}
		}
	})
	t.Run("given arguments it cannot raise, when raised, then each has its error", func(t *testing.T) {
		for name, c := range map[string]struct {
			base, exponent string
			precision      int
			want           error
		}{
			"fraction": {"2", "0.5", 5, errs.ErrInvalidArgValue}, "huge exponent": {"2", "1e400", 5, errs.ErrInvalidArgValue},
			"exact reciprocal": {"2", "-1", 0, errs.ErrInvalidArgValue}, "zero reciprocal": {"0", "-1", 5, errs.ErrDivisionByZero},
			"precision": {"2", "2", -1, errs.ErrOutOfRange}, "exact too large": {"2", "1e9", 0, errs.ErrOverflow},
			"rounded too large": {"10", "300001", 5, errs.ErrOverflow},
		} {
			if _, err := dec(t, c.base).Pow(dec(t, c.exponent), c.precision); !errors.Is(err, c.want) {
				t.Errorf("%s: error = %v, want %v", name, err, c.want)
			}
		}
	})
}

func TestGCDAndLCM(t *testing.T) {
	t.Run("given fractions of any sign, when asked, then the results are non-negative", func(t *testing.T) {
		for _, c := range [][4]string{
			{"0.5", "0.25", "0.25", "0.5"}, {"-1.5", "2.5", "0.5", "7.5"}, {"0", "-0.5", "0.5", "0"}, {"0", "0", "0", "0"}, {"12", "18", "6", "36"}, {"1e-1000", "1", "1e-1000", "1"},
		} {
			a, b := dec(t, c[0]), dec(t, c[1])
			gcd, errGCD := decimal.GCD(a, b)
			lcm, errLCM := decimal.LCM(a, b)
			if errGCD != nil || errLCM != nil || gcd.Cmp(dec(t, c[2])) != 0 || lcm.Cmp(dec(t, c[3])) != 0 || gcd.Signbit() || lcm.Signbit() {
				t.Errorf("GCD, LCM(%s, %s) = %.20s, %.20s (%v, %v)", c[0], c[1], gcd, lcm, errGCD, errLCM)
			}
		}
	})
	t.Run("given too many places or too large a value, when asked, then it is an error", func(t *testing.T) {
		for _, fn := range []func(a, b decimal.Decimal) (decimal.Decimal, error){decimal.GCD, decimal.LCM} {
			if _, err := fn(dec(t, "1e-1001"), dec(t, "1")); !errors.Is(err, errs.ErrOutOfRange) {
				t.Errorf("1001 places: error = %v", err)
			}
			for _, args := range [][2]string{{"1e300000", "0.5"}, {"0.5", "1e300000"}} {
				if _, err := fn(dec(t, args[0]), dec(t, args[1])); !errors.Is(err, errs.ErrInvalidArgValue) {
					t.Errorf("%v: error = %v", args, err)
				}
			}
		}
	})
}

// nearTie returns a base whose power of 2^squarings is above the tie 2.00005 by about two
// unit in the given decimal place, so only about that many working digits can round it.
func nearTie(t *testing.T, squarings, places int) decimal.Decimal {
	t.Helper()
	scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(places)), nil)
	root := new(big.Int).Quo(new(big.Int).Mul(big.NewInt(200_005), scale), big.NewInt(100_000))
	for range squarings {
		root.Sqrt(root.Mul(root, scale))
	}
	base, err := decimal.New(root.Add(root, big.NewInt(2)), -places)
	if err != nil {
		t.Fatal(err)
	}
	return base
}

func TestPowWork(t *testing.T) {
	const squarings = 200
	exponent, err := decimal.FromBig(new(big.Int).Lsh(big.NewInt(1), squarings))
	if err != nil {
		t.Fatal(err)
	}
	t.Run("given a huge exponent and a tie within its work limit, when raised, then it is rounded up", func(t *testing.T) {
		got, err := nearTie(t, squarings, 2_000).Pow(exponent, 5)
		if err != nil || got.String() != "2.0001" {
			t.Errorf("Pow = %v, %v; want 2.0001", got, err)
		}
	})
	t.Run("given a huge exponent and a tie beyond its work limit, when raised, then it is refused", func(t *testing.T) {
		got, err := nearTie(t, squarings, 10_000).Pow(exponent, 5)
		if !errors.Is(err, errs.ErrPrecisionLoss) {
			t.Errorf("Pow = %v, %v; want %v", got, err, errs.ErrPrecisionLoss)
		}
	})
}

func TestAddOfOppositesIsPositiveZero(t *testing.T) {
	for _, s := range []string{"1.5", "-1.5", "123456789012345678901234567890.1"} {
		d, err := decimal.Parse(s)
		if err != nil {
			t.Fatal(err)
		}
		if sum, err := d.Add(d.Neg()); err != nil || !sum.IsZero() || sum.Signbit() {
			t.Errorf("%s + its negation = %v (signbit %t), %v; want 0", s, sum, sum.Signbit(), err)
		}
	}
}
