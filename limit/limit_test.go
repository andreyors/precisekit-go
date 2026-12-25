package limit_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/tracetest"
	"github.com/andreyors/precisekit-go/limit"
)

const recording = "testdata/parity/async.jsonl"

var errBoom = errors.New("boom")

// limiter is the shape Concurrency and Rate share.
type limiter interface {
	Do(context.Context, func() error) error
	Pending() int
	Clear(error) int
}

// starts runs five tasks of 10 ms each and returns when each one started.
func starts(t *testing.T, do func(context.Context, func() error) error) (at []time.Duration) {
	t.Helper()
	begin := time.Now()
	var mu sync.Mutex
	for range 5 {
		go func() {
			err := do(t.Context(), func() error {
				mu.Lock()
				at = append(at, time.Since(begin))
				mu.Unlock()
				time.Sleep(10 * time.Millisecond)
				return nil
			})
			if err != nil {
				t.Error(err)
			}
		}()
		synctest.Wait()
	}
	time.Sleep(time.Hour)
	synctest.Wait()
	return at
}

func millis(d []time.Duration) string {
	out := []int64{}
	for _, v := range d {
		out = append(out, v.Milliseconds())
	}
	return fmt.Sprint(out)
}

// checkQueue checks the behaviour every limiter shares. busy must return a limiter that
// makes its second caller wait.
func checkQueue(t *testing.T, busy func(t *testing.T) limiter) {
	// hold takes the only place for a second. The returned function outlives that task, as
	// a synctest bubble requires.
	hold := func(t *testing.T, l limiter) func() {
		go l.Do(t.Context(), func() error { time.Sleep(time.Second); return nil })
		synctest.Wait()
		return func() { time.Sleep(time.Second) }
	}
	never := func(t *testing.T) func() error {
		return func() error { t.Error("a turned-away task ran"); return nil }
	}
	t.Run("given a task that fails, when it runs, then its error is returned", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			if err := busy(t).Do(t.Context(), func() error { return errBoom }); err != errBoom {
				t.Errorf("Do = %v", err)
			}
		})
	})
	t.Run("given a waiting caller, when its context is cancelled, then it leaves at once", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			l := busy(t)
			defer hold(t, l)()
			ctx, cancel := context.WithCancelCause(t.Context())
			result := make(chan error, 1)
			go func() { result <- l.Do(ctx, never(t)) }()
			synctest.Wait()
			if l.Pending() != 1 {
				t.Errorf("Pending = %d, want 1", l.Pending())
			}
			cancel(errBoom)
			synctest.Wait()
			if l.Pending() != 0 || len(result) != 1 {
				t.Fatalf("Pending = %d, returned = %d, want 0, 1", l.Pending(), len(result))
			}
			if err := <-result; err != errBoom {
				t.Errorf("Do = %v, want the cause", err)
			}
		})
	})
	t.Run("given a cancelled context, when called, then the task never runs", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			if err := busy(t).Do(ctx, never(t)); !errors.Is(err, context.Canceled) {
				t.Errorf("Do = %v", err)
			}
		})
	})
	t.Run("given waiting callers, when cleared, then each gets the reason", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			for reason, want := range map[error]error{errBoom: errBoom, nil: context.Canceled} {
				l := busy(t)
				defer hold(t, l)()
				results := make(chan error, 2)
				for range 2 {
					go func() { results <- l.Do(t.Context(), never(t)) }()
				}
				synctest.Wait()
				if got := l.Clear(reason); got != 2 || l.Pending() != 0 {
					t.Fatalf("Clear = %d, Pending = %d, want 2, 0", got, l.Pending())
				}
				for range 2 {
					if err := <-results; err != want {
						t.Errorf("Do = %v, want %v", err, want)
					}
				}
				time.Sleep(time.Hour)
				if got := l.Clear(reason); got != 0 {
					t.Errorf("Clear of an empty queue = %d", got)
				}
			}
		})
	})
}

