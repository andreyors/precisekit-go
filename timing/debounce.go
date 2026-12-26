package timing

import (
	"fmt"
	"sync"
	"time"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/jstimer"
)

// DebounceOptions says on which edge of a burst a Debouncer calls its function. At least
// one of the two must be set.
type DebounceOptions struct {
	Leading  bool // call on the first call of a burst
	Trailing bool // call after the burst ends
}

// DefaultDebounceOptions calls on the trailing edge only.
func DefaultDebounceOptions() DebounceOptions { return DebounceOptions{Trailing: true} }

// Debouncer delays a function until calls stop arriving. It is safe for concurrent use.
// The function runs without any lock held, so it may call the Debouncer again.
type Debouncer[A, R any] struct {
	lazy    lazy[A, R]
	wait    time.Duration
	options DebounceOptions
}

// NewDebouncer returns a Debouncer that calls fn after wait without another call.
func NewDebouncer[A, R any](fn func(A) R, wait time.Duration, options DebounceOptions) (*Debouncer[A, R], error) {
	if wait < 0 {
		return nil, negative("wait", wait)
	}
	if !options.Leading && !options.Trailing {
		return nil, noEdge()
	}
	return &Debouncer[A, R]{lazy: lazy[A, R]{fn: fn}, wait: wait, options: options}, nil
}

// Call notes arg as the latest argument and restarts the wait. It returns the result of the
// latest run of the function, and false when it has never run.
func (d *Debouncer[A, R]) Call(arg A) (R, bool) {
	d.lazy.mu.Lock()
	defer d.lazy.mu.Unlock()
	startsBurst := d.lazy.timer == nil
	d.lazy.hold(arg)
	// A timer that stops in time will never run, so it can wait again. One that has fired
	// may be about to run, and is told apart from its successor by the generation.
	if d.lazy.timer != nil && d.lazy.timer.Stop() {
		d.lazy.timer.Reset(jstimer.Delay(d.wait))
	} else {
		d.lazy.stop()
		generation := d.lazy.generation
		d.lazy.timer = time.AfterFunc(jstimer.Delay(d.wait), func() { d.expire(generation) })
	}
	if d.options.Leading && startsBurst {
		d.lazy.run()
	}
	return d.lazy.result, d.lazy.ran
}

func (d *Debouncer[A, R]) expire(generation int) {
	d.lazy.mu.Lock()
	defer d.lazy.mu.Unlock()
	if generation != d.lazy.generation {
		return // stopped or replaced after it fired
	}
	d.lazy.timer = nil
	if d.options.Trailing {
		d.lazy.run()
	} else {
		d.lazy.drop()
	}
}

// Flush runs the pending call now, if a wait is running, and returns the latest result.
func (d *Debouncer[A, R]) Flush() (R, bool) {
	d.lazy.mu.Lock()
	defer d.lazy.mu.Unlock()
	if d.lazy.timer != nil {
		d.lazy.stop()
		d.lazy.run()
	}
	return d.lazy.result, d.lazy.ran
}

// Cancel drops the pending call.
func (d *Debouncer[A, R]) Cancel() {
	d.lazy.mu.Lock()
	defer d.lazy.mu.Unlock()
	d.lazy.stop()
	d.lazy.drop()
}

// noEdge refuses options under which the function would never be called.
func noEdge() error {
	return fmt.Errorf("%w: Leading or Trailing must be set", errs.ErrInvalidArgValue)
}

// lazy is the state Debouncer and Throttler share. mu guards every field.
type lazy[A, R any] struct {
	mu         sync.Mutex
	fn         func(A) R
	timer      *time.Timer // nil when no wait is running
	generation int         // tells a timer that has already fired that it was stopped
	pending    A           // the argument still to be passed to fn, if held
	held       bool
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

// hold keeps arg for the next run.
func (l *lazy[A, R]) hold(arg A) { l.pending, l.held = arg, true }

// drop forgets the held argument.
func (l *lazy[A, R]) drop() {
	var none A
	l.pending, l.held = none, false
}

// run calls fn with the pending argument, if any. The caller holds mu, which is released
// while fn runs.
func (l *lazy[A, R]) run() {
	if !l.held {
		return
	}
	arg := l.pending
	l.drop()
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
