package numeric

import (
	"encoding/json"
	"errors"
	"math"
	"math/big"
	"testing"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/paritytest"
)

// pow10 is 10^n.
func pow10(n int64) *big.Int { return new(big.Int).Exp(big.NewInt(10), big.NewInt(n), nil) }

// bigLimit is 2^996578, the first magnitude the original refuses.
func bigLimit() *big.Int { return new(big.Int).Lsh(big.NewInt(1), 996_578) }

func TestFactorial(t *testing.T) {
	t.Run("given a small n, when asked for n!, then it is exact", func(t *testing.T) {
		for n, want := range map[int]float64{0: 1, 1: 1, 2: 2, 5: 120, 10: 3628800, 18: 6402373705728000} {
			if got, err := Factorial(n); err != nil || got != want {
				t.Errorf("Factorial(%d) = %v, %v; want %v", n, got, err, want)
			}
		}
	})
	t.Run("given the largest float64 factorial, when asked, then it is finite", func(t *testing.T) {
		if got, err := Factorial(170); err != nil || got != 7.257415615307999e306 {
			t.Errorf("Factorial(170) = %v, %v", got, err)
		}
	})
	t.Run("given n outside 0..170, when asked, then it is out of range", func(t *testing.T) {
		for _, n := range []int{-1, 171, math.MinInt, math.MaxInt} {
			if _, err := Factorial(n); !errors.Is(err, errs.ErrOutOfRange) {
				t.Errorf("Factorial(%d) error = %v, want errs.ErrOutOfRange", n, err)
			}
		}
	})
}

func TestFactorialBig(t *testing.T) {
	t.Run("given n above float64 precision, when asked, then every digit is kept", func(t *testing.T) {
		got, err := FactorialBig(big.NewInt(25))
		if err != nil || got.String() != "15511210043330985984000000" {
			t.Errorf("FactorialBig(25) = %v, %v", got, err)
		}
	})
	t.Run("given the largest accepted n, when asked, then it is computed", func(t *testing.T) {
		got, err := FactorialBig(big.NewInt(MaxFactorialBig))
		if err != nil || got.BitLen() != 945_465 || got.TrailingZeroBits() != 64_989 {
			t.Errorf("FactorialBig(65000): %d bits, %d trailing zero bits, %v", got.BitLen(), got.TrailingZeroBits(), err)
		}
	})
	t.Run("given n outside 0..65000, when asked, then it is out of range", func(t *testing.T) {
		for _, n := range []*big.Int{big.NewInt(-1), big.NewInt(MaxFactorialBig + 1), new(big.Int).Lsh(big.NewInt(1), 64)} {
			if _, err := FactorialBig(n); !errors.Is(err, errs.ErrOutOfRange) {
				t.Errorf("FactorialBig(%v) error = %v, want errs.ErrOutOfRange", n, err)
			}
		}
	})
	t.Run("given a magnitude of 2^996578, when asked, then it overflows before the range check", func(t *testing.T) {
		limit := bigLimit()
		for _, n := range []*big.Int{limit, new(big.Int).Neg(limit)} {
			if _, err := FactorialBig(n); !errors.Is(err, errs.ErrOverflow) {
				t.Errorf("FactorialBig(±2^996578) error = %v, want errs.ErrOverflow", err)
			}
		}
		if _, err := FactorialBig(new(big.Int).Sub(limit, big.NewInt(1))); !errors.Is(err, errs.ErrOutOfRange) {
			t.Errorf("FactorialBig(2^996578-1) error = %v, want errs.ErrOutOfRange", err)
		}
	})
	t.Run("given an argument, when computing, then it is left unchanged", func(t *testing.T) {
		n := big.NewInt(20)
		if _, err := FactorialBig(n); err != nil || n.Int64() != 20 {
			t.Errorf("argument is now %v, err %v", n, err)
		}
	})
}

func TestFactorialParity(t *testing.T) {
	paritytest.Run(t, recording, "factorial", 144, func(args []json.RawMessage) (any, error, bool) {
		if n, ok := paritytest.BigArg(args[0]); ok {
			got, err := FactorialBig(n)
			return got, err, true
		}
		if n, ok := paritytest.IntArg(args[0]); ok {
			got, err := Factorial(n)
			return got, err, true
		}
		return nil, nil, false
	})
}
