package memo

import (
	"context"
	"sync"
	"time"
)

// flight is one call of a load function, which any number of callers wait for.
type flight[V any] struct {
	done  chan struct{} // closed when value and err are set
	value V
	err   error
}

// fly runs load in its own goroutine. settled is called before the waiters resume. The
// context of load keeps the values of ctx but is never cancelled, since the result is
// shared.
func fly[V any](ctx context.Context, load func(context.Context) (V, error), settled func(*flight[V])) *flight[V] {
	r0_ := new(flight[V])
	return r0_
}

// wait returns the result of the call, or the cause when ctx is cancelled first.
func (f *flight[V]) wait(ctx context.Context) (V, error) {
	var r0_ V
	var r1_ error
	return r0_, r1_
}

// Group makes callers who ask for the same key at the same time share one call. The zero
// value is ready for use, and it is safe for concurrent use.
type Group[K comparable, V any] struct {
	mu      sync.Mutex
	flights map[K]*flight[V]
}

// Do returns the result of the call in flight for key, starting load if there is none.
// Cancelling ctx stops the wait, not the call.
func (g *Group[K, V]) Do(ctx context.Context, key K, load func(context.Context) (V, error)) (V, error) {
	var r0_ V
	var r1_ error
	return r0_, r1_
}

// InFlight returns the number of keys with a call in flight.
func (g *Group[K, V]) InFlight() int {
	var r0_ int
	return r0_
}

// Clear forgets the calls in flight, which carry on for those already waiting.
func (g *Group[K, V]) Clear() {
}

// AsyncCache remembers results for a time and, when full, forgets the one used longest ago.
// Callers share a call in flight, and a failure is forgotten. It is safe for concurrent use.
type AsyncCache[K comparable, V any] struct {
	mu      sync.Mutex
	maxSize int
	ttl     time.Duration
	store   store[K, timed[V]]
}

// timed is a call and the time it started, from which its life is counted.
type timed[V any] struct {
	flight  *flight[V]
	started time.Time
}

// NewAsyncCache returns a cache of at most maxSize results, each kept for ttl. Use
// Unbounded and Forever for no limit.
func NewAsyncCache[K comparable, V any](maxSize int, ttl time.Duration) (*AsyncCache[K, V], error) {
	r0_ := new(AsyncCache[K, V])
	var r1_ error
	return r0_, r1_
}

// Get returns the result for key, starting load if there is none or it is too old.
// Cancelling ctx stops the wait, not the call.
func (c *AsyncCache[K, V]) Get(ctx context.Context, key K, load func(context.Context) (V, error)) (V, error) {
	var r0_ V
	var r1_ error
	return r0_, r1_
}

func (c *AsyncCache[K, V]) flight(ctx context.Context, key K, load func(context.Context) (V, error)) *flight[V] {
	r0_ := new(flight[V])
	return r0_
}

// Delete forgets key and reports whether it was there.
func (c *AsyncCache[K, V]) Delete(key K) bool {
	var r0_ bool
	return r0_
}

// Len returns the number of results held, those in flight included.
func (c *AsyncCache[K, V]) Len() int {
	var r0_ int
	return r0_
}

// Clear forgets everything.
func (c *AsyncCache[K, V]) Clear() {
}
