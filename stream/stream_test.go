package stream_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/paritytest"
	"github.com/andreyors/precisekit-go/internal/tracetest"
	"github.com/andreyors/precisekit-go/stream"
)

const recording = "testdata/parity/async.jsonl"

var errBoom = errors.New("boom")

type mapper = func(context.Context, iter.Seq2[int, error], int, func(context.Context, int, int) (int, error)) (iter.Seq2[int, error], error)

// tenfold takes 10 ms for each unit of its item and fails on a negative one.
func tenfold(_ context.Context, item, _ int) (int, error) {
	time.Sleep(time.Duration(max(item, -item)) * 10 * time.Millisecond)
	if item < 0 {
		return 0, errBoom
	}
	return item * 10, nil
}

// drain reads a sequence to its end.
func drain[T any](seq iter.Seq2[T, error]) (values []T, errs []error) {
	for v, err := range seq {
		if err != nil {
			errs = append(errs, err)
			continue
		}
		values = append(values, v)
	}
	return values, errs
}

// source yields items and then err, if it is not nil.
func source(err error, items ...int) iter.Seq2[int, error] {
	return func(yield func(int, error) bool) {
		for _, v := range items {
			if !yield(v, nil) {
				return
			}
		}
		if err != nil {
			yield(0, err)
		}
	}
}

func mapped(t *testing.T, m mapper, ctx context.Context, src iter.Seq2[int, error], n int) iter.Seq2[int, error] {
	t.Helper()
	seq, err := m(ctx, src, n, tenfold)
	if err != nil {
		t.Fatal(err)
	}
	return seq
}

func TestMap(t *testing.T) {
	for name, tc := range map[string]struct {
		m    mapper
		want []int
	}{
		"in order":     {stream.Map[int, int], []int{30, 10, 50}},
		"out of order": {stream.MapUnordered[int, int], []int{10, 30, 50}},
	} {
		t.Run("given results "+name+", when mapped, then they arrive that way", func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				got, failed := drain(mapped(t, tc.m, t.Context(), source(nil, 3, 1, 5), 2))
				if !slices.Equal(got, tc.want) || failed != nil {
					t.Errorf("got %v, %v", got, failed)
				}
			})
		})
	}
	t.Run("given a slow consumer, when mapped, then only that many items are taken ahead", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			taken := 0
			src := stream.Values(func(yield func(int) bool) {
				for range 10 {
					taken++
					if !yield(0) {
						return
					}
				}
			})
			for range mapped(t, stream.Map[int, int], t.Context(), src, 3) {
				time.Sleep(time.Second)
				break
			}
			if taken != 3 {
				t.Errorf("taken = %d, want 3", taken)
			}
		})
	})
	for name, src := range map[string]iter.Seq2[int, error]{
		"a failing call":   source(nil, 1, -1, 5),
		"a failing source": source(errBoom, 1),
	} {
		t.Run("given "+name+", when mapped, then the error ends the sequence", func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				_, failed := drain(mapped(t, stream.Map[int, int], t.Context(), src, 2))
				if len(failed) != 1 || failed[0] != errBoom {
					t.Errorf("errors = %v", failed)
				}
			})
		})
	}
	t.Run("given a cancellation, when a source is stuck, then the sequence does not wait for it", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			ctx, cancel := context.WithCancelCause(t.Context())
			defer cancel(nil)
			time.AfterFunc(time.Second, func() { cancel(errBoom) })
			stuck := stream.Values(func(func(int) bool) { time.Sleep(time.Hour) })
			start := time.Now()
			for range 2 { // the second time it is cancelled from the start
				_, failed := drain(mapped(t, stream.Map[int, int], ctx, stuck, 1))
				if len(failed) != 1 || failed[0] != errBoom || time.Since(start) != time.Second {
					t.Errorf("errors = %v after %v", failed, time.Since(start))
				}
			}
			time.Sleep(time.Hour)
		})
	})
	t.Run("given no places, when mapped, then it is out of range", func(t *testing.T) {
		if _, err := stream.Map(t.Context(), source(nil), 0, tenfold); !errors.Is(err, errs.ErrOutOfRange) {
			t.Errorf("err = %v", err)
		}
	})
}

