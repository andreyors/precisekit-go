package numeric

import (
	"fmt"
	"math"
	"math/big"
	"math/rand/v2"

	"github.com/andreyors/precisekit-go/errs"
)

// The random source of RandomInt and RandomBig returns values in [0, 1); nil means
// math/rand/v2.Float64. Any other value is errs.ErrOutOfRange. Neither is meant for secrets
// with the default source.

const (
	maxSpan       = 1 << 53
	directSpan    = 1 << 32
	maxRejections = 64
)

func draw(random func() float64) (float64, error) {
	v := random()
	if !(v >= 0 && v < 1) {
		return 0, fmt.Errorf("%w: random() returned %v, want [0, 1)", errs.ErrOutOfRange, v)
	}
	return v, nil
}

// RandomInt returns an integer from low to high, both included. The range may hold at most
// 2^53 integers; use RandomBig beyond that. Like the original it counts the range in float64,
// so a range of 2^53+1 integers is accepted and never gives high.
func RandomInt(low, high int64, random func() float64) (int64, error) {
	if low > high {
		return 0, fmt.Errorf("%w: min must not exceed max", errs.ErrOutOfRange)
	}
	// Unsigned, so that the difference of extreme bounds does not wrap.
	width := uint64(high) - uint64(low)
	if width > maxSpan {
		return 0, fmt.Errorf("%w: range is wider than 2^53", errs.ErrOutOfRange)
	}
	if random == nil {
		random = rand.Float64
	}
	v, err := draw(random)
	if err != nil {
		return 0, err
	}
	return low + int64(math.Floor(v*(float64(width)+1))), nil
}

// RandomBig returns an integer from low to high, both included. It reads one value from
// random for a range of at most 2^32 integers, and one per 32 bits of a wider range. After
// 64 rejected candidates it takes the last one modulo the range.
func RandomBig(low, high *big.Int, random func() float64) (*big.Int, error) {
	if err := checkPair(low, high); err != nil {
		return nil, err
	}
	if low.Cmp(high) > 0 {
		return nil, fmt.Errorf("%w: min must not exceed max", errs.ErrOutOfRange)
	}
	if random == nil {
		random = rand.Float64
	}
	span := new(big.Int).Sub(high, low)
	span.Add(span, big.NewInt(1))
	offset, err := below(span, random)
	if err != nil {
		return nil, err
	}
	return offset.Add(offset, low), nil
}

// below returns an integer from 0 up to, but not including, span.
func below(span *big.Int, random func() float64) (*big.Int, error) {
	if span.IsUint64() && span.Uint64() <= directSpan {
		v, err := draw(random)
		if err != nil {
			return nil, err
		}
		return big.NewInt(int64(math.Floor(v * float64(span.Uint64())))), nil
	}
	// The original counts whole hexadecimal digits, not bits.
	largest := new(big.Int).Sub(span, big.NewInt(1))
	size := (largest.BitLen() + 3) / 4 * 4
	chunks := (size + 31) / 32
	excess := uint(chunks*32 - size)
	candidate := new(big.Int)
	for range maxRejections {
		candidate.SetInt64(0)
		for range chunks {
			v, err := draw(random)
			if err != nil {
				return nil, err
			}
			candidate.Lsh(candidate, 32).Or(candidate, big.NewInt(int64(uint32(v*directSpan))))
		}
		if candidate.Rsh(candidate, excess).Cmp(span) < 0 {
			return candidate, nil
		}
	}
	return candidate.Rem(candidate, span), nil
}
