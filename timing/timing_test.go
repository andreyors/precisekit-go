package timing_test

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/paritytest"
	"github.com/andreyors/precisekit-go/internal/tracetest"
	"github.com/andreyors/precisekit-go/timing"
)

const recording = "testdata/parity/async.jsonl"

const ms = time.Millisecond

var errBoom = errors.New("boom")

func TestWait(t *testing.T) {
	t.Run("given a delay, when waiting, then it returns after exactly that delay", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			start := time.Now()
			if err := timing.Wait(t.Context(), 40*ms); err != nil || time.Since(start) != 40*ms {
				t.Errorf("Wait = %v after %v, want nil after 40ms", err, time.Since(start))
			}
		})
	})
	t.Run("given a delay of 30 days, when waiting, then it returns after 30 days", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			const month = 30 * 24 * time.Hour
			start := time.Now()
			if err := timing.Wait(t.Context(), month); err != nil || time.Since(start) != month {
				t.Errorf("Wait = %v after %v, want nil after %v", err, time.Since(start), month)
			}
		})
	})
	t.Run("given a context cancelled with a cause, when waiting, then the cause is returned at once", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			ctx, cancel := context.WithCancelCause(t.Context())
			cancel(errBoom)
			start := time.Now()
			if err := timing.Wait(ctx, time.Hour); !errors.Is(err, errBoom) || time.Since(start) != 0 {
				t.Errorf("Wait = %v after %v, want boom at once", err, time.Since(start))
			}
		})
	})
	t.Run("given a negative delay, when waiting, then it is out of range", func(t *testing.T) {
		if err := timing.Wait(t.Context(), -1); !errors.Is(err, errs.ErrOutOfRange) {
			t.Errorf("Wait = %v", err)
		}
	})
}

