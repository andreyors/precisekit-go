package limit

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/jstimer"
)

// RateOptions configures a Rate. Start from DefaultRateOptions: a zero MaxQueue is not
// replaced by Unbounded. With it nobody waits: a Do that cannot start at once returns an
// error.
type RateOptions struct {
	Limit    int           // the most starts in any window
	Window   time.Duration // the length of the sliding window
	MaxQueue int           // the most callers waiting; Unbounded for no limit
}

// DefaultRateOptions allows limit starts in each window and an unbounded queue.
func DefaultRateOptions(limit int, window time.Duration) RateOptions {
	return RateOptions{Limit: limit, Window: window, MaxQueue: Unbounded}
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
	if options.Limit < 1 || options.Window <= 0 || options.MaxQueue < 0 {
		return nil, fmt.Errorf("%w: Limit and Window must be positive and MaxQueue non-negative", errs.ErrOutOfRange)
	}
	return &Rate{options: options}, nil
}

// Do waits for the window to have room, runs fn and returns its error. If ctx is cancelled
// while Do waits, it returns the cause without running fn. A full queue is
// errs.ErrOutOfRange.
func (r *Rate) Do(ctx context.Context, fn func() error) error {
	if ctx.Err() != nil {
		return context.Cause(ctx)
	}
	r.mu.Lock()
	now := jstimer.Now()
	r.prune(now)
	if len(r.queue) == 0 && len(r.starts) < r.options.Limit {
		r.starts = append(r.starts, now)
		r.mu.Unlock()
		return fn()
	}
	if len(r.queue) >= r.options.MaxQueue {
		r.mu.Unlock()
		return fmt.Errorf("%w: MaxQueue (%d) exceeded", errs.ErrOutOfRange, r.options.MaxQueue)
	}
	w := newWaiter(ctx, 0)
	r.queue = append(r.queue, w)
	r.schedule()
	r.mu.Unlock()
	if err := await(&r.mu, &r.queue, w, r.stopIfIdle); err != nil {
		return err
	}
	return fn()
}

// prune forgets the starts that have left the window.
func (r *Rate) prune(now time.Time) {
	old := 0
	for old < len(r.starts) && jstimer.Between(r.starts[old], now) >= r.options.Window {
		old++
	}
	r.starts = r.starts[old:]
}

// schedule starts the waiters there is room for and sets the timer for the next one.
func (r *Rate) schedule() {
	now := jstimer.Now()
	r.prune(now)
	for len(r.queue) > 0 && len(r.starts) < r.options.Limit {
		if !r.queue.rejected() {
			r.starts = append(r.starts, now)
			r.queue.pop().ready <- nil
		}
	}
	if len(r.queue) == 0 {
		r.stopIfIdle()
	} else if r.timer == nil {
		r.timer = time.AfterFunc(jstimer.Delay(r.options.Window-jstimer.Between(r.starts[0], now)), func() {
			r.mu.Lock()
			defer r.mu.Unlock()
			r.timer = nil
			r.schedule()
		})
	}
}

func (r *Rate) stopIfIdle() {
	if len(r.queue) == 0 && r.timer != nil {
		r.timer.Stop()
		r.timer = nil
	}
}

// Pending returns the number of callers waiting.
func (r *Rate) Pending() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.queue)
}

// Remaining returns how many more functions may start in the current window.
func (r *Rate) Remaining() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.prune(jstimer.Now())
	return max(0, r.options.Limit-len(r.starts))
}

// Clear turns away every waiting caller with reason, context.Canceled when nil, and returns
// how many there were.
func (r *Rate) Clear(reason error) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	count := r.queue.clear(reason)
	r.stopIfIdle()
	return count
}
