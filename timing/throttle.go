package timing

import (
	"time"

	"github.com/andreyors/precisekit-go/internal/jstimer"
)

// ThrottleOptions says on which edge of an interval a Throttler calls its function.
type ThrottleOptions struct {
	Leading  bool // call on the first call
	Trailing bool // call once more with the latest argument after the wait
}

// DefaultThrottleOptions calls on both edges.
func DefaultThrottleOptions() ThrottleOptions {
	return ThrottleOptions{Leading: true, Trailing: true}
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
	if wait < 0 {
		return nil, negative("wait", wait)
	}
	return &Throttler[A, R]{lazy: lazy[A, R]{fn: fn}, wait: wait, options: options}, nil
}

// Call runs the function now, or notes arg for the end of the interval. It returns the
// result of the latest run of the function, and false when it has never run.
func (t *Throttler[A, R]) Call(arg A) (R, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	now := jstimer.Now()
	if t.lastCall.IsZero() && !t.options.Leading {
		t.lastCall = now
	}
	remaining := t.wait - jstimer.Between(t.lastCall, now)
	t.pending = &arg
	if remaining <= 0 {
		t.stop()
		t.lastCall = now
		t.run()
	} else if t.timer == nil && t.options.Trailing {
		generation := t.generation
		t.timer = time.AfterFunc(jstimer.Delay(remaining), func() { t.expire(generation) })
	}
	return t.result, t.ran
}

func (t *Throttler[A, R]) expire(generation int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if generation != t.generation {
		return // stopped after it fired
	}
	t.timer = nil
	t.lastCall = time.Time{}
	if t.options.Leading {
		t.lastCall = jstimer.Now()
	}
	t.run()
}

// Cancel drops the pending call and starts a fresh interval.
func (t *Throttler[A, R]) Cancel() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.stop()
	t.lastCall = time.Time{}
	t.pending = nil
}
