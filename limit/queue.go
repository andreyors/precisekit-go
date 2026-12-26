// Package limit holds limiters that make callers wait their turn: a concurrency limit, a
// sliding-window rate limit and a token bucket. Waiting callers are served first in, first
// out.
package limit

import (
	"context"
	"math"
	"slices"
	"sync"
)

// Unbounded as a MaxQueue lets any number of callers wait.
const Unbounded = math.MaxInt

// waiter is a caller in a queue. Once it has left the queue, ready is signalled exactly
// once, after err is set: nil to start, or why it must not.
type waiter struct {
	ctx   context.Context
	cost  float64
	err   error
	ready chan struct{} // of no size, so the channel needs no buffer of its own
}

func newWaiter(ctx context.Context, cost float64) *waiter {
	return &waiter{ctx: ctx, cost: cost, ready: make(chan struct{}, 1)}
}

// leave tells a waiter that is off the queue the outcome.
func (w *waiter) leave(err error) {
	w.err = err
	w.ready <- struct{}{}
}

// queue holds the callers that wait. The owner's mutex guards it.
type queue []*waiter

func (q *queue) pop() *waiter {
	w := (*q)[0]
	(*q)[0] = nil
	*q = (*q)[1:]
	return w
}

// rejected takes the head off the queue and turns it away if its context is cancelled.
func (q *queue) rejected() bool {
	w := (*q)[0]
	if w.ctx.Err() == nil {
		return false
	}
	q.pop().leave(context.Cause(w.ctx))
	return true
}

// clear turns every waiter away with reason, context.Canceled when nil, and counts them.
func (q *queue) clear(reason error) int {
	if reason == nil {
		reason = context.Canceled
	}
	count := len(*q)
	for _, w := range *q {
		w.leave(reason)
	}
	*q = nil
	return count
}

// await blocks until w may start or must give up. A nil result means start. When the
// context of w is cancelled while it is still queued, await takes it out and calls removed
// with mu held.
func await(mu *sync.Mutex, q *queue, w *waiter, removed func()) error {
	select {
	case <-w.ready:
		return w.err
	case <-w.ctx.Done():
	}
	mu.Lock()
	if i := slices.Index(*q, w); i >= 0 {
		*q = slices.Delete(*q, i, i+1)
		removed()
		mu.Unlock()
		return context.Cause(w.ctx)
	}
	mu.Unlock()
	<-w.ready // it left the queue first; take what was decided there
	return w.err
}
