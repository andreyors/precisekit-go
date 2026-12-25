package poll_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"testing"
	"testing/synctest"
	"time"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/tracetest"
	"github.com/andreyors/precisekit-go/poll"
)

const recording = "testdata/parity/async.jsonl"

var errBoom = errors.New("boom")

// after returns an operation that is done on attempt n.
func after(n int) func(context.Context, int) (int, bool, error) {
	return func(_ context.Context, attempt int) (int, bool, error) { return attempt, attempt == n, nil }
}

func TestUntil(t *testing.T) {
	run := func(name string, options poll.Options, fn func(context.Context, int) (int, bool, error), value int, want error, took time.Duration) {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				start := time.Now()
				got, err := poll.Until(t.Context(), options, fn)
				if got != value || !errors.Is(err, want) || time.Since(start) != took {
					t.Errorf("Until = %d, %v after %v, want %d, %v after %v", got, err, time.Since(start), value, want, took)
				}
				time.Sleep(time.Hour) // abandoned attempts end inside the bubble
			})
		})
	}
	with := func(change func(*poll.Options)) poll.Options {
		o := poll.Defaults()
		change(&o)
		return o
	}
	ms := time.Millisecond
	run("given the third attempt succeeds, when polled, then its value arrives after two pauses",
		poll.Defaults(), after(2), 2, nil, 200*ms)
	run("given a growing interval, when polled, then each pause follows the attempt",
		with(func(o *poll.Options) {
			o.NextInterval = func(attempt int) time.Duration { return time.Duration(attempt+1) * ms }
		}), after(3), 3, nil, 6*ms)
	run("given no interval, when polled, then attempts follow at once",
		with(func(o *poll.Options) { o.Interval = 0 }), after(5), 5, nil, 0)
	run("given two attempts, when neither succeeds, then they run out",
		with(func(o *poll.Options) { o.MaxAttempts = 2 }), after(5), 0, errs.ErrAttemptsExhausted, 100*ms)
	run("given a pause that would pass the timeout, when polled, then it times out at the deadline",
		with(func(o *poll.Options) { o.Timeout = 150 * ms }), after(5), 0, errs.ErrTimeout, 150*ms)
	run("given an attempt that outlives the timeout, when polled, then it is left behind",
		with(func(o *poll.Options) { o.Timeout = 30 * ms }),
		func(ctx context.Context, _ int) (int, bool, error) { <-ctx.Done(); return 1, true, nil }, 0, errs.ErrTimeout, 30*ms)
	run("given an attempt that uses up the timeout without finishing, when it returns, then there is no other",
		with(func(o *poll.Options) { o.Timeout, o.Interval = 30*ms, 0 }),
		func(context.Context, int) (int, bool, error) { time.Sleep(30 * ms); return 0, false, nil }, 0, errs.ErrTimeout, 30*ms)
	run("given a failing operation, when polled, then its error is returned",
		poll.Defaults(), func(context.Context, int) (int, bool, error) { return 1, true, errBoom }, 0, errBoom, 0)
	run("given a negative next interval, when polled, then it is out of range",
		with(func(o *poll.Options) { o.NextInterval = func(int) time.Duration { return -1 } }), after(1), 0, errs.ErrOutOfRange, 0)
	for name, change := range map[string]func(*poll.Options){
		"no timeout":        func(o *poll.Options) { o.Timeout = 0 },
		"no attempts":       func(o *poll.Options) { o.MaxAttempts = 0 },
		"negative interval": func(o *poll.Options) { o.Interval = -1 },
	} {
		run("given "+name+", when polled, then it is out of range", with(change), after(0), 0, errs.ErrOutOfRange, 0)
	}
	for name, timeout := range map[string]time.Duration{"without a timeout": poll.Forever, "with a timeout": time.Hour} {
		for during, fn := range map[string]func(context.Context, int) (int, bool, error){
			"a pause": after(9),
			"an attempt": func(ctx context.Context, _ int) (int, bool, error) {
				<-ctx.Done()
				return 0, false, context.Cause(ctx)
			},
		} {
			t.Run("given a poll "+name+", when cancelled during "+during+", then the cause is returned", func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					ctx, cancel := context.WithCancelCause(t.Context())
					time.AfterFunc(10*ms, func() { cancel(errBoom) })
					o := poll.Defaults()
					o.Timeout = timeout
					start := time.Now()
					if _, err := poll.Until(ctx, o, fn); err != errBoom || time.Since(start) != 10*ms {
						t.Errorf("Until = %v after %v", err, time.Since(start))
					}
					if _, err := poll.Until(ctx, o, after(0)); err != errBoom {
						t.Errorf("Until on a cancelled context = %v", err)
					}
				})
			})
		}
	}
}

