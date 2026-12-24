package retry_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"testing"
	"testing/synctest"
	"time"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/paritytest"
	"github.com/andreyors/precisekit-go/internal/tracetest"
	"github.com/andreyors/precisekit-go/retry"
)

const recording = "testdata/parity/async.jsonl"

const ms = time.Millisecond

var errBoom = errors.New("boom")

// failing returns an operation that fails n times and then returns the number of the call.
func failing(n int, calls *int) func(context.Context) (int, error) {
	return func(context.Context) (int, error) {
		*calls++
		if *calls <= n {
			return 0, errBoom
		}
		return *calls, nil
	}
}

func TestDo(t *testing.T) {
	for name, tc := range map[string]struct {
		options    retry.Options
		failures   int
		calls      int
		want       int
		err        error
		spentPause time.Duration
	}{
		"given the defaults, when two calls fail, then the third succeeds after two pauses": {retry.Defaults(), 2, 3, 3, nil, 200 * ms},
		"given the defaults, when every call fails, then the last error is returned":        {retry.Defaults(), 9, 3, 0, errBoom, 200 * ms},
		"given the zero value, when the call fails, then there is no retry":                 {retry.Options{}, 9, 1, 0, errBoom, 0},
		"given no delay, when calls fail, then they are retried at once":                    {retry.Options{Retries: 3}, 3, 4, 4, nil, 0},
		"given ShouldRetry that stops, when it says no, then the error is returned":         {retry.Options{Retries: 5, ShouldRetry: func(count int, _ error) bool { return count < 1 }}, 9, 2, 0, errBoom, 0},
		"given a negative delay, when a retry is due, then it is out of range":              {retry.Options{Retries: 1, Delay: retry.Fixed(-1)}, 9, 1, 0, errs.ErrOutOfRange, 0},
		"given a delay that fails, when a retry is due, then its error is returned":         {retry.Options{Retries: 1, Delay: func(int, error) (time.Duration, error) { return 0, errs.ErrTimeout }}, 9, 1, 0, errs.ErrTimeout, 0},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				calls := 0
				start := time.Now()
				got, err := retry.Do(t.Context(), tc.options, failing(tc.failures, &calls))
				if got != tc.want || !errors.Is(err, tc.err) || calls != tc.calls || time.Since(start) != tc.spentPause {
					t.Errorf("Do = %d, %v after %d calls and %v, want %d, %v, %d, %v", got, err, calls, time.Since(start), tc.want, tc.err, tc.calls, tc.spentPause)
				}
			})
		})
	}
	t.Run("given an operation that reports cancellation, when it fails, then it is not retried", func(t *testing.T) {
		calls := 0
		_, err := retry.Do(t.Context(), retry.Options{Retries: 3}, func(context.Context) (int, error) {
			calls++
			return 0, context.Canceled
		})
		if !errors.Is(err, context.Canceled) || calls != 1 {
			t.Errorf("err = %v after %d calls", err, calls)
		}
	})
	t.Run("given a pause, when the context is cancelled during it, then the cause is returned", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			ctx, cancel := context.WithCancelCause(t.Context())
			cause := errors.New("stop")
			time.AfterFunc(5*ms, func() { cancel(cause) })
			calls := 0
			_, err := retry.Do(ctx, retry.Options{Retries: 3, Delay: retry.Fixed(time.Hour)}, failing(9, &calls))
			if !errors.Is(err, cause) || calls != 1 {
				t.Errorf("err = %v after %d calls", err, calls)
			}
		})
	})
	t.Run("given a cancelled context, when called, then the operation never runs", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		calls := 0
		if _, err := retry.Do(ctx, retry.Defaults(), failing(0, &calls)); !errors.Is(err, context.Canceled) || calls != 0 {
			t.Errorf("err = %v after %d calls", err, calls)
		}
	})
}

