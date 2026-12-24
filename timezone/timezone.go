// Package timezone converts between instants and the wall-clock time of IANA time zones.
//
// A zone is named as "Asia/Bangkok" (in any letter case) or as a fixed offset such as
// "+07:00". The zone data is found as package time finds it, normally in the operating system.
// A program for hosts without a zone database has to import _ "time/tzdata" in its main
// package or be built with -tags timetzdata.
package timezone

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/andreyors/precisekit-go/errs"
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
func Location(name string) (*time.Location, error) {
	if m := offsetName.FindStringSubmatch(name); m != nil {
		hours, _ := strconv.Atoi(m[2])
		minutes, _ := strconv.Atoi(m[3]) // absent is 0
		seconds := hours*3600 + minutes*60
		if m[1] == "-" {
			seconds = -seconds
		}
		return time.FixedZone(name, seconds), nil
	}
	canonical, ok := known()[strings.ToLower(name)]
	if !ok {
		return nil, fmt.Errorf("timezone: unknown time zone %.60q: %w", name, errs.ErrInvalidArgValue)
	}
	if loc, ok := loaded.Load(canonical); ok {
		return loc.(*time.Location), nil
	}
	loc, err := time.LoadLocation(canonical)
	if err != nil {
		return nil, fmt.Errorf("timezone: %v: %w", err, errs.ErrInvalidArgValue)
	}
	loaded.Store(canonical, loc)
	return loc, nil
}

// IsTimeZone reports whether name stands for a zone.
func IsTimeZone(name string) bool {
	_, err := Location(name)
	return err == nil
}

// ParseWall reads YYYY-MM-DD, optionally followed by T or a space and HH:mm[:ss[.sss]].
// The fields are checked when the result is used.
func ParseWall(s string) (Wall, error) {
	m := wallText.FindStringSubmatch(s)
	if m == nil {
		return Wall{}, fmt.Errorf("timezone: %.40q is not YYYY-MM-DD[THH:mm[:ss[.sss]]]: %w", s, errs.ErrInvalidArgValue)
	}
	var v [7]int
	if m[7] != "" {
		m[7] = (m[7] + "00")[:3]
	}
	for i := range v {
		v[i], _ = strconv.Atoi(m[i+1]) // absent is 0
	}
	return Wall{v[0], v[1], v[2], v[3], v[4], v[5], v[6]}, nil
}

// ZonedTimeToUTC returns the instant at which clocks in the zone show wall.
func ZonedTimeToUTC(wall Wall, zone string, d Disambiguation) (time.Time, error) {
	loc, err := Location(zone)
	if err != nil {
		return time.Time{}, err
	}
	if d < Compatible || d > Reject {
		return time.Time{}, fmt.Errorf("timezone: unknown disambiguation %d: %w", int(d), errs.ErrInvalidArgValue)
	}
	utc, err := wall.utc()
	if err != nil {
		return time.Time{}, err
	}
	return resolve(utc, loc, d)
}

// UTCToZonedParts returns the wall-clock time and offset of the zone at t.
func UTCToZonedParts(t time.Time, zone string) (Parts, error) {
	local, offset, err := in(t, zone)
	if err != nil {
		return Parts{}, err
	}
	year, month, day := local.Date()
	hour, minute, second := local.Clock()
	wall := Wall{year, int(month), day, hour, minute, second, local.Nanosecond() / 1e6}
	return Parts{wall, offset, zone}, nil
}

// Offset returns what the zone adds to UTC at t.
func Offset(t time.Time, zone string) (time.Duration, error) {
	_, offset, err := in(t, zone)
	return offset, err
}

// StartOfDay returns the first instant of the day that t falls on in the zone.
func StartOfDay(t time.Time, zone string) (time.Time, error) {
	p, err := UTCToZonedParts(t, zone)
	if err != nil {
		return time.Time{}, err
	}
	return ZonedTimeToUTC(Wall{Year: p.Year, Month: p.Month, Day: p.Day}, zone, Compatible)
}

// EndOfDay returns the last millisecond of the day that t falls on in the zone.
func EndOfDay(t time.Time, zone string) (time.Time, error) {
	p, err := UTCToZonedParts(t, zone)
	if err != nil {
		return time.Time{}, err
	}
	if p.Year == 9999 && p.Month == 12 && p.Day == 31 {
		return ZonedTimeToUTC(Wall{p.Year, 12, 31, 23, 59, 59, 999}, zone, Later)
	}
	next := time.Date(p.Year, time.Month(p.Month), p.Day+1, 0, 0, 0, 0, time.UTC)
	if next.UnixMilli() > limitMillis {
		// The original reads NaN out of such a date and reports the type of the year.
		return time.Time{}, fmt.Errorf("timezone: the next day is past the last date: %w", errs.ErrInvalidArgType)
	}
	year, month, day := next.Date()
	midnight := Wall{Year: year, Month: int(month), Day: day}
	start, err := ZonedTimeToUTC(midnight, zone, Compatible)
	if err != nil {
		return time.Time{}, err
	}
	// Where clocks went back from just past midnight into the day, the day ends before the
	// second midnight.
	again, err := ZonedTimeToUTC(midnight, zone, Later)
	if err != nil {
		return time.Time{}, err
	}
	end := again.Add(-time.Millisecond)
	q, err := UTCToZonedParts(end, zone)
	if err != nil {
		return time.Time{}, err
	}
	if q.Day == p.Day {
		return end, nil
	}
	return start.Add(-time.Millisecond), nil
}

