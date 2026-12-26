package money

import (
	"cmp"
	"math"
	"math/big"
	"math/bits"
	"slices"

	"github.com/andreyors/precisekit-go/decimal"
)

// MaxParts is the largest number of shares of Split.
const MaxParts = 1_000_000

const (
	// MaxRatios is the largest number of ratios of Allocate.
	MaxRatios = 10_000
	// MaxRatioDigits bounds the digits from the leading digit of the largest ratio of
	// Allocate down to the lowest digit of any.
	MaxRatioDigits = 1000
)

// Allocate splits amount in proportion to ratios, which may not be negative and need a
// positive total. The shares add up to the amount: minor units left over go one each to the
// largest remainders, and to the earlier of equal ones.
//
// There are at most MaxRatios ratios, spread over at most MaxRatioDigits digits, and the
// amount has at most MaxAmountDigits digits of minor units; more is errs.ErrOutOfRange.
func Allocate(amount decimal.Decimal, ratios []decimal.Decimal, o Options) ([]decimal.Decimal, error) {
	digits, err := o.scale()
	if err != nil {
		return nil, err
	}
	if err := checkAmount("amount", amount, digits); err != nil {
		return nil, err
	}
	converted, err := o.units(digits, amount)
	if err != nil {
		return nil, err
	}
	units := converted[0]
	weights, total, err := weigh(ratios)
	if err != nil {
		return nil, err
	}
	negative := units.Sign() < 0
	units.Abs(units)
	if units.IsUint64() && total.IsUint64() {
		return apportion(units.Uint64(), total.Uint64(), weights, negative, digits)
	}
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
	return allFromUnits(digits, shares...)
}

// apportion is the sharing of Allocate for units and a total that fit a uint64, as then every
// weight does, without an integer for every step.
func apportion(units, total uint64, weights []*big.Int, negative bool, digits int) ([]decimal.Decimal, error) {
	shares := make([]uint64, len(weights))
	remainders := make([]uint64, len(weights))
	order := make([]int, len(weights))
	left := units
	for i, weight := range weights {
		// weight is at most total, so the quotient fits.
		hi, lo := bits.Mul64(weight.Uint64(), units)
		shares[i], remainders[i] = bits.Div64(hi, lo, total)
		left -= shares[i]
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(remainders[b], remainders[a]) })
	// Every remainder is below one unit, so fewer units than shares are left.
	for _, i := range order[:left] {
		shares[i]++
	}
	out := make([]decimal.Decimal, len(shares))
	share := new(big.Int)
	for i, u := range shares {
		share.SetUint64(u)
		if negative {
			share.Neg(share)
		}
		var err error
		if out[i], err = fromUnits(share, digits); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// weigh returns ratios as whole numbers of one shared power of ten, and their total.
func weigh(ratios []decimal.Decimal) ([]*big.Int, *big.Int, error) {
	if len(ratios) == 0 || len(ratios) > MaxRatios {
		return nil, nil, outOfRange("%d ratios, want 1 to %d", len(ratios), MaxRatios)
	}
	weights := make([]*big.Int, len(ratios))
	exps := make([]int, len(ratios))
	// A zero has no digits: the exponents are those of the other ratios.
	lowest, leading := math.MaxInt, math.MinInt
	for i, r := range ratios {
		if r.Sign() < 0 {
			return nil, nil, outOfRange("ratios must not be negative")
		}
		weights[i], exps[i] = r.Coefficient()
		if r.IsZero() {
			continue
		}
		lowest, leading = min(lowest, exps[i]), max(leading, r.Exponent())
		if leading-lowest >= MaxRatioDigits {
			return nil, nil, outOfRange("ratios span more than %d digits", MaxRatioDigits)
		}
	}
	total := new(big.Int)
	for i, w := range weights {
		if w.Sign() != 0 {
			total.Add(total, w.Mul(w, pow10(exps[i]-lowest)))
		}
	}
	if total.Sign() == 0 {
		return nil, nil, outOfRange("the total of the ratios must be positive")
	}
	return weights, total, nil
}

// Split splits amount into parts shares, 1 to MaxParts, which add up to the amount. Minor
// units left over go one each to the first shares.
func Split(amount decimal.Decimal, parts int, o Options) ([]decimal.Decimal, error) {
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
	sizes, err := allFromUnits(digits, new(big.Int).Add(base, big.NewInt(int64(rest.Sign()))), base)
	if err != nil {
		return nil, err
	}
	extra := int(rest.Abs(rest).Int64())
	out := make([]decimal.Decimal, parts)
	for i := range out {
		if i < extra {
			out[i] = sizes[0]
		} else {
			out[i] = sizes[1]
		}
	}
	return out, nil
}
