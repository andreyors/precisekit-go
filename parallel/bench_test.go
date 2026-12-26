package parallel_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/andreyors/precisekit-go/parallel"
)

func BenchmarkMap(b *testing.B) {
	ctx := context.Background()
	double := func(_ context.Context, item, _ int) (int, error) { return item * 2, nil }
	sum := func(_ context.Context, batch []int) (int, error) { return len(batch), nil }
	for _, c := range []struct{ items, concurrency int }{{8, 4}, {1000, 8}, {10000, 64}} {
		items := make([]int, c.items)
		name := fmt.Sprintf("%dx%d", c.items, c.concurrency)
		b.Run("Map/"+name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_, _ = parallel.Map(ctx, items, c.concurrency, double)
			}
		})
		b.Run("MapSettled/"+name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_, _ = parallel.MapSettled(ctx, items, c.concurrency, double)
			}
		})
		b.Run("Batch/"+name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_, _ = parallel.Batch(ctx, items, 4, c.concurrency, sum)
			}
		})
	}
}
