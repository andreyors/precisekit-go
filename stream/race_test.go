package stream_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"testing/synctest"

	"github.com/andreyors/precisekit-go/stream"
)

// cancelOnErr is a context that is cancelled just after an armed call of Err has answered,
// so that the cancellation lands between a check and what follows it.
type cancelOnErr struct {
	context.Context
	done  chan struct{}
	mu    sync.Mutex
	err   error
	armed bool
}

func newCancelOnErr() *cancelOnErr {
	return &cancelOnErr{Context: context.Background(), done: make(chan struct{})}
}

func (c *cancelOnErr) arm() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.armed = true
}

func (c *cancelOnErr) Err() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	err := c.err
	if c.armed {
		c.armed, c.err = false, context.Canceled
		close(c.done)
	}
	return err
}

func (c *cancelOnErr) Done() <-chan struct{} { return c.done }

// onlyCanceled wants seq to yield the cancellation and nothing else.
func onlyCanceled[T any](t *testing.T, seq func(func(T, error) bool)) {
	t.Helper()
	values, failed := drain(seq)
	if len(values) != 0 || len(failed) != 1 || !errors.Is(failed[0], context.Canceled) {
		t.Fatalf("values %v, errors %v, want only the cancellation", values, failed)
	}
}

func TestCancelRaces(t *testing.T) {
	// Which of two ready cases a select takes is random, so each race is run many times.
	const rounds = 100
	t.Run("given a cancellation as a batch is completed, then no batch follows", func(t *testing.T) {
		for range rounds {
			synctest.Test(t, func(t *testing.T) {
				ctx := newCancelOnErr()
				source := stream.Values(func(yield func(int) bool) {
					ctx.arm() // the next Err is the one Batch asks before it keeps the item
					yield(1)
				})
				seq, err := stream.Batch(ctx, source, 1)
				if err != nil {
					t.Fatal(err)
				}
				onlyCanceled(t, seq)
				synctest.Wait()
			})
		}
	})
	t.Run("given a cancellation as Map starts, then nothing is read or called", func(t *testing.T) {
		for range rounds {
			synctest.Test(t, func(t *testing.T) {
				ctx := newCancelOnErr()
				source := stream.Values(func(func(int) bool) { t.Error("the source was read") })
				seq, err := stream.Map(ctx, source, 1, func(context.Context, int, int) (int, error) {
					t.Error("fn was called")
					return 0, nil
				})
				if err != nil {
					t.Fatal(err)
				}
				ctx.arm() // the next Err is the check at the start of the sequence
				onlyCanceled(t, seq)
				synctest.Wait()
			})
		}
	})
}
