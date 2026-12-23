package timing

import (
	"time"
)

// ThrottleOptions says on which edge of an interval a Throttler calls its function.
type ThrottleOptions struct {
	Leading  bool // call on the first call
	Trailing bool // call once more with the latest argument after the wait
}

// DefaultThrottleOptions calls on both edges.
func DefaultThrottleOptions() ThrottleOptions {
	var r0_ ThrottleOptions
	return r0_
}

// Throttler calls a function at most once in each interval. It is safe for concurrent use.
// The function runs without any lock held, so it may call the Throttler again.
type Throttler[A, R any] struct {
	lazy[A, R]
	wait     time.Duration
	options  ThrottleOptions
	lastCall time.Time // zero when the next call starts a fresh interval
}

// NewThrottler returns a Throttler that calls fn at most once every wait.
func NewThrottler[A, R any](fn func(A) R, wait time.Duration, options ThrottleOptions) (*Throttler[A, R], error) {
	r0_ := new(Throttler[A, R])
	var r1_ error
	return r0_, r1_
}

// Call runs the function now, or notes arg for the end of the interval. It returns the
// result of the latest run of the function, and false when it has never run.
func (t *Throttler[A, R]) Call(arg A) (R, bool) {
	var r0_ R
	var r1_ bool
	return r0_, r1_
}

func (t *Throttler[A, R]) expire(generation int) {
}

// Cancel drops the pending call and starts a fresh interval.
func (t *Throttler[A, R]) Cancel() {
}
