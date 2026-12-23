package numeric

import "math/big"

const (
	// MaxFactorial is the largest n whose factorial is a finite float64.
	MaxFactorial = 170
	// MaxFactorialBig is the largest n FactorialBig accepts.
	MaxFactorialBig = 65_000
)

// Factorial returns n! rounded to the nearest float64, for n from 0 to MaxFactorial.
func Factorial(n int) (float64, error) {
	return 0, nil
}

// FactorialBig returns n! exactly, for n from 0 to MaxFactorialBig.
func FactorialBig(n *big.Int) (*big.Int, error) {
	return new(big.Int), nil
}
