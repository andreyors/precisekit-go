package retry_test

import (
	"context"
	"math"
	"testing"
	"testing/synctest"
	"time"

	"github.com/andreyors/precisekit-go/internal/fuzztest"
	"github.com/andreyors/precisekit-go/internal/tracetest"
	"github.com/andreyors/precisekit-go/retry"
)

// FuzzDo checks Do against a model that walks the same attempts and pauses.
func FuzzDo(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{2, 3, 0, 4, 1, 1, 0})
	f.Add([]byte{1, 3, 0, 4, 1, 1, 1})
	f.Add([]byte{3, 5, 2, 1, 1, 1, 1, 1})
	f.Add([]byte{3, 5, 0, 0, 2})
	f.Add([]byte{0, 0, 0, 2})
	reached := fuzztest.RequireKinds(f, "succeeded", "gave up", "cancelled", "cancelled error")
	f.Fuzz(func(t *testing.T, data []byte) {
		synctest.Test(t, func(t *testing.T) {
			script := tracetest.Script(data)
			retries := script.Int(5)
			delay := time.Duration(script.Int(10)) * time.Millisecond
			// The cancellation falls between two milliseconds, so that it never ties with a pause.
			cancelAt := time.Duration(script.Int(20))*time.Millisecond - time.Millisecond/2
			outcomes := make([]error, retries+1)
			for i := range outcomes {
				outcomes[i] = []error{nil, errBoom, context.Canceled}[script.Int(3)]
			}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if cancelAt > 0 {
				time.AfterFunc(cancelAt, cancel)
			}

			var want error
			var calls int
			var spent time.Duration
			for {
				result := outcomes[calls]
				calls++
				want = result
				if result == nil || result == context.Canceled || calls > retries {
					break
				}
				if cancelAt > 0 && spent+delay > cancelAt {
					want, spent = context.Canceled, cancelAt
					reached("cancelled")
					break
				}
				spent += delay
			}
			switch {
			case want == nil:
				reached("succeeded")
			case want == errBoom:
				reached("gave up")
			case outcomes[calls-1] == context.Canceled:
				reached("cancelled error")
			}

			made, begun := 0, time.Now()
			got, err := retry.Do(ctx, retry.Options{Retries: retries, Delay: retry.Fixed(delay)}, func(context.Context) (int, error) {
				made++
				return made, outcomes[made-1]
			})
			if err != want || made != calls || time.Since(begun) != spent {
				t.Fatalf("Do = %v after %d calls and %v, want %v, %d, %v", err, made, time.Since(begun), want, calls, spent)
			}
			if err == nil && got != calls {
				t.Fatalf("value %d, want %d", got, calls)
			}
			time.Sleep(time.Second)
		})
	})
}

// FuzzBackoff checks the bounds of every delay and that, without jitter, delays never
// shrink as the retries go on.
func FuzzBackoff(f *testing.F) {
	f.Add(int64(100), int64(30000), 2.0, 0, 0.5, 3)
	f.Add(int64(0), int64(10), 1.0, 1, 0.0, 5000)
	f.Add(int64(101), int64(1000), 1.5, 2, 0.999, 1)
	f.Add(int64(5000), int64(10), 3.0, 0, 0.0, 0)
	reached := fuzztest.RequireKinds(f, "none", "full", "equal", "capped", "below the cap")
	f.Fuzz(func(t *testing.T, base, maxMs int64, factor float64, jitter int, sample float64, count int) {
		// Whole milliseconds up to an hour and more: every value an application would use.
		const limit = 1 << 32
		if base < 0 || maxMs < 0 || factor < 1 || math.IsNaN(factor) || math.IsInf(factor, 0) || count < 0 || count == math.MaxInt {
			return
		}
		base, maxMs = base%limit, maxMs%limit
		kind := retry.Jitter(uint(jitter) % 3)
		if !(sample >= 0 && sample < 1) {
			sample = 0
		}
		delay, err := retry.NewBackoff(retry.Backoff{
			Base: time.Duration(base) * ms, Max: time.Duration(maxMs) * ms, Factor: factor, Jitter: kind,
			Random: func() float64 { return sample },
		})
		if err != nil {
			t.Fatal(err)
		}
		plain, err := retry.NewBackoff(retry.Backoff{Base: time.Duration(base) * ms, Max: time.Duration(maxMs) * ms, Factor: factor})
		if err != nil {
			t.Fatal(err)
		}
		get := func(d retry.Delay, n int) time.Duration {
			v, err := d(n, nil)
			if err != nil {
				t.Fatal(err)
			}
			return v
		}
		capped, got, top := get(plain, count), get(delay, count), time.Duration(maxMs)*ms
		if capped < 0 || capped > top || got < 0 || got > capped {
			t.Fatalf("delay %v, capped %v, max %v", got, capped, top)
		}
		// A zero Base with a power too large for a float64 gives Max, as in the original.
		if next := get(plain, count+1); next < capped {
			t.Fatalf("delay shrank from %v to %v", capped, next)
		}
		if capped == top {
			reached("capped")
		} else {
			reached("below the cap")
		}
		switch kind {
		case retry.NoJitter:
			reached("none")
			if got != capped {
				t.Fatalf("delay %v, want %v", got, capped)
			}
		case retry.FullJitter:
			reached("full")
			if got%ms != 0 && got != top {
				t.Fatalf("delay %v is not whole milliseconds", got)
			}
		case retry.EqualJitter:
			reached("equal")
			if got < (capped / 2).Truncate(ms) {
				t.Fatalf("delay %v is below half of %v", got, capped)
			}
		}
	})
}
