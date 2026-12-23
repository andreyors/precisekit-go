package numeric

import (
	"fmt"
	"math/big"
	"math/bits"
	"sync"

	"github.com/andreyors/precisekit-go/errs"
)

const (
	// MaxFibonacci is the largest n whose Fibonacci number is a finite float64.
	MaxFibonacci = 1476
	// MaxFibonacciBig is the largest n FibonacciBig accepts.
	MaxFibonacciBig = 1_000_000
)

var fibonaccis = sync.OnceValue(func() *[MaxFibonacci + 1]float64 {
	var table [MaxFibonacci + 1]float64
	a, b, float := new(big.Int), big.NewInt(1), new(big.Float)
	for n := range table {
		table[n], _ = float.SetPrec(0).SetInt(a).Float64()
		a, b = b, a.Add(a, b)
	}
	return &table
})

// Fibonacci returns F(n) rounded to the nearest float64, with F(0) = 0.
func Fibonacci(n int) (float64, error) {
	if n < 0 || n > MaxFibonacci {
		return 0, fmt.Errorf("%w: fibonacci of %d; a float64 holds n from 0 to %d", errs.ErrOutOfRange, n, MaxFibonacci)
	}
	return fibonaccis()[n], nil
}

// FibonacciBig returns F(n) exactly, for n from 0 to MaxFibonacciBig.
func FibonacciBig(n *big.Int) (*big.Int, error) {
	k, err := index(n, "fibonacci", MaxFibonacciBig)
	if err != nil {
		return nil, err
	}
	return fastDoubling(uint(k)), nil
}

// fastDoubling uses F(2k) = F(k)(2F(k+1) - F(k)) and F(2k+1) = F(k)^2 + F(k+1)^2.
func fastDoubling(n uint) *big.Int {
	a, b := new(big.Int), big.NewInt(1) // F(k), F(k+1)
	c, d, t := new(big.Int), new(big.Int), new(big.Int)
	for bit := bits.Len(n) - 1; bit >= 0; bit-- {
		c.Mul(a, t.Sub(t.Lsh(b, 1), a))
		d.Add(d.Mul(a, a), t.Mul(b, b))
		if n>>bit&1 == 1 {
			a.Set(d)
			b.Add(c, d)
		} else {
			a.Set(c)
			b.Set(d)
		}
	}
	return a
}
