package limit

import (
	"context"
	"fmt"
	"sync"

	"github.com/andreyors/precisekit-go/errs"
)

// Concurrency lets a fixed number of functions run at once.
type Concurrency struct {
	mu     sync.Mutex
	limit  int
	active int
	queue  queue
}

// NewConcurrency returns a limiter that runs at most n functions at once.
func NewConcurrency(n int) (*Concurrency, error) {
	if n <= 0 {
		return nil, fmt.Errorf("%w: concurrency must be positive, received %d", errs.ErrOutOfRange, n)
	}
	return &Concurrency{limit: n}, nil
}

// Do waits for a free place, runs fn and returns its error. If ctx is cancelled while Do
// waits, it returns the cause without running fn.
func (c *Concurrency) Do(ctx context.Context, fn func() error) error {
	if ctx.Err() != nil {
		return context.Cause(ctx)
	}
	c.mu.Lock()
	if c.active < c.limit {
		c.active++
		c.mu.Unlock()
	} else {
		w := newWaiter(ctx, 0)
		c.queue = append(c.queue, w)
		c.mu.Unlock()
		if err := await(&c.mu, &c.queue, w, func() {}); err != nil {
			return err
		}
	}
	defer c.release()
	return fn()
}

func (c *Concurrency) release() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.active--
	for c.active < c.limit && len(c.queue) > 0 {
		if !c.queue.rejected() {
			c.active++
			c.queue.pop().ready <- nil
		}
	}
}

// Active returns the number of functions running now.
func (c *Concurrency) Active() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.active
}

// Pending returns the number of callers waiting.
func (c *Concurrency) Pending() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.queue)
}

// Clear turns away every waiting caller with reason, context.Canceled when nil, and returns
// how many there were. Running functions carry on.
func (c *Concurrency) Clear(reason error) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.queue.clear(reason)
}
