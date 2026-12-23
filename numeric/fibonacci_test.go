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

func TestFibonacci(t *testing.T) {
	t.Run("given a small n, when asked for F(n), then it is exact", func(t *testing.T) {
		for n, want := range map[int]float64{0: 0, 1: 1, 2: 1, 3: 2, 10: 55, 78: 8944394323791464} {
			if got, err := Fibonacci(n); err != nil || got != want {
				t.Errorf("Fibonacci(%d) = %v, %v; want %v", n, got, err, want)
			}
		}
	})
	t.Run("given the largest float64 index, when asked, then it is finite", func(t *testing.T) {
		if got, err := Fibonacci(1476); err != nil || got != 1.3069892237633993e308 {
			t.Errorf("Fibonacci(1476) = %v, %v", got, err)
		}
	})
	t.Run("given n outside 0..1476, when asked, then it is out of range", func(t *testing.T) {
		for _, n := range []int{-1, 1477, math.MinInt, math.MaxInt} {
			if _, err := Fibonacci(n); !errors.Is(err, errs.ErrOutOfRange) {
				t.Errorf("Fibonacci(%d) error = %v, want errs.ErrOutOfRange", n, err)
			}
		}
	})
}

func TestFibonacciBig(t *testing.T) {
	t.Run("given n above float64 precision, when asked, then every digit is kept", func(t *testing.T) {
		got, err := FibonacciBig(big.NewInt(100))
		if err != nil || got.String() != "354224848179261915075" {
			t.Errorf("FibonacciBig(100) = %v, %v", got, err)
		}
	})
	t.Run("given the largest accepted n, when asked, then it is computed", func(t *testing.T) {
		got, err := FibonacciBig(big.NewInt(MaxFibonacciBig))
		if err != nil || got.BitLen() != 694_241 || new(big.Int).Mod(got, big.NewInt(1_000_000_000)).Int64() != 242_546_875 {
			t.Errorf("FibonacciBig(1000000): %d bits, %v", got.BitLen(), err)
		}
	})
	t.Run("given n outside 0..1000000, when asked, then it is out of range", func(t *testing.T) {
		for _, n := range []*big.Int{big.NewInt(-1), big.NewInt(MaxFibonacciBig + 1), new(big.Int).Lsh(big.NewInt(1), 64)} {
			if _, err := FibonacciBig(n); !errors.Is(err, errs.ErrOutOfRange) {
				t.Errorf("FibonacciBig(%v) error = %v, want errs.ErrOutOfRange", n, err)
			}
		}
	})
	t.Run("given a magnitude of 10^300000, when asked, then it overflows", func(t *testing.T) {
		if _, err := FibonacciBig(pow10(300_000)); !errors.Is(err, errs.ErrOverflow) {
			t.Errorf("error = %v, want errs.ErrOverflow", err)
		}
	})
}

func TestFibonacciParity(t *testing.T) {
	paritytest.Run(t, recording, "fibonacci", 144, func(args []json.RawMessage) (any, error, bool) {
		if n, ok := paritytest.BigArg(args[0]); ok {
			got, err := FibonacciBig(n)
			return got, err, true
		}
		if n, ok := paritytest.IntArg(args[0]); ok {
			got, err := Fibonacci(n)
			return got, err, true
		}
		return nil, nil, false
	})
}
