package retry

import (
	"context"
	"errors"
)

// FallbackOptions controls Fallback.
type FallbackOptions struct {
	ShouldFallback func(error) bool // nil falls back for every error but context.Canceled
	OnFallback     func(error)      // if set, is told of the error before fallback runs
}

// Fallback returns what fn returns, or what fallback returns when fn fails and
// ShouldFallback accepts the error.
func Fallback[T any](fn func() (T, error), fallback func(error) (T, error), options FallbackOptions) (T, error) {
	value, err := fn()
	if err == nil {
		return value, nil
	}
	should := options.ShouldFallback
	if should == nil {
		should = func(err error) bool { return !errors.Is(err, context.Canceled) }
	}
	if !should(err) {
		var zero T
		return zero, err
	}
	if options.OnFallback != nil {
		options.OnFallback(err)
	}
	return fallback(err)
}
