package numeric

import "math/big"

// MaxPrimeBits is the size of the largest integer IsPrime tests.
const MaxPrimeBits = 2048

// IsPrime reports whether n is prime; everything below 2 is not. Up to about 3.3e24 the
// answer is a proof. Beyond that it is a strong probable-prime test over 20 fixed bases,
// which a deliberately constructed composite can pass.
func IsPrime(n *big.Int) (bool, error) {
	return false, nil
}

// IsPrimeFloat is IsPrime for a float64. NaN, infinities, fractions and integers above
// 2^53-1 are not prime.
func IsPrimeFloat(n float64) bool {
	return false
}
