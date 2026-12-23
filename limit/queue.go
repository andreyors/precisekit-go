// Package limit holds limiters that make callers wait their turn: a concurrency limit, a
// sliding-window rate limit and a token bucket. Waiting callers are served first in, first
// out.
package limit

import (
	"context"
	"math"
	"sync"
)

// Unbounded as a MaxQueue lets any number of callers wait.
const Unbounded = math.MaxInt

// waiter is a caller in a queue. Exactly one value is sent on ready once it has left the
// queue: nil to start, or why it must not.
type waiter struct {
	ctx   context.Context
	cost  float64
	ready chan error
}

func newWaiter(ctx context.Context, cost float64) *waiter {
	r0_ := new(waiter)
	return r0_
}

// queue holds the callers that wait. The owner's mutex guards it.
type queue []*waiter

func (q *queue) pop() *waiter {
	r0_ := new(waiter)
	return r0_
}

// rejected takes the head off the queue and turns it away if its context is cancelled.
func (q *queue) rejected() bool {
	var r0_ bool
	return r0_
}

// clear turns every waiter away with reason, context.Canceled when nil, and counts them.
func (q *queue) clear(reason error) int {
	var r0_ int
	return r0_
}

// await blocks until w may start or must give up. A nil result means start. When the
// context of w is cancelled while it is still queued, await takes it out and calls removed
// with mu held.
func await(mu *sync.Mutex, q *queue, w *waiter, removed func()) error {
	var r0_ error
	return r0_
}
