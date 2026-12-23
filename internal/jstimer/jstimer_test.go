package jstimer_test

import (
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/internal/jstimer"
)

// Node.js waits 1 to 2147483647 ms, in whole milliseconds.
func TestDelay(t *testing.T) {
	const longest = 2147483647 * time.Millisecond
	for _, c := range []struct{ in, want time.Duration }{
		{-time.Second, time.Millisecond},
		{0, time.Millisecond},
		{time.Millisecond - 1, time.Millisecond},
		{time.Millisecond, time.Millisecond},
		{time.Millisecond + 1, time.Millisecond},
		{10900 * time.Microsecond, 10 * time.Millisecond},
		{longest - 1, longest - time.Millisecond},
		{longest, longest},
		{longest + 1, time.Millisecond},
	} {
		if got := jstimer.Delay(c.in); got != c.want {
			t.Errorf("Delay(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}
