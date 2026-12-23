package jstimer

import "time"

// Now is time.Now cut to the whole millisecond, the clock the original reads with Date.now.
// It keeps the monotonic reading.
func Now() time.Time {
	now := time.Now()
	return now.Add(-time.Duration(now.Nanosecond() % int(time.Millisecond)))
}

// Since returns the whole milliseconds that Now has moved on since t, itself a result of
// Now. It rounds away the drift between the wall and the monotonic clock.
func Since(t time.Time) time.Duration { return Now().Sub(t).Round(time.Millisecond) }
