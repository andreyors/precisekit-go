// Package timezone converts between instants and the wall-clock time of IANA time zones.
//
// A zone is named as "Asia/Bangkok" (in any letter case) or as a fixed offset such as
// "+07:00". The zone data is that of the operating system, or the copy that time/tzdata
// embeds when there is none.
package timezone

import (
	"time"
	_ "time/tzdata" // zones work on hosts that have no database of their own
)

// Wall is a date and time as a clock shows it, without a zone.
type Wall struct {
	Year, Month, Day, Hour, Minute, Second, Millisecond int
}

// Parts is an instant as seen in a zone.
type Parts struct {
	Wall
	// Offset is added to UTC to get the wall-clock time.
	Offset   time.Duration
	TimeZone string
}

// Disambiguation says which instant a wall-clock time means when a clock change skipped it or
// repeated it.
type Disambiguation int

const (
	// Compatible takes the first of a repeated time and moves a skipped time forward.
	Compatible Disambiguation = iota
	// Earlier takes the first of a repeated time and moves a skipped time backward.
	Earlier
	// Later takes the second of a repeated time and moves a skipped time forward.
	Later
	// Reject returns an error for both.
	Reject
)

// Location returns the zone that name stands for.
func Location(name string) (*time.Location, error) { return nil, nil }

// IsTimeZone reports whether name stands for a zone.
func IsTimeZone(name string) bool { return false }

// ParseWall reads YYYY-MM-DD, optionally followed by T or a space and HH:mm[:ss[.sss]].
// The fields are checked when the result is used.
func ParseWall(s string) (Wall, error) { return Wall{}, nil }

// ZonedTimeToUTC returns the instant at which clocks in the zone show wall.
func ZonedTimeToUTC(wall Wall, zone string, d Disambiguation) (time.Time, error) {
	return time.Time{}, nil
}

// UTCToZonedParts returns the wall-clock time and offset of the zone at t.
func UTCToZonedParts(t time.Time, zone string) (Parts, error) { return Parts{}, nil }

// Offset returns what the zone adds to UTC at t.
func Offset(t time.Time, zone string) (time.Duration, error) { return 0, nil }

// StartOfDay returns the first instant of the day that t falls on in the zone.
func StartOfDay(t time.Time, zone string) (time.Time, error) { return time.Time{}, nil }

// EndOfDay returns the last millisecond of the day that t falls on in the zone.
func EndOfDay(t time.Time, zone string) (time.Time, error) { return time.Time{}, nil }

// CalendarDate returns the date that t falls on in the zone, as YYYY-MM-DD.
func CalendarDate(t time.Time, zone string) (string, error) { return "", nil }
