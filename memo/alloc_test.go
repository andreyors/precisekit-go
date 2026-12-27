package memo_test

import (
	"context"
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/internal/alloctest"
	"github.com/andreyors/precisekit-go/memo"
)

func TestAllocs(t *testing.T) {
	ctx := context.Background()
	cache := func() *memo.Cache[int, int] {
		c, err := memo.NewCache[int, int](1024)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	async := func(ttl time.Duration) *memo.AsyncCache[int, int] {
		c, err := memo.NewAsyncCache[int, int](1024, ttl)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	hit, miss, emptied := cache(), cache(), cache()
	asyncHit, asyncMiss, asyncTTL, asyncEmptied := async(memo.Forever), async(memo.Forever), async(time.Hour), async(memo.Forever)
	// The misses are measured on full caches, where each new key evicts the oldest.
	var next, asyncNext int
	for ; next < 2048; next++ {
		_, _ = miss.Get(next, load)
	}
	for ; asyncNext < 2048; asyncNext++ {
		_, _ = asyncMiss.Get(ctx, asyncNext, loadContext)
	}
	var group memo.Group[int, int]
	alloctest.Check(t,
		alloctest.Case{Name: "Cache/hit", Run: func() { _, _ = hit.Get(1, load) }},
		alloctest.Case{Name: "Cache/miss", Run: func() { _, _ = miss.Get(next, load); next++ }},
		alloctest.Case{Name: "Cache/Len", Run: func() { _ = emptied.Len() }},
		alloctest.Case{Name: "Cache/GetDelete", Allocs: 1, Bytes: 32, Run: func() { _, _ = emptied.Get(1, load); emptied.Delete(1) }},
		alloctest.Case{Name: "Cache/GetClear", Allocs: 1, Bytes: 32, Run: func() { _, _ = emptied.Get(1, load); emptied.Clear() }},
		alloctest.Case{Name: "Group/Do", Allocs: 4, Bytes: 240, Run: func() { _, _ = group.Do(ctx, 1, loadContext) }},
		alloctest.Case{Name: "Group/InFlight", Run: func() { _ = group.InFlight() }},
		alloctest.Case{Name: "Group/Clear", Run: func() { group.Clear() }},
		alloctest.Case{Name: "AsyncCache/hit", Run: func() { _, _ = asyncHit.Get(ctx, 1, loadContext) }},
		alloctest.Case{Name: "AsyncCache/hit/ttl", Run: func() { _, _ = asyncTTL.Get(ctx, 1, loadContext) }},
		alloctest.Case{Name: "AsyncCache/miss", Allocs: 4, Bytes: 240, Run: func() { _, _ = asyncMiss.Get(ctx, asyncNext, loadContext); asyncNext++ }},
		alloctest.Case{Name: "AsyncCache/Len", Run: func() { _ = asyncEmptied.Len() }},
		alloctest.Case{Name: "AsyncCache/GetDelete", Allocs: 5, Bytes: 304, Run: func() { _, _ = asyncEmptied.Get(ctx, 1, loadContext); asyncEmptied.Delete(1) }},
		alloctest.Case{Name: "AsyncCache/GetClear", Allocs: 5, Bytes: 304, Run: func() { _, _ = asyncEmptied.Get(ctx, 1, loadContext); asyncEmptied.Clear() }},
	)
}
