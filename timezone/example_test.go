package timezone_test

import (
	"fmt"
	"time"

	"github.com/andreyors/precisekit-go/timezone"
)

func ExampleZonedTimeToUTC() {
	// The clocks of New York skip from 02:00 to 03:00 on this day.
	wall := timezone.Wall{Year: 2026, Month: 3, Day: 8, Hour: 2, Minute: 30}
	t, err := timezone.ZonedTimeToUTC(wall, "America/New_York", timezone.Compatible)
	fmt.Println(t.UTC().Format(time.RFC3339), err)
	// Output: 2026-03-08T07:30:00Z <nil>
}
