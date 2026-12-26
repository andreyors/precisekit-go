package decimal

import "math/big"

// Coefficient returns a new integer c and an exponent e with d == c * 10^e, the inverse of
// New. A zero is 0 whatever its sign; c may end in zeros.
func (d Decimal) Coefficient() (c *big.Int, e int) {
	c = newAbs(d.magnitude())
	if d.neg {
		c.Neg(c)
	}
	return c, d.exp
}
