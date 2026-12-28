package numeric

import (
	"fmt"
	"math"
	"math/big"
	"math/bits"

	"github.com/andreyors/precisekit-go/errs"
)

const (
	// MaxPrimeBits is the size of the largest integer IsPrime tests.
	MaxPrimeBits = 2048
	// trialDivisionLimit is the size below which IsPrime divides instead of using Miller-Rabin.
	trialDivisionLimit = 1_000_000
	// maxSafeInteger is the largest integer a float64 holds with no neighbour rounding to it.
	maxSafeInteger = 1<<53 - 1
)

// witnesses are the Miller-Rabin bases. The first provenWitnesses of them decide
// primality for certain below provenBound.
var witnesses = [...]uint64{2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47, 53, 59, 61, 67, 71}

const provenWitnesses = 13

var provenBound, _ = new(big.Int).SetString("3317044064679887385961981", 10)

// IsPrime reports whether n is prime; everything below 2 is not. Up to about 3.3e24 the
// answer is a proof. Beyond that it is a strong probable-prime test over 20 fixed bases,
// which a deliberately constructed composite can pass.
func IsPrime(n *big.Int) (bool, error) {
	switch {
	case n.Sign() <= 0:
		return false, nil
	case n.BitLen() > MaxPrimeBits:
		return false, fmt.Errorf("%w: a primality test takes at most %d bits", errs.ErrOutOfRange, MaxPrimeBits)
	case n.IsUint64():
		return primeWord(n.Uint64()), nil
	}
	return millerRabin(n), nil
}

// IsPrimeFloat is IsPrime for a float64. NaN, infinities, fractions and integers above
// 2^53-1 are not prime.
func IsPrimeFloat(n float64) bool {
	// NaN fails the first test, and +Inf the second.
	if n != math.Trunc(n) || n <= 1 || n > maxSafeInteger {
		return false
	}
	return primeWord(uint64(n))
}

// primeWord is IsPrime for a number below 2^64. It does not allocate.
func primeWord(n uint64) bool {
	if n < trialDivisionLimit {
		return trialDivision(int64(n))
	}
	return millerRabinWord(n)
}

func trialDivision(n int64) bool {
	if n <= 3 {
		return n > 1
	}
	if n%2 == 0 || n%3 == 0 {
		return false
	}
	for i := int64(5); i*i <= n; i += 6 {
		if n%i == 0 || n%(i+2) == 0 {
			return false
		}
	}
	return true
}

// wordBases are Sinclair's seven Miller-Rabin bases, which decide every number below 2^64.
var wordBases = [...]uint64{2, 325, 9375, 28178, 450775, 9780504, 1795265022}

// millerRabinWord tests n >= trialDivisionLimit. Its answers are proofs, so they are those
// of millerRabin. It multiplies in Montgomery form, where x stands for x*2^64 mod n.
func millerRabinWord(n uint64) bool {
	for _, p := range witnesses {
		if n%p == 0 {
			return false
		}
	}
	// n is odd, so it has an inverse mod 2^64. n itself is right to 3 bits, and each
	// Newton step doubles them.
	inverse := n
	for range 5 {
		inverse *= 2 - n*inverse
	}
	negInverse := -inverse
	one := -n % n // 2^64 mod n
	minusOne := n - one
	square := bits.Rem64(one, 0, n) // 2^128 mod n
	s := bits.TrailingZeros64(n - 1)
	d := (n - 1) >> s
	for _, a := range wordBases {
		a %= n
		if a == 0 {
			continue
		}
		base := montgomeryMul(a, square, n, negInverse)
		x := base
		for i := bits.Len64(d) - 2; i >= 0; i-- {
			x = montgomeryMul(x, x, n, negInverse)
			if d>>i&1 != 0 {
				x = montgomeryMul(x, base, n, negInverse)
			}
		}
		if x == one || x == minusOne {
			continue
		}
		for range s - 1 {
			if x = montgomeryMul(x, x, n, negInverse); x == minusOne {
				break
			}
		}
		if x != minusOne {
			return false
		}
	}
	return true
}

// montgomeryMul returns a*b/2^64 mod n, for a and b below the odd n and negInverse = -1/n
// mod 2^64.
func montgomeryMul(a, b, n, negInverse uint64) uint64 {
	high, low := bits.Mul64(a, b)
	mHigh, mLow := bits.Mul64(low*negInverse, n)
	_, carry := bits.Add64(low, mLow, 0)
	t, over := bits.Add64(high, mHigh, carry)
	// The sum is below 2n, which can pass 2^64.
	if over != 0 || t >= n {
		t -= n
	}
	return t
}

// millerRabin tests n >= 2^64. It is not big.Int.ProbablyPrime, whose bases
// differ, so that both libraries agree even on composites built to fool the test.
func millerRabin(n *big.Int) bool {
	base, rest := new(big.Int), new(big.Int)
	for _, p := range witnesses {
		if rest.Rem(n, base.SetUint64(p)).Sign() == 0 {
			return false
		}
	}
	minusOne := new(big.Int).Sub(n, big.NewInt(1))
	s := minusOne.TrailingZeroBits()
	d := new(big.Int).Rsh(minusOne, s)
	bases := witnesses[:]
	if n.Cmp(provenBound) < 0 {
		bases = bases[:provenWitnesses]
	}
	x := new(big.Int)
	for _, a := range bases {
		if !strongProbablePrime(x.Exp(base.SetUint64(a), d, n), n, minusOne, s) {
			return false
		}
	}
	return true
}

// strongProbablePrime squares x = a^d mod n up to s-1 times, looking for -1.
func strongProbablePrime(x, n, minusOne *big.Int, s uint) bool {
	if x.IsUint64() && x.Uint64() == 1 || x.Cmp(minusOne) == 0 {
		return true
	}
	for range s - 1 {
		x.Rem(x.Mul(x, x), n)
		if x.Cmp(minusOne) == 0 {
			return true
		}
	}
	return false
}
