// Package retry calls an operation again after it fails, or falls back to another value.
package retry

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/timing"
)

// Delay gives the pause before retry number count, counted from zero, after err. An error
// it returns ends the retries.
type Delay func(count int, err error) (time.Duration, error)

// Options controls Do. The zero value makes one attempt and no retries.
type Options struct {
	Retries     int                             // the most retries after the first attempt
	Delay       Delay                           // nil retries at once
	ShouldRetry func(count int, err error) bool // nil retries every error
}

// Defaults returns two retries, 100 ms apart.
func Defaults() Options { return Options{Retries: 2, Delay: Fixed(100 * time.Millisecond)} }

// Fixed returns a Delay that always pauses for d.
func Fixed(d time.Duration) Delay {
	return func(int, error) (time.Duration, error) { return d, nil }
}

// Do calls fn until it succeeds, the retries run out or ShouldRetry says no, and returns the
// last result. An error that is context.Canceled is returned at once. When ctx is
// cancelled, Do returns the cause.
func Do[T any](ctx context.Context, options Options, fn func(context.Context) (T, error)) (T, error) {
	var zero T
	for count := 0; ; count++ {
		if ctx.Err() != nil {
			return zero, context.Cause(ctx)
		}
		value, err := fn(ctx)
		switch {
		case err == nil:
			return value, nil
		case ctx.Err() != nil:
			return zero, context.Cause(ctx)
		case errors.Is(err, context.Canceled),
			count >= options.Retries,
			options.ShouldRetry != nil && !options.ShouldRetry(count, err):
			return zero, err
		}
		if err := pause(ctx, options.Delay, count, err); err != nil {
			return zero, err
		}
	}
}

func pause(ctx context.Context, delay Delay, count int, cause error) error {
	if delay == nil {
		return nil
	}
	d, err := delay(count, cause)
	switch {
	case err != nil:
		return err
	case d == 0:
		return nil
	case d < 0:
		return fmt.Errorf("%w: delay must be non-negative, received %v", errs.ErrOutOfRange, d)
	}
	return timing.Wait(ctx, d)
}
