package limit_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/andreyors/precisekit-go/limit"
)

// stagedContext is a context whose cancellation is made in steps, to hold a race open.
type stagedContext struct {
	context.Context
	done   chan struct{}
	mu     sync.Mutex
	err    error
	onDone func() // runs once, when Done is first asked for
}

func staged() *stagedContext {
	return &stagedContext{Context: context.Background(), done: make(chan struct{})}
}

func (c *stagedContext) Err() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.err
}

// expire cancels the context without waking those who wait on Done, as in the instant
// before they run.
func (c *stagedContext) expire() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.err = context.Canceled
}

func (c *stagedContext) Done() <-chan struct{} {
	if f := c.onDone; f != nil {
		c.onDone = nil
		f()
		c.expire()
		close(c.done)
	}
	return c.done
}

// A caller whose context is cancelled, but who has not yet woken to leave the queue, must
// not start when a place comes free, and must not hold up the caller behind it.
func TestCancelledWaiterAtTheHeadIsTurnedAway(t *testing.T) {
	for name, busy := range map[string]func(t *testing.T) func(context.Context, func() error) error{
		"Concurrency": func(t *testing.T) func(context.Context, func() error) error {
			l, err := limit.NewConcurrency(1)
			if err != nil {
				t.Fatal(err)
			}
			go l.Do(t.Context(), func() error { time.Sleep(time.Second); return nil })
			return l.Do
		},
		"Rate": func(t *testing.T) func(context.Context, func() error) error {
			l, err := limit.NewRate(limit.DefaultRateOptions(1, time.Second))
			if err != nil {
				t.Fatal(err)
			}
			go l.Do(t.Context(), func() error { return nil })
			return l.Do
		},
		"Bucket": func(t *testing.T) func(context.Context, func() error) error {
			l, err := limit.NewBucket(limit.DefaultBucketOptions(1, 1, time.Second))
			if err != nil {
				t.Fatal(err)
			}
			go l.Do(t.Context(), 1, func() error { return nil })
			return bucketOf{l}.Do
		},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				do := busy(t)
				synctest.Wait()
				ctx := staged()
				var headErr, nextErr error
				headRan, nextRan := false, false
				go func() { headErr = do(ctx, func() error { headRan = true; return nil }) }()
				synctest.Wait()
				go func() { nextErr = do(t.Context(), func() error { nextRan = true; return nil }) }()
				synctest.Wait()
				ctx.expire()
				time.Sleep(time.Hour)
				synctest.Wait()
				if headRan || !errors.Is(headErr, context.Canceled) {
					t.Errorf("head: ran %v, err %v, want it turned away", headRan, headErr)
				}
				if !nextRan || nextErr != nil {
					t.Errorf("next: ran %v, err %v, want it run", nextRan, nextErr)
				}
			})
		})
	}
}

// What the queue decided for a caller stands, even when its context is cancelled before it
// wakes. The select inside Do then picks either case at random, so each is run many times.
func TestDecisionBeatsLaterCancellation(t *testing.T) {
	const rounds = 100
	t.Run("a granted place is used and given back", func(t *testing.T) {
		for range rounds {
			l, err := limit.NewConcurrency(1)
			if err != nil {
				t.Fatal(err)
			}
			started, release, finished := make(chan struct{}), make(chan struct{}), make(chan struct{})
			go func() {
				defer close(finished)
				_ = l.Do(context.Background(), func() error { close(started); <-release; return nil })
			}()
			<-started
			ctx := staged()
			// The holder returns, which grants the place, before the cancellation.
			ctx.onDone = func() { close(release); <-finished }
			ran := false
			if err := l.Do(ctx, func() error { ran = true; return nil }); err != nil || !ran {
				t.Fatalf("ran %v, err %v, want the granted caller to run", ran, err)
			}
			if active, pending := l.Active(), l.Pending(); active != 0 || pending != 0 {
				t.Fatalf("Active %d, Pending %d, want none", active, pending)
			}
		}
	})
	errCleared := errors.New("cleared")
	for name, busy := range map[string]func(t *testing.T) limiter{
		"Concurrency": func(t *testing.T) limiter {
			l, err := limit.NewConcurrency(1)
			if err != nil {
				t.Fatal(err)
			}
			started, release := make(chan struct{}), make(chan struct{})
			go l.Do(context.Background(), func() error { close(started); <-release; return nil })
			<-started
			t.Cleanup(func() { close(release) })
			return l
		},
		"Rate": func(t *testing.T) limiter {
			l, err := limit.NewRate(limit.DefaultRateOptions(1, time.Hour))
			if err != nil {
				t.Fatal(err)
			}
			_ = l.Do(context.Background(), func() error { return nil })
			return l
		},
		"Bucket": func(t *testing.T) limiter {
			l, err := limit.NewBucket(limit.DefaultBucketOptions(1, 1, time.Hour))
			if err != nil {
				t.Fatal(err)
			}
			_ = l.Do(context.Background(), 1, func() error { return nil })
			return bucketOf{l}
		},
	} {
		t.Run(name+" cleared keeps the reason of Clear", func(t *testing.T) {
			l := busy(t)
			for range rounds {
				ctx := staged()
				cleared := 0
				ctx.onDone = func() { cleared = l.Clear(errCleared) }
				err := l.Do(ctx, func() error { t.Error("a cleared caller ran"); return nil })
				if err != errCleared || cleared != 1 || l.Pending() != 0 {
					t.Fatalf("err %v, cleared %d, Pending %d", err, cleared, l.Pending())
				}
			}
		})
	}
}
