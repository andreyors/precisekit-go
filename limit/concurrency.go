package limit

import (
	"context"
	"sync"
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
	r0_ := new(Concurrency)
	var r1_ error
	return r0_, r1_
}

// Do waits for a free place, runs fn and returns its error. If ctx is cancelled while Do
// waits, it returns the cause without running fn.
func (c *Concurrency) Do(ctx context.Context, fn func() error) error {
	var r0_ error
	return r0_
}

func (c *Concurrency) release() {
}

// Active returns the number of functions running now.
func (c *Concurrency) Active() int {
	var r0_ int
	return r0_
}

// Pending returns the number of callers waiting.
func (c *Concurrency) Pending() int {
	var r0_ int
	return r0_
}

// Clear turns away every waiting caller with reason, context.Canceled when nil, and returns
// how many there were. Running functions carry on.
func (c *Concurrency) Clear(reason error) int {
	var r0_ int
	return r0_
}
