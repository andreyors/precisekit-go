package decimal_test

import (
	"reflect"
	"testing"

	"github.com/andreyors/precisekit-go/decimal"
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
