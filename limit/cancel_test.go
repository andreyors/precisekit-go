package limit_test

import (
	"context"
	"errors"
	"math/rand/v2"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/limit"
)

// oneAtATime returns limiters whose only place is taken, so every later caller queues, and
// frees it a second at a time.
var oneAtATime = map[string]func(t *testing.T, maxQueue int) limiter{
	"Concurrency": func(t *testing.T, _ int) limiter {
		l, err := limit.NewConcurrency(1)
		if err != nil {
			t.Fatal(err)
		}
		go l.Do(t.Context(), func() error { time.Sleep(time.Second); return nil })
		return l
	},
	"Rate": func(t *testing.T, maxQueue int) limiter {
		l, err := limit.NewRate(limit.RateOptions{Limit: 1, Window: time.Second, MaxQueue: maxQueue})
		if err != nil {
			t.Fatal(err)
		}
		go l.Do(t.Context(), func() error { return nil })
		return l
	},
	"Bucket": func(t *testing.T, maxQueue int) limiter {
		options := limit.DefaultBucketOptions(1, 1, time.Second)
		options.MaxQueue = maxQueue
		l, err := limit.NewBucket(options)
		if err != nil {
			t.Fatal(err)
		}
		go l.Do(t.Context(), 1, func() error { return nil })
		return bucketOf{l}
	},
}

// Callers that are cancelled leave from anywhere in the queue, and the others, with those
// who join afterwards, still start first in, first out.
func TestCancelledWaitersLeaveTheQueueInOrder(t *testing.T) {
	const queued = 5
	for _, c := range []struct {
		name      string
		cancelled []int // in the order they are cancelled
	}{
		{"head", []int{0}},
		{"tail", []int{4}},
		{"middle", []int{2}},
		{"neighbours", []int{2, 1, 3}},
		{"both ends", []int{4, 0}},
		{"the same one twice", []int{2, 2}},
		{"all from the head", []int{0, 1, 2, 3, 4}},
		{"all from the tail", []int{4, 3, 2, 1, 0}},
		{"all from the inside", []int{2, 3, 1, 4, 0}},
	} {
		for name, busy := range oneAtATime {
			t.Run(name+" "+c.name, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					l := busy(t, limit.Unbounded)
					synctest.Wait()
					var order, want []int
					var mu sync.Mutex // the race detector sees no order between two starts
					var cancels [queued]context.CancelCauseFunc
					var results [queued]error
					join := func(ctx context.Context, i int, result *error) {
						go func() {
							err := l.Do(ctx, func() error {
								mu.Lock()
								defer mu.Unlock()
								order = append(order, i)
								return nil
							})
							if result != nil {
								*result = err
							}
						}()
						synctest.Wait()
					}
					for i := range queued {
						ctx, cancel := context.WithCancelCause(t.Context())
						cancels[i] = cancel
						join(ctx, i, &results[i])
					}
					left := map[int]bool{}
					for _, i := range c.cancelled {
						cancels[i](errBoom)
						left[i] = true
						synctest.Wait()
						if got := l.Pending(); got != queued-len(left) {
							t.Fatalf("Pending = %d after cancelling %d, want %d", got, i, queued-len(left))
						}
						if results[i] != errBoom {
							t.Fatalf("caller %d: %v, want the cause", i, results[i])
						}
					}
					for i := range queued {
						if !left[i] {
							want = append(want, i)
						}
					}
					join(t.Context(), queued, nil)
					join(t.Context(), queued+1, nil)
					want = append(want, queued, queued+1)
					time.Sleep(time.Hour)
					synctest.Wait()
					if !slices.Equal(order, want) || l.Pending() != 0 {
						t.Errorf("starts = %v with %d waiting, want %v", order, l.Pending(), want)
					}
				})
			})
		}
	}
}

