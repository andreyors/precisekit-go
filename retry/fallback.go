package retry

// FallbackOptions controls Fallback.
type FallbackOptions struct {
	ShouldFallback func(error) bool // nil falls back for every error but context.Canceled
	OnFallback     func(error)      // if set, is told of the error before fallback runs
}

// Fallback returns what fn returns, or what fallback returns when fn fails and
// ShouldFallback accepts the error.
func Fallback[T any](fn func() (T, error), fallback func(error) (T, error), options FallbackOptions) (T, error) {
	var r0_ T
	var r1_ error
	return r0_, r1_
}
