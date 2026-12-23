package timing

import (
	"sync"
	"time"

	"github.com/andreyors/precisekit-go/internal/jstimer"
)

// DebounceOptions says on which edge of a burst a Debouncer calls its function.
type DebounceOptions struct {
	Leading  bool // call on the first call of a burst
	Trailing bool // call after the burst ends
}

// DefaultDebounceOptions calls on the trailing edge only.
func DefaultDebounceOptions() DebounceOptions { return DebounceOptions{Trailing: true} }

// Debouncer delays a function until calls stop arriving. It is safe for concurrent use.
// The function runs without any lock held, so it may call the Debouncer again.
type Debouncer[A, R any] struct {
	lazy[A, R]
	wait    time.Duration
	options DebounceOptions
}

// NewDebouncer returns a Debouncer that calls fn after wait without another call.
func NewDebouncer[A, R any](fn func(A) R, wait time.Duration, options DebounceOptions) (*Debouncer[A, R], error) {
	if wait < 0 {
		return nil, negative("wait", wait)
	}
	return &Debouncer[A, R]{lazy: lazy[A, R]{fn: fn}, wait: wait, options: options}, nil
}

// Call notes arg as the latest argument and restarts the wait. It returns the result of the
// latest run of the function, and false when it has never run.
func (d *Debouncer[A, R]) Call(arg A) (R, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	startsBurst := d.timer == nil
	d.pending = &arg
	d.stop()
	generation := d.generation
	d.timer = time.AfterFunc(jstimer.Delay(d.wait), func() { d.expire(generation) })
	if d.options.Leading && startsBurst {
		d.run()
	}
	return d.result, d.ran
}

func (d *Debouncer[A, R]) expire(generation int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if generation != d.generation {
		return // stopped or replaced after it fired
	}
	d.timer = nil
	if d.options.Trailing {
		d.run()
	} else {
		d.pending = nil
	}
}

// Flush runs the pending call now, if a wait is running, and returns the latest result.
func (d *Debouncer[A, R]) Flush() (R, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.timer != nil {
		d.stop()
		d.run()
	}
	return d.result, d.ran
}

// Cancel drops the pending call.
func (d *Debouncer[A, R]) Cancel() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.stop()
	d.pending = nil
}

// lazy is the state Debouncer and Throttler share. mu guards every field.
type lazy[A, R any] struct {
	mu         sync.Mutex
	fn         func(A) R
	timer      *time.Timer // nil when no wait is running
	generation int         // tells a timer that has already fired that it was stopped
	pending    *A          // the argument still to be passed to fn
	result     R
	ran        bool
}

func (l *lazy[A, R]) stop() {
	l.generation++
	if l.timer != nil {
		l.timer.Stop()
		l.timer = nil
	}
}

// run calls fn with the pending argument, if any. The caller holds mu, which is released
// while fn runs.
func (l *lazy[A, R]) run() {
	if l.pending == nil {
		return
	}
	arg := *l.pending
	l.pending = nil
	var result R
	returned := false
	l.mu.Unlock()
	defer func() { // also when fn panics: the caller expects mu held
		l.mu.Lock()
		if returned {
			l.result, l.ran = result, true
		}
	}()
	result = l.fn(arg)
	returned = true
}
