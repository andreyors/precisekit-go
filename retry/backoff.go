package retry

import (
	"fmt"
	"math"
	"math/rand/v2"
	"time"

	"github.com/andreyors/precisekit-go/errs"
)

// Jitter is how a backoff delay is randomised.
type Jitter int

// The jitter strategies.
const (
	NoJitter    Jitter = iota // the capped delay itself
	FullJitter                // between zero and the capped delay
	EqualJitter               // between half of the capped delay and all of it
)

// Backoff describes delays that grow exponentially up to a cap.
type Backoff struct {
	Base   time.Duration  // the delay before the first retry
	Max    time.Duration  // the cap
	Factor float64        // the growth for each retry, at least 1
	Jitter Jitter         // jittered delays are whole milliseconds
	Random func() float64 // returns a number in [0, 1); nil uses math/rand
}

// DefaultBackoff doubles from 100 ms up to 30 s without jitter.
func DefaultBackoff() Backoff {
	return Backoff{Base: 100 * time.Millisecond, Max: 30 * time.Second, Factor: 2}
}

// NewBackoff checks b and returns its Delay.
func NewBackoff(b Backoff) (Delay, error) {
	switch {
	case b.Base < 0 || b.Max < 0:
		return nil, fmt.Errorf("%w: Base and Max must be non-negative", errs.ErrOutOfRange)
	case math.IsNaN(b.Factor) || math.IsInf(b.Factor, 0):
		return nil, fmt.Errorf("%w: Factor must be a finite number, received %v", errs.ErrInvalidNumber, b.Factor)
	case b.Factor < 1:
		return nil, fmt.Errorf("%w: Factor must be at least 1", errs.ErrOutOfRange)
	case b.Jitter < NoJitter || b.Jitter > EqualJitter:
		return nil, fmt.Errorf("%w: unknown Jitter %d", errs.ErrInvalidArgValue, b.Jitter)
	}
	if b.Random == nil {
		b.Random = rand.Float64
	}
	return b.delay, nil
}

// delay works in floating-point milliseconds, as the original does.
func (b Backoff) delay(count int, _ error) (time.Duration, error) {
	if count < 0 {
		return 0, fmt.Errorf("%w: count must be non-negative", errs.ErrOutOfRange)
	}
	capped := milliseconds(b.Max)
	// An infinite power makes raw infinite, or NaN for a zero Base; both give Max.
	raw := milliseconds(b.Base) * math.Pow(b.Factor, float64(count))
	if !math.IsNaN(raw) && !math.IsInf(raw, 0) {
		capped = min(raw, capped)
	}
	if b.Jitter != NoJitter {
		sample := b.Random()
		if !(sample >= 0 && sample < 1) {
			return 0, fmt.Errorf("%w: Random must return a number in [0, 1), returned %v", errs.ErrInvalidArgValue, sample)
		}
		if b.Jitter == FullJitter {
			capped = math.Floor(sample * capped)
		} else {
			half := capped / 2
			capped = math.Floor(half + float64(sample*half)) // float64 forbids a fused multiply-add
		}
	}
	if capped >= milliseconds(b.Max) {
		return b.Max, nil // converting back could overflow
	}
	return time.Duration(capped * float64(time.Millisecond)), nil
}

func milliseconds(d time.Duration) float64 { return float64(d) / float64(time.Millisecond) }
