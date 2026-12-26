package decimal_test

import (
	"math/big"
	"reflect"
	"testing"

	"github.com/andreyors/precisekit-go/decimal"
)

// A caller may compare a returned big.Int with reflect.DeepEqual, which tells a zero with
// storage from a zero without any.
func TestZeroRepresentation(t *testing.T) {
	t.Run("given a zero decimal, when its coefficient is read, then it is the zero of new(big.Int)", func(t *testing.T) {
		fromBig, err := decimal.FromBig(new(big.Int))
		if err != nil {
			t.Fatal(err)
		}
		parsed, err := decimal.Parse("-0.00")
		if err != nil {
			t.Fatal(err)
		}
		for name, d := range map[string]decimal.Decimal{"FromInt": decimal.FromInt(0), "FromBig": fromBig, "Parse": parsed} {
			if c, _ := d.Coefficient(); !reflect.DeepEqual(c, new(big.Int)) {
				t.Errorf("%s: Coefficient() = %#v", name, *c)
			}
		}
	})
}
