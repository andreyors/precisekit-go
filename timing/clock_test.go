package timing_test

import (
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/timing"
)

// This runs on the real clock: the time does not move between two reads in a bubble.
func TestThrottleRunsOncePerWait(t *testing.T) {
	runs := int64(0)
	start := time.Now()
	th, err := timing.NewThrottler(func(int) int { runs++; return 0 }, time.Millisecond, timing.ThrottleOptions{Leading: true})
	if err != nil {
		t.Fatal(err)
	}
	for time.Since(start) < 200*time.Millisecond {
		th.Call(0)
	}
	if most := time.Since(start).Milliseconds() + 10; runs > most {
		t.Errorf("%d runs with one per millisecond, want at most %d", runs, most)
	}
}
