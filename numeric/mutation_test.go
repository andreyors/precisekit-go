package numeric

// Cases added to kill surviving mutants.

import (
	"errors"
	"math/big"
	"slices"
	"testing"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/errs"
)

func TestMutationArithmetic(t *testing.T) {
	t.Run("given a small base and a huge exponent, when raised, then it overflows", func(t *testing.T) {
		if _, err := Power(decimal.FromInt(2), decimal.FromInt(2_000_000), 40); !errors.Is(err, errs.ErrOverflow) {
			t.Errorf("Power error = %v", err)
		}
	})
	t.Run("given a value equal to a bound but for the sign of zero, when clamped, then the value is kept", func(t *testing.T) {
		zero, minus, one := decimal.FromInt(0), decimal.FromInt(0).Neg(), decimal.FromInt(1)
		for _, c := range []struct {
			value, low, high decimal.Decimal
			negative         bool
		}{{zero, minus, one, false}, {minus, zero, one, true}, {zero, one.Neg(), minus, false}} {
			got, err := Clamp(c.value, c.low, c.high)
			if err != nil || got.Signbit() != c.negative {
				t.Errorf("Clamp(%v) signbit %v, %v; want %v", c.value, got.Signbit(), err, c.negative)
			}
		}
	})
}

func TestMutationRandom(t *testing.T) {
	// counted returns a source that plays draws and then zeros, and the number read.
	counted := func(draws ...float64) (func() float64, *int) {
		read := new(int)
		rest := slices.Clone(draws)
		return func() float64 {
			*read++
			if len(rest) == 0 {
				return 0
			}
			v := rest[0]
			rest = rest[1:]
			return v
		}, read
	}
	t.Run("given a range of exactly 2^64, when drawn, then two values are read", func(t *testing.T) {
		random, read := counted(0.5, 0.25)
		high := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 64), big.NewInt(1))
		got, err := RandomBig(new(big.Int), high, random)
		if err != nil || *read != 2 || got.Uint64() != 1<<63|1<<30 {
			t.Errorf("RandomBig = %v after %d draws, %v", got, *read, err)
		}
	})
	t.Run("given a candidate equal to the range size, when drawn, then it is rejected", func(t *testing.T) {
		// 312500000 * 2^32 >> 28 is 5e9, one past the top of the range.
		random, read := counted(312_500_000.0/(1<<32), 0)
		got, err := RandomBig(new(big.Int), big.NewInt(4_999_999_999), random)
		if err != nil || *read != 4 || got.Sign() != 0 {
			t.Errorf("RandomBig = %v after %d draws, %v; want 0 after 4", got, *read, err)
		}
	})
}
