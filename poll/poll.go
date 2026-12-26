// Package poll calls an operation until it reports that it is done.
package poll

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/jstimer"
	"github.com/andreyors/precisekit-go/timing"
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
	return Options{Interval: 100 * time.Millisecond, Timeout: Forever, MaxAttempts: Unbounded}
}

// Until calls fn, numbering attempts from zero, until it reports done, and returns its
// value. It returns errs.ErrTimeout when the timeout passes, or would pass during the next
// pause; errs.ErrAttemptsExhausted when the attempts run out; the error of fn; or the cause when
// ctx is cancelled. With a timeout, fn runs in its own goroutine, which Until leaves behind
// if the time is up, after cancelling its context.
func Until[T any](ctx context.Context, options Options, fn func(ctx context.Context, attempt int) (value T, done bool, err error)) (T, error) {
	var zero T
	if options.Timeout <= 0 || options.MaxAttempts < 1 || options.Interval < 0 {
		return zero, fmt.Errorf("%w: Timeout and MaxAttempts must be positive and Interval non-negative", errs.ErrOutOfRange)
	}
	var left func() time.Duration // of the timeout; nil without one
	if options.Timeout != Forever {
		start := jstimer.Now()
		left = func() time.Duration { return options.Timeout - jstimer.Since(start) }
	}
	// Made only when needed: formatting it costs more than an attempt.
	timedOut := func() error { return fmt.Errorf("%w: polling timed out after %v", errs.ErrTimeout, options.Timeout) }
	for attempt := 0; ; attempt++ {
		if ctx.Err() != nil {
			return zero, context.Cause(ctx)
		}
		if left != nil && left() <= 0 {
			return zero, timedOut()
		}
		value, done, err := call(ctx, left, attempt, fn, timedOut)
		switch {
		case err != nil:
			return zero, err
		case done:
			return value, nil
		case attempt >= options.MaxAttempts-1:
			return zero, fmt.Errorf("%w: MaxAttempts (%d) exceeded before the condition was met", errs.ErrAttemptsExhausted, options.MaxAttempts)
		}
		pause := options.Interval
		if options.NextInterval != nil {
			pause = options.NextInterval(attempt)
		}
		if pause < 0 {
			return zero, fmt.Errorf("%w: interval must be non-negative, received %v", errs.ErrOutOfRange, pause)
		}
		if left != nil {
			if remaining := left(); remaining <= 0 || pause >= remaining {
				if remaining > 0 {
					if err := timing.Wait(ctx, remaining); err != nil {
						return zero, err
					}
				}
				return zero, timedOut()
			}
		}
		if pause > 0 {
			if err := timing.Wait(ctx, pause); err != nil {
				return zero, err
			}
		}
	}
}

// call runs one attempt, giving up at the deadline.
func call[T any](ctx context.Context, left func() time.Duration, attempt int, fn func(context.Context, int) (T, bool, error), timedOut func() error) (T, bool, error) {
	if left == nil {
		return fn(ctx, attempt)
	}
	var zero T
	inner, cancel := context.WithCancel(ctx)
	defer cancel()
	type result struct {
		value T
		done  bool
		err   error
	}
	results := make(chan result, 1) // buffered, so an abandoned attempt can still finish
	timer := time.NewTimer(jstimer.Delay(left()))
	defer timer.Stop()
	go func() {
		value, done, err := fn(inner, attempt)
		results <- result{value, done, err}
	}()
	select {
	case r := <-results:
		return r.value, r.done, r.err
	case <-timer.C:
		return zero, false, timedOut()
	case <-ctx.Done():
		return zero, false, context.Cause(ctx)
	}
}
