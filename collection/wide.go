package collection

import (
	"math"
	"math/bits"
)

// fives are the powers of five that fit in an int64. Dividing by 10^n is dividing by 5^n
// and then halving n times, which is exact for a float64 this far from the subnormals.
var fives = [...]uint64{
	1, 5, 25, 125, 625, 3125, 15625, 78125, 390625, 1953125, 9765625, 48828125, 244140625,
	1220703125, 6103515625, 30517578125, 152587890625, 762939453125, 3814697265625,
	19073486328125, 95367431640625, 476837158203125, 2384185791015625, 11920928955078125,
	59604644775390625, 298023223876953125, 1490116119384765625, 7450580596923828125,
}

const (
	// maxWideBase and maxWideStep bound the upper halves of the first item and of the
	// step, so that maxRangeLength steps from the first item stay within 128 bits.
	maxWideBase = 1 << 59 // magnitudes below 2^123
	maxWideStep = 1 << 36 // magnitudes below 2^100
)

// wideRange is the decimal range counted in 128-bit integers, for count items. It is ok only
// when start and step, as multiples of one power of ten, are within the bounds above.
func wideRange(start, step float64, count int) (out []float64, ok bool) {
	startDigits, startExponent := shortest(start)
	stepDigits, stepExponent := shortest(step)
	// The exponent of zero is 0, so neither shift below is negative.
	scale := max(0, -startExponent, -stepExponent)
	if scale >= len(fives) {
		return nil, false
	}
	hi, lo, ok := widen(startDigits, startExponent+scale, maxWideBase)
	if !ok {
		return nil, false
	}
	stepHi, stepLo, ok := widen(stepDigits, stepExponent+scale, maxWideStep)
	if !ok {
		return nil, false
	}
	out = make([]float64, count)
	for i := range out {
		out[i] = nearest(hi, lo, scale)
		var carry uint64
		lo, carry = bits.Add64(lo, stepLo, 0)
		hi, _ = bits.Add64(hi, stepHi, carry)
	}
	// An integer has no -0: the first item keeps the sign of start + increment*0.
	if start == 0 && math.Signbit(step) {
		out[0] = start
	}
	return out, true
}

// widen is digits times 10^exponent as a 128-bit two's complement integer. It is ok only
// when the upper half of the magnitude is below limit, which is at most maxWideBase.
func widen(digits int64, exponent int, limit uint64) (hi, lo uint64, ok bool) {
	lo = uint64(max(digits, -digits))
	for range exponent {
		carry, low := bits.Mul64(lo, 10)
		// No overflow: hi was below limit.
		hi, lo = hi*10+carry, low
		if hi >= limit {
			return 0, 0, false
		}
	}
	if digits < 0 {
		hi, lo = negate(hi, lo)
	}
	return hi, lo, true
}

// negate is the two's complement of a 128-bit integer.
func negate(hi, lo uint64) (uint64, uint64) {
	lo, borrow := bits.Sub64(0, lo, 0)
	hi, _ = bits.Sub64(0, hi, borrow)
	return hi, lo
}

// nearest is the float64 nearest to the 128-bit two's complement integer divided by
// 10^scale, ties to even. scale is an index of fives.
func nearest(hi, lo uint64, scale int) float64 {
	negative := int64(hi) < 0
	if negative {
		hi, lo = negate(hi, lo)
	}
	length := bits.Len64(lo)
	if hi != 0 {
		length = 64 + bits.Len64(hi)
	}
	if length == 0 {
		return 0
	}
	divisor := fives[scale]
	// Shifted by shift, the dividend gives a quotient between 2^61 and 2^63: more bits
	// than a float64 rounds to, so that the last one can stand for everything dropped.
	shift := 62 - (length - bits.Len64(divisor))
	var high, low, dropped uint64
	switch {
	case shift >= 64:
		high = lo << (shift - 64)
	case shift >= 0:
		high, low = hi<<shift|lo>>(64-shift), lo<<shift
	default:
		right := -shift
		dropped = lo << (64 - right)
		high, low = hi>>right, lo>>right|hi<<(64-right)
	}
	quotient, remainder := bits.Div64(high, low, divisor)
	if remainder|dropped != 0 {
		quotient |= 1
	}
	f := math.Ldexp(float64(int64(quotient)), -shift-scale)
	if negative {
		return -f
	}
	return f
}