func TestCancelledWaiterFreesItsRoomInTheQueue(t *testing.T) {
	for _, name := range []string{"Rate", "Bucket"} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				l := oneAtATime[name](t, 3)
				synctest.Wait()
				never := func() error { return nil }
				ctx, cancel := context.WithCancel(t.Context())
				go l.Do(t.Context(), never)
				synctest.Wait()
				go l.Do(ctx, never)
				synctest.Wait()
				go l.Do(t.Context(), never)
				synctest.Wait()
				if err := l.Do(t.Context(), never); !errors.Is(err, errs.ErrQueueFull) {
					t.Fatalf("a fourth caller: %v, want ErrQueueFull", err)
				}
				cancel()
				synctest.Wait()
				go l.Do(t.Context(), never)
				synctest.Wait()
				if got := l.Pending(); got != 3 {
					t.Fatalf("Pending = %d, want 3", got)
				}
				if err := l.Do(t.Context(), never); !errors.Is(err, errs.ErrQueueFull) {
					t.Errorf("after refilling: %v, want ErrQueueFull", err)
				}
				l.Clear(nil)
			})
		})
	}
}

// A caller turned away by the queue, and only then woken by its own cancellation, must not
// be taken out a second time.
func TestWaiterTurnedAwayBeforeItWakesLeavesOnce(t *testing.T) {
	for range 100 {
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
		next, hold := make(chan error, 1), make(chan struct{})
		ctx.onDone = func() {
			go func() { next <- l.Do(context.Background(), func() error { <-hold; return nil }) }()
			for l.Pending() != 2 {
				time.Sleep(time.Microsecond)
			}
			ctx.expire()
			close(release)
			<-finished
		}
		if err := l.Do(ctx, func() error { t.Error("a cancelled caller ran"); return nil }); !errors.Is(err, context.Canceled) {
			t.Fatalf("err = %v", err)
		}
		if active, pending := l.Active(), l.Pending(); active != 1 || pending != 0 {
			t.Fatalf("Active %d, Pending %d, want the caller behind running", active, pending)
		}
		close(hold)
		if err := <-next; err != nil {
			t.Fatal(err)
		}
	}
}

// Cancellations that race with grants and with Clear leave every caller with exactly one
// outcome, and the limiter with an empty queue that still works.
func TestCancellationRacingGrantsAndClear(t *testing.T) {
	errCleared := errors.New("cleared")
	for name, make1 := range map[string]func() (limiter, error){
		"Concurrency": func() (limiter, error) { return limit.NewConcurrency(2) },
		"Rate": func() (limiter, error) {
			return limit.NewRate(limit.DefaultRateOptions(4, time.Millisecond))
		},
		"Bucket": func() (limiter, error) {
			l, err := limit.NewBucket(limit.DefaultBucketOptions(4, 4, time.Millisecond))
			return bucketOf{l}, err
		},
	} {
		t.Run(name, func(t *testing.T) {
			for range 20 {
				l, err := make1()
				if err != nil {
					t.Fatal(err)
				}
				var wg sync.WaitGroup
				var ran atomic.Int64
				for i := range 100 {
					ctx, cancel := context.WithCancelCause(context.Background())
					wg.Go(func() {
						defer cancel(nil)
						started := false
						err := l.Do(ctx, func() error { started = true; ran.Add(1); return nil })
						if started != (err == nil) || err != nil && err != errBoom && err != errCleared {
							t.Errorf("Do = %v, ran %v", err, started)
						}
					})
					if rand.IntN(2) == 0 {
						wg.Go(func() { cancel(errBoom) })
					}
					if i%40 == 39 {
						wg.Go(func() { l.Clear(errCleared) })
					}
				}
				wg.Wait()
				if got := l.Pending(); got != 0 {
					t.Fatalf("Pending = %d after %d ran", got, ran.Load())
				}
				if c, ok := l.(*limit.Concurrency); ok && c.Active() != 0 {
					t.Fatalf("Active = %d", c.Active())
				}
				if err := l.Do(context.Background(), func() error { return nil }); err != nil {
					t.Fatalf("Do afterwards = %v", err)
				}
			}
		})
	}
}
