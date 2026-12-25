package decimal_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/errs"
)

func parsed(t *testing.T, s string) decimal.Decimal {
	t.Helper()
	d, err := decimal.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestStringFixedWritesExactlyThePlaces(t *testing.T) {
	for _, c := range []struct {
		in     string
		places int
		want   string
	}{
		{"0", 2, "0.00"}, {"19.9", 2, "19.90"}, {"-7", 3, "-7.000"}, {"1200", 0, "1200"},
		{"1e3", 2, "1000.00"}, {"0.05", 2, "0.05"}, {"2.345", 2, "2.34"}, {"2.355", 2, "2.36"},
		{"-0.001", 2, "0.00"}, {"9.999", 2, "10.00"}, {"5.5", -1, "6"},
	} {
		if got := parsed(t, c.in).StringFixed(c.places); got != c.want {
			t.Errorf("StringFixed(%s, %d) = %q, want %q", c.in, c.places, got, c.want)
		}
	}
}

func TestEqualComparesValues(t *testing.T) {
	if !parsed(t, "1.50").Equal(parsed(t, "15e-1")) || !parsed(t, "-0").Equal(decimal.Decimal{}) {
		t.Error("equal values reported unequal")
	}
	if parsed(t, "1").Equal(parsed(t, "-1")) {
		t.Error("unequal values reported equal")
	}
}

// == would compare pointers, so it must not compile.
func TestDecimalIsNotComparable(t *testing.T) {
	if reflect.TypeFor[decimal.Decimal]().Comparable() {
		t.Error("Decimal is comparable with ==")
	}
}

// Rounding may carry the largest value past the magnitude limit; printing it must still work.
func TestStringFixedAtTheMagnitudeLimit(t *testing.T) {
	nines := strings.Repeat("9", decimal.MaxExponent+1)
	carried := "1" + strings.Repeat("0", decimal.MaxExponent+1)
	for _, c := range []struct {
		name, in string
		places   int
		want     string
	}{
		{"given the largest integer part and a half, when written without places, then it carries past the limit", nines + ".5", 0, carried},
		{"given the largest negative value and a tie at the third place, when written with two, then it carries past the limit", "-" + nines + ".995", 2, "-" + carried + ".00"},
		{"given the largest integer part and less than a half, when written without places, then it stays", nines + ".4", 0, nines},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := parsed(t, c.in)
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("StringFixed(%d) panicked: %v", c.places, r)
				}
			}()
			if got := d.StringFixed(c.places); got != c.want {
				t.Errorf("StringFixed(%d) = %.20q... of %d bytes, want %d bytes", c.places, got, len(got), len(c.want))
			}
		})
	}
	t.Run("given such a value, when rounded, then it is still an overflow", func(t *testing.T) {
		if _, err := parsed(t, nines+".5").Round(0, decimal.HalfEven); !errors.Is(err, errs.ErrOverflow) {
			t.Errorf("Round error = %v", err)
		}
	})
}
