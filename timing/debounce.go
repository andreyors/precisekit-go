package timing

import (
	"sync"
	"time"
)

// DebounceOptions says on which edge of a burst a Debouncer calls its function.
type DebounceOptions struct {
	Leading  bool // call on the first call of a burst
	Trailing bool // call after the burst ends
}

// DefaultDebounceOptions calls on the trailing edge only.
func DefaultDebounceOptions() DebounceOptions {
	var r0_ DebounceOptions
	return r0_
}

// Debouncer delays a function until calls stop arriving. It is safe for concurrent use.
// The function runs without any lock held, so it may call the Debouncer again.
type Debouncer[A, R any] struct {
	lazy[A, R]
	wait    time.Duration
	options DebounceOptions
}

// NewDebouncer returns a Debouncer that calls fn after wait without another call.
func NewDebouncer[A, R any](fn func(A) R, wait time.Duration, options DebounceOptions) (*Debouncer[A, R], error) {
	r0_ := new(Debouncer[A, R])
	var r1_ error
	return r0_, r1_
}

// Call notes arg as the latest argument and restarts the wait. It returns the result of the
// latest run of the function, and false when it has never run.
func (d *Debouncer[A, R]) Call(arg A) (R, bool) {
	var r0_ R
	var r1_ bool
	return r0_, r1_
}

func (d *Debouncer[A, R]) expire(generation int) {
}

// Flush runs the pending call now, if a wait is running, and returns the latest result.
func (d *Debouncer[A, R]) Flush() (R, bool) {
	var r0_ R
	var r1_ bool
	return r0_, r1_
}

// Cancel drops the pending call.
func (d *Debouncer[A, R]) Cancel() {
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
}

// run calls fn with the pending argument, if any. The caller holds mu, which is released
// while fn runs.
func (l *lazy[A, R]) run() {
}
