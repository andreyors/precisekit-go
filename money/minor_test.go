package money_test

import (
	"errors"
	"math/big"
	"testing"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/money"
)

var (
	usd = money.Options{Currency: "USD"}
	vnd = money.Options{Currency: "vnd"}
	gem = money.Options{Currency: "GEM", FractionDigits: new(18)}
)

func in(mode decimal.RoundingMode) money.Options {
	return money.Options{Currency: "USD", Rounding: &mode}
}

func dec(t testing.TB, s string) decimal.Decimal {
	t.Helper()
	d, err := decimal.Parse(s)
	if err != nil {
		t.Fatalf("Parse(%q): %v", s, err)
	}
	return d
}

func decs(t testing.TB, texts ...string) []decimal.Decimal {
	t.Helper()
	out := make([]decimal.Decimal, len(texts))
	for i, s := range texts {
		out[i] = dec(t, s)
	}
	return out
}

// check compares a result with the wanted value, or the error with the wanted sentinel.
func check[T comparable](t *testing.T, got T, err error, want T, wantErr error) {
	t.Helper()
	if wantErr != nil {
		if !errors.Is(err, wantErr) {
			t.Errorf("got %v, %v; want error %v", got, err, wantErr)
		}
		return
	}
	if err != nil || got != want {
		t.Errorf("got %v, %v; want %v", got, err, want)
	}
}

// checkAmount compares an amount by value with the wanted text; its decimals are a matter
// of printing, which the parity tests compare.
func checkAmount(t *testing.T, got decimal.Decimal, err error, want string, wantErr error) {
	t.Helper()
	if wantErr != nil {
		if !errors.Is(err, wantErr) {
			t.Errorf("got %v, %v; want error %v", got, err, wantErr)
		}
		return
	}
	if err != nil || !got.Equal(dec(t, want)) {
		t.Errorf("got %v, %v; want %s", got, err, want)
	}
}

func TestMinorUnits(t *testing.T) {
	t.Run("Given amounts within the scale When converted Then they are whole minor units", func(t *testing.T) {
		for _, c := range []struct {
			amount string
			o      money.Options
			want   string
		}{
			{"12.34", usd, "1234"}, {"-0.5", usd, "-50"}, {"0", usd, "0"}, {"7", vnd, "7"},
			{"1.000000000000000001", gem, "1000000000000000001"}, {"1.5", money.Options{Currency: "KWD"}, "1500"},
		} {
			units, err := money.ToMinorUnits(dec(t, c.amount), c.o)
			check(t, units.String(), err, c.want, nil)
		}
	})
	t.Run("Given more decimals than the scale When there is a rounding mode Then it rounds, else it is out of range", func(t *testing.T) {
		_, err := money.ToMinorUnits(dec(t, "1.005"), usd)
		check(t, 0, err, 0, errs.ErrOutOfRange)
		for mode, want := range map[decimal.RoundingMode]string{
			decimal.Up: "-101", decimal.Down: "-100", decimal.Ceil: "-100", decimal.Floor: "-101",
			decimal.HalfUp: "-101", decimal.HalfDown: "-100", decimal.HalfEven: "-100",
		} {
			units, err := money.ToMinorUnits(dec(t, "-1.005"), in(mode))
			check(t, units.String(), err, want, nil)
		}
		units, err := money.ToMinorUnits(dec(t, "1e-300000"), in(decimal.Ceil))
		check(t, units.String(), err, "1", nil)
	})
	t.Run("Given minor units When printed Then there are exactly the currency's decimals", func(t *testing.T) {
		for _, c := range []struct {
			units int64
			o     money.Options
			want  string
		}{{1234, usd, "12.34"}, {-5, usd, "-0.05"}, {0, usd, "0.00"}, {100, usd, "1.00"}, {-12345, vnd, "-12345"}, {1, gem, "0.000000000000000001"}} {
			got, err := money.FromMinorUnits(big.NewInt(c.units), c.o)
			checkAmount(t, got, err, c.want, nil)
		}
	})
	t.Run("Given options that cannot be used When any function runs Then it says why", func(t *testing.T) {
		for _, c := range []struct {
			o    money.Options
			want error
		}{
			{money.Options{}, errs.ErrOutOfRange},
			{money.Options{Currency: "ABC"}, errs.ErrOutOfRange},
			{money.Options{Currency: "AB1", FractionDigits: new(2)}, errs.ErrInvalidArgValue},
			{money.Options{Currency: "ABC", FractionDigits: new(19)}, errs.ErrOutOfRange},
			{money.Options{Currency: "ABC", FractionDigits: new(-1)}, errs.ErrOutOfRange},
			{money.Options{Currency: "USD", FractionDigits: new(3)}, errs.ErrInvalidArgValue},
			{in(decimal.Floor + 1), errs.ErrOutOfRange},
		} {
			got, err := money.ToMinorUnits(dec(t, "1"), c.o)
			check(t, got, err, nil, c.want)
		}
	})
	t.Run("Given a result beyond the supported size When converted Then it overflows", func(t *testing.T) {
		got, err := money.ToMinorUnits(dec(t, "1e299999"), usd)
		check(t, got, err, nil, errs.ErrOverflow)
		_, err = money.FromMinorUnits(new(big.Int).Lsh(big.NewInt(1), decimal.MaxBigBits), usd)
		check(t, 0, err, 0, errs.ErrOverflow)
	})
}

