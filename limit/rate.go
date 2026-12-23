package limit

import (
	"context"
	"sync"
	"time"
)

// RateOptions configures a Rate. Start from DefaultRateOptions.
type RateOptions struct {
	Limit    int           // the most starts in any window
	Window   time.Duration // the length of the sliding window
	MaxQueue int           // the most callers waiting; Unbounded for no limit
}

// DefaultRateOptions allows limit starts in each window and an unbounded queue.
func DefaultRateOptions(limit int, window time.Duration) RateOptions {
	var r0_ RateOptions
	return r0_
}

// Rate lets at most a number of functions start within any window of time.
type Rate struct {
	mu      sync.Mutex
	options RateOptions
	starts  []time.Time // of the starts still inside the window, oldest first
	queue   queue
	timer   *time.Timer // set while callers wait for the window to move
}

// NewRate returns a sliding-window limiter.
func NewRate(options RateOptions) (*Rate, error) {
	r0_ := new(Rate)
	var r1_ error
	return r0_, r1_
}

// Do waits for the window to have room, runs fn and returns its error. If ctx is cancelled
// while Do waits, it returns the cause without running fn. A full queue is
// errs.ErrOutOfRange.
func (r *Rate) Do(ctx context.Context, fn func() error) error {
	var r0_ error
	return r0_
}

// prune forgets the starts that have left the window.
func (r *Rate) prune(now time.Time) {
}

// schedule starts the waiters there is room for and sets the timer for the next one.
func (r *Rate) schedule() {
}

func (r *Rate) stopIfIdle() {
}

// Pending returns the number of callers waiting.
func (r *Rate) Pending() int {
	var r0_ int
	return r0_
}

// Remaining returns how many more functions may start in the current window.
func (r *Rate) Remaining() int {
	var r0_ int
	return r0_
}

// Clear turns away every waiting caller with reason, context.Canceled when nil, and returns
// how many there were.
func (r *Rate) Clear(reason error) int {
	var r0_ int
	return r0_
}
