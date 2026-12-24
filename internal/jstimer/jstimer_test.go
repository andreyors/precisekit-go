package jstimer_test

import (
	"math"
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/internal/jstimer"
)

// Timers wait whole milliseconds, at least one, however long.
func TestDelay(t *testing.T) {
	const longest = 2147483647 * time.Millisecond // the longest Node.js timer
	for _, c := range []struct{ in, want time.Duration }{
		{-time.Second, time.Millisecond},
		{0, time.Millisecond},
		{time.Millisecond - 1, time.Millisecond},
		{time.Millisecond, time.Millisecond},
		{time.Millisecond + 1, time.Millisecond},
		{10900 * time.Microsecond, 10 * time.Millisecond},
		{longest, longest},
		{longest + 1, longest},
		{longest + time.Millisecond, longest + time.Millisecond},
		{math.MaxInt64, math.MaxInt64 - math.MaxInt64%time.Millisecond},
	} {
		if got := jstimer.Delay(c.in); got != c.want {
			t.Errorf("Delay(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}
