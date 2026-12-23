// Package jstimer reproduces the delay a Node.js timer really waits, so that the port times
// out, debounces and retries when the original does.
package jstimer

import "time"

// longest is the largest delay Node.js accepts, in milliseconds a signed 32-bit integer.
const longest = (1<<31 - 1) * time.Millisecond

// Delay returns d in whole milliseconds, dropping the rest, or one millisecond when d is
// shorter than that or longer than about 24.8 days, which is what setTimeout does with it.
func Delay(d time.Duration) time.Duration {
	if d < time.Millisecond || d > longest {
		return time.Millisecond
	}
	return d.Truncate(time.Millisecond)
}
