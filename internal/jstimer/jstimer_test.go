package jstimer_test

import (
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/internal/jstimer"
)

// The limits are those of setTimeout in Node.js: 1 to 2147483647 ms.
func TestDelay(t *testing.T) {
	const longest = 2147483647 * time.Millisecond
	for _, c := range []struct{ in, want time.Duration }{
		{-time.Second, time.Millisecond},
		{0, time.Millisecond},
		{time.Millisecond - 1, time.Millisecond},
		{time.Millisecond, time.Millisecond},
		{time.Millisecond + 1, time.Millisecond + 1},
		{longest - 1, longest - 1},
		{longest, longest},
		{longest + 1, time.Millisecond},
	} {
		if got := jstimer.Delay(c.in); got != c.want {
			t.Errorf("Delay(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}
