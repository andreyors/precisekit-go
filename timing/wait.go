// Package timing waits, times out, debounces and throttles.
package timing

import (
	"context"
	"fmt"
	"time"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/jstimer"
)

// Wait blocks for d, or until ctx is cancelled, and then returns the cause. As in the
// original, zero waits one millisecond. A negative d is out of range.
func Wait(ctx context.Context, d time.Duration) error {
	if d < 0 {
		return negative("time", d)
	}
	if ctx.Err() != nil {
		return context.Cause(ctx)
	}
	timer := time.NewTimer(jstimer.Delay(d))
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return context.Cause(ctx)
	}
}

// Timeout runs fn and returns its result, or errs.ErrTimeout when it takes longer than d,
// or the cause when ctx is cancelled first. In both cases the context given to fn is
// cancelled, and Timeout returns without waiting for fn.
func Timeout[T any](ctx context.Context, d time.Duration, fn func(context.Context) (T, error)) (T, error) {
	var zero T
	if d < 0 {
		return zero, negative("ms", d)
	}
	if ctx.Err() != nil {
		return zero, context.Cause(ctx)
	}
	inner, cancel := context.WithCancel(ctx)
	defer cancel()
	type result struct {
		value T
		err   error
	}
	done := make(chan result, 1) // buffered, so an abandoned fn can still finish
	timer := time.NewTimer(jstimer.Delay(d))
	defer timer.Stop()
	go func() {
		value, err := fn(inner)
		done <- result{value, err}
	}()
	select {
	case r := <-done:
		return r.value, r.err
	case <-timer.C:
		return zero, fmt.Errorf("%w: timed out after %v", errs.ErrTimeout, d)
	case <-ctx.Done():
		return zero, context.Cause(ctx)
	}
}

func negative(name string, d time.Duration) error {
	return fmt.Errorf("%w: %s must be non-negative, received %v", errs.ErrOutOfRange, name, d)
}
