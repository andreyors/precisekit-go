package numeric

import (
	"math/big"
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
	return *new(float64), *new(error)
}

// RandomInt returns an integer from low to high, both included. The range may hold at most
// 2^53 integers; use RandomBig beyond that. Like the original it counts the range in float64,
// so a range of 2^53+1 integers is accepted and never gives high.
func RandomInt(low, high int64, random func() float64) (int64, error) {
	return *new(int64), *new(error)
}

// RandomBig returns an integer from low to high, both included. It reads one value from
// random for a range of at most 2^32 integers, and one per 32 bits of a wider range. After
// 64 rejected candidates it takes the last one modulo the range.
func RandomBig(low, high *big.Int, random func() float64) (*big.Int, error) {
	return new(big.Int), *new(error)
}

// below returns an integer from 0 up to, but not including, span.
func below(span *big.Int, random func() float64) (*big.Int, error) {
	return new(big.Int), *new(error)
}
