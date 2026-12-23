package jstimer

import "time"

// Now is time.Now cut to the whole millisecond, the clock the original reads with Date.now.
// It keeps the monotonic reading.
func Now() time.Time {
	now := time.Now()
	return now.Add(-time.Duration(now.Nanosecond() % int(time.Millisecond)))
}

// Between returns the whole milliseconds from t to now, both results of Now. It rounds away
// the drift between the wall and the monotonic clock. Use it, not Since, when now is kept.
func Between(t, now time.Time) time.Duration { return now.Sub(t).Round(time.Millisecond) }

// Since is Between t and a new reading of Now.
func Since(t time.Time) time.Duration { return Between(t, Now()) }