func TestBatch(t *testing.T) {
	batched := func(t *testing.T, ctx context.Context, src iter.Seq2[int, error], size int) iter.Seq2[[]int, error] {
		seq, err := stream.Batch(ctx, src, size)
		if err != nil {
			t.Fatal(err)
		}
		return seq
	}
	t.Run("given five items in twos, when batched, then the last batch is short", func(t *testing.T) {
		got, failed := drain(batched(t, t.Context(), source(nil, 1, 2, 3, 4, 5), 2))
		if fmt.Sprint(got) != "[[1 2] [3 4] [5]]" || failed != nil {
			t.Errorf("got %v, %v", got, failed)
		}
	})
	t.Run("given a source that fails, when batched, then the part batch is dropped", func(t *testing.T) {
		got, failed := drain(batched(t, t.Context(), source(errBoom, 1, 2, 3), 2))
		if fmt.Sprint(got) != "[[1 2]]" || len(failed) != 1 || failed[0] != errBoom {
			t.Errorf("got %v, %v", got, failed)
		}
	})
	t.Run("given a consumer that stops, when batched, then the source stops", func(t *testing.T) {
		for range batched(t, t.Context(), source(nil, 1, 2, 3), 1) {
			break
		}
	})
	t.Run("given a cancellation between batches, when batched, then the cause ends it", func(t *testing.T) {
		ctx, cancel := context.WithCancelCause(t.Context())
		defer cancel(nil)
		var seen []string
		for batch, err := range batched(t, ctx, source(nil, 1, 2, 3), 1) {
			seen = append(seen, fmt.Sprint(batch, err))
			cancel(errBoom)
		}
		if strings.Join(seen, ";") != "[1] <nil>;[] boom" {
			t.Errorf("seen = %q", seen)
		}
		got, failed := drain(batched(t, ctx, source(nil, 1), 1))
		if got != nil || len(failed) != 1 {
			t.Errorf("cancelled from the start: %v, %v", got, failed)
		}
	})
	t.Run("given a cancellation while the source is read, when batched, then no batch follows", func(t *testing.T) {
		ctx, cancel := context.WithCancelCause(t.Context())
		defer cancel(nil)
		src := stream.Values(func(yield func(int) bool) {
			if yield(1) {
				cancel(errBoom)
				yield(2)
			}
		})
		got, failed := drain(batched(t, ctx, src, 2))
		if got != nil || len(failed) != 1 || failed[0] != errBoom {
			t.Errorf("got %v, %v", got, failed)
		}
	})
	t.Run("given no size, when batched, then it is out of range", func(t *testing.T) {
		if _, err := stream.Batch(t.Context(), source(nil), 0); !errors.Is(err, errs.ErrOutOfRange) {
			t.Errorf("err = %v", err)
		}
	})
}

type item struct {
	Wait, Us int
	Fail     bool
}

type spec struct {
	Limit, Consume, StopAfter, AbortAt int
	Ordered, SourceFails               bool
	Items                              []item
}

func TestMapParity(t *testing.T) {
	tracetest.Run(t, recording, "mapStream", 500, func(tr *tracetest.Trace, s spec) {
		ctx := tr.Context(s.AbortAt)
		src := func(yield func(int, error) bool) {
			for i, it := range s.Items {
				time.Sleep(time.Duration(it.Wait) * time.Microsecond)
				tr.Log("pull %d", i)
				if !yield(i, nil) {
					return
				}
			}
			if s.SourceFails {
				time.Sleep(10200 * time.Microsecond)
				yield(0, errors.New("source"))
			}
		}
		m := stream.MapUnordered[int, int]
		if s.Ordered {
			m = stream.Map[int, int]
		}
		seq, err := m(ctx, src, s.Limit, func(fnCtx context.Context, i, _ int) (int, error) {
			tr.Log("start %d", i)
			// Map waits for the calls it started, the original does not, so a call gives up
			// when its context is cancelled.
			select {
			case <-time.After(time.Duration(s.Items[i].Us) * time.Microsecond):
			case <-fnCtx.Done():
				return 0, fnCtx.Err()
			}
			if s.Items[i].Fail {
				return 0, fmt.Errorf("failed %d", i)
			}
			return i, nil
		})
		if err != nil {
			t.Error(err)
			return
		}
		go func() {
			n := 0
			stopped := ""
			for v, err := range seq {
				if err != nil {
					text := err.Error()
					if !strings.HasPrefix(text, "failed") && text != "source" {
						text = tracetest.Code(err)
					}
					tr.Log("error %s", text)
					return
				}
				// The original hands a result over some microticks after it has restarted its
				// reader, which therefore gets as far as it can before the consumer acts.
				synctest.Wait()
				tr.Log("yield %d %d", n, v)
				n++
				if n == s.StopAfter {
					stopped = tr.Now()
					break
				}
				time.Sleep(time.Duration(s.Consume) * time.Microsecond)
			}
			// What the reader still does in the instant in which the consumer stops depends
			// on the microtasks of the original, so it is not compared.
			if stopped != "" {
				tr.Forget(stopped+" pull", stopped+" start")
			}
			tr.Log("end")
		}()
	})
}

