package limit_test

import (
	"context"
	"errors"
	"math"
	"testing"
	"testing/synctest"
	"time"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/limit"
)

func TestBucketEdges(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		options := limit.DefaultBucketOptions(1, 1, time.Nanosecond)
		options.InitialTokens = 0
		b, err := limit.NewBucket(options)
		if err != nil {
			t.Fatalf("a 1 ns interval: %v", err)
		}
		time.Sleep(time.Millisecond) // the clock counts whole milliseconds
		if got := b.Available(); got != 1 {
			t.Errorf("Available after 1 ms = %v, want 1", got)
		}
		if _, err := b.TryAcquire(math.Inf(-1)); !errors.Is(err, errs.ErrInvalidNumber) {
			t.Errorf("cost -Inf: %v, want ErrInvalidNumber", err)
		}

		// A shortfall of exactly the forgiven rounding error is still paid, as in the original.
		options = limit.DefaultBucketOptions(1, 1, time.Hour)
		options.InitialTokens = 1 - 1e-12
		b, err = limit.NewBucket(options)
		if err != nil {
			t.Fatal(err)
		}
		if ok, err := b.TryAcquire(1); !ok || err != nil {
			t.Errorf("TryAcquire(1) = %v, %v; want true", ok, err)
		}
	})
}

func TestRateEdges(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		if _, err := limit.NewRate(limit.DefaultRateOptions(1, 1)); err != nil {
			t.Fatalf("a 1 ns window: %v", err)
		}
		r, err := limit.NewRate(limit.DefaultRateOptions(1, time.Second))
		if err != nil {
			t.Fatal(err)
		}
		begun := time.Now()
		var last time.Duration
		ctx, cancel := context.WithCancel(t.Context())
		run := func(ctx context.Context) {
			go r.Do(ctx, func() error { last = time.Since(begun); return nil })
			synctest.Wait()
		}
		run(t.Context())
		run(ctx)
		run(t.Context())
		// Leaving the queue must not stop the timer of the caller behind.
		cancel()
		synctest.Wait()
		time.Sleep(time.Second)
		synctest.Wait()
		if last != time.Second || r.Pending() != 0 {
			t.Errorf("last start at %v with %d waiting, want 1s", last, r.Pending())
		}
	})
}

func TestBucketWaitsForASubMillisecondRefill(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		options := limit.DefaultBucketOptions(1, 1, time.Microsecond)
		options.InitialTokens = 0
		b, err := limit.NewBucket(options)
		if err != nil {
			t.Fatal(err)
		}
		begun := time.Now()
		if err := b.Do(t.Context(), 1, func() error { return nil }); err != nil {
			t.Fatal(err)
		}
		// The shortest timer is 1 ms, as in the original.
		if got := time.Since(begun); got != time.Millisecond {
			t.Errorf("started after %v, want 1ms", got)
		}
	})
}
