// Package poll calls an operation until it reports that it is done.
package poll

import (
	"context"
	"math"
	"time"
)

// Forever and Unbounded switch off the limits of Options.
const (
	Forever   time.Duration = math.MaxInt64
	Unbounded               = math.MaxInt
)

// Options controls Until. Start from Defaults.
type Options struct {
	Interval     time.Duration                   // pause after an attempt
	NextInterval func(attempt int) time.Duration // if set, gives the pause instead
	Timeout      time.Duration                   // for the whole poll; Forever for none
	MaxAttempts  int                             // Unbounded for no limit
}

// Defaults polls every 100 ms with no timeout and no limit on attempts.
func Defaults() Options {
	var r0_ Options
	return r0_
}

// Until calls fn, numbering attempts from zero, until it reports done, and returns its
// value. It returns errs.ErrTimeout when the timeout passes, or would pass during the next
// pause; errs.ErrOutOfRange when the attempts run out; the error of fn; or the cause when
// ctx is cancelled. With a timeout, fn runs in its own goroutine, which Until leaves behind
// if the time is up, after cancelling its context.
func Until[T any](ctx context.Context, options Options, fn func(ctx context.Context, attempt int) (value T, done bool, err error)) (T, error) {
	var r0_ T
	var r1_ error
	return r0_, r1_
}

// call runs one attempt, giving up at the deadline.
func call[T any](ctx context.Context, deadline time.Time, attempt int, fn func(context.Context, int) (T, bool, error), timedOut error) (T, bool, error) {
	var r0_ T
	var r1_ bool
	var r2_ error
	return r0_, r1_, r2_
}
