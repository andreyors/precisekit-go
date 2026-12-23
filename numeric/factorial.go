package numeric

import (
	"fmt"
	"math/big"
	"sync"

	"github.com/andreyors/precisekit-go/errs"
)

const (
	// MaxFactorial is the largest n whose factorial is a finite float64.
	MaxFactorial = 170
	// MaxFactorialBig is the largest n FactorialBig accepts.
	MaxFactorialBig = 65_000
)

var factorials = sync.OnceValue(func() *[MaxFactorial + 1]float64 {
	var table [MaxFactorial + 1]float64
	exact, float := big.NewInt(1), new(big.Float)
	for n := range table {
		if n > 0 {
			exact.Mul(exact, big.NewInt(int64(n)))
		}
		table[n], _ = float.SetPrec(0).SetInt(exact).Float64()
	}
	return &table
})

// Factorial returns n! rounded to the nearest float64, for n from 0 to MaxFactorial.
func Factorial(n int) (float64, error) {
	if n < 0 || n > MaxFactorial {
		return 0, fmt.Errorf("%w: factorial of %d; a float64 holds n from 0 to %d", errs.ErrOutOfRange, n, MaxFactorial)
	}
	return factorials()[n], nil
}

// FactorialBig returns n! exactly, for n from 0 to MaxFactorialBig.
func FactorialBig(n *big.Int) (*big.Int, error) {
	k, err := index(n, "factorial", MaxFactorialBig)
	if err != nil {
		return nil, err
	}
	return new(big.Int).MulRange(1, k), nil
}

// index reads the argument of a sequence function, which must lie in 0..limit.
func index(n *big.Int, fn string, limit int64) (int64, error) {
	if err := checkMagnitude(n, "n"); err != nil {
		return 0, err
	}
	if n.Sign() < 0 || !n.IsInt64() || n.Int64() > limit {
		return 0, fmt.Errorf("%w: %s needs n from 0 to %d", errs.ErrOutOfRange, fn, limit)
	}
	return n.Int64(), nil
}