func TestBatchParity(t *testing.T) {
	paritytest.Run(t, recording, "batchStream", 300, func(args []json.RawMessage) (any, error, bool) {
		var items []int
		var size int
		var fails bool
		if err := errors.Join(json.Unmarshal(args[0], &items), json.Unmarshal(args[1], &size), json.Unmarshal(args[2], &fails)); err != nil {
			return nil, err, true
		}
		var failure error
		if fails {
			failure = errBoom
		}
		seq, err := stream.Batch(t.Context(), source(failure, items...), size)
		if err != nil {
			return nil, err, true
		}
		seen := []string{}
		for batch, err := range seq {
			if err != nil {
				seen = append(seen, "error")
				continue
			}
			parts := []string{}
			for _, v := range batch {
				parts = append(parts, strconv.Itoa(v))
			}
			seen = append(seen, strings.Join(parts, ","))
		}
		return seen, nil, true
	})
}

func TestInvalidParity(t *testing.T) {
	tracetest.Invalid(t, recording, 8, func(kind string, a, _ json.RawMessage) (error, bool) {
		n, whole := tracetest.Int(a)
		if !whole || n > 1000 {
			return nil, false
		}
		var err error
		switch kind {
		case "mapStream":
			_, err = stream.Map(t.Context(), source(nil), n, tenfold)
		case "batchStream":
			_, err = stream.Batch(t.Context(), source(nil), n)
		}
		return err, true
	})
}

func TestBatchStuckSource(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancelCause(t.Context())
		defer cancel(nil)
		time.AfterFunc(time.Second, func() { cancel(errBoom) })
		stuck := stream.Values(func(func(int) bool) { time.Sleep(time.Hour) })
		seq, err := stream.Batch(ctx, stuck, 2)
		if err != nil {
			t.Fatal(err)
		}
		start := time.Now()
		_, failed := drain(seq)
		if len(failed) != 1 || failed[0] != errBoom || time.Since(start) != time.Second {
			t.Errorf("errors = %v after %v, want the cause after 1s", failed, time.Since(start))
		}
		time.Sleep(time.Hour) // let the source return
	})
}

// ended reads seq and wants it to end with ErrNoResult. The context of seq has a deadline,
// so that a sequence that never ends fails rather than deadlocks.
func ended[T any](t *testing.T, seq iter.Seq2[T, error], err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	if _, failed := drain(seq); len(failed) != 1 || !errors.Is(failed[0], errs.ErrNoResult) {
		t.Errorf("errors = %v", failed)
	}
}

func TestExits(t *testing.T) {
	exitingCall := func(context.Context, int, int) (int, error) { runtime.Goexit(); return 0, nil }
	exitingSource := stream.Values(func(yield func(int) bool) {
		yield(1)
		runtime.Goexit()
	})
	for name, read := range map[string]func(*testing.T, context.Context){
		"a call of Map": func(t *testing.T, ctx context.Context) {
			seq, err := stream.Map(ctx, source(nil, 1, 2), 1, exitingCall)
			ended(t, seq, err)
		},
		"a call of MapUnordered": func(t *testing.T, ctx context.Context) {
			seq, err := stream.MapUnordered(ctx, source(nil, 1, 2), 2, exitingCall)
			ended(t, seq, err)
		},
		"the source of Map": func(t *testing.T, ctx context.Context) {
			seq, err := stream.Map(ctx, exitingSource, 2, tenfold)
			ended(t, seq, err)
		},
		"the source of Batch": func(t *testing.T, ctx context.Context) {
			seq, err := stream.Batch(ctx, exitingSource, 2)
			ended(t, seq, err)
		},
	} {
		t.Run("given "+name+" that exits, then the sequence fails", func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), time.Hour)
				defer cancel()
				read(t, ctx)
			})
		})
	}
}
