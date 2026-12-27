// Package alloctest holds hot paths to their recorded allocations.
//
// A test lists what each call allocated when the limit was recorded; Check adds the slack.
// "go test -v -run Allocs ./pkg" prints the current figures. Call Check from tests named
// TestAllocs..., which scripts/check runs without the race detector, and not in parallel.
package alloctest

import (
	"math"
	"runtime"
	"strconv"
	"testing"
)

// Case is one hot path: the allocations and bytes of one call of Run.
type Case struct {
	Name   string
	Allocs uint64
	Bytes  uint64
	Run    func()
}

const (
	runs     = 100
	attempts = 3
	// Counts up to exact must not grow at all; larger ones may vary by a twentieth.
	exact = 20
)

// Check fails when a call allocates more often than recorded (by more than 5% above 20), or
// more than 25% more bytes. It skips the race detector and coverage
// instrumentation, which change what allocates, and 32-bit targets, whose sizes are not
// recorded.
func Check(t *testing.T, cases ...Case) {
	t.Helper()
	if raceEnabled {
		t.Skip("the race detector changes allocations")
	}
	if testing.CoverMode() != "" {
		t.Skip("coverage instrumentation changes allocations")
	}
	if strconv.IntSize != 64 {
		t.Skip("allocations are recorded on 64-bit targets")
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			allocs, bytes := measure(c.Run)
			t.Logf("%d allocs, %d bytes", allocs, bytes)
			maxAllocs := c.Allocs
			if maxAllocs > exact {
				maxAllocs += maxAllocs / 20
			}
			if allocs > maxAllocs {
				t.Errorf("got %d allocations, want at most %d", allocs, maxAllocs)
			}
			if maxBytes := c.Bytes + c.Bytes/4; bytes > maxBytes {
				t.Errorf("got %d bytes, want at most %d", bytes, maxBytes)
			}
		})
	}
}

// measure returns the average allocations of one call, as testing.AllocsPerRun counts
// them. The lowest of several attempts leaves out what other goroutines allocated.
func measure(f func()) (allocs, bytes uint64) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	f() // one-time set-up is not part of a call
	allocs, bytes = math.MaxUint64, math.MaxUint64
	var before, after runtime.MemStats
	for range attempts {
		runtime.ReadMemStats(&before)
		for range runs {
			f()
		}
		runtime.ReadMemStats(&after)
		allocs = min(allocs, (after.Mallocs-before.Mallocs)/runs)
		bytes = min(bytes, (after.TotalAlloc-before.TotalAlloc)/runs)
	}
	return allocs, bytes
}
