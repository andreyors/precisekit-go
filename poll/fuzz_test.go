package poll_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/fuzztest"
	"github.com/andreyors/precisekit-go/internal/tracetest"
	"github.com/andreyors/precisekit-go/poll"
)

// FuzzUntil checks Until against a model that walks the same attempts and pauses.
func FuzzUntil(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{3, 9, 9, 0, 1, 0, 1, 0, 0})
	f.Add([]byte{5, 2, 9, 0, 1, 1, 1})
	f.Add([]byte{1, 6, 9, 3, 1, 3, 1, 3, 1, 3, 1})
	f.Add([]byte{1, 1, 9, 9, 1})
	f.Add([]byte{1, 0, 2, 0, 1, 0, 1, 0, 1})
	reached := fuzztest.RequireKinds(f, "done", "attempts", "pause past the deadline", "attempt past the deadline", "no timeout")
	f.Fuzz(func(t *testing.T, data []byte) {
		synctest.Test(t, func(t *testing.T) {
			script := tracetest.Script(data)
			options := poll.Defaults()
			options.Interval = time.Duration(script.Int(10)) * 2 * time.Millisecond
			// Steps take an even number of milliseconds and the timeout an odd one, so that the
			// deadline never ties with a step.
			if n := script.Int(30); n > 0 {
				options.Timeout = time.Duration(2*n+1) * time.Millisecond
			}
			if n := script.Int(10); n > 0 {
				options.MaxAttempts = n
			}
			var takes []time.Duration
			var finished []bool
			for script.More() && len(takes) < 40 {
				takes = append(takes, time.Duration(script.Int(8))*2*time.Millisecond)
				finished = append(finished, script.Int(4) == 0)
			}
			takes, finished = append(takes, 0), append(finished, true)

			var want error
			var attempts int
			var spent time.Duration
			limited := options.Timeout != poll.Forever
			for {
				took, done := takes[attempts], finished[attempts]
				attempts++
				if limited && spent+took > options.Timeout {
					want, spent = errs.ErrTimeout, options.Timeout
					reached("attempt past the deadline")
					break
				}
				spent += took
				if done {
					reached("done")
					break
				}
				if attempts >= options.MaxAttempts {
					want = errs.ErrAttemptsExhausted
					reached("attempts")
					break
				}
				if limited && options.Interval >= options.Timeout-spent {
					want, spent = errs.ErrTimeout, options.Timeout
					reached("pause past the deadline")
					break
				}
				spent += options.Interval
			}
			if !limited {
				reached("no timeout")
			}

			// Atomic: an abandoned attempt has no channel back to the test.
			var made atomic.Int32
			begun := time.Now()
			got, err := poll.Until(t.Context(), options, func(_ context.Context, attempt int) (int, bool, error) {
				if n := made.Add(1) - 1; attempt != int(n) {
					t.Errorf("attempt %d, want %d", attempt, n)
				}
				time.Sleep(takes[attempt])
				return attempt, finished[attempt], nil
			})
			if !errors.Is(err, want) || int(made.Load()) != attempts || time.Since(begun) != spent {
				t.Fatalf("Until = %v after %d attempts and %v, want %v, %d, %v", err, made.Load(), time.Since(begun), want, attempts, spent)
			}
			if err == nil && got != attempts-1 {
				t.Fatalf("value %d, want %d", got, attempts-1)
			}
			time.Sleep(time.Second) // an abandoned attempt finishes
		})
	})
}
