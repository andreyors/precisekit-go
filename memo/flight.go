package memo

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/jstimer"
)

// flight is one call of a load function, which any number of callers wait for.
type flight[V any] struct {
	done  chan struct{} // closed when value and err are set
	value V
	err   error
}

// owner is told that a call has finished, before the waiters resume.
type owner[K comparable, V any] interface {
	settled(key K, f *flight[V])
}

// fly runs load in its own goroutine. The context of load keeps the values of ctx but is
// never cancelled, since the result is shared.
func fly[K comparable, V any](ctx context.Context, load func(context.Context) (V, error), by owner[K, V], key K) *flight[V] {
	// The error stands if load ends its goroutine, as runtime.Goexit does.
	f := &flight[V]{done: make(chan struct{}), err: errs.ErrNoResult}
	go func() {
		defer close(f.done)
		defer by.settled(key, f)
		f.value, f.err = load(context.WithoutCancel(ctx))
	}()
	return f
}

// wait returns the result of the call, or the cause when ctx is cancelled first.
func (f *flight[V]) wait(ctx context.Context) (V, error) {
	select {
	case <-f.done:
		return f.value, f.err
	case <-ctx.Done():
		var zero V
		return zero, context.Cause(ctx)
	}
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
	if ctx.Err() != nil {
		var zero V
		return zero, context.Cause(ctx)
	}
	if err := checkKey(key); err != nil {
		var zero V
		return zero, err
	}
	g.mu.Lock()
	f := g.flights[key]
	if f == nil {
		if g.flights == nil {
			g.flights = map[K]*flight[V]{}
		}
		f = fly(ctx, load, g, key)
		g.flights[key] = f
	}
	g.mu.Unlock()
	return f.wait(ctx)
}

func (g *Group[K, V]) settled(key K, f *flight[V]) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.flights[key] == f {
		delete(g.flights, key)
	}
}

// InFlight returns the number of keys with a call in flight.
func (g *Group[K, V]) InFlight() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return len(g.flights)
}

// Clear forgets the calls in flight, which carry on for those already waiting.
func (g *Group[K, V]) Clear() {
	g.mu.Lock()
	defer g.mu.Unlock()
	clear(g.flights)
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
	if err := size(maxSize); err != nil {
		return nil, err
	}
	if ttl <= 0 {
		return nil, fmt.Errorf("%w: ttl must be positive, received %v", errs.ErrOutOfRange, ttl)
	}
	c := &AsyncCache[K, V]{maxSize: maxSize, ttl: ttl}
	c.store.init()
	return c, nil
}

// Get returns the result for key, starting load if there is none or it is too old.
// Cancelling ctx stops the wait, not the call.
func (c *AsyncCache[K, V]) Get(ctx context.Context, key K, load func(context.Context) (V, error)) (V, error) {
	if ctx.Err() != nil {
		var zero V
		return zero, context.Cause(ctx)
	}
	if err := checkKey(key); err != nil {
		var zero V
		return zero, err
	}
	return c.flight(ctx, key, load).wait(ctx)
}

func (c *AsyncCache[K, V]) flight(ctx context.Context, key K, load func(context.Context) (V, error)) *flight[V] {
	c.mu.Lock()
	defer c.mu.Unlock()
	var now time.Time // the clock is read only for results that can grow old
	if c.ttl != Forever {
		now = jstimer.Now()
	}
	if held, n := c.store.get(key); n != nil {
		if c.ttl == Forever || jstimer.Between(held.started, now) < c.ttl {
			c.store.touch(n)
			return held.flight
		}
		c.store.remove(key)
	}
	f := fly(ctx, load, c, key)
	c.store.set(key, timed[V]{f, now}, c.maxSize)
	return f
}

// settled forgets a failure.
func (c *AsyncCache[K, V]) settled(key K, f *flight[V]) {
	if f.err == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if held, n := c.store.get(key); n != nil && held.flight == f {
		c.store.remove(key)
	}
}

// Delete forgets key and reports whether it was there.
func (c *AsyncCache[K, V]) Delete(key K) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.store.remove(key)
}

// Len returns the number of results held, those in flight included.
func (c *AsyncCache[K, V]) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.store.entries)
}

// Clear forgets everything.
func (c *AsyncCache[K, V]) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.store.clear()
}
