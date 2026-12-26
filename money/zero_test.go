package money_test

import (
	"math/big"
	"reflect"
	"testing"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/money"
)

// A caller may compare minor units with reflect.DeepEqual, so the representation of a zero
// is kept: an amount of zero gives new(big.Int), and an amount rounded to zero gives one
// with empty storage, as long division leaves it.
func TestZeroMinorUnits(t *testing.T) {
	down := decimal.Down
	o := money.Options{Currency: "USD", Rounding: &down}
	check := func(t *testing.T, want *big.Int, amounts ...string) {
		t.Helper()
		for _, text := range amounts {
			amount, err := decimal.Parse(text)
			if err != nil {
				t.Fatal(err)
			}
			units, err := money.ToMinorUnits(amount, o)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(units, want) {
				t.Errorf("%s: %#v, want %#v", text, *units, *want)
			}
		}
	}
	t.Run("given an amount that rounds to zero, when converted to minor units, then the zero has empty storage", func(t *testing.T) {
		check(t, new(big.Int).SetBits([]big.Word{}), "0.001", "-0.001", "0.0000001", "0.00999999")
	})
	t.Run("given an amount of twenty decimals or more that rounds to zero, when converted to minor units, then the zero is new(big.Int)", func(t *testing.T) {
		check(t, new(big.Int), "0.00100000000000000001", "-0.00100000000000000001", "0.001000000000000000001")
	})
	t.Run("given an amount of zero, when converted to minor units, then the zero is new(big.Int)", func(t *testing.T) {
		check(t, new(big.Int), "0", "-0", "0.000", "0e5")
	})
}