type attempt struct {
	Us         int
	Done, Fail bool
}

type spec struct {
	Interval, Timeout, Max, AbortAt int
	Grow                            bool
	Attempts                        []attempt
}

func TestUntilParity(t *testing.T) {
	tracetest.Run(t, recording, "poll", 400, func(tr *tracetest.Trace, s spec) {
		o := poll.Defaults()
		o.Interval = time.Duration(s.Interval) * time.Millisecond
		if s.Grow {
			o.NextInterval = func(n int) time.Duration { return o.Interval * time.Duration(n+1) }
		}
		if s.Timeout != 0 {
			o.Timeout = time.Duration(s.Timeout) * time.Millisecond
		}
		if s.Max != 0 {
			o.MaxAttempts = s.Max
		}
		ctx := tr.Context(s.AbortAt)
		go func() {
			v, err := poll.Until(ctx, o, func(_ context.Context, n int) (string, bool, error) {
				a := s.Attempts[n%len(s.Attempts)]
				tr.Log("attempt %d", n)
				time.Sleep(time.Duration(a.Us) * time.Microsecond)
				if a.Fail || n > 20 {
					return "", false, tracetest.ErrFailed
				}
				if a.Done {
					return fmt.Sprintf("value %d", n), true, nil
				}
				return "", false, nil
			})
			if err != nil {
				tr.Log("error %s", tracetest.Code(err))
				return
			}
			tr.Log("ok %s", v)
		}()
	}, &tracetest.Recode{From: "ERR_ATTEMPTS_EXHAUSTED", To: "ERR_OUT_OF_RANGE", Want: 66})
}

func TestInvalidParity(t *testing.T) {
	exhausted := 0 // the original reports used-up attempts as out of range
	tracetest.Invalid(t, recording, 25, func(kind string, a, b json.RawMessage) (error, bool) {
		o := poll.Defaults()
		d, ok := tracetest.Millis(a)
		if !ok {
			return nil, false
		}
		done := true
		switch kind {
		case "poll":
			n, whole := tracetest.Int(b)
			if !whole || n == math.MaxInt || d == poll.Forever { // the original rejects an explicit Infinity
				return nil, false
			}
			o.Timeout, o.MaxAttempts = d, n
		case "interval":
			if d == poll.Forever {
				return nil, false
			}
			o.Interval, o.MaxAttempts, done = d, 2, false
		}
		var err error
		synctest.Test(t, func(t *testing.T) {
			_, err = poll.Until(t.Context(), o, func(context.Context, int) (int, bool, error) { return 0, done, nil })
		})
		if errors.Is(err, errs.ErrAttemptsExhausted) {
			exhausted, err = exhausted+1, fmt.Errorf("%w: %v", errs.ErrOutOfRange, err)
		}
		return err, true
	})
	if exhausted != 4 {
		t.Errorf("converted %d calls from ErrAttemptsExhausted, want 4", exhausted)
	}
}

// The original reads a clock in whole milliseconds, so time within one does not count.
func TestDeadlineWithinAMillisecond(t *testing.T) {
	const ms = time.Millisecond
	options := poll.Defaults()
	options.Timeout, options.Interval = 2*ms, 0
	// slow takes a microsecond, then 1.5 ms: both within the 2 ms.
	slow := func(_ context.Context, n int) (int, bool, error) {
		if n == 0 {
			time.Sleep(time.Microsecond)
			return 0, false, nil
		}
		time.Sleep(1500 * time.Microsecond)
		return n, true, nil
	}
	t.Run("given an attempt that fits, when polled, then it is not cut short", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			if v, err := poll.Until(t.Context(), options, slow); v != 1 || err != nil {
				t.Errorf("Until = %d, %v", v, err)
			}
			time.Sleep(time.Second) // let an abandoned attempt end
		})
	})
	t.Run("given a pause past the deadline, when polled, then the whole time is waited out", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			o := options
			o.Interval = 5 * ms
			start := time.Now()
			_, err := poll.Until(t.Context(), o, slow)
			if took := time.Since(start); !errors.Is(err, errs.ErrTimeout) || took != 2001*time.Microsecond {
				t.Errorf("Until = %v after %v", err, took)
			}
			time.Sleep(time.Second)
		})
	})
}
