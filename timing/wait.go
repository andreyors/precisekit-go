// Package timing waits, times out, debounces and throttles.
package timing

import (
	"context"
	"time"
)

// Wait blocks for d, or until ctx is cancelled, and then returns the cause. As in the
// original, zero waits one millisecond. A negative d is out of range.
func Wait(ctx context.Context, d time.Duration) error {
	var r0_ error
	return r0_
}

// Timeout runs fn and returns its result, or errs.ErrTimeout when it takes longer than d,
// or the cause when ctx is cancelled first. In both cases the context given to fn is
// cancelled, and Timeout returns without waiting for fn.
func Timeout[T any](ctx context.Context, d time.Duration, fn func(context.Context) (T, error)) (T, error) {
	var r0_ T
	var r1_ error
	return r0_, r1_
}

func negative(name string, d time.Duration) error {
	var r0_ error
	return r0_
}
