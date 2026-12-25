package decimal

import (
	"math"
	"testing"
)

// The coefficient that shows this through New has over 100 million digits and takes minutes
// to count, so the clamp is tested by itself.
func TestClampExponent(t *testing.T) {
	t.Run("given an exponent that a long coefficient cancels, when clamped, then it is kept", func(t *testing.T) {
		// 340 million bits are about 102 million digits.
		const bits = 340_000_000
		for _, exponent := range []int{-102_000_000, -bits} {
			if got := clampExponent(exponent, bits); got != exponent {
				t.Errorf("clampExponent(%d, %d) = %d", exponent, bits, got)
			}
		}
	})
	t.Run("given an exponent nothing can cancel, when clamped, then it stays out of range", func(t *testing.T) {
		for _, c := range []struct{ exponent, bits, want int }{
			{math.MaxInt, 0, 1_000_000},
			{math.MinInt, 0, -1_000_000},
			{math.MaxInt, 100, 1_000_100},
			{math.MinInt, 100, -1_000_100},
			{-7, 100, -7},
		} {
			if got := clampExponent(c.exponent, c.bits); got != c.want {
				t.Errorf("clampExponent(%d, %d) = %d; want %d", c.exponent, c.bits, got, c.want)
			}
		}
	})
}
