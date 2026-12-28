package numeric

import (
	"cmp"
	"math/rand/v2"
	"slices"

	"github.com/andreyors/precisekit-go/decimal"
)

// Sum returns the exact sum of values; none give zero.
func Sum(values []decimal.Decimal) (decimal.Decimal, error) {
	var total decimal.Decimal
	for _, v := range values {
		var err error
		if total, err = total.Add(v); err != nil {
			return decimal.Decimal{}, err
		}
	}
	return total, nil
}

// Average returns the mean of values rounded half-up to precision significant digits; none
// give zero.
func Average(values []decimal.Decimal, precision int) (decimal.Decimal, error) {
	if err := checkPrecision(precision); err != nil {
		return decimal.Decimal{}, err
	}
	if len(values) == 0 {
		return decimal.Decimal{}, nil
	}
	total, err := Sum(values)
	if err != nil {
		return decimal.Decimal{}, err
	}
	return Divide(total, decimal.FromInt(int64(len(values))), precision)
}

// Median returns the middle value of values, or the mean of the two middle ones; none give
// zero. The argument keeps its order.
func Median(values []decimal.Decimal) (decimal.Decimal, error) {
	if len(values) == 0 {
		return decimal.Decimal{}, nil
	}
	lower, upper := middles(values)
	if len(values)%2 == 1 {
		return upper, nil
	}
	sum, err := lower.Add(upper)
	if err != nil {
		return decimal.Decimal{}, err
	}
	return sum.Mul(half)
}

// selectFrom is the length from which middles selects rather than sorts.
const selectFrom = 16

// middles returns the elements that a stable sort of values puts at len/2-1 and len/2. The
// first is meaningful only for an even length. values must not be empty.
func middles(values []decimal.Decimal) (lower, upper decimal.Decimal) {
	k := len(values) / 2
	if len(values) < selectFrom {
		sorted := slices.Clone(values)
		slices.SortStableFunc(sorted, decimal.Decimal.Cmp)
		return sorted[max(k-1, 0)], sorted[k]
	}
	// Sorted input, or input with a few values appended to a sorted run, needs no selection.
	n := 1
	for n < len(values) && values[n-1].Cmp(values[n]) <= 0 {
		n++
	}
	if len(values)-n <= len(values)/8 {
		run, tail := values[:n], slices.Clone(values[n:])
		slices.SortStableFunc(tail, decimal.Decimal.Cmp)
		return merged(run, tail, k-1), merged(run, tail, k)
	}
	// Equal values are ranked by their position, as a stable sort leaves them, which makes
	// every rank unique.
	rank := func(i, j int) int {
		if c := values[i].Cmp(values[j]); c != 0 {
			return c
		}
		return cmp.Compare(i, j)
	}
	order := make([]int, len(values))
	for i := range order {
		order[i] = i
	}
	// Quickselect with random pivots, which no input can steer into quadratic time.
	for lo, hi := 0, len(order); ; {
		if hi-lo < selectFrom {
			slices.SortFunc(order[lo:hi], rank)
			break
		}
		at := lo + rand.IntN(hi-lo)
		order[lo], order[at] = order[at], order[lo]
		pivot := order[lo]
		i, j := lo+1, hi-1
		for {
			for i <= j && rank(order[i], pivot) < 0 {
				i++
			}
			for i <= j && rank(order[j], pivot) > 0 {
				j--
			}
			if i > j {
				break
			}
			order[i], order[j] = order[j], order[i]
			i, j = i+1, j-1
		}
		order[lo], order[j] = order[j], pivot
		if j == k {
			break
		}
		if j < k {
			lo = j + 1
		} else {
			hi = j
		}
	}
	// order[k] is in place and everything before it ranks lower.
	below := order[0]
	for _, i := range order[1:k] {
		if rank(i, below) > 0 {
			below = i
		}
	}
	return values[below], values[order[k]]
}

// merged returns the element at k of the stable merge of two sorted slices, whose equal
// values keep those of run first.
func merged(run, tail []decimal.Decimal, k int) decimal.Decimal {
	for j, v := range tail {
		// The position of v is j plus the number of values in run that are not above it.
		i, _ := slices.BinarySearchFunc(run, v, func(r, v decimal.Decimal) int {
			if r.Cmp(v) > 0 {
				return 1
			}
			return -1
		})
		switch {
		case i+j == k:
			return v
		case i+j > k:
			return run[k-j]
		}
	}
	return run[k-len(tail)]
}
