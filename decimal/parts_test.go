package decimal_test

import (
	"math/big"
	"testing"

	"github.com/andreyors/precisekit-go/decimal"
)

func TestCoefficient(t *testing.T) {
	for _, text := range []string{"0", "1", "-12.345", "1200", "0.001"} {
		t.Run("Given "+text+" When split and rebuilt Then it is the same value", func(t *testing.T) {
			d := dec(t, text)
			c, e := d.Coefficient()
			got, err := decimal.New(c, e)
			if err != nil || got.String() != text {
				t.Fatalf("New(%v, %d) = %v, %v; want %s", c, e, got, err, text)
			}
		})
	}
	t.Run("Given a value When the coefficient is changed Then the value is not", func(t *testing.T) {
		d := dec(t, "-5")
		c, _ := d.Coefficient()
		c.Add(c, big.NewInt(1))
		if d.String() != "-5" || c.String() != "-4" {
			t.Fatalf("value %v, coefficient %v; want -5 and -4", d, c)
		}
	})
}