func TestConcurrency(t *testing.T) {
	one := func(t *testing.T) limiter {
		l, err := limit.NewConcurrency(1)
		if err != nil {
			t.Fatal(err)
		}
		return l
	}
	checkQueue(t, one)
	t.Run("given a limit of two, when five tasks arrive, then two run at a time in order", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			l, err := limit.NewConcurrency(2)
			if err != nil {
				t.Fatal(err)
			}
			if got, want := millis(starts(t, l.Do)), "[0 0 10 10 20]"; got != want {
				t.Errorf("starts = %s, want %s", got, want)
			}
			if l.Active() != 0 {
				t.Errorf("Active = %d", l.Active())
			}
		})
	})
	t.Run("given a task that panics, when it unwinds, then its place is free", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			l := one(t)
			func() {
				defer func() {
					if recover() == nil {
						t.Error("the panic did not reach the caller")
					}
				}()
				l.Do(t.Context(), func() error { panic("boom") })
			}()
			ran := false
			l.Do(t.Context(), func() error { ran = true; return nil })
			if !ran {
				t.Error("the next task did not run")
			}
		})
	})
	t.Run("given no places, when made, then it is out of range", func(t *testing.T) {
		if _, err := limit.NewConcurrency(0); !errors.Is(err, errs.ErrOutOfRange) {
			t.Errorf("err = %v", err)
		}
	})
}

func TestRate(t *testing.T) {
	make1 := func(t *testing.T, n, queue int) *limit.Rate {
		l, err := limit.NewRate(limit.RateOptions{Limit: n, Window: time.Minute, MaxQueue: queue})
		if err != nil {
			t.Fatal(err)
		}
		return l
	}
	checkQueue(t, func(t *testing.T) limiter { return make1(t, 1, limit.Unbounded) })
	t.Run("given two starts per 25 ms, when five tasks arrive, then the window slides", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			l, err := limit.NewRate(limit.DefaultRateOptions(2, 25*time.Millisecond))
			if err != nil {
				t.Fatal(err)
			}
			if got, want := millis(starts(t, l.Do)), "[0 0 25 25 50]"; got != want {
				t.Errorf("starts = %s, want %s", got, want)
			}
		})
	})
	t.Run("given starts in the window, when asked, then Remaining counts what is left", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			l := make1(t, 3, 0)
			l.Do(t.Context(), func() error { return nil })
			if got := l.Remaining(); got != 2 {
				t.Errorf("Remaining = %d, want 2", got)
			}
			time.Sleep(time.Minute)
			if got := l.Remaining(); got != 3 {
				t.Errorf("Remaining after the window = %d, want 3", got)
			}
		})
	})
	t.Run("given a full queue, when called, then it says so", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			l := make1(t, 1, 0)
			l.Do(t.Context(), func() error { return nil })
			if err := l.Do(t.Context(), func() error { return nil }); !errors.Is(err, errs.ErrQueueFull) {
				t.Errorf("Do = %v", err)
			}
		})
	})
	t.Run("given bad settings, when made, then each is refused", func(t *testing.T) {
		for _, o := range []limit.RateOptions{{0, time.Second, 0}, {1, 0, 0}, {1, time.Second, -1}} {
			if _, err := limit.NewRate(o); !errors.Is(err, errs.ErrOutOfRange) {
				t.Errorf("NewRate(%+v) = %v", o, err)
			}
		}
	})
}

// bucketOf adapts a Bucket to the shape of the other limiters, at one token a call.
type bucketOf struct{ *limit.Bucket }

func (b bucketOf) Do(ctx context.Context, fn func() error) error { return b.Bucket.Do(ctx, 1, fn) }

