package limit_test

import (
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/limit"
)

// These run on the real clock: the time does not move between two reads in a bubble.
const spin = 200 * time.Millisecond

func TestBucketCreditsAMillisecondOnce(t *testing.T) {
	options := limit.DefaultBucketOptions(1e9, 1, time.Millisecond)
	options.InitialTokens = 0
	start := time.Now()
	b, err := limit.NewBucket(options)
	if err != nil {
		t.Fatal(err)
	}
	var tokens float64
	for time.Since(start) < spin {
		tokens = b.Available()
	}
	if most := float64(time.Since(start).Milliseconds() + 10); tokens > most {
		t.Errorf("%v tokens at one per millisecond, want at most %v", tokens, most)
	}
}

func TestRateStartsOncePerWindow(t *testing.T) {
	options := limit.DefaultRateOptions(1, time.Millisecond)
	options.MaxQueue = 0
	r, err := limit.NewRate(options)
	if err != nil {
		t.Fatal(err)
	}
	starts, start := int64(0), time.Now()
	for time.Since(start) < spin {
		_ = r.Do(t.Context(), func() error { starts++; return nil }) // refused while the window is full
	}
	if most := time.Since(start).Milliseconds() + 10; starts > most {
		t.Errorf("%d starts with one per millisecond, want at most %d", starts, most)
	}
}
