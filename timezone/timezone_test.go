package timezone

import (
	"encoding/binary"
	"errors"
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/errs"
)

func utc(s string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		panic(err)
	}
	return t
}

func expect(t *testing.T, got time.Time, err error, want string) {
	t.Helper()
	if s := got.UTC().Format("2006-01-02T15:04:05.999Z"); err != nil || s != want {
		t.Errorf("got %s, %v, want %s", s, err, want)
	}
}

func TestZones(t *testing.T) {
	t.Run("given known names and offsets, when looked up, then they are zones", func(t *testing.T) {
		for _, name := range []string{"Asia/Bangkok", "asia/BANGKOK", "UTC", "gmt", "Etc/GMT-14", "+07", "+0700", "-07:30", "+23:59"} {
			if !IsTimeZone(name) {
				t.Errorf("IsTimeZone(%q) = false", name)
			}
		}
	})
	t.Run("given other text, when looked up, then it is refused", func(t *testing.T) {
		for _, name := range []string{"", "Local", "localtime", "Factory", "+24:00", "+07:60", "+07:00:00", "Etc/GMT+13", "Mars/Olympus"} {
			if _, err := Location(name); IsTimeZone(name) || !errors.Is(err, errs.ErrInvalidArgValue) {
				t.Errorf("%q: error = %v", name, err)
			}
		}
	})
}

func TestZonedTimeToUTC(t *testing.T) {
	const ny = "America/New_York"
	for _, c := range []struct {
		name string
		wall Wall
		want map[Disambiguation]string
	}{
		{"given an ordinary time, when converted, then all choices agree", Wall{Year: 2026, Month: 1, Day: 15, Hour: 12},
			map[Disambiguation]string{Compatible: "2026-01-15T17:00:00Z", Earlier: "2026-01-15T17:00:00Z", Later: "2026-01-15T17:00:00Z", Reject: "2026-01-15T17:00:00Z"}},
		{"given a skipped hour, when converted, then the choice moves it", Wall{Year: 2026, Month: 3, Day: 8, Hour: 2, Minute: 30},
			map[Disambiguation]string{Compatible: "2026-03-08T07:30:00Z", Earlier: "2026-03-08T06:30:00Z", Later: "2026-03-08T07:30:00Z"}},
		{"given a repeated hour, when converted, then the choice picks a pass", Wall{Year: 2026, Month: 11, Day: 1, Hour: 1, Minute: 30},
			map[Disambiguation]string{Compatible: "2026-11-01T05:30:00Z", Earlier: "2026-11-01T05:30:00Z", Later: "2026-11-01T06:30:00Z"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			for d, want := range c.want {
				got, err := ZonedTimeToUTC(c.wall, ny, d)
				expect(t, got, err, want)
			}
		})
	}
	t.Run("given reject, when the time is skipped or repeated, then the error says which", func(t *testing.T) {
		if _, err := ZonedTimeToUTC(Wall{Year: 2026, Month: 3, Day: 8, Hour: 2}, ny, Reject); !errors.Is(err, errs.ErrNonexistentTime) {
			t.Errorf("skipped: error = %v", err)
		}
		if _, err := ZonedTimeToUTC(Wall{Year: 2026, Month: 11, Day: 1, Hour: 1}, ny, Reject); !errors.Is(err, errs.ErrAmbiguousTime) {
			t.Errorf("repeated: error = %v", err)
		}
	})
	t.Run("given bad input, when converted, then it is refused", func(t *testing.T) {
		ok := Wall{Year: 2026, Month: 1, Day: 1}
		for _, d := range []Disambiguation{-1, 4} {
			if _, err := ZonedTimeToUTC(ok, ny, d); !errors.Is(err, errs.ErrInvalidArgValue) {
				t.Errorf("disambiguation %d: error = %v", d, err)
			}
		}
		for _, w := range []Wall{{Year: -1, Month: 1, Day: 1}, {Year: 10000, Month: 1, Day: 1}, {Year: 2026, Month: 13, Day: 1}, {Year: 2026, Month: 1}, {Year: 2026, Month: 1, Day: 1, Hour: 24}, {Year: 2026, Month: 1, Day: 1, Minute: 60}, {Year: 2026, Month: 1, Day: 1, Second: -1}, {Year: 2026, Month: 1, Day: 1, Millisecond: 1000}} {
			if _, err := ZonedTimeToUTC(w, ny, Compatible); !errors.Is(err, errs.ErrOutOfRange) {
				t.Errorf("%+v: error = %v", w, err)
			}
		}
		if _, err := ZonedTimeToUTC(Wall{Year: 2026, Month: 2, Day: 29}, ny, Compatible); !errors.Is(err, errs.ErrInvalidArgValue) {
			t.Errorf("29 February: error = %v", err)
		}
	})
	t.Run("given wall-clock text, when parsed, then offsets are refused", func(t *testing.T) {
		for s, want := range map[string]Wall{
			"2026-01-02":            {Year: 2026, Month: 1, Day: 2},
			"2026-01-02 03:04":      {Year: 2026, Month: 1, Day: 2, Hour: 3, Minute: 4},
			"2026-01-02T03:04:05.6": {Year: 2026, Month: 1, Day: 2, Hour: 3, Minute: 4, Second: 5, Millisecond: 600},
		} {
			if got, err := ParseWall(s); err != nil || got != want {
				t.Errorf("ParseWall(%q) = %+v, %v", s, got, err)
			}
		}
		for _, s := range []string{"", "2026-01-02Z", "2026-01-02T03", "2026-01-02T03:04+07:00"} {
			if _, err := ParseWall(s); !errors.Is(err, errs.ErrInvalidFormat) {
				t.Errorf("ParseWall(%q): error = %v", s, err)
			}
		}
	})
}

