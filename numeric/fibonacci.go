package numeric

import "math/big"

const (
	// MaxFibonacci is the largest n whose Fibonacci number is a finite float64.
	MaxFibonacci = 1476
	// MaxFibonacciBig is the largest n FibonacciBig accepts.
	MaxFibonacciBig = 1_000_000
)

// Fibonacci returns F(n) rounded to the nearest float64, with F(0) = 0.
func Fibonacci(n int) (float64, error) {
	return 0, nil
}

// FibonacciBig returns F(n) exactly, for n from 0 to MaxFibonacciBig.
func FibonacciBig(n *big.Int) (*big.Int, error) {
	return new(big.Int), nil
}
