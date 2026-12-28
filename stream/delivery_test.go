package stream_test

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"math"
	"slices"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/andreyors/precisekit-go/stream"
)

var mappers = map[string]mapper{
	"Map":          stream.Map[int, int],
	"MapUnordered": stream.MapUnordered[int, int],
}

// counted yields 0 to n-1 and counts in pulled the items it has produced.
func counted(n int, pulled *atomic.Int64) iter.Seq2[int, error] {
	return stream.Values(func(yield func(int) bool) {
		for i := range n {
			pulled.Add(1)
			if !yield(i) {
				return
			}
		}
	})
}

func instant(_ context.Context, item, _ int) (int, error) { return item, nil }

// These tests pin what a consumer can see while it is busy and the calls of fn are done.
func TestDelivery(t *testing.T) {
	for name, m := range mappers {
		for _, concurrency := range []int{1, 3, 64, 200} {
			t.Run(fmt.Sprintf("given %s of %d and a slow consumer, then no more is read ahead", name, concurrency), func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					const items = 1000
					var pulled atomic.Int64
					handed := 0
					seq, err := m(t.Context(), counted(items, &pulled), concurrency, instant)
					if err != nil {
						t.Fatal(err)
					}
					for _, err := range seq {
						if err != nil {
							t.Fatal(err)
						}
						handed++
						time.Sleep(time.Second)
						synctest.Wait()
						// The places free when this result was asked for are filled, and
						// that of this result only by a reader that was still running.
						want := min(handed+concurrency-1, items)
						if n := int(pulled.Load()); n != want && n != min(want+1, items) {
							t.Fatalf("result %d: pulled %d, want %d", handed, n, want)
						}
					}
					if handed != items || pulled.Load() != items {
						t.Errorf("handed %d, pulled %d", handed, pulled.Load())
					}
				})
			})
		}
		t.Run("given "+name+" without a limit, then all is read while the first result is held", func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var pulled atomic.Int64
				handed := 0
				seq, err := m(t.Context(), counted(500, &pulled), math.MaxInt, instant)
				if err != nil {
					t.Fatal(err)
				}
				for range seq {
					if handed++; handed == 1 {
						time.Sleep(time.Second)
						synctest.Wait()
						if pulled.Load() != 500 {
							t.Errorf("pulled %d", pulled.Load())
						}
					}
				}
				if handed != 500 {
					t.Errorf("handed %d", handed)
				}
			})
		})
	}

	t.Run("given calls that end while the consumer is busy, then Map keeps input order and MapUnordered the order they ended in", func(t *testing.T) {
		for name, want := range map[string][]int{"Map": {0, 9, 7, 5, 3, 1}, "MapUnordered": {0, 1, 3, 5, 7, 9}} {
			synctest.Test(t, func(t *testing.T) {
				seq := mapped(t, mappers[name], t.Context(), source(nil, 0, 9, 7, 5, 3, 1), 6)
				var got []int
				for v, err := range seq {
					if err != nil {
						t.Fatal(err)
					}
					got = append(got, v/10)
					time.Sleep(time.Second)
				}
				if !slices.Equal(got, want) {
					t.Errorf("%s: got %v, want %v", name, got, want)
				}
			})
		}
	})

	for name, m := range mappers {
		for _, event := range []string{"a cancellation", "a failed call"} {
			t.Run("given "+name+" with results ready, when "+event+" comes, then they are dropped", func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					ctx, cancel := context.WithCancelCause(t.Context())
					defer cancel(nil)
					src := source(nil, 0, 0, 0, 0, 0)
					if event == "a failed call" {
						src = source(nil, 0, 0, 0, 0, -1)
					}
					var values []int
					var failed []error
					for v, err := range mapped(t, m, ctx, src, 8) {
						if err != nil {
							failed = append(failed, err)
							continue
						}
						values = append(values, v)
						time.Sleep(time.Second)
						if event == "a cancellation" {
							cancel(errBoom)
						}
					}
					if len(values) != 1 || len(failed) != 1 || failed[0] != errBoom {
						t.Errorf("values %v, errors %v", values, failed)
					}
				})
			})
		}

		t.Run("given "+name+" and a source that fails while the consumer is busy, then the source returns when the next result is asked for", func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				returned := false
				src := func(yield func(int, error) bool) {
					defer func() { returned = true }()
					if yield(0, nil) && yield(0, nil) {
						time.Sleep(time.Millisecond)
						yield(0, errBoom)
					}
				}
				var failed []error
				for _, err := range mapped(t, m, t.Context(), src, 4) {
					if err != nil {
						failed = append(failed, err)
						if !returned {
							t.Error("the failure came before the source returned")
						}
						continue
					}
					time.Sleep(time.Second)
					synctest.Wait()
					if returned {
						t.Error("the source returned while the consumer was busy")
					}
				}
				if len(failed) != 1 || failed[0] != errBoom {
					t.Errorf("errors = %v", failed)
				}
			})
		})

		for _, exit := range []string{"breaks", "cancels and breaks"} {
			t.Run("given a consumer of "+name+" that "+exit+" mid-stream, then the source and the calls end", func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					ctx, cancel := context.WithCancel(t.Context())
					defer cancel()
					var pulled, started, ended atomic.Int64
					seq, err := m(ctx, counted(1000, &pulled), 100, func(ctx context.Context, item, _ int) (int, error) {
						started.Add(1)
						defer ended.Add(1)
						if item%2 == 1 {
							<-ctx.Done()
						}
						return item, ctx.Err()
					})
					if err != nil {
						t.Fatal(err)
					}
					handed := 0
					for _, err := range seq {
						if err != nil {
							t.Fatal(err)
						}
						synctest.Wait()
						handed++
						if handed == 1 {
							if exit == "cancels and breaks" {
								cancel()
							}
							break
						}
					}
					if exit == "breaks" && ended.Load() != started.Load() {
						t.Errorf("returned before the calls: %d ended of %d", ended.Load(), started.Load())
					}
					synctest.Wait() // synctest also fails on a goroutine that is left over
					if pulled.Load() > 101 || ended.Load() != started.Load() {
						t.Errorf("pulled %d, calls %d, ended %d", pulled.Load(), started.Load(), ended.Load())
					}
				})
			})
		}
	}
}