func TestInstants(t *testing.T) {
	at := utc("2026-01-15T17:30:00.25Z")
	t.Run("given an instant, when seen in a zone, then wall time, offset and date follow", func(t *testing.T) {
		got, err := UTCToZonedParts(at, "asia/ho_chi_minh")
		want := Parts{Wall{2026, 1, 16, 0, 30, 0, 250}, 7 * time.Hour, "asia/ho_chi_minh"}
		if err != nil || got != want {
			t.Errorf("parts = %+v, %v", got, err)
		}
		if offset, err := Offset(at, "-07:30"); err != nil || offset != -(7*time.Hour+30*time.Minute) {
			t.Errorf("Offset = %v, %v", offset, err)
		}
		if date, err := CalendarDate(at, "Asia/Ho_Chi_Minh"); err != nil || date != "2026-01-16" {
			t.Errorf("CalendarDate = %q, %v", date, err)
		}
		start, err := StartOfDay(at, "Asia/Ho_Chi_Minh")
		expect(t, start, err, "2026-01-15T17:00:00Z")
		end, err := EndOfDay(at, "Asia/Ho_Chi_Minh")
		expect(t, end, err, "2026-01-16T16:59:59.999Z")
	})
	t.Run("given a skipped or repeated midnight, when the day is bounded, then days do not overlap", func(t *testing.T) {
		start, err := StartOfDay(utc("2026-03-08T12:00:00Z"), "America/Havana")
		expect(t, start, err, "2026-03-08T05:00:00Z")
		end, err := EndOfDay(utc("2026-03-07T12:00:00Z"), "America/Havana")
		expect(t, end, err, "2026-03-08T04:59:59.999Z")
	})
	t.Run("given the last day of year 9999, when it ends, then its last millisecond comes out", func(t *testing.T) {
		end, err := EndOfDay(utc("9999-12-31T12:00:00Z"), "UTC")
		expect(t, end, err, "9999-12-31T23:59:59.999Z")
	})
	t.Run("given an instant outside what the original holds, when used, then it is refused", func(t *testing.T) {
		far := time.UnixMilli(8_640_000_000_000_001)
		_, parts := UTCToZonedParts(far, "UTC")
		_, offset := Offset(time.UnixMilli(-8_640_000_000_000_001), "UTC")
		_, start := StartOfDay(far, "UTC")
		_, end := EndOfDay(far, "UTC")
		_, date := CalendarDate(far, "UTC")
		for _, err := range []error{parts, offset, start, end, date} {
			if !errors.Is(err, errs.ErrInvalidArgValue) {
				t.Errorf("error = %v", err)
			}
		}
		if _, err := UTCToZonedParts(time.UnixMilli(8_640_000_000_000_000), "+07:00"); !errors.Is(err, errs.ErrOutOfRange) {
			t.Errorf("past the end in the zone: error = %v", err)
		}
	})
	t.Run("given years outside 0000 to 9999, when dated, then they are out of range", func(t *testing.T) {
		for _, s := range []string{"-0001-06-01T00:00:00Z", "+10000"} {
			v := time.Date(-1, 6, 1, 0, 0, 0, 0, time.UTC)
			if s == "+10000" {
				v = time.Date(10000, 6, 1, 0, 0, 0, 0, time.UTC)
			}
			_, date := CalendarDate(v, "UTC")
			_, start := StartOfDay(v, "UTC")
			_, end := EndOfDay(v, "UTC")
			for _, err := range []error{date, start, end} {
				if !errors.Is(err, errs.ErrOutOfRange) {
					t.Errorf("%s: error = %v", s, err)
				}
			}
		}
	})
}

