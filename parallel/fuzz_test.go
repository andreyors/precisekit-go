package parallel_test

// Random items, limits, failures and cancellations checked against simple rules. Every run
// is a synctest bubble, which fails if a goroutine is left behind.

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/andreyors/precisekit-go/internal/fuzztest"
	"github.com/andreyors/precisekit-go/internal/tracetest"
	"github.com/andreyors/precisekit-go/parallel"
)

var errStopped = errors.New("stopped")

func FuzzMap(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{1, 5, 0, 1, 0, 2, 0, 3, 0, 4, 0, 5, 0})
	f.Add([]byte{2, 5, 0, 1, 1, 2, 0, 3, 0, 4, 0, 5, 1})
	f.Add([]byte{0, 3, 2, 9, 0, 9, 0, 9, 0})
	reached := fuzztest.RequireKinds(f, "all", "failed", "cancelled", "bounded")
	f.Fuzz(func(t *testing.T, data []byte) {
		synctest.Test(t, func(t *testing.T) {
			script := tracetest.Script(data)
			limit := 1 + script.Int(4)
			items := make([]int, script.Int(8))
			// Between two milliseconds, so that it never ties with the end of a call.
			cancelAt := time.Duration(script.Int(12))*time.Millisecond - time.Millisecond/2
			takes := make([]time.Duration, len(items))
			fails := make([]error, len(items))
			for i := range items {
				items[i] = 100 + i
				takes[i] = time.Duration(1+script.Int(5)) * time.Millisecond
				if script.Int(5) == 1 {
					fails[i] = fmt.Errorf("item %d", i)
				}
			}
			ctx, cancel := context.WithCancelCause(t.Context())
			defer cancel(nil)
			if cancelAt > 0 {
				time.AfterFunc(cancelAt, func() { cancel(errStopped) })
			}
			var mu sync.Mutex
			running, peak := 0, 0
			calls := make([]int, len(items))
			work := func(_ context.Context, item, i int) (int, error) {
				mu.Lock()
				running++
				peak = max(peak, running)
				calls[i]++
				mu.Unlock()
				time.Sleep(takes[i])
				mu.Lock()
				running--
				mu.Unlock()
				return 2 * item, fails[i]
			}

			begun := time.Now()
			got, err := parallel.Map(ctx, items, limit, work)
			synctest.Wait()
			if peak > limit || running != 0 {
				t.Fatalf("peak %d with a limit of %d, %d still running", peak, limit, running)
			}
			if slices.ContainsFunc(calls, func(n int) bool { return n > 1 }) {
				t.Fatalf("calls %v", calls)
			}
			if peak == limit && len(items) > limit {
				reached("bounded")
			}
			switch {
			case err == nil:
				reached("all")
				for i, v := range got {
					if v != 2*items[i] || calls[i] != 1 {
						t.Fatalf("result %d = %d after %d calls", i, v, calls[i])
					}
				}
				if len(got) != len(items) {
					t.Fatalf("%d results for %d items", len(got), len(items))
				}
			case errors.Is(err, errStopped):
				reached("cancelled")
				if got != nil || cancelAt < 0 || time.Since(begun) < cancelAt {
					t.Fatalf("cancelled with %v", got)
				}
			default:
				reached("failed")
				if got != nil || !slices.Contains(fails, err) {
					t.Fatalf("Map = %v, %v", got, err)
				}
			}

			// MapSettled keeps every outcome, whatever fails.
			calls = make([]int, len(items))
			peak = 0
			settled, err := parallel.MapSettled(t.Context(), items, limit, work)
			if err != nil || len(settled) != len(items) || peak > limit {
				t.Fatalf("MapSettled = %v, %v, peak %d", settled, err, peak)
			}
			for i, r := range settled {
				if r.Value != 2*items[i] || r.Err != fails[i] || calls[i] != 1 {
					t.Fatalf("settled %d = %+v after %d calls", i, r, calls[i])
				}
			}

			// Batch loses no item and keeps their order.
			size := 1 + script.Int(4)
			batches, err := parallel.Batch(t.Context(), items, size, limit, func(_ context.Context, batch []int) ([]int, error) {
				time.Sleep(takes[(batch[0]-100)%len(takes)])
				return slices.Clone(batch), nil
			})
			if err != nil || !slices.Equal(slices.Concat(batches...), items) || slices.ContainsFunc(batches, func(b []int) bool { return len(b) > size }) {
				t.Fatalf("Batch = %v, %v", batches, err)
			}
		})
	})
}
