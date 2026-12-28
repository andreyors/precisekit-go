package collection

import (
	"errors"
	"math"
	"math/big"
	"math/rand/v2"
	"testing"

	"github.com/andreyors/precisekit-go/errs"
)

// maxSummed keeps the reference sum of a test case short.
const maxSummed = 50_000

// rationalItems is how many items the decimal range holds, counted with rationals.
func rationalItems(start, end, step float64) int64 {
	q := new(big.Rat).Sub(decimal(end), decimal(start))
	q.Quo(q, decimal(step))
	if q.Sign() <= 0 {
		return 0
	}
	if n := ceilQuotient(q); n.IsInt64() {
		return n.Int64()
	}
	return math.MaxInt64
}

// checkRange compares Range bit for bit with a sum of rationals. Arguments that Range
// rejects, and ranges too long to sum in a test, are left out.
func checkRange(t *testing.T, start, end, step float64) {
	t.Helper()
	for _, f := range []float64{start, end, step} {
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return
		}
	}
	if step == 0 || math.Abs(start) > maxSafeInteger || math.Abs(end) > maxSafeInteger {
		return
	}
	count := rationalItems(start, end, step)
	if count > maxSummed && count <= maxRangeLength {
		return
	}
	got, err := Range(start, end, step)
	if count > maxRangeLength {
		if !errors.Is(err, errs.ErrOutOfRange) {
			t.Fatalf("Range(%v, %v, %v) = %d items, %v; want out of range", start, end, step, len(got), err)
		}
		return
	}
	if err != nil || got == nil || int64(len(got)) != count {
		t.Fatalf("Range(%v, %v, %v) = %d items, %v; want %d", start, end, step, len(got), err, count)
	}
	sum, delta := decimal(start), decimal(step)
	for i, item := range got {
		want, _ := sum.Float64()
		// A rational has no -0: the first item keeps the sign of start + step*0.
		if i == 0 && start == 0 && math.Signbit(step) {
			want = start
		}
		if math.Float64bits(item) != math.Float64bits(want) {
			t.Fatalf("Range(%v, %v, %v)[%d] = %v, want %v", start, end, step, i, item, want)
		}
		sum.Add(sum, delta)
	}
}

func TestRangeAgainstRationalSum(t *testing.T) {
	const third = 1.0 / 3
	negativeZero := math.Copysign(0, -1)
	for _, c := range [][3]float64{
		{0, 30_000 * third, third},
		{0, -1000 * third, -third},
		{negativeZero, -100 * third, -third},
		{negativeZero, 100 * third, third},
		{-100, 100, third},
		{100, -100, -third},
		{1000, -5, -1.0 / 7},
		// Items halfway between two floats, which round to the even one.
		{1 << 50, 1<<50 + 8, 0.125},
		{-(1 << 50), -(1<<50 + 8), -0.125},
		{1<<50 + 8, 1 << 50, -0.125},
		{1 << 52, 1<<52 + 4, 0.25},
		// 19 to 30 decimal places.
		{0, 100 * third / 1000, third / 1000},
		{0, 100 * third / 10_000, third / 10_000},
		{-third / 1e6, 100 * third / 1e11, third / 1e11},
		{0, 100 * third / 1e12, third / 1e12},
		{1e-28, 1e-25, 1.0000000000000001e-27},
		{0, 1e-28, 3e-30},
		// Subnormal and barely normal numbers.
		{0, 1e-322, 5e-324},
		{-1e-322, 1e-322, 1.5e-323},
		{5e-324, 3e-308, 7e-310},
		{2.2250738585072014e-308, -2.2250738585072014e-308, -1.1e-309},
		// Large magnitudes, alone and next to small ones.
		{maxSafeInteger - 100, maxSafeInteger, third},
		{-maxSafeInteger, -maxSafeInteger + 100, third},
		{0.5, maxSafeInteger, 1234567890123.4567},
		{-maxSafeInteger, maxSafeInteger, 123456789012345.67},
		{0.1, 1e15, 1e300},
		{1e-25, 1e15, 3.3333333333333333e14},
		{1e-27, maxSafeInteger, 1.2e15},
		{1e15, 1e15 + 1, 0.1234567},
		{123456789, 123456790, third / 1000},
		// The end has more places than the start and the step.
		{0, 1e-30, 1},
		{0, 100.00000000000001, third},
		{-1e-300, 2, 1},
	} {
		checkRange(t, c[0], c[1], c[2])
	}
}

// randomDecimal has up to 17 digits, so that it lands on every length of decimal text.
func randomDecimal(r *rand.Rand, minExponent, maxExponent int) float64 {
	digits := r.Int64N(int64(math.Pow10(1 + r.IntN(17))))
	f := float64(digits) * math.Pow10(minExponent+r.IntN(maxExponent-minExponent+1))
	if r.IntN(2) == 0 {
		return -f
	}
	return f
}

func TestRangeAgainstRationalSumAtRandom(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 2_000 {
		step := randomDecimal(r, -45, 3)
		if r.IntN(2) == 0 {
			step = 1 / float64(1+r.IntN(1_000_000)) * math.Pow10(-r.IntN(15))
		}
		var start float64
		switch r.IntN(4) {
		case 0:
			start = 0
		case 1:
			start = float64(r.IntN(2001) - 1000)
		case 2:
			start = step * float64(r.IntN(2001)-1000)
		case 3:
			start = randomDecimal(r, -40, 3)
		}
		checkRange(t, start, start+float64(r.IntN(60))*step, step)
	}
}

func FuzzRangeAgainstRationalSum(f *testing.F) {
	f.Add(0.0, 10.0, 1.0/3)
	f.Add(math.Copysign(0, -1), -10.0, -1.0/7)
	f.Add(float64(1<<50), float64(1<<50+8), 0.125)
	f.Add(0.0, 1e-322, 5e-324)
	f.Add(9007199254740000.0, 9007199254740991.0, 1.0/3)
	f.Add(0.0, 1e-25, 3.3333333333333333e-27)
	f.Fuzz(func(t *testing.T, start, end, step float64) {
		checkRange(t, start, end, step)
		// Few items from the same start and step, which arbitrary ends seldom give.
		for _, n := range []float64{1, 7.5, 100} {
			checkRange(t, start, start+float64(n*step), step)
		}
	})
}
