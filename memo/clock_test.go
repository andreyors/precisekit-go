package memo_test

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/memo"
)

// This runs on the real clock: the time does not move between two reads in a bubble.
func TestCacheKeepsAResultForItsLife(t *testing.T) {
	c, err := memo.NewAsyncCache[int, int](1, time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	var loads atomic.Int64
	start := time.Now()
	for time.Since(start) < 200*time.Millisecond {
		if _, err := c.Get(t.Context(), 0, func(context.Context) (int, error) { loads.Add(1); return 0, nil }); err != nil {
			t.Fatal(err)
		}
	}
	if got, most := loads.Load(), time.Since(start).Milliseconds()+10; got > most {
		t.Errorf("%d loads with a life of one millisecond, want at most %d", got, most)
	}
}
