package memo_test

import (
	"context"
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/memo"
)

func load() (int, error)                       { return 1, nil }
func loadContext(context.Context) (int, error) { return 1, nil }

func serialAndParallel(b *testing.B, name string, op func(i int)) {
	b.Run(name, func(b *testing.B) {
		b.ReportAllocs()
		i := 0
		for b.Loop() {
			op(i)
			i++
		}
	})
	b.Run(name+"/parallel", func(b *testing.B) {
		b.ReportAllocs()
		b.RunParallel(func(pb *testing.PB) {
			for i := 0; pb.Next(); i++ {
				op(i)
			}
		})
	})
}

func BenchmarkCache(b *testing.B) {
	hit, err := memo.NewCache[int, int](1024)
	if err != nil {
		b.Fatal(err)
	}
	serialAndParallel(b, "hit", func(i int) { _, _ = hit.Get(i&511, load) })
	miss, err := memo.NewCache[int, int](1024)
	if err != nil {
		b.Fatal(err)
	}
	serialAndParallel(b, "miss", func(i int) { _, _ = miss.Get(i, load) })
}

func BenchmarkGroup(b *testing.B) {
	ctx := context.Background()
	var group memo.Group[int, int]
	serialAndParallel(b, "Do", func(i int) { _, _ = group.Do(ctx, i&7, loadContext) })
}

func BenchmarkAsyncCache(b *testing.B) {
	ctx := context.Background()
	hit, err := memo.NewAsyncCache[int, int](1024, memo.Forever)
	if err != nil {
		b.Fatal(err)
	}
	serialAndParallel(b, "hit", func(i int) { _, _ = hit.Get(ctx, i&511, loadContext) })
	miss, err := memo.NewAsyncCache[int, int](1024, memo.Forever)
	if err != nil {
		b.Fatal(err)
	}
	serialAndParallel(b, "miss", func(i int) { _, _ = miss.Get(ctx, i, loadContext) })
}

func BenchmarkAsyncCacheTTL(b *testing.B) {
	ctx := context.Background()
	hit, err := memo.NewAsyncCache[int, int](1024, time.Hour)
	if err != nil {
		b.Fatal(err)
	}
	serialAndParallel(b, "hit", func(i int) { _, _ = hit.Get(ctx, i&511, loadContext) })
}