func TestBucket(t *testing.T) {
	bucket := func(t *testing.T, o limit.BucketOptions) *limit.Bucket {
		b, err := limit.NewBucket(o)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	checkQueue(t, func(t *testing.T) limiter {
		return bucketOf{bucket(t, limit.DefaultBucketOptions(1, 1, time.Minute))}
	})
	t.Run("given a burst of two and one token per 10 ms, when five tasks arrive, then they follow the refill", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			b := bucket(t, limit.DefaultBucketOptions(2, 1, 10*time.Millisecond))
			if got, want := millis(starts(t, bucketOf{b}.Do)), "[0 0 10 20 30]"; got != want {
				t.Errorf("starts = %s, want %s", got, want)
			}
		})
	})
	t.Run("given tokens, when acquired at once, then they are taken only if there are enough", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			b := bucket(t, limit.DefaultBucketOptions(4, 2, time.Second))
			for _, want := range []bool{true, false} {
				if got, err := b.TryAcquire(3); got != want || err != nil {
					t.Errorf("TryAcquire = %v, %v, want %v", got, err, want)
				}
			}
			if got := b.Available(); got != 1 {
				t.Errorf("Available = %v, want 1", got)
			}
			time.Sleep(500 * time.Millisecond)
			if got := b.Available(); got != 2 {
				t.Errorf("Available = %v, want 2", got)
			}
			time.Sleep(time.Hour)
			if got := b.Available(); got != 4 {
				t.Errorf("Available = %v, want the capacity", got)
			}
		})
	})
	t.Run("given a costly caller at the head, when it leaves, then a cheap one behind starts", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			options := limit.DefaultBucketOptions(10, 1, time.Second)
			options.InitialTokens = 2
			b := bucket(t, options)
			ctx, cancel := context.WithCancel(t.Context())
			go b.Do(ctx, 10, func() error { return nil })
			synctest.Wait()
			ran := false
			go b.Do(t.Context(), 2, func() error { ran = true; return nil })
			synctest.Wait()
			if got, _ := b.TryAcquire(1); got {
				t.Error("TryAcquire jumped the queue")
			}
			cancel()
			synctest.Wait()
			if !ran {
				t.Error("the cheap caller still waits")
			}
		})
	})
	t.Run("given a full queue, when called, then it says so", func(t *testing.T) {
		options := limit.DefaultBucketOptions(1, 1, time.Second)
		options.MaxQueue, options.InitialTokens = 0, 0
		if err := bucket(t, options).Do(t.Context(), 1, func() error { return nil }); !errors.Is(err, errs.ErrQueueFull) {
			t.Errorf("Do = %v", err)
		}
	})
	t.Run("given a cost that cannot be met, when asked, then it is refused", func(t *testing.T) {
		b := bucket(t, limit.DefaultBucketOptions(2, 1, time.Second))
		for cost, want := range map[float64]error{0: errs.ErrOutOfRange, 3: errs.ErrOutOfRange, math.NaN(): errs.ErrInvalidNumber, math.Inf(1): errs.ErrInvalidNumber} {
			if _, err := b.TryAcquire(cost); !errors.Is(err, want) {
				t.Errorf("TryAcquire(%v) = %v, want %v", cost, err, want)
			}
			if err := b.Do(t.Context(), cost, func() error { return nil }); !errors.Is(err, want) {
				t.Errorf("Do(%v) = %v, want %v", cost, err, want)
			}
		}
	})
	t.Run("given bad settings, when made, then each is refused", func(t *testing.T) {
		for _, tc := range []struct {
			change func(*limit.BucketOptions)
			want   error
		}{
			{func(o *limit.BucketOptions) { o.Capacity = 0 }, errs.ErrOutOfRange},
			{func(o *limit.BucketOptions) { o.Capacity = math.Inf(1) }, errs.ErrInvalidNumber},
			{func(o *limit.BucketOptions) { o.RefillTokens = 0 }, errs.ErrOutOfRange},
			{func(o *limit.BucketOptions) { o.RefillTokens = math.NaN() }, errs.ErrInvalidNumber},
			{func(o *limit.BucketOptions) { o.RefillInterval = 0 }, errs.ErrOutOfRange},
			{func(o *limit.BucketOptions) { o.InitialTokens = -1 }, errs.ErrOutOfRange},
			{func(o *limit.BucketOptions) { o.InitialTokens = 3 }, errs.ErrOutOfRange},
			{func(o *limit.BucketOptions) { o.MaxQueue = -1 }, errs.ErrOutOfRange},
		} {
			options := limit.DefaultBucketOptions(2, 1, time.Second)
			tc.change(&options)
			if _, err := limit.NewBucket(options); !errors.Is(err, tc.want) {
				t.Errorf("NewBucket(%+v) = %v, want %v", options, err, tc.want)
			}
		}
	})
}

type task struct {
	Us, Run, AbortAt, Cost int
	Fail, Tried            bool
}

type spec struct {
	Limit, Window, Capacity, Refill, Interval, Initial, Queue, ClearAt int
	Tasks                                                              []task
}

// play drives a limiter with the recorded tasks.
func play(tr *tracetest.Trace, s spec, do func(task, context.Context, func() error) error, state func() string, clear func(error) int) {
	for i, t := range s.Tasks {
		abortAt := 0
		if t.AbortAt != 0 {
			abortAt = t.AbortAt + i
		}
		ctx := tr.Context(abortAt)
		tr.At(t.Us, func() {
			// A task that takes no time still ends after its arrival is noted, as in the
			// original.
			arrived := make(chan struct{})
			go func() {
				err := do(t, ctx, func() error {
					tr.Log("start %d", i)
					if t.Run == 0 {
						<-arrived
					}
					time.Sleep(time.Duration(t.Run) * time.Microsecond)
					if t.Fail {
						return tracetest.ErrFailed
					}
					return nil
				})
				if err != nil {
					tr.Log("error %d %s", i, tracetest.Code(err))
					return
				}
				tr.Log("done %d", i)
			}()
			synctest.Wait()
			tr.Log("arrive %d %s", i, state())
			close(arrived)
		})
	}
	if s.ClearAt != 0 {
		tr.At(s.ClearAt, func() { tr.Log("clear %d", clear(nil)) })
	}
}