// zone builds a zone whose offset from UTC is at[i].offset seconds from at[i].from on, and
// zero before at[0].from: a TZif file of version 1.
func zone(t *testing.T, at ...struct {
	from   time.Time
	offset int32
}) *time.Location {
	t.Helper()
	data := append([]byte("TZif"), make([]byte, 16)...)
	// Counts: isut, isstd, leap, transitions, types, name bytes.
	for _, n := range []int{0, 0, 0, len(at), len(at) + 1, 4} {
		data = binary.BigEndian.AppendUint32(data, uint32(n))
	}
	for _, a := range at {
		data = binary.BigEndian.AppendUint32(data, uint32(a.from.Unix()))
	}
	for i := range at {
		data = append(data, byte(i+1))
	}
	types := []int32{0}
	for _, a := range at {
		types = append(types, a.offset)
	}
	for _, offset := range types {
		data = append(binary.BigEndian.AppendUint32(data, uint32(offset)), 0, 0)
	}
	loc, err := time.LoadLocationFromTZData("Test/Zone", append(data, "ZZZ\x00"...))
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

// No zone of the database changes its offset twice within hours, which is what it takes for
// only one of the offsets tried around a wall-clock time to fit it.
func TestResolveWithASingleCandidate(t *testing.T) {
	type change = struct {
		from   time.Time
		offset int32
	}
	start := time.Date(2001, 6, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(2 * time.Hour)
	loc := zone(t, change{start, 2 * 3600}, change{end, 3600})
	t.Run("given a time that fits one offset only, when duplicates are rejected, then it is returned", func(t *testing.T) {
		wall := end.Add(30 * time.Minute)
		got, err := resolve(wall, loc, Reject)
		if want := wall.Add(-2 * time.Hour); err != nil || !got.Equal(want) {
			t.Errorf("resolve = %v, %v; want %v", got, err, want)
		}
	})
}

// Goose Bay went back from 00:01 to 23:01, so the last hour of 6 November 2010 ran twice.
func TestEndOfDayOfARepeatedHour(t *testing.T) {
	end, err := EndOfDay(utc("2010-11-06T12:00:00Z"), "America/Goose_Bay")
	expect(t, end, err, "2010-11-07T03:59:59.999Z")
}

func TestDayBoundsOfAYearPastTheCalendar(t *testing.T) {
	past := time.Date(10000, 6, 15, 12, 0, 0, 0, time.UTC)
	for name, f := range map[string]func(time.Time, string) (time.Time, error){"StartOfDay": StartOfDay, "EndOfDay": EndOfDay} {
		if got, err := f(past, "Asia/Bangkok"); !errors.Is(err, errs.ErrOutOfRange) || !got.IsZero() {
			t.Errorf("%s: %v, %v", name, got, err)
		}
	}
}
