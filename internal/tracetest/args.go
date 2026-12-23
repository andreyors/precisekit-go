package tracetest

import (
	"encoding/json"
	"math"
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/internal/paritytest"
)

// Number returns a recorded number, NaN and the infinities included.
func Number(raw json.RawMessage) float64 {
	v, err := paritytest.Decode(raw)
	n, ok := v.(float64)
	if err != nil || !ok {
		panic("not a number: " + string(raw))
	}
	return n
}

// Int returns a recorded integer, with math.MaxInt, which the port reads as unbounded, for
// Infinity. It returns false for a number an int cannot hold.
func Int(raw json.RawMessage) (int, bool) {
	n := Number(raw)
	if math.IsInf(n, 1) {
		return math.MaxInt, true
	}
	return int(n), n == math.Trunc(n)
}

// Millis returns a recorded number of milliseconds, with the longest Duration, which the
// port reads as forever, for Infinity. It returns false for NaN and -Infinity.
func Millis(raw json.RawMessage) (time.Duration, bool) {
	n := Number(raw)
	switch {
	case math.IsNaN(n) || math.IsInf(n, -1):
		return 0, false
	case math.IsInf(n, 1):
		return math.MaxInt64, true
	}
	return time.Duration(n * float64(time.Millisecond)), true
}

// Invalid replays the recorded "invalid" calls of file: the arguments that the original
// rejects or accepts. build makes the call of kind, and returns false when the Go API cannot
// express its arguments.
func Invalid(t *testing.T, file string, want int, build func(kind string, a, b json.RawMessage) (error, bool)) {
	t.Helper()
	paritytest.Run(t, file, "invalid", want, func(args []json.RawMessage) (any, error, bool) {
		var kind string
		if err := json.Unmarshal(args[0], &kind); err != nil {
			return nil, err, true
		}
		err, applies := build(kind, args[1], args[2])
		return "accepted", err, applies
	})
}
