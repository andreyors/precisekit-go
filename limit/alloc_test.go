package limit_test

import (
	"context"
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/internal/alloctest"
	"github.com/andreyors/precisekit-go/limit"
)

func TestAllocs(t *testing.T) {
	ctx := context.Background()
	concurrency, err := limit.NewConcurrency(1)
	if err != nil {
		t.Fatal(err)
	}
	// The starts a Rate remembers grow with the time, so an admitted Do is measured on a new one.
	rateOptions := limit.DefaultRateOptions(10, time.Hour)
	rate, err := limit.NewRate(rateOptions)
	if err != nil {
		t.Fatal(err)
	}
	fullOptions := limit.RateOptions{Limit: 1, Window: time.Hour}
	full, err := limit.NewRate(fullOptions)
	if err != nil {
		t.Fatal(err)
	}
	_ = full.Do(ctx, nothing)
	options := limit.DefaultBucketOptions(1e12, 1e12, time.Second)
	bucket, err := limit.NewBucket(options)
	if err != nil {
		t.Fatal(err)
	}
	alloctest.Check(t,
		alloctest.Case{Name: "Concurrency/Do", Run: func() { _ = concurrency.Do(ctx, nothing) }},
		alloctest.Case{Name: "Concurrency/Active", Run: func() { _ = concurrency.Active() }},
		alloctest.Case{Name: "Concurrency/Pending", Run: func() { _ = concurrency.Pending() }},
		alloctest.Case{Name: "Concurrency/Clear", Run: func() { _ = concurrency.Clear(nil) }},
		alloctest.Case{Name: "Rate/NewAndDo", Allocs: 2, Bytes: 120, Run: func() {
			r, _ := limit.NewRate(rateOptions)
			_ = r.Do(ctx, nothing)
		}},
		alloctest.Case{Name: "Rate/Do/refused", Allocs: 2, Bytes: 80, Run: func() { _ = full.Do(ctx, nothing) }},
		alloctest.Case{Name: "Rate/Remaining", Run: func() { _ = rate.Remaining() }},
		alloctest.Case{Name: "Rate/Pending", Run: func() { _ = rate.Pending() }},
		alloctest.Case{Name: "Rate/Clear", Run: func() { _ = rate.Clear(nil) }},
		alloctest.Case{Name: "Bucket/Do", Run: func() { _ = bucket.Do(ctx, 1, nothing) }},
		alloctest.Case{Name: "Bucket/TryAcquire", Run: func() { _, _ = bucket.TryAcquire(1) }},
		alloctest.Case{Name: "Bucket/New", Allocs: 1, Bytes: 112, Run: func() { _, _ = limit.NewBucket(options) }},
		alloctest.Case{Name: "Bucket/Available", Run: func() { _ = bucket.Available() }},
		alloctest.Case{Name: "Bucket/Pending", Run: func() { _ = bucket.Pending() }},
		alloctest.Case{Name: "Bucket/Clear", Run: func() { _ = bucket.Clear(nil) }},
	)
}
