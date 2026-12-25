package breaker

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/andreyors/precisekit-go/internal/jstimer"
)

// On the real clock two readings are a whole number of milliseconds apart only up to the drift
// between the wall and the monotonic clock, so the end of a pause can read a fraction of a
// millisecond ahead in the very millisecond that ends it. The fake clock has no drift and the
// real one cannot be made to drift on demand, so the end is moved by hand.
func TestPauseOverAtItsMillisecond(t *testing.T) {
	for _, tc := range []struct {
		scenario string
		left     time.Duration
		want     State
	}{
		{"given a pause that reads a fraction of a millisecond short, when asked, then it is half-open", 100 * time.Microsecond, HalfOpen},
		{"given a pause with a whole millisecond left, when asked, then it is open", time.Millisecond, Open},
	} {
		t.Run(tc.scenario, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				b, err := New(Defaults())
				if err != nil {
					t.Fatal(err)
				}
				b.Trip()
				b.snapshot.NextAttemptAt = jstimer.Now().Add(tc.left)
				if got := b.State(); got != tc.want {
					t.Errorf("state = %v, want %v", got, tc.want)
				}
			})
		})
	}
}
