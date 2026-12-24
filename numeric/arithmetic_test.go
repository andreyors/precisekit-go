package numeric

import (
	"errors"
	"testing"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/errs"
)

func dec(s string) decimal.Decimal {
	d, err := decimal.Parse(s)
	if err != nil {
		panic(err)
	}
	return d
}

func decs(values ...string) []decimal.Decimal {
	out := make([]decimal.Decimal, len(values))
	for i, v := range values {
		out[i] = dec(v)
	}
	return out
}

// check compares a result with the text of the wanted number or with the wanted error.
func check(t *testing.T, name string, got decimal.Decimal, err error, want string, wantErr error) {
	t.Helper()
	switch {
	case wantErr != nil:
		if !errors.Is(err, wantErr) {
			t.Errorf("%s: error = %v, want %v", name, err, wantErr)
		}
	case err != nil || got.String() != want:
		t.Errorf("%s = %.60v, %v; want %s", name, got, err, want)
	}
}

func TestMultiplyAndDivide(t *testing.T) {
	t.Run("given two numbers, when multiplied or divided, then the result matches the methods", func(t *testing.T) {
		got, err := Multiply(dec("-1.5"), dec("2"))
		check(t, "Multiply", got, err, "-3", nil)
		got, err = Multiply(dec("0"), dec("1e-300000"))
		check(t, "Multiply zero", got, err, "0", nil)
		got, err = Divide(dec("2"), dec("3"), 3)
		check(t, "Divide", got, err, "0.667", nil)
		got, err = Divide(dec("0"), dec("3"), 3)
		check(t, "Divide zero", got, err, "0", nil)
	})
	t.Run("given a result too small or too large, when computed, then it is an error", func(t *testing.T) {
		got, err := Multiply(dec("1e-200000"), dec("1e-200000"))
		check(t, "Multiply", got, err, "", errs.ErrUnderflow)
		got, err = Multiply(dec("1e200000"), dec("1e200000"))
		check(t, "Multiply", got, err, "", errs.ErrOverflow)
		got, err = Divide(dec("1e-300000"), dec("1e10"), 5)
		check(t, "Divide", got, err, "", errs.ErrUnderflow)
		got, err = Divide(dec("1"), dec("0"), 5)
		check(t, "Divide", got, err, "", errs.ErrDivisionByZero)
		got, err = Divide(dec("1"), dec("1"), 0)
		check(t, "Divide", got, err, "", errs.ErrOutOfRange)
	})
}

func TestPower(t *testing.T) {
	t.Run("given an integer exponent, when raised, then integer bases stay exact", func(t *testing.T) {
		for _, c := range []struct {
			base, exponent string
			precision      int
			want           string
		}{
			{"15", "2", 1, "225"}, {"1.5", "3", 2, "3.4"}, {"2", "-2", 40, "0.25"}, {"0", "0", 40, "1"}, {"0", "3", 40, "0"}, {"5", "0", 40, "1"},
			{"-1", "1e400", 40, "1"}, {"-1", "3", 40, "-1"}, {"2", "1", 40, "2"}, {"1", "-7", 40, "1"}, {"-10", "3", 40, "-1000"}, {"-1.0000000000000001", "9007199254740993", 10, "-2.46137448"},
		} {
			got, err := Power(dec(c.base), dec(c.exponent), c.precision)
			check(t, "Power("+c.base+", "+c.exponent+")", got, err, c.want, nil)
		}
	})
	t.Run("given arguments it cannot raise, when raised, then each has its error", func(t *testing.T) {
		for _, c := range []struct {
			base, exponent string
			precision      int
			want           error
		}{
			{"2", "0.5", 40, errs.ErrNotInteger}, {"0", "-1", 40, errs.ErrDivisionByZero}, {"2", "2", 0, errs.ErrOutOfRange},
			{"10", "300002", 40, errs.ErrOverflow}, {"0.1", "-300002", 40, errs.ErrOverflow}, {"0.1", "300002", 40, errs.ErrUnderflow},
			{"10", "-300002", 40, errs.ErrUnderflow}, {"1.5", "1e400", 40, errs.ErrOverflow}, {"1.5", "-1e400", 40, errs.ErrUnderflow},
			{"0.1", "300001", 40, errs.ErrUnderflow}, {"10", "300001", 40, errs.ErrOverflow}, {"0.1", "-300001", 40, errs.ErrOverflow},
		} {
			got, err := Power(dec(c.base), dec(c.exponent), c.precision)
			check(t, "Power("+c.base+", "+c.exponent+")", got, err, "", c.want)
		}
	})
}

