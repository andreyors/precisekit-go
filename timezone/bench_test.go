package timezone_test

import (
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/timezone"
)

func BenchmarkTimezone(b *testing.B) {
	t := time.Date(2024, 6, 15, 12, 34, 56, 789e6, time.UTC)
	wall := timezone.Wall{Year: 2024, Month: 6, Day: 15, Hour: 12, Minute: 34}
	for name, f := range map[string]func(){
		"Location":        func() { timezone.Location("Europe/Berlin") },
		"LocationLower":   func() { timezone.Location("europe/berlin") },
		"LocationOffset":  func() { timezone.Location("+07:00") },
		"LocationUnknown": func() { timezone.Location("Mars/Base") },
		"IsTimeZone":      func() { timezone.IsTimeZone("Europe/Berlin") },
		"IsNotTimeZone":   func() { timezone.IsTimeZone("Mars/Base") },
		"ParseWall":       func() { timezone.ParseWall("2024-06-15T12:34:56.789") },
		"ZonedTimeToUTC":  func() { timezone.ZonedTimeToUTC(wall, "Europe/Berlin", timezone.Compatible) },
		"UTCToZonedParts": func() { timezone.UTCToZonedParts(t, "Europe/Berlin") },
		"Offset":          func() { timezone.Offset(t, "Asia/Bangkok") },
		"StartOfDay":      func() { timezone.StartOfDay(t, "Europe/Berlin") },
		"EndOfDay":        func() { timezone.EndOfDay(t, "Europe/Berlin") },
		"CalendarDate":    func() { timezone.CalendarDate(t, "Europe/Berlin") },
	} {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				f()
			}
		})
	}
}
