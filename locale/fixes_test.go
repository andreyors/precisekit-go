package locale

import (
	"testing"
	"time"
)

func TestFormatDateLocalMeanTimeOffset(t *testing.T) {
	at := time.Date(1800, time.January, 1, 12, 0, 0, 0, time.UTC)
	for zone, want := range map[string]string{
		"Asia/Bangkok":     "18:42:04 +06:42 +06:42 +0642 GMT+6:42 GMT+06:42",
		"America/New_York": "07:03:58 -04:56 -04:56 -0456 GMT-4:56 GMT-04:56",
	} {
		got, err := FormatDate(at, "HH:mm:ss xxx XXX x O OOOO", DateOptions{TimeZone: zone})
		if err != nil || got != want {
			t.Errorf("%s: got %q, %v, want %q", zone, got, err, want)
		}
	}
}
