package decimal

// Coefficients of up to 128 bits and powers of ten, made without repeated work or memory.

import (
	"math/big"
	"math/bits"

	"github.com/andreyors/precisekit-go/internal/coef"
)

func init() { coef.Int64 = Decimal.int64Coefficient }

// words are the words of 128 bits.
const words = 128 / bits.UintSize

// inline is a big.Int with room for 128 bits in the same allocation.
type inline struct {
	n big.Int
	w [words]big.Word
}

// newUint128 returns hi<<64 | lo. Zero has no storage, as new(big.Int) has none.
func newUint128(hi, lo uint64) *big.Int {
	if hi|lo == 0 {
		return new(big.Int)
	}
	v := new(inline)
	for i := range words / 2 {
		v.w[i] = big.Word(lo >> (i * bits.UintSize))
		v.w[words/2+i] = big.Word(hi >> (i * bits.UintSize))
	}
	return v.n.SetBits(v.w[:])
}

func newUint(u uint64) *big.Int { return newUint128(0, u) }

// newAbs returns a copy of |n|.
func newAbs(n *big.Int) *big.Int {
	if bits := n.BitLen(); bits == 0 || bits > 128 {
		return new(big.Int).Abs(n)
	}
	v := new(inline)
	copy(v.w[:], n.Bits())
	return v.n.SetBits(v.w[:])
}

// uintPow10 holds the powers of ten a uint64 can.
var uintPow10 = func() (p [20]uint64) {
	p[0] = 1
	for i := 1; i < len(p); i++ {
		p[i] = p[i-1] * 10
	}
	return p
}()

// bigPow10 holds the powers of ten of everyday precisions. They are shared and read only.
var bigPow10 = func() (p [100]*big.Int) {
	ten := big.NewInt(10)
	p[0] = big.NewInt(1)
	for i := 1; i < len(p); i++ {
		p[i] = new(big.Int).Mul(p[i-1], ten)
	}
	return p
}()

// pow10 returns 10^n for n >= 0, which callers must not change.
func pow10(n int) *big.Int {
	if n < len(bigPow10) {
		return bigPow10[n]
	}
	return new(big.Int).Exp(bigPow10[1], big.NewInt(int64(n)), nil)
}

// small returns the coefficient if it fits a uint64.
func (d Decimal) small() (uint64, bool) {
	c := d.magnitude()
	return c.Uint64(), c.IsUint64()
}

// int64Coefficient returns the signed coefficient and the exponent, if the magnitude of the
// former fits 63 bits.
func (d Decimal) int64Coefficient() (int64, int, bool) {
	c := d.magnitude()
	if c.BitLen() > 63 {
		return 0, 0, false
	}
	n := c.Int64()
	if d.neg {
		n = -n
	}
	return n, d.exp, true
}

// scaleUint returns u * 10^n, for n >= 0, if it fits a uint64.
func scaleUint(u uint64, n int) (uint64, bool) {
	if n >= len(uintPow10) {
		return 0, u == 0
	}
	hi, lo := bits.Mul64(u, uintPow10[n])
	return lo, hi == 0
}

// alignSmall is align for coefficients that fit a uint64 before and after scaling.
func alignSmall(a, b Decimal) (x, y uint64, exp int, ok bool) {
	x, xok := a.small()
	y, yok := b.small()
	if !xok || !yok {
		return 0, 0, 0, false
	}
	exp = a.exp
	switch {
	case a.exp > b.exp:
		x, ok = scaleUint(x, a.exp-b.exp)
		return x, y, b.exp, ok
	case b.exp > a.exp:
		y, ok = scaleUint(y, b.exp-a.exp)
		return x, y, exp, ok
	}
	return x, y, exp, true
}

// trailingZeros returns the number of zeros that end u > 0.
func trailingZeros(u uint64) int {
	n := 0
	for u%10 == 0 {
		u /= 10
		n++
	}
	return n
}
