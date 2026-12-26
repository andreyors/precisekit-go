package limit_test

import (
	"context"
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/limit"
)

func nothing() error { return nil }

func serialAndParallel(b *testing.B, name string, op func()) {
	b.Run(name, func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			op()
		}
	})
	b.Run(name+"/parallel", func(b *testing.B) {
		b.ReportAllocs()
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				op()
			}
		})
	})
}

func BenchmarkConcurrency(b *testing.B) {
	ctx := context.Background()
	free, err := limit.NewConcurrency(1 << 20)
	if err != nil {
		b.Fatal(err)
	}
	serialAndParallel(b, "free", func() { _ = free.Do(ctx, nothing) })
	full, err := limit.NewConcurrency(2)
	if err != nil {
		b.Fatal(err)
	}
	serialAndParallel(b, "contended", func() { _ = full.Do(ctx, nothing) })
}

func BenchmarkRate(b *testing.B) {
	ctx := context.Background()
	// A short window keeps the list of starts small and moving.
	rate, err := limit.NewRate(limit.DefaultRateOptions(1<<30, time.Millisecond))
	if err != nil {
		b.Fatal(err)
	}
	serialAndParallel(b, "Do", func() { _ = rate.Do(ctx, nothing) })
}

func BenchmarkBucket(b *testing.B) {
	ctx := context.Background()
	bucket, err := limit.NewBucket(limit.DefaultBucketOptions(1e12, 1e12, time.Second))
	if err != nil {
		b.Fatal(err)
	}
	serialAndParallel(b, "Do", func() { _ = bucket.Do(ctx, 1, nothing) })
	serialAndParallel(b, "TryAcquire", func() { _, _ = bucket.TryAcquire(1) })
}

func BenchmarkNewBucket(b *testing.B) {
	options := limit.DefaultBucketOptions(10, 1, time.Second)
	b.ReportAllocs()
	for b.Loop() {
		_, _ = limit.NewBucket(options)
	}
}