// CalendarDate returns the date that t falls on in the zone, as YYYY-MM-DD.
func CalendarDate(t time.Time, zone string) (string, error) {
	p, err := UTCToZonedParts(t, zone)
	if err != nil {
		return "", err
	}
	if p.Year < 0 || p.Year > 9999 {
		return "", fmt.Errorf("timezone: date outside years 0000 through 9999: %w", errs.ErrOutOfRange)
	}
	return fmt.Sprintf("%04d-%02d-%02d", p.Year, p.Month, p.Day), nil
}

// The original cannot hold instants further than this from 1970.
const limitMillis = 8_640_000_000_000_000

var (
	offsetName = regexp.MustCompile(`^([+-])([01]\d|2[0-3])(?::?([0-5]\d))?$`)
	wallText   = regexp.MustCompile(`^(\d{4})-(\d{2})-(\d{2})(?:[T ](\d{2}):(\d{2})(?::(\d{2})(?:\.(\d{1,3}))?)?)?$`)

	// known maps a name in lower case to the name the database uses.
	known = sync.OnceValue(func() map[string]string {
		m := make(map[string]string, len(names))
		for _, name := range names {
			m[strings.ToLower(name)] = name
		}
		return m
	})
	loaded sync.Map // canonical name to *time.Location
)

func inRange(t time.Time) bool {
	return !t.Before(time.UnixMilli(-limitMillis)) && !t.After(time.UnixMilli(limitMillis))
}

// in returns t in the zone and the offset there. The wall-clock time there has to be within
// the range of the original too.
func in(t time.Time, zone string) (time.Time, time.Duration, error) {
	if !inRange(t) {
		return time.Time{}, 0, fmt.Errorf("timezone: instant outside the range of the original: %w", errs.ErrInvalidArgValue)
	}
	loc, err := Location(zone)
	if err != nil {
		return time.Time{}, 0, err
	}
	local := t.In(loc)
	offset := offsetAt(local, loc)
	if !inRange(t.Add(offset)) {
		return time.Time{}, 0, fmt.Errorf("timezone: wall-clock time outside the range of the original: %w", errs.ErrOutOfRange)
	}
	return local, offset, nil
}

func offsetAt(t time.Time, loc *time.Location) time.Duration {
	_, seconds := t.In(loc).Zone()
	return time.Duration(seconds) * time.Second
}

// utc checks the fields and returns the instant at which a UTC clock shows them.
func (w Wall) utc() (time.Time, error) {
	for _, f := range [...]struct {
		name          string
		value, lo, hi int
	}{
		{"year", w.Year, 0, 9999}, {"month", w.Month, 1, 12}, {"day", w.Day, 1, 31},
		{"hour", w.Hour, 0, 23}, {"minute", w.Minute, 0, 59}, {"second", w.Second, 0, 59},
		{"millisecond", w.Millisecond, 0, 999},
	} {
		if f.value < f.lo || f.value > f.hi {
			return time.Time{}, fmt.Errorf("timezone: %s %d is not from %d through %d: %w", f.name, f.value, f.lo, f.hi, errs.ErrOutOfRange)
		}
	}
	t := time.Date(w.Year, time.Month(w.Month), w.Day, w.Hour, w.Minute, w.Second, w.Millisecond*1e6, time.UTC)
	if t.Day() != w.Day {
		return time.Time{}, fmt.Errorf("timezone: %04d-%02d-%02d is not on the calendar: %w", w.Year, w.Month, w.Day, errs.ErrInvalidArgValue)
	}
	return t, nil
}

// resolve finds the instants at which clocks in loc show what wall shows in UTC. It tries the
// offsets in force around that time.
func resolve(wall time.Time, loc *time.Location, d Disambiguation) (time.Time, error) {
	const day = 24 * time.Hour
	first := offsetAt(wall, loc)
	near := wall.Add(-first)
	var found []time.Time
	for _, offset := range [...]time.Duration{
		first, offsetAt(near, loc), offsetAt(near.Add(-day), loc), offsetAt(near.Add(day), loc),
	} {
		if t := wall.Add(-offset); offsetAt(t, loc) == offset {
			found = append(found, t)
		}
	}
	if len(found) > 0 {
		earliest, latest := slices.MinFunc(found, time.Time.Compare), slices.MaxFunc(found, time.Time.Compare)
		switch {
		case earliest.Equal(latest):
			return earliest, nil
		case d == Reject:
			return time.Time{}, fmt.Errorf("timezone: the clock shows this time twice in %s: %w", loc, errs.ErrAmbiguousTime)
		case d == Later:
			return latest, nil
		}
		return earliest, nil
	}
	switch d {
	case Reject:
		return time.Time{}, fmt.Errorf("timezone: the clock skips this time in %s: %w", loc, errs.ErrNonexistentTime)
	case Earlier:
		return wall.Add(-offsetAt(near.Add(2*day), loc)), nil
	}
	return wall.Add(-offsetAt(near.Add(-2*day), loc)), nil
}
