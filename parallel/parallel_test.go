package parallel_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/tracetest"
	"github.com/andreyors/precisekit-go/parallel"
)

const recording = "testdata/parity/async.jsonl"

var errBoom = errors.New("boom")

// tenfold takes 10 ms for each unit of its item and fails on a negative one.
func tenfold(_ context.Context, item, _ int) (int, error) {
	time.Sleep(time.Duration(max(item, -item)) * 10 * time.Millisecond)
	if item < 0 {
		return 0, errBoom
	}
	return item * 10, nil
}

func TestMap(t *testing.T) {
	t.Run("given a limit of two, when mapped, then results keep input order", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			start := time.Now()
			got, err := parallel.Map(t.Context(), []int{3, 1, 1, 1}, 2, tenfold)
			if err != nil || !slices.Equal(got, []int{30, 10, 10, 10}) || time.Since(start) != 30*time.Millisecond {
				t.Errorf("Map = %v, %v after %v", got, err, time.Since(start))
			}
		})
	})
	t.Run("given a failure, when mapped, then no more items start and the running ones are cancelled and awaited", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			start := time.Now()
			var started atomic.Int32
			got, err := parallel.Map(t.Context(), []int{0, 1, 2, 3}, 2, func(ctx context.Context, _, i int) (int, error) {
				started.Add(1)
				if i == 0 {
					return 0, errBoom
				}
				<-ctx.Done()
				time.Sleep(time.Second)
				return 0, ctx.Err()
			})
			if got != nil || err != errBoom || started.Load() != 2 || time.Since(start) != time.Second {
				t.Errorf("Map = %v, %v after %v with %d started", got, err, time.Since(start), started.Load())
			}
		})
	})
	t.Run("given a cancellation, when mapped, then the cause is returned", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			ctx, cancel := context.WithCancelCause(t.Context())
			time.AfterFunc(15*time.Millisecond, func() { cancel(errBoom) })
			for range 2 { // the second time it is cancelled from the start
				if got, err := parallel.Map(ctx, []int{1, 1, 1}, 1, tenfold); got != nil || err != errBoom {
					t.Errorf("Map = %v, %v", got, err)
				}
			}
		})
	})
	t.Run("given no items, when mapped, then the result is empty", func(t *testing.T) {
		if got, err := parallel.Map(t.Context(), nil, 1, tenfold); got == nil || len(got) != 0 || err != nil {
			t.Errorf("Map = %#v, %v", got, err)
		}
	})
}

func TestMapSettled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		got, err := parallel.MapSettled(t.Context(), []int{1, -1, 2}, 3, tenfold)
		want := []parallel.Result[int]{{Value: 10}, {Err: errBoom}, {Value: 20}}
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("MapSettled = %v, %v", got, err)
		}
		ctx, cancel := context.WithCancel(t.Context())
		time.AfterFunc(time.Millisecond, cancel)
		if got, err := parallel.MapSettled(ctx, []int{1}, 1, tenfold); got != nil || err != context.Canceled {
			t.Errorf("cancelled MapSettled = %v, %v", got, err)
		}
	})
}

func TestBatch(t *testing.T) {
	t.Run("given seven items in threes, when batched, then three batches come back in order", func(t *testing.T) {
		got, err := parallel.Batch(t.Context(), []int{1, 2, 3, 4, 5, 6, 7}, 3, 2, func(_ context.Context, b []int) (string, error) {
			_ = append(b, 99) // must not reach the next batch
			return fmt.Sprint(b), nil
		})
		if err != nil || strings.Join(got, "") != "[1 2 3][4 5 6][7]" {
			t.Errorf("Batch = %v, %v", got, err)
		}
	})
	t.Run("given a failing batch, when batched, then its error is returned", func(t *testing.T) {
		got, err := parallel.Batch(t.Context(), []int{1}, 1, 1, func(context.Context, []int) (int, error) { return 0, errBoom })
		if got != nil || err != errBoom {
			t.Errorf("Batch = %v, %v", got, err)
		}
	})
}

func TestLimitsAreChecked(t *testing.T) {
	one := []int{1}
	for name, call := range map[string]func() error{
		"Map":        func() error { _, err := parallel.Map(t.Context(), one, 0, tenfold); return err },
		"MapSettled": func() error { _, err := parallel.MapSettled(t.Context(), one, -1, tenfold); return err },
		"Batch size": func() error { _, err := parallel.Batch[int, int](t.Context(), one, 0, 1, nil); return err },
		"Batch":      func() error { _, err := parallel.Batch[int, int](t.Context(), one, 1, 0, nil); return err },
	} {
		if err := call(); !errors.Is(err, errs.ErrOutOfRange) {
			t.Errorf("%s = %v", name, err)
		}
	}
}

type item struct {
	Index int
	Us    int
	Fail  bool
}

type spec struct {
	Limit, Size, AbortAt int
	Items                []item
}

// work is the recorded task: it takes the time of its first item and fails if any item does.
func work(tr *tracetest.Trace, n int, part []item) (string, error) {
	tr.Log("start %d", n)
	time.Sleep(time.Duration(part[0].Us) * time.Microsecond)
	tr.Log("end %d", n)
	if slices.ContainsFunc(part, func(i item) bool { return i.Fail }) {
		return "", fmt.Errorf("failed %d", n)
	}
	return strconv.Itoa(n), nil
}

