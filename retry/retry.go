// Package retry calls an operation again after it fails, or falls back to another value.
package retry

import (
	"context"
	"time"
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
func Defaults() Options {
	var r0_ Options
	return r0_
}

// Fixed returns a Delay that always pauses for d.
func Fixed(d time.Duration) Delay {
	var r0_ Delay
	return r0_
}

// Do calls fn until it succeeds, the retries run out or ShouldRetry says no, and returns the
// last result. An error that is context.Canceled is returned at once. When ctx is
// cancelled, Do returns the cause.
func Do[T any](ctx context.Context, options Options, fn func(context.Context) (T, error)) (T, error) {
	var r0_ T
	var r1_ error
	return r0_, r1_
}

func pause(ctx context.Context, delay Delay, count int, cause error) error {
	var r0_ error
	return r0_
}
