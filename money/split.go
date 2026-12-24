package money

import (
	"math/big"
	"slices"

	"github.com/andreyors/precisekit-go/decimal"
)

// MaxParts is the largest number of shares of Split.
const MaxParts = 1_000_000

// Allocate splits amount in proportion to ratios, which may not be negative and need a
// positive total. The shares add up to the amount: minor units left over go one each to the
// largest remainders, and to the earlier of equal ones.
//
// Every ratio is scaled to the smallest exponent among them, and their number has no
// limit, so ratios of very different sizes, such as 1e-300000 beside 1e299999, cost
// seconds of CPU and hundreds of megabytes. Bound the number, size and precision of
// ratios, and the amount, before passing user input.
func Allocate(amount decimal.Decimal, ratios []decimal.Decimal, o Options) ([]string, error) {
	units, digits, err := o.amount(amount)
	if err != nil {
		return nil, err
	}
	weights, total, err := weigh(ratios)
	if err != nil {
		return nil, err
	}
	negative := units.Sign() < 0
	units.Abs(units)
	left := new(big.Int).Set(units)
	shares := make([]*big.Int, len(weights))
	remainders := make([]*big.Int, len(weights))
	order := make([]int, len(weights))
	for i, weight := range weights {
		product := weight.Mul(weight, units)
		shares[i], remainders[i] = product.QuoRem(product, total, new(big.Int))
		left.Sub(left, shares[i])
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return remainders[b].Cmp(remainders[a]) })
	// Every remainder is below one unit, so fewer units than shares are left.
	for _, i := range order[:left.Int64()] {
		shares[i].Add(shares[i], big.NewInt(1))
	}
	if negative {
		for _, share := range shares {
			share.Neg(share)
		}
	}
	return renderAll(digits, shares...)
}

// weigh returns ratios as whole numbers of one shared power of ten, and their total.
func weigh(ratios []decimal.Decimal) ([]*big.Int, *big.Int, error) {
	if len(ratios) == 0 {
		return nil, nil, outOfRange("ratios must not be empty")
	}
	weights := make([]*big.Int, len(ratios))
	exps := make([]int, len(ratios))
	lowest := 0
	for i, r := range ratios {
		if r.Sign() < 0 {
			return nil, nil, outOfRange("ratios must not be negative")
		}
		weights[i], exps[i] = r.Coefficient()
		lowest = min(lowest, exps[i])
	}
	total := new(big.Int)
	for i, w := range weights {
		total.Add(total, w.Mul(w, pow10(exps[i]-lowest)))
	}
	if total.Sign() == 0 {
		return nil, nil, outOfRange("the total of the ratios must be positive")
	}
	return weights, total, nil
}

// Split splits amount into parts shares, 1 to MaxParts, which add up to the amount. Minor
// units left over go one each to the first shares.
func Split(amount decimal.Decimal, parts int, o Options) ([]string, error) {
	digits, err := o.scale()
	if err != nil {
		return nil, err
	}
	if parts < 1 || parts > MaxParts {
		return nil, outOfRange("parts %d, want 1 to %d", parts, MaxParts)
	}
	units, err := o.units(digits, amount)
	if err != nil {
		return nil, err
	}
	base, rest := units[0].QuoRem(units[0], big.NewInt(int64(parts)), new(big.Int))
	texts, err := renderAll(digits, new(big.Int).Add(base, big.NewInt(int64(rest.Sign()))), base)
	if err != nil {
		return nil, err
	}
	extra := int(rest.Abs(rest).Int64())
	out := make([]string, parts)
	for i := range out {
		if i < extra {
			out[i] = texts[0]
		} else {
			out[i] = texts[1]
		}
	}
	return out, nil
}