func TestArithmetic(t *testing.T) {
	a, b := dec(t, "10.10"), dec(t, "-0.20")
	t.Run("Given two amounts When combined Then the result is exact", func(t *testing.T) {
		got, err := money.Add(a, b, usd)
		checkAmount(t, got, err, "9.90", nil)
		got, err = money.Subtract(a, b, usd)
		checkAmount(t, got, err, "10.30", nil)
		for _, c := range []struct {
			x, y decimal.Decimal
			want int
		}{{a, b, 1}, {b, a, -1}, {a, a, 0}} {
			order, err := money.Compare(c.x, c.y, usd)
			check(t, order, err, c.want, nil)
		}
		got, err = money.Abs(b, usd)
		checkAmount(t, got, err, "0.20", nil)
		got, err = money.Negate(a, usd)
		checkAmount(t, got, err, "-10.10", nil)
		got, err = money.Negate(dec(t, "-0"), usd)
		checkAmount(t, got, err, "0.00", nil)
	})
	t.Run("Given a factor or percentage When applied Then the product rounds half-even", func(t *testing.T) {
		got, err := money.Multiply(dec(t, "0.05"), dec(t, "0.5"), usd)
		checkAmount(t, got, err, "0.02", nil)
		got, err = money.Multiply(dec(t, "0.05"), dec(t, "-0.5"), in(decimal.HalfUp))
		checkAmount(t, got, err, "-0.03", nil)
		got, err = money.PercentageOf(dec(t, "200"), dec(t, "15"), usd)
		checkAmount(t, got, err, "30.00", nil)
	})
	t.Run("Given a list When summed or ranked Then every amount counts", func(t *testing.T) {
		list := decs(t, "10.00", "2.50", "7.25")
		for want, f := range map[string]func([]decimal.Decimal, money.Options) (decimal.Decimal, error){"19.75": money.Sum, "2.50": money.Min, "10.00": money.Max} {
			got, err := f(list, usd)
			checkAmount(t, got, err, want, nil)
		}
		got, err := money.Sum(nil, usd)
		checkAmount(t, got, err, "0.00", nil)
		for _, f := range []func([]decimal.Decimal, money.Options) (decimal.Decimal, error){money.Min, money.Max} {
			got, err := f(nil, usd)
			checkAmount(t, got, err, "", errs.ErrOutOfRange)
		}
		for _, f := range []func([]decimal.Decimal, money.Options) (decimal.Decimal, error){money.Sum, money.Min, money.Max} {
			got, err := f(decs(t, "1", "0.001"), usd)
			checkAmount(t, got, err, "", errs.ErrOutOfRange)
		}
	})
	t.Run("Given an amount When asked for its sign Then rounding comes first", func(t *testing.T) {
		for _, c := range []struct {
			amount                   string
			zero, positive, negative bool
		}{{"0.004", true, false, false}, {"0.01", false, true, false}, {"-0.01", false, false, true}} {
			zero, err := money.IsZero(dec(t, c.amount), in(decimal.HalfEven))
			check(t, zero, err, c.zero, nil)
			positive, err := money.IsPositive(dec(t, c.amount), in(decimal.HalfEven))
			check(t, positive, err, c.positive, nil)
			negative, err := money.IsNegative(dec(t, c.amount), in(decimal.HalfEven))
			check(t, negative, err, c.negative, nil)
		}
	})
	t.Run("Given an inexact amount and no rounding mode When used Then every function refuses it", func(t *testing.T) {
		bad, one := dec(t, "0.001"), dec(t, "1")
		for _, f := range []func() (decimal.Decimal, error){
			func() (decimal.Decimal, error) { return money.Add(bad, one, usd) },
			func() (decimal.Decimal, error) { return money.Add(one, bad, usd) },
			func() (decimal.Decimal, error) { return money.Subtract(bad, one, usd) },
			func() (decimal.Decimal, error) { return money.Subtract(one, bad, usd) },
			func() (decimal.Decimal, error) { return money.Multiply(bad, one, usd) },
			func() (decimal.Decimal, error) { return money.PercentageOf(bad, one, usd) },
			func() (decimal.Decimal, error) { return money.Abs(bad, usd) },
			func() (decimal.Decimal, error) { return money.Negate(bad, usd) },
		} {
			got, err := f()
			checkAmount(t, got, err, "", errs.ErrOutOfRange)
		}
		_, err := money.Compare(bad, one, usd)
		check(t, 0, err, 0, errs.ErrOutOfRange)
		_, err = money.Compare(one, bad, usd)
		check(t, 0, err, 0, errs.ErrOutOfRange)
		for _, f := range []func(decimal.Decimal, money.Options) (bool, error){money.IsZero, money.IsPositive, money.IsNegative} {
			got, err := f(bad, usd)
			check(t, got, err, false, errs.ErrOutOfRange)
		}
	})
}