func TestBackoff(t *testing.T) {
	delays := func(t *testing.T, b retry.Backoff, counts ...int) (got []time.Duration) {
		delay, err := retry.NewBackoff(b)
		if err != nil {
			t.Fatal(err)
		}
		for _, count := range counts {
			d, err := delay(count, nil)
			if err != nil {
				t.Fatal(err)
			}
			got = append(got, d)
		}
		return got
	}
	t.Run("given the defaults, when retries go on, then the delay doubles up to the cap", func(t *testing.T) {
		got := delays(t, retry.DefaultBackoff(), 0, 1, 8, 9, 5000)
		want := []time.Duration{100 * ms, 200 * ms, 25600 * ms, 30 * time.Second, 30 * time.Second}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("delay %d = %v, want %v", i, got[i], want[i])
			}
		}
	})
	t.Run("given a zero Base, when the growth overflows, then the delay stays zero", func(t *testing.T) {
		b := retry.Backoff{Max: time.Second, Factor: 2}
		for _, jitter := range []retry.Jitter{retry.NoJitter, retry.FullJitter, retry.EqualJitter} {
			b.Jitter = jitter
			if got := delays(t, b, 0, 5000); got[0] != 0 || got[1] != 0 {
				t.Errorf("jitter %d: delays = %v, want zeros", jitter, got)
			}
		}
	})
	t.Run("given jitter, when a delay is drawn, then it is a whole number of milliseconds", func(t *testing.T) {
		b := retry.Backoff{Base: 101 * ms, Max: time.Second, Factor: 2, Random: func() float64 { return 0.5 }}
		b.Jitter = retry.FullJitter
		if got := delays(t, b, 0)[0]; got != 50*ms {
			t.Errorf("full = %v, want 50ms", got)
		}
		b.Jitter = retry.EqualJitter
		if got := delays(t, b, 0)[0]; got != 75*ms {
			t.Errorf("equal = %v, want 75ms", got)
		}
	})
	t.Run("given no Random, when a delay is drawn, then it stays within the cap", func(t *testing.T) {
		b := retry.DefaultBackoff()
		b.Jitter = retry.FullJitter
		if got := delays(t, b, 3)[0]; got < 0 || got >= 800*ms {
			t.Errorf("delay = %v", got)
		}
	})
	t.Run("given bad settings, when made, then each is refused", func(t *testing.T) {
		for _, tc := range []struct {
			b    retry.Backoff
			want error
		}{
			{retry.Backoff{Base: -1, Factor: 2}, errs.ErrOutOfRange},
			{retry.Backoff{Max: -1, Factor: 2}, errs.ErrOutOfRange},
			{retry.Backoff{Factor: 0.5}, errs.ErrOutOfRange},
			{retry.Backoff{Factor: math.NaN()}, errs.ErrInvalidNumber},
			{retry.Backoff{Factor: math.Inf(1)}, errs.ErrInvalidNumber},
			{retry.Backoff{Factor: 2, Jitter: -1}, errs.ErrInvalidArgValue},
			{retry.Backoff{Factor: 2, Jitter: 3}, errs.ErrInvalidArgValue},
		} {
			if _, err := retry.NewBackoff(tc.b); !errors.Is(err, tc.want) {
				t.Errorf("NewBackoff(%+v) = %v, want %v", tc.b, err, tc.want)
			}
		}
	})
	t.Run("given a bad count or sample, when a delay is asked for, then it is refused", func(t *testing.T) {
		delay, _ := retry.NewBackoff(retry.DefaultBackoff())
		if _, err := delay(-1, nil); !errors.Is(err, errs.ErrOutOfRange) {
			t.Errorf("count -1: %v", err)
		}
		for _, sample := range []float64{1, -0.1, math.NaN()} {
			delay, _ := retry.NewBackoff(retry.Backoff{Base: ms, Max: ms, Factor: 1, Jitter: retry.FullJitter, Random: func() float64 { return sample }})
			if _, err := delay(0, nil); !errors.Is(err, errs.ErrInvalidArgValue) {
				t.Errorf("sample %v: %v", sample, err)
			}
		}
	})
}