func TestPercentages(t *testing.T) {
	t.Run("given a value and a total, when asked, then the share is in percent", func(t *testing.T) {
		got, err := Percentage(dec("25"), dec("200"), 40)
		check(t, "Percentage", got, err, "12.5", nil)
		got, err = Percentage(dec("1"), dec("-0"), 40)
		check(t, "Percentage of zero", got, err, "0", nil)
		got, err = PercentageChange(dec("-50"), dec("25"), 40)
		check(t, "PercentageChange", got, err, "150", nil)
		got, err = PercentageChange(dec("1e-300000"), dec("1e-300000"), 40)
		check(t, "PercentageChange none", got, err, "0", nil)
	})
	t.Run("given bad arguments, when asked, then each has its error", func(t *testing.T) {
		got, err := Percentage(dec("1"), dec("0"), 0)
		check(t, "Percentage precision", got, err, "", errs.ErrOutOfRange)
		got, err = Percentage(dec("1e300000"), dec("1e300000"), 40)
		check(t, "Percentage overflow", got, err, "", errs.ErrOverflow)
		got, err = PercentageChange(dec("0"), dec("1"), 40)
		check(t, "PercentageChange zero", got, err, "", errs.ErrDivisionByZero)
		got, err = PercentageChange(dec("1"), dec("1"), 0)
		check(t, "PercentageChange precision", got, err, "", errs.ErrOutOfRange)
		got, err = PercentageChange(dec("9e300000"), dec("-9e300000"), 40)
		check(t, "PercentageChange difference", got, err, "", errs.ErrOverflow)
		got, err = PercentageChange(dec("1"), dec("1e300000"), 40)
		check(t, "PercentageChange scaled", got, err, "", errs.ErrOverflow)
	})
}

func TestClampAndRates(t *testing.T) {
	t.Run("given a range, when clamping, then the value stays inside", func(t *testing.T) {
		for in, want := range map[string]string{"0": "1", "2": "2", "5": "3", "1": "1", "3": "3"} {
			got, err := Clamp(dec(in), dec("1"), dec("3"))
			check(t, "Clamp("+in+")", got, err, want, nil)
		}
		got, err := Clamp(dec("1"), dec("3"), dec("2"))
		check(t, "Clamp reversed", got, err, "", errs.ErrOutOfRange)
	})
	t.Run("given a rate, when converted, then the scale is exact", func(t *testing.T) {
		got, err := PercentToRate(dec("7"))
		check(t, "PercentToRate", got, err, "0.07", nil)
		got, err = RateToPercent(dec("0.07"))
		check(t, "RateToPercent", got, err, "7", nil)
		got, err = BasisPointsToRate(dec("25"))
		check(t, "BasisPointsToRate", got, err, "0.0025", nil)
		got, err = RateToBasisPoints(dec("0.0025"))
		check(t, "RateToBasisPoints", got, err, "25", nil)
	})
}

func TestAggregates(t *testing.T) {
	t.Run("given values, when aggregated, then the results are exact and the order is kept", func(t *testing.T) {
		values := decs("3", "0.1", "-1", "0.2")
		got, err := Sum(values)
		check(t, "Sum", got, err, "2.3", nil)
		got, err = Average(values, 40)
		check(t, "Average", got, err, "0.575", nil)
		got, err = Median(values)
		check(t, "Median even", got, err, "0.15", nil)
		got, err = Median(values[:3])
		check(t, "Median odd", got, err, "0.1", nil)
		if values[0].String() != "3" || values[2].String() != "-1" {
			t.Errorf("Median changed its argument to %v", values)
		}
	})
	t.Run("given no values or too large ones, when aggregated, then zero or an error", func(t *testing.T) {
		for name, fn := range map[string]func([]decimal.Decimal) (decimal.Decimal, error){
			"Sum": Sum, "Median": Median, "Average": func(v []decimal.Decimal) (decimal.Decimal, error) { return Average(v, 40) },
		} {
			got, err := fn(nil)
			check(t, name+"(nil)", got, err, "0", nil)
			got, err = fn(decs("9e300000", "9e300000"))
			check(t, name+" overflow", got, err, "", errs.ErrOverflow)
		}
		got, err := Average(nil, 0)
		check(t, "Average precision", got, err, "", errs.ErrOutOfRange)
		got, err = Average(decs("1e-300000", "0"), 40)
		check(t, "Average underflow", got, err, "", errs.ErrUnderflow)
	})
}
