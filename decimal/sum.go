package decimal

import (
	"math/big"

	"github.com/andreyors/precisekit-go/internal/decsum"
)

func init() { decsum.Sum = sum }

// sum adds values from left to right as Add does, but makes a long power of ten only once
// for the values that need the same one.
func sum(values []Decimal) (Decimal, error) {
	var total Decimal
	var powers [8]struct {
		n     int
		value *big.Int // 10^n, read only
	}
	var scaled *big.Int // v's coefficient at total's scale; Add never returns or keeps it here
	for _, v := range values {
		// Scale v here when its power of ten is beyond the table: Add then has nothing to align.
		if n := v.exp - total.exp; n >= len(bigPow10) && !v.IsZero() && !total.IsZero() {
			p := &powers[n%len(powers)]
			if p.n != n {
				p.n, p.value = n, pow10(n)
			}
			if scaled == nil {
				scaled = new(big.Int)
			}
			v = Decimal{coef: scaled.Mul(v.coef, p.value), exp: total.exp, neg: v.neg}
		}
		var err error
		if total, err = total.Add(v); err != nil {
			return Decimal{}, err
		}
	}
	return total, nil
}
