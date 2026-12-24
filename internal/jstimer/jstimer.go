// Package jstimer reproduces the clock and timers of Node.js, so that the port times out,
// debounces and retries when the original does.
package jstimer

import "time"

// Delay returns d in whole milliseconds, dropping the rest, or one millisecond when d is
// shorter than that, as setTimeout does. Unlike setTimeout, which fires after one
// millisecond when d is longer than about 24.8 days, it keeps a long delay.
func Delay(d time.Duration) time.Duration { return max(d, time.Millisecond).Truncate(time.Millisecond) }