func parity(t *testing.T, fn string, call func(context.Context, *tracetest.Trace, spec) ([]string, error)) {
	tracetest.Run(t, recording, fn, 250, func(tr *tracetest.Trace, s spec) {
		for i := range s.Items {
			s.Items[i].Index = i
		}
		ctx := tr.Context(s.AbortAt)
		go func() {
			values, err := call(ctx, tr, s)
			switch {
			case err != nil && strings.HasPrefix(err.Error(), "failed"):
				tr.Note("result " + err.Error())
			case err != nil:
				tr.Note("result " + tracetest.Code(err))
			default:
				tr.Note("result " + strings.Join(values, ","))
			}
		}()
	})
}

func TestMapParity(t *testing.T) {
	parity(t, "mapConcurrent", func(ctx context.Context, tr *tracetest.Trace, s spec) ([]string, error) {
		return parallel.Map(ctx, s.Items, s.Limit, func(_ context.Context, i item, n int) (string, error) {
			return work(tr, n, []item{i})
		})
	})
}

func TestMapSettledParity(t *testing.T) {
	parity(t, "mapSettled", func(ctx context.Context, tr *tracetest.Trace, s spec) ([]string, error) {
		results, err := parallel.MapSettled(ctx, s.Items, s.Limit, func(_ context.Context, i item, n int) (string, error) {
			return work(tr, n, []item{i})
		})
		values := []string{}
		for _, r := range results {
			if r.Err != nil {
				r.Value = r.Err.Error()
			}
			values = append(values, r.Value)
		}
		return values, err
	})
}

func TestBatchParity(t *testing.T) {
	parity(t, "batch", func(ctx context.Context, tr *tracetest.Trace, s spec) ([]string, error) {
		return parallel.Batch(ctx, s.Items, s.Size, s.Limit, func(_ context.Context, part []item) (string, error) {
			return work(tr, part[0].Index/s.Size, part)
		})
	})
}

func TestInvalidParity(t *testing.T) {
	tracetest.Invalid(t, recording, 24, func(kind string, a, b json.RawMessage) (error, bool) {
		n, whole := tracetest.Int(a)
		second, secondWhole := tracetest.Int(b)
		if !whole || n > 1000 {
			return nil, false
		}
		var err error
		switch kind {
		case "map":
			_, err = parallel.Map(t.Context(), []int{}, n, tenfold)
		case "mapSettled":
			_, err = parallel.MapSettled(t.Context(), []int{}, n, tenfold)
		case "batch":
			if !secondWhole || second > 1000 {
				return nil, false
			}
			_, err = parallel.Batch[int, int](t.Context(), []int{}, n, second, nil)
		}
		return err, true
	})
}

func TestCallThatExits(t *testing.T) {
	items := []int{0, 1, 2, 3}
	exit := func(i int) (int, error) {
		if i == 1 {
			runtime.Goexit()
		}
		return i + 10, nil
	}
	one := func(_ context.Context, item, _ int) (int, error) { return exit(item) }
	t.Run("given a call that exits, when mapped, then the map fails", func(t *testing.T) {
		if got, err := parallel.Map(t.Context(), items, 2, one); !errors.Is(err, errs.ErrNoResult) {
			t.Errorf("Map = %v, %v", got, err)
		}
	})
	t.Run("given a batch that exits, when mapped, then the map fails", func(t *testing.T) {
		got, err := parallel.Batch(t.Context(), items, 1, 2, func(_ context.Context, b []int) (int, error) { return exit(b[0]) })
		if !errors.Is(err, errs.ErrNoResult) {
			t.Errorf("Batch = %v, %v", got, err)
		}
	})
	t.Run("given a call that exits, when settled, then only that item fails and the rest run", func(t *testing.T) {
		got, err := parallel.MapSettled(t.Context(), items, 1, one)
		if err != nil || len(got) != 4 || !errors.Is(got[1].Err, errs.ErrNoResult) || got[3].Value != 13 || got[3].Err != nil {
			t.Errorf("MapSettled = %v, %v", got, err)
		}
	})
}

// expiring is a context that reports itself canceled from the given call of Err on. It has no
// Done channel, so nothing but the calls of Err observes it, in a fixed order.
type expiring struct {
	context.Context
	left atomic.Int32
}

func (c *expiring) Err() error {
	if c.left.Add(-1) >= 0 {
		return nil
	}
	return context.Canceled
}

func TestCancelAfterTheLastItem(t *testing.T) {
	t.Run("given a context canceled once every item has finished, when mapping, then the results are returned", func(t *testing.T) {
		// Err is asked before the run and when the item finishes.
		ctx := &expiring{Context: context.Background()}
		ctx.left.Store(2)
		got, err := parallel.Map(ctx, []int{4}, 1, tenfold)
		if err != nil || !slices.Equal(got, []int{40}) {
			t.Errorf("Map = %v, %v; want [40]", got, err)
		}
		if ctx.Err() == nil {
			t.Error("the context was never canceled")
		}
	})
}