func TestFallback(t *testing.T) {
	ok := func() (int, error) { return 1, nil }
	bad := func() (int, error) { return 0, errBoom }
	two := func(error) (int, error) { return 2, nil }
	t.Run("given success, when called, then the fallback is not used", func(t *testing.T) {
		got, err := retry.Fallback(ok, func(error) (int, error) { t.Error("fallback ran"); return 0, nil }, retry.FallbackOptions{})
		if got != 1 || err != nil {
			t.Errorf("got %d, %v", got, err)
		}
	})
	t.Run("given a failure, when called, then the fallback gets the error and OnFallback is told first", func(t *testing.T) {
		var told error
		got, err := retry.Fallback(bad, func(err error) (int, error) {
			if told != err {
				t.Errorf("OnFallback saw %v before fallback saw %v", told, err)
			}
			return 2, nil
		}, retry.FallbackOptions{OnFallback: func(err error) { told = err }})
		if got != 2 || err != nil || told != errBoom {
			t.Errorf("got %d, %v, told %v", got, err, told)
		}
	})
	t.Run("given a cancellation, when called, then it is returned, not covered", func(t *testing.T) {
		_, err := retry.Fallback(func() (int, error) { return 0, context.Canceled }, two, retry.FallbackOptions{})
		if !errors.Is(err, context.Canceled) {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("given ShouldFallback that says no, when it fails, then the error is returned", func(t *testing.T) {
		got, err := retry.Fallback(func() (int, error) { return 9, errBoom }, two, retry.FallbackOptions{ShouldFallback: func(error) bool { return false }})
		if got != 0 || err != errBoom {
			t.Errorf("got %d, %v", got, err)
		}
	})
}

func TestDoParity(t *testing.T) {
	type spec struct {
		Retries, Delay, Factor, StopAt, AbortAt int
		Outcomes                                []struct {
			Us        int
			OK, Abort bool
		}
	}
	tracetest.Run(t, recording, "retry", 300, func(tr *tracetest.Trace, s spec) {
		ctx := tr.Context(s.AbortAt)
		options := retry.Options{Retries: s.Retries, Delay: retry.Fixed(time.Duration(s.Delay) * ms)}
		if s.Delay < 0 {
			options.Delay, _ = retry.NewBackoff(retry.Backoff{Base: 10 * ms, Max: 50 * ms, Factor: float64(s.Factor)})
		}
		options.ShouldRetry = func(count int, _ error) bool { return count != s.StopAt }
		attempt := 0
		failure := map[error]string{}
		go func() {
			got, err := retry.Do(ctx, options, func(context.Context) (int, error) {
				i := attempt
				attempt++
				o := s.Outcomes[i%len(s.Outcomes)]
				tr.Log("attempt %d", i)
				time.Sleep(time.Duration(o.Us) * time.Microsecond)
				switch {
				case o.Abort:
					return 0, context.Canceled
				case !o.OK:
					err := errors.New("fail")
					failure[err] = fmt.Sprintf("fail %d", i)
					return 0, err
				}
				return i, nil
			})
			switch {
			case err == nil:
				tr.Log("ok %d", got)
			case failure[err] != "":
				tr.Log("error %s", failure[err])
			default:
				tr.Log("error %s", tracetest.Code(err))
			}
		}()
	})
}

// Go's math.Pow and the one of the original can differ in the last bit, which a fractional
// Factor can turn into one nanosecond. That is accepted for a fractional Factor only, and
// the number of such delays is pinned.
//
// The rule "zero-base" leaves out the delays of a zero Base whose Factor^count overflows:
// the original answers Max (times the sample with jitter), the port keeps zero.
func TestBackoffParity(t *testing.T) {
	jitters := map[string]retry.Jitter{`"none"`: retry.NoJitter, `"full"`: retry.FullJitter, `"equal"`: retry.EqualJitter, `"other"`: 3}
	call := backoffCall(jitters)
	offByOne, zeroBase := 0, 0
	paritytest.Run(t, recording, "backoff", 457, func(args []json.RawMessage) (any, error, bool) {
		got, err, applies := call(args)
		if count, ok := tracetest.Int(args[5]); ok && applies && err == nil &&
			tracetest.Number(args[0]) == 0 && math.IsInf(math.Pow(tracetest.Number(args[2]), float64(count)), 1) {
			zeroBase++
			return nil, nil, false
		}
		if factor := tracetest.Number(args[2]); applies && err == nil && factor != math.Trunc(factor) {
			if want := recorded(t, args); got.(int64)-want == 1 || want-got.(int64) == 1 {
				offByOne++
				got = want
			}
		}
		return got, err, applies
	})
	if offByOne != 2 {
		t.Errorf("%d delays differ by one nanosecond, want 2", offByOne)
	}
	if zeroBase != 3 {
		t.Errorf("rule zero-base excluded %d recorded calls, want 3", zeroBase)
	}
}

// recorded returns the delay the original gave for args.
func recorded(t *testing.T, args []json.RawMessage) int64 {
	t.Helper()
	if recordedDelays == nil {
		recordedDelays = map[string]int64{}
		data, err := os.ReadFile(recording)
		if err != nil {
			t.Fatal(err)
		}
		for line := range bytes.Lines(data) {
			var r struct {
				Fn   string
				Args []json.RawMessage
				OK   any
			}
			if err := json.Unmarshal(line, &r); err != nil {
				t.Fatal(err)
			}
			if n, ok := r.OK.(float64); ok && r.Fn == "backoff" {
				recordedDelays[fmt.Sprintf("%s", r.Args)] = int64(n)
			}
		}
	}
	return recordedDelays[fmt.Sprintf("%s", args)]
}

var recordedDelays map[string]int64

// backoffCall builds the same backoff from [base, max, factor, jitter, sample, count] and
// returns the delay in nanoseconds.
func backoffCall(jitters map[string]retry.Jitter) paritytest.Call {
	return func(args []json.RawMessage) (any, error, bool) {
		base, ok1 := tracetest.Millis(args[0])
		limit, ok2 := tracetest.Millis(args[1])
		count, ok3 := tracetest.Int(args[5])
		if !ok1 || !ok2 || !ok3 {
			return nil, nil, false
		}
		sample := tracetest.Number(args[4])
		delay, err := retry.NewBackoff(retry.Backoff{
			Base: base, Max: limit, Factor: tracetest.Number(args[2]),
			Jitter: jitters[string(args[3])], Random: func() float64 { return sample },
		})
		if err != nil {
			return nil, err, true
		}
		d, err := delay(count, nil)
		return int64(d), err, true
	}
}