// queueFull names a full queue, which the original reports as out of range.
func queueFull(want int) *tracetest.Recode {
	return &tracetest.Recode{From: "ERR_QUEUE_FULL", To: "ERR_OUT_OF_RANGE", Want: want}
}

func queueBound(recorded int) int {
	if recorded < 0 {
		return limit.Unbounded
	}
	return recorded
}

func TestConcurrencyParity(t *testing.T) {
	tracetest.Run(t, recording, "concurrency", 300, func(tr *tracetest.Trace, s spec) {
		l, _ := limit.NewConcurrency(s.Limit)
		play(tr, s, func(_ task, ctx context.Context, fn func() error) error { return l.Do(ctx, fn) },
			func() string { return fmt.Sprintf("%d %d", l.Active(), l.Pending()) }, l.Clear)
	})
}

func TestRateParity(t *testing.T) {
	tracetest.Run(t, recording, "rate", 300, func(tr *tracetest.Trace, s spec) {
		l, _ := limit.NewRate(limit.RateOptions{Limit: s.Limit, Window: time.Duration(s.Window) * time.Millisecond, MaxQueue: queueBound(s.Queue)})
		play(tr, s, func(_ task, ctx context.Context, fn func() error) error { return l.Do(ctx, fn) },
			func() string { return fmt.Sprintf("%d %d", l.Pending(), l.Remaining()) }, l.Clear)
	}, queueFull(106))
}

func TestBucketParity(t *testing.T) {
	tracetest.Run(t, recording, "bucket", 300, func(tr *tracetest.Trace, s spec) {
		b, _ := limit.NewBucket(limit.BucketOptions{
			Capacity: float64(s.Capacity), RefillTokens: float64(s.Refill), InitialTokens: float64(s.Initial),
			RefillInterval: time.Duration(s.Interval) * time.Millisecond, MaxQueue: queueBound(s.Queue),
		})
		play(tr, s, func(t task, ctx context.Context, fn func() error) error {
			if t.Tried {
				if ok, _ := b.TryAcquire(float64(t.Cost)); ok {
					return fn()
				}
			}
			return b.Do(ctx, float64(t.Cost), fn)
		}, func() string { return fmt.Sprintf("%d %.6f", b.Pending(), b.Available()) }, b.Clear)
	}, queueFull(119))
}

func TestInvalidParity(t *testing.T) {
	tracetest.Invalid(t, recording, 184, func(kind string, a, b json.RawMessage) (error, bool) {
		x, y := tracetest.Number(a), tracetest.Number(b)
		n, whole := tracetest.Int(a)
		window, finite := tracetest.Millis(b)
		interval, finiteInterval := tracetest.Millis(a)
		bucket := limit.DefaultBucketOptions(1, 1, time.Millisecond)
		var err error
		switch kind {
		case "concurrency":
			if !whole || math.IsInf(x, 0) {
				return nil, false
			}
			_, err = limit.NewConcurrency(n)
			return err, true
		case "rate":
			if !whole || math.IsInf(x, 0) || !finite || window == math.MaxInt64 {
				return nil, false
			}
			_, err = limit.NewRate(limit.DefaultRateOptions(n, window))
			return err, true
		case "rateQueue":
			if !whole || math.IsInf(x, 0) {
				return nil, false
			}
			_, err = limit.NewRate(limit.RateOptions{Limit: 1, Window: time.Millisecond, MaxQueue: n})
			return err, true
		case "bucket":
			bucket = limit.DefaultBucketOptions(x, y, time.Millisecond)
		case "bucketInterval":
			if !finiteInterval || interval == math.MaxInt64 {
				return nil, false
			}
			bucket.RefillInterval = interval
		case "bucketInitial":
			bucket = limit.DefaultBucketOptions(x, 1, time.Millisecond)
			bucket.InitialTokens = y
		case "bucketQueue":
			if !whole || math.IsInf(x, 0) {
				return nil, false
			}
			bucket.MaxQueue = n
		case "cost":
			l, err := limit.NewBucket(limit.DefaultBucketOptions(x, 1, time.Millisecond))
			if err == nil {
				_, err = l.TryAcquire(y)
			}
			return err, true
		}
		_, err = limit.NewBucket(bucket)
		return err, true
	})
}
