package stream_test

// Random sources, limits, failures, breaks and cancellations checked against simple rules.
// Every run is a synctest bubble, which fails if a goroutine is left behind.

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
	"github.com/andreyors/precisekit-go/stream"
)

var (
	errStopped = errors.New("stopped")
	errSource  = errors.New("source")
)

func FuzzStream(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{1, 0, 5, 0, 0, 0, 1, 0, 2, 0, 3, 0, 4, 0, 5, 0})
	f.Add([]byte{2, 1, 5, 0, 1, 0, 0, 3, 1, 0, 0, 3, 0, 4, 0, 5, 1})
	f.Add([]byte{0, 0, 3, 2, 0, 1, 9, 0, 9, 0, 9, 0})
	f.Add([]byte{3, 1, 6, 0, 2, 0, 0, 9, 0, 1, 0, 9, 0, 1, 0})
	f.Add([]byte{1, 0, 1, 0, 0, 1, 0, 0})
	// One item whose call fails and nothing else to race with it.
	f.Add([]byte{0, 0, 1, 0, 0, 0, 0, 1})
	reached := fuzztest.RequireKinds(f, "ordered", "unordered", "all", "failed call", "failed source", "cancelled", "broke off")
	f.Fuzz(func(t *testing.T, data []byte) {
		synctest.Test(t, func(t *testing.T) {
			script := tracetest.Script(data)
			limit := 1 + script.Int(4)
			ordered := script.Int(2) == 0
			count := script.Int(8)
			// Between two milliseconds, so that it never ties with the end of a call.
			cancelAt := time.Duration(script.Int(12))*time.Millisecond - time.Millisecond/2
			stopAfter := script.Int(8) // 0 reads to the end
			sourceFails := script.Int(4) == 1
			takes := make([]time.Duration, count)
			fails := make([]error, count)
			items := make([]int, count)
			for i := range items {
				items[i] = i
				takes[i] = time.Duration(1+script.Int(5)) * time.Millisecond
				if script.Int(6) == 1 {
					fails[i] = fmt.Errorf("item %d", i)
				}
			}
			ctx, cancel := context.WithCancelCause(t.Context())
			defer cancel(nil)
			if cancelAt > 0 {
				time.AfterFunc(cancelAt, func() { cancel(errStopped) })
			}

			var mu sync.Mutex
			taken, running, yielded := 0, 0, 0
			source := func(yield func(int, error) bool) {
				for _, v := range items {
					mu.Lock()
					taken++
					// The result being handed over frees its place before the consumer
					// can count it.
					if taken-yielded > limit+1 {
						t.Errorf("%d items taken and %d consumed with a limit of %d", taken, yielded, limit)
					}
					mu.Unlock()
					if !yield(v, nil) {
						return
					}
				}
				if sourceFails {
					yield(0, errSource)
				}
			}
			work := func(ctx context.Context, item, i int) (int, error) {
				mu.Lock()
				running++
				if running > limit {
					t.Errorf("%d calls running with a limit of %d", running, limit)
				}
				mu.Unlock()
				defer func() {
					mu.Lock()
					running--
					mu.Unlock()
				}()
				select {
				case <-time.After(takes[i]):
				case <-ctx.Done():
					return 0, ctx.Err()
				}
				return 2 * item, fails[i]
			}
			mapper := stream.Map[int, int]
			if ordered {
				reached("ordered")
			} else {
				mapper = stream.MapUnordered[int, int]
				reached("unordered")
			}
			results, err := mapper(ctx, source, limit, work)
			if err != nil {
				t.Fatal(err)
			}

			var got []int
			var failure error
			broke := false
			for v, err := range results {
				if failure != nil {
					t.Fatal("a result followed the failure")
				}
				if err != nil {
					failure = err
					continue
				}
				mu.Lock()
				yielded++
				if taken-yielded > limit {
					t.Errorf("%d items taken and %d consumed with a limit of %d", taken, yielded, limit)
				}
				mu.Unlock()
				got = append(got, v)
				if len(got) == stopAfter {
					broke = true
					break
				}
			}
			synctest.Wait()
			if running != 0 {
				t.Fatalf("%d calls still running", running)
			}

			sorted := slices.Sorted(slices.Values(got))
			if len(slices.Compact(sorted)) != len(got) {
				t.Fatalf("a result was yielded twice: %v", got)
			}
			if ordered {
				for i, v := range got {
					if v != 2*i {
						t.Fatalf("results %v are out of order", got)
					}
				}
			}
			switch {
			case failure == nil && broke:
				reached("broke off")
			case failure == nil:
				reached("all")
				if len(got) != count || sourceFails || slices.ContainsFunc(fails, func(e error) bool { return e != nil }) {
					t.Fatalf("%d of %d results and no failure", len(got), count)
				}
			case errors.Is(failure, errStopped):
				reached("cancelled")
			case failure == errSource:
				reached("failed source")
				if !sourceFails {
					t.Fatal(failure)
				}
			default:
				reached("failed call")
				if !slices.Contains(fails, failure) {
					t.Fatal(failure)
				}
			}
			time.Sleep(time.Second) // after a cancellation the sequence does not wait

			// Batch loses no item and keeps their order.
			size := 1 + script.Int(4)
			batches, err := stream.Batch(t.Context(), stream.Values(slices.Values(items)), size)
			if err != nil {
				t.Fatal(err)
			}
			var joined []int
			for batch, err := range batches {
				if err != nil || len(batch) == 0 || len(batch) > size {
					t.Fatalf("batch %v, %v", batch, err)
				}
				joined = append(joined, batch...)
			}
			if !slices.Equal(joined, items) {
				t.Fatalf("batches joined give %v, want %v", joined, items)
			}
		})
	})
}