func TestTimeout(t *testing.T) {
	slow := func(ctx context.Context) (int, error) {
		<-ctx.Done()
		return 0, context.Cause(ctx)
	}
	t.Run("given quick work, when it finishes in time, then its result and error are returned", func(t *testing.T) {
		got, err := timing.Timeout(t.Context(), time.Hour, func(context.Context) (int, error) { return 7, errBoom })
		if got != 7 || !errors.Is(err, errBoom) {
			t.Errorf("Timeout = %d, %v, want 7, boom", got, err)
		}
	})
	t.Run("given slow work, when the time is up, then it is a timeout and the work is cancelled", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			var cancelled bool
			_, err := timing.Timeout(t.Context(), 30*ms, func(ctx context.Context) (int, error) {
				<-ctx.Done()
				cancelled = true
				return 0, nil
			})
			synctest.Wait()
			if !errors.Is(err, errs.ErrTimeout) || !cancelled {
				t.Errorf("err = %v, work cancelled = %v", err, cancelled)
			}
		})
	})
	t.Run("given slow work, when the context is cancelled first, then the cause is returned", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			ctx, cancel := context.WithCancelCause(t.Context())
			time.AfterFunc(5*ms, func() { cancel(errBoom) })
			if _, err := timing.Timeout(ctx, time.Hour, slow); !errors.Is(err, errBoom) {
				t.Errorf("err = %v, want boom", err)
			}
		})
	})
	t.Run("given a context already cancelled, when called, then the work never starts", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		_, err := timing.Timeout(ctx, time.Hour, func(context.Context) (int, error) {
			t.Error("work started")
			return 0, nil
		})
		if !errors.Is(err, context.Canceled) {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("given a negative time, when called, then it is out of range", func(t *testing.T) {
		if _, err := timing.Timeout(t.Context(), -1, slow); !errors.Is(err, errs.ErrOutOfRange) {
			t.Errorf("err = %v", err)
		}
	})
}

func TestDebouncer(t *testing.T) {
	// calls runs three calls 10 ms apart and returns the arguments the function received.
	calls := func(t *testing.T, options timing.DebounceOptions) (ran []int) {
		synctest.Test(t, func(t *testing.T) {
			d, err := timing.NewDebouncer(func(n int) int { ran = append(ran, n); return n }, 20*ms, options)
			if err != nil {
				t.Fatal(err)
			}
			for n := range 3 {
				d.Call(n)
				time.Sleep(10 * ms)
			}
			time.Sleep(time.Second)
		})
		return ran
	}
	for name, tc := range map[string]struct {
		options timing.DebounceOptions
		want    []int
	}{
		"given the default, when calls arrive in a burst, then only the last one runs": {timing.DefaultDebounceOptions(), []int{2}},
		"given leading only, when calls arrive in a burst, then only the first runs":   {timing.DebounceOptions{Leading: true}, []int{0}},
		"given both edges, when calls arrive in a burst, then first and last run":      {timing.DebounceOptions{Leading: true, Trailing: true}, []int{0, 2}},
	} {
		t.Run(name, func(t *testing.T) {
			if got := calls(t, tc.options); !equal(got, tc.want) {
				t.Errorf("ran %v, want %v", got, tc.want)
			}
		})
	}
	t.Run("given a pending call, when flushed or cancelled, then it runs now or never", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			var ran []int
			d, _ := timing.NewDebouncer(func(n int) int { ran = append(ran, n); return n * 10 }, time.Hour, timing.DefaultDebounceOptions())
			if _, ok := d.Call(1); ok {
				t.Error("Call reported a result before any run")
			}
			if got, ok := d.Flush(); got != 10 || !ok {
				t.Errorf("Flush = %d, %v, want 10, true", got, ok)
			}
			d.Call(2)
			d.Cancel()
			d.Flush()
			time.Sleep(2 * time.Hour)
			if !equal(ran, []int{1}) {
				t.Errorf("ran %v, want [1]", ran)
			}
		})
	})
	t.Run("given a function that calls its debouncer, when it runs, then it does not deadlock", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			var ran []int
			var d *timing.Debouncer[int, int]
			d, _ = timing.NewDebouncer(func(n int) int {
				ran = append(ran, n)
				if n < 3 {
					d.Call(n + 1)
				}
				return n
			}, ms, timing.DefaultDebounceOptions())
			d.Call(1)
			time.Sleep(time.Second)
			synctest.Wait()
			if !equal(ran, []int{1, 2, 3}) {
				t.Errorf("ran %v, want [1 2 3]", ran)
			}
		})
	})
	t.Run("given a function that panics, when it runs on the leading edge, then the debouncer still works", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			var ran int
			d, _ := timing.NewDebouncer(func(n int) int {
				ran++
				if n == 0 {
					panic("boom")
				}
				return n
			}, ms, timing.DebounceOptions{Leading: true})
			func() {
				defer func() {
					if recover() == nil {
						t.Error("the panic did not reach the caller")
					}
				}()
				d.Call(0)
			}()
			time.Sleep(time.Second)
			if got, ok := d.Call(5); got != 5 || !ok || ran != 2 {
				t.Errorf("Call = %d, %v after %d runs, want 5, true after 2", got, ok, ran)
			}
		})
	})
	t.Run("given neither edge, when made, then it is a bad value", func(t *testing.T) {
		if _, err := timing.NewDebouncer(func(int) int { return 0 }, ms, timing.DebounceOptions{}); !errors.Is(err, errs.ErrInvalidArgValue) {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("given a negative wait, when made, then it is out of range", func(t *testing.T) {
		if _, err := timing.NewDebouncer(func(int) int { return 0 }, -1, timing.DebounceOptions{}); !errors.Is(err, errs.ErrOutOfRange) {
			t.Errorf("err = %v", err)
		}
	})
}

func TestThrottler(t *testing.T) {
	calls := func(t *testing.T, options timing.ThrottleOptions) (ran []int) {
		synctest.Test(t, func(t *testing.T) {
			th, err := timing.NewThrottler(func(n int) int { ran = append(ran, n); return n }, 25*ms, options)
			if err != nil {
				t.Fatal(err)
			}
			for n := range 3 {
				th.Call(n)
				time.Sleep(10 * ms)
			}
			time.Sleep(time.Second)
		})
		return ran
	}
	for name, tc := range map[string]struct {
		options timing.ThrottleOptions
		want    []int
	}{
		"given the default, when calls arrive faster, then the first and the latest run": {timing.DefaultThrottleOptions(), []int{0, 2}},
		"given leading only, when calls arrive faster, then only the first runs":         {timing.ThrottleOptions{Leading: true}, []int{0}},
		"given trailing only, when calls arrive faster, then only the latest runs":       {timing.ThrottleOptions{Trailing: true}, []int{2}},
	} {
		t.Run(name, func(t *testing.T) {
			if got := calls(t, tc.options); !equal(got, tc.want) {
				t.Errorf("ran %v, want %v", got, tc.want)
			}
		})
	}
	t.Run("given a pending call, when cancelled, then it never runs and the next call starts afresh", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			var ran []int
			th, _ := timing.NewThrottler(func(n int) int { ran = append(ran, n); return n }, time.Hour, timing.DefaultThrottleOptions())
			th.Call(1)
			th.Call(2)
			th.Cancel()
			th.Call(3)
			time.Sleep(2 * time.Hour)
			if !equal(ran, []int{1, 3}) {
				t.Errorf("ran %v, want [1 3]", ran)
			}
		})
	})
	t.Run("given neither edge, when made, then it is a bad value", func(t *testing.T) {
		if _, err := timing.NewThrottler(func(int) int { return 0 }, ms, timing.ThrottleOptions{}); !errors.Is(err, errs.ErrInvalidArgValue) {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("given a negative wait, when made, then it is out of range", func(t *testing.T) {
		if _, err := timing.NewThrottler(func(int) int { return 0 }, -1, timing.ThrottleOptions{}); !errors.Is(err, errs.ErrOutOfRange) {
			t.Errorf("err = %v", err)
		}
	})
}

func equal(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// runLongTimerRule is tracetest.Run without the rule "long-timer": Node.js fires a timer of
// more than 2^31-1 ms after 1 ms, and the port waits the time asked for. Exactly one
// recorded call of each fn that uses the rule asks for such a timer.
func runLongTimerRule[S any](t *testing.T, fn string, want int, asked func(S) time.Duration, script func(*tracetest.Trace, S)) {
	t.Helper()
	excluded := 0
	paritytest.Run(t, recording, fn, want, func(args []json.RawMessage) (any, error, bool) {
		var spec S
		if err := json.Unmarshal(args[0], &spec); err != nil {
			return nil, err, true
		}
		if asked(spec) > math.MaxInt32*ms {
			excluded++
			return nil, nil, false
		}
		events := tracetest.Play(t, func(tr *tracetest.Trace) { script(tr, spec) })
		if events == nil {
			events = []string{}
		}
		return events, nil, true
	})
	if excluded != 1 {
		t.Fatalf("%s: rule long-timer excluded %d recorded calls, want 1", fn, excluded)
	}
}

func TestWaitParity(t *testing.T) {
	type spec struct {
		Us      int64
		AbortAt int
	}
	asked := func(s spec) time.Duration { return time.Duration(s.Us) * time.Microsecond }
	runLongTimerRule(t, "wait", 59, asked, func(tr *tracetest.Trace, s spec) {
		ctx := tr.Context(s.AbortAt)
		go func() {
			if err := timing.Wait(ctx, time.Duration(s.Us)*time.Microsecond); err != nil {
				tr.Log("error %s", tracetest.Code(err))
				return
			}
			tr.Log("done")
		}()
	})
}

func TestTimeoutParity(t *testing.T) {
	type spec struct {
		Ms, Us  int64
		AbortAt int
		OK      bool
	}
	asked := func(s spec) time.Duration { return time.Duration(s.Ms) * ms }
	runLongTimerRule(t, "timeout", 199, asked, func(tr *tracetest.Trace, s spec) {
		ctx := tr.Context(s.AbortAt)
		go func() {
			got, err := timing.Timeout(ctx, time.Duration(s.Ms)*ms, func(context.Context) (string, error) {
				time.Sleep(time.Duration(s.Us) * time.Microsecond)
				if !s.OK {
					return "", tracetest.ErrFailed
				}
				return "value", nil
			})
			if err != nil {
				tr.Log("error %s", tracetest.Code(err))
				return
			}
			tr.Log("ok %s", got)
		}()
	})
}

type burst struct {
	Wait              int
	Leading, Trailing bool
	Ops               []struct {
		Us  int
		Op  string
		Arg int
	}
}

type limited interface {
	Call(int) (int, bool)
	Cancel()
}

func playBurst(tr *tracetest.Trace, s burst, l limited) {
	text := func(v int, ok bool) any {
		if !ok {
			return "undefined"
		}
		return v
	}
	for _, o := range s.Ops {
		tr.At(o.Us, func() {
			d, debouncer := l.(*timing.Debouncer[int, int])
			switch {
			case o.Op == "cancel":
				l.Cancel()
			case o.Op == "flush" && debouncer:
				tr.Log("flush %d = %v", o.Arg, text(d.Flush()))
			default:
				tr.Log("call %d = %v", o.Arg, text(l.Call(o.Arg)))
			}
		})
	}
}

func run(tr *tracetest.Trace) func(int) int {
	return func(n int) int {
		tr.Log("run %d", n)
		return n
	}
}

// leftOut is the number of recorded scenarios of each function that ask for neither edge.
// The original never calls their function; the constructors here refuse the options.
var leftOut = map[string]int{"debounce": 57, "throttle": 64}

// bursts replays the recorded scenarios of fn that have an edge, and checks that build
// refuses the others.
func bursts(t *testing.T, fn string, want int, build func(*tracetest.Trace, burst) (limited, error)) {
	t.Helper()
	refused := 0
	paritytest.Run(t, recording, fn, want, func(args []json.RawMessage) (any, error, bool) {
		var s burst
		if err := json.Unmarshal(args[0], &s); err != nil {
			return nil, err, true
		}
		if !s.Leading && !s.Trailing {
			if _, err := build(&tracetest.Trace{}, s); !errors.Is(err, errs.ErrInvalidArgValue) {
				t.Errorf("%s without an edge: err = %v", fn, err)
			}
			refused++
			return nil, nil, false
		}
		events := tracetest.Play(t, func(tr *tracetest.Trace) {
			l, err := build(tr, s)
			if err != nil {
				tr.Note(err.Error())
				return
			}
			playBurst(tr, s, l)
		})
		return events, nil, true
	})
	if refused != leftOut[fn] {
		t.Errorf("%s: left out %d scenarios, want %d", fn, refused, leftOut[fn])
	}
}

func TestDebounceParity(t *testing.T) {
	bursts(t, "debounce", 343, func(tr *tracetest.Trace, s burst) (limited, error) {
		return timing.NewDebouncer(run(tr), time.Duration(s.Wait)*ms, timing.DebounceOptions{Leading: s.Leading, Trailing: s.Trailing})
	})
}

func TestThrottleParity(t *testing.T) {
	bursts(t, "throttle", 336, func(tr *tracetest.Trace, s burst) (limited, error) {
		return timing.NewThrottler(run(tr), time.Duration(s.Wait)*ms, timing.ThrottleOptions{Leading: s.Leading, Trailing: s.Trailing})
	})
}

func TestInvalidParity(t *testing.T) {
	tracetest.Invalid(t, recording, 20, func(kind string, a, _ json.RawMessage) (error, bool) {
		d, ok := tracetest.Millis(a)
		if !ok || d == math.MaxInt64 { // a Duration has no infinity
			return nil, false
		}
		var err error
		switch kind {
		case "debounce":
			_, err = timing.NewDebouncer(func(int) int { return 0 }, d, timing.DefaultDebounceOptions())
		case "throttle":
			_, err = timing.NewThrottler(func(int) int { return 0 }, d, timing.DefaultThrottleOptions())
		case "wait":
			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			if err = timing.Wait(ctx, d); errors.Is(err, context.Canceled) {
				err = nil
			}
		case "timeout":
			// On a real clock a busy machine can let a 1 ms timer beat the function.
			synctest.Test(t, func(t *testing.T) {
				_, err = timing.Timeout(t.Context(), d, func(context.Context) (int, error) { return 0, nil })
			})
		}
		return err, true
	})
}

// The original reads a clock in whole milliseconds, so time within one does not count.
func TestThrottleWithinAMillisecond(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var at []time.Duration
		start := time.Now()
		th, err := timing.NewThrottler(func(n int) int {
			at = append(at, time.Since(start))
			return n
		}, 2*time.Millisecond, timing.DefaultThrottleOptions())
		if err != nil {
			t.Fatal(err)
		}
		th.Call(1)
		time.Sleep(time.Microsecond)
		th.Call(2)
		time.Sleep(time.Second)
		synctest.Wait()
		if want := []time.Duration{0, 2001 * time.Microsecond}; !slices.Equal(at, want) {
			t.Errorf("ran at %v, want %v", at, want)
		}
	})
}
