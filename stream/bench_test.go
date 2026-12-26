package stream_test

import (
	"context"
	"fmt"
	"slices"
	"testing"

	"github.com/andreyors/precisekit-go/stream"
)

func BenchmarkStream(b *testing.B) {
	ctx := context.Background()
	double := func(_ context.Context, item, _ int) (int, error) { return item * 2, nil }
	for _, c := range []struct{ items, concurrency int }{{8, 4}, {1000, 8}, {10000, 64}} {
		source := stream.Values(slices.Values(make([]int, c.items)))
		name := fmt.Sprintf("%dx%d", c.items, c.concurrency)
		run := func(b *testing.B, seq func(func(int, error) bool)) {
			b.ReportAllocs()
			for b.Loop() {
				for _, err := range seq {
					if err != nil {
						b.Fatal(err)
					}
				}
			}
		}
		ordered, err := stream.Map(ctx, source, c.concurrency, double)
		if err != nil {
			b.Fatal(err)
		}
		b.Run("Map/"+name, func(b *testing.B) { run(b, ordered) })
		unordered, err := stream.MapUnordered(ctx, source, c.concurrency, double)
		if err != nil {
			b.Fatal(err)
		}
		b.Run("MapUnordered/"+name, func(b *testing.B) { run(b, unordered) })
		batches, err := stream.Batch(ctx, source, c.concurrency)
		if err != nil {
			b.Fatal(err)
		}
		b.Run("Batch/"+name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				for _, err := range batches {
					if err != nil {
						b.Fatal(err)
					}
				}
			}
		})
	}
}