// A slow source stands in for a slow network.
func TestSlowSource(t *testing.T) {
	for name, m := range mappers {
		t.Run("given a slow source of "+name+", then each result comes as it is ready", func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				src := stream.Values(func(yield func(int) bool) {
					for i := range 200 {
						time.Sleep(time.Second)
						if !yield(i) {
							return
						}
					}
				})
				seq, err := m(t.Context(), src, 64, instant)
				if err != nil {
					t.Fatal(err)
				}
				start, next := time.Now(), 0
				for v, err := range seq {
					if err != nil || v != next || time.Since(start) != time.Duration(next+1)*time.Second {
						t.Fatalf("result %d: %d, %v after %v", next, v, err, time.Since(start))
					}
					next++
				}
				if next != 200 {
					t.Errorf("results = %d", next)
				}
			})
		})
		t.Run("given a consumer of "+name+" that cancels while the source is stuck, then the sequence ends at once", func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				src := stream.Values(func(yield func(int) bool) {
					if yield(1) {
						time.Sleep(time.Hour)
						yield(2)
					}
				})
				start := time.Now()
				var failed []error
				for _, err := range mapped(t, m, ctx, src, 4) {
					if err != nil {
						failed = append(failed, err)
						continue
					}
					cancel()
				}
				if len(failed) != 1 || !errors.Is(failed[0], context.Canceled) || time.Since(start) != 10*time.Millisecond {
					t.Errorf("errors %v after %v", failed, time.Since(start))
				}
				time.Sleep(2 * time.Hour)
			})
		})
	}
}
