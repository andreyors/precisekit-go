package timezone_test

import (
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/internal/alloctest"
	"github.com/andreyors/precisekit-go/timezone"
)

func TestAllocsTimezone(t *testing.T) {
	x := time.Date(2024, 6, 15, 12, 34, 56, 789e6, time.UTC)
	wall := timezone.Wall{Year: 2024, Month: 6, Day: 15, Hour: 12, Minute: 34}
	alloctest.Check(t,
		alloctest.Case{Name: "Location", Allocs: 0, Bytes: 0, Run: func() { timezone.Location("Europe/Berlin") }},
		alloctest.Case{Name: "LocationLower", Allocs: 0, Bytes: 0, Run: func() { timezone.Location("europe/berlin") }},
		alloctest.Case{Name: "LocationOffset", Allocs: 3, Bytes: 160, Run: func() { timezone.Location("+07:00") }},
		alloctest.Case{Name: "LocationUnknown", Allocs: 4, Bytes: 144, Run: func() { timezone.Location("Mars/Base") }},
		alloctest.Case{Name: "IsTimeZone", Allocs: 0, Bytes: 0, Run: func() { timezone.IsTimeZone("Europe/Berlin") }},
		alloctest.Case{Name: "ParseWall", Allocs: 0, Bytes: 0, Run: func() { timezone.ParseWall("2024-06-15T12:34:56.789") }},
		alloctest.Case{Name: "ZonedTimeToUTC", Allocs: 0, Bytes: 0, Run: func() { timezone.ZonedTimeToUTC(wall, "Europe/Berlin", timezone.Compatible) }},
		alloctest.Case{Name: "UTCToZonedParts", Allocs: 0, Bytes: 0, Run: func() { timezone.UTCToZonedParts(x, "Europe/Berlin") }},
		alloctest.Case{Name: "Offset", Allocs: 0, Bytes: 0, Run: func() { timezone.Offset(x, "Asia/Bangkok") }},
		alloctest.Case{Name: "StartOfDay", Allocs: 0, Bytes: 0, Run: func() { timezone.StartOfDay(x, "Europe/Berlin") }},
		alloctest.Case{Name: "EndOfDay", Allocs: 0, Bytes: 0, Run: func() { timezone.EndOfDay(x, "Europe/Berlin") }},
		alloctest.Case{Name: "CalendarDate", Allocs: 1, Bytes: 16, Run: func() { timezone.CalendarDate(x, "Europe/Berlin") }},
	)
}
