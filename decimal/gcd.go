package decimal

import (
	"math/big"
)

// maxScale is the most decimal places GCD and LCM scale to integers.
const maxScale = 1_000

// GCD returns the greatest common divisor of a and b, which may have fractions: the GCD of
// 0.5 and 0.25 is 0.25. Signs are ignored. More than 1000 decimal places is
// errs.ErrOutOfRange.
func GCD(a, b Decimal) (Decimal, error) {
	return *new(Decimal), *new(error)
}

// LCM returns the least common multiple of a and b, or 0 when either is 0. Fractions are
// allowed, as in GCD.
func LCM(a, b Decimal) (Decimal, error) {
	return *new(Decimal), *new(error)
}

// toIntegers scales |a| and |b| by the same power of ten so that both are integers.
func toIntegers(a, b Decimal) (x, y *big.Int, places int, err error) {
	return new(big.Int), new(big.Int), *new(int), *new(error)
}

// scaled returns |d| * 10^places.
func scaled(d Decimal, places int) *big.Int {
	return new(big.Int)
}
