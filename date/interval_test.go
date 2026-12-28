package date

import (
	"archive/zip"
	"encoding/binary"
	"fmt"
	"io/fs"
	"maps"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

// sameDays checks Interval.Days, which reads a zone period once for many days, against shiftDays,
// which looks the zone up for every day. The times must be equal as values, Location included.
func sameDays(t *testing.T, from time.Time, span, step int) {
	t.Helper()
	i := Interval{from, shiftDays(from, span)}
	got, err := i.Days(step)
	if err != nil {
		t.Fatal(i.Start, i.End, step, err)
	}
	start := StartOfDay(from)
	want := DifferenceInCalendarDays(start, StartOfDay(i.End.In(start.Location())))/step + 1
	if len(got) != want {
		t.Fatal(from.Location(), from, span, step, "length", len(got), want)
	}
	for n, day := range got {
		if w := shiftDays(start, n*step); day != w {
			t.Fatalf("%v: from %v span %d step %d: day %d is %v (%d), want %v (%d)",
				from.Location(), from, span, step, n, day, day.Unix(), w, w.Unix())
		}
	}
}

// around walks the days near t at the start of the day, late in it and at the hours that
// transitions skip and repeat.
func around(t *testing.T, at time.Time) {
	t.Helper()
	year, month, day := at.Date()
	for _, clock := range [][2]int{{0, 0}, {0, 30}, {2, 30}, {12, 0}, {23, 59}} {
		from := time.Date(year, month, day-10, clock[0], clock[1], 0, 123, at.Location())
		sameDays(t, from, 20, 1)
		sameDays(t, from, 20, 3)
	}
}

// diffZone compares random intervals, up to years far past the transition table, and the days
// around transitions: every one that skips or repeats half a day or more, and a few others.
func diffZone(t *testing.T, loc *time.Location, r *rand.Rand) {
	t.Helper()
	for _, years := range [][2]int{{-100, 1900}, {1900, 2040}, {2040, 2600}} {
		from := time.Date(years[0]+r.IntN(years[1]-years[0]), time.Month(1+r.IntN(12)), 1+r.IntN(28),
			r.IntN(24), r.IntN(60), r.IntN(60), r.IntN(1e9), loc)
		sameDays(t, from, 500, 1)
		sameDays(t, from, 3000, 2+r.IntN(40))
		sameDays(t, from, 20000, 100+r.IntN(400))
	}
	var jumps []time.Time
	for at := time.Date(1800, 1, 1, 0, 0, 0, 0, loc); at.Year() < 2045; {
		_, end := at.ZoneBounds()
		if end.IsZero() || !end.After(at) {
			break
		}
		_, before := end.Add(-time.Second).Zone()
		_, after := end.Zone()
		if after-before >= 12*3600 || before-after >= 12*3600 {
			around(t, end)
		} else {
			jumps = append(jumps, end)
		}
		at = end
	}
	for range min(3, len(jumps)) {
		around(t, jumps[r.IntN(len(jumps))])
	}
}

// zonesOf reads every zone of a database. It skips the files that are not zones.
func zonesOf(t *testing.T, db fs.FS) map[string]*time.Location {
	t.Helper()
	zones := map[string]*time.Location{}
	err := fs.WalkDir(db, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || strings.HasPrefix(path, "posix/") || strings.HasPrefix(path, "right/") {
			return err
		}
		data, err := fs.ReadFile(db, path)
		if err != nil {
			return nil // a link that leads nowhere
		}
		if loc, err := time.LoadLocationFromTZData(path, data); err == nil {
			zones[path] = loc
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return zones
}

// database is the zone database of the system, or the one that comes with Go where there is none.
func database(t *testing.T) fs.FS {
	t.Helper()
	if _, err := os.Stat("/usr/share/zoneinfo"); err == nil {
		return os.DirFS("/usr/share/zoneinfo")
	}
	archive, err := zip.OpenReader(os.Getenv("ZONEINFO"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { archive.Close() })
	return archive
}

func TestIntervalDaysMatchEveryZone(t *testing.T) {
	t.Run("database", func(t *testing.T) {
		if testing.Short() {
			t.Skip("walks every zone")
		}
		zones := zonesOf(t, database(t))
		if len(zones) < 300 {
			t.Fatal("only", len(zones), "zones")
		}
		r := rand.New(rand.NewPCG(1, 2))
		for _, zone := range slices.Sorted(maps.Keys(zones)) {
			diffZone(t, zones[zone], r)
		}
	})
	t.Run("fixed", func(t *testing.T) {
		r := rand.New(rand.NewPCG(3, 4))
		for _, loc := range []*time.Location{time.UTC, time.Local, time.FixedZone("x", 14*3600+1), time.FixedZone("", -43200)} {
			diffZone(t, loc, r)
		}
	})
}

// tzif is a zone file with one transition, at which the rule takes over.
func tzif(transition int64, rule string) []byte {
	header := func(times, types, chars uint32) []byte {
		b := append([]byte("TZif2"), make([]byte, 15)...)
		for _, n := range []uint32{0, 0, 0, times, types, chars} {
			b = binary.BigEndian.AppendUint32(b, n)
		}
		return b
	}
	b := append(header(0, 0, 0), header(1, 1, 4)...)
	b = binary.BigEndian.AppendUint64(b, uint64(transition))
	b = append(b, 0)                // the type of the transition
	b = append(b, 0, 0, 0, 0, 0, 0) // offset 0, not daylight saving, name 0
	b = append(b, "LMT\x00"...)
	return append(b, "\n"+rule+"\n"...)
}

// Rules that reach over the turn of a year, and years before 1970, where Go computes the bounds
// of a rule a day off for instants that are not at midnight UTC.
func TestIntervalDaysMatchOddRules(t *testing.T) {
	rules := []string{
		"EST5EDT,M3.2.0,M11.1.0",
		"EST5EDT,0/0,J365/25",
		"<+00>0<+02>-2,0/0,J365/23",
		"AAA-14BBB,J1/-167,J365/167",
		"AAA12BBB,J365/167,J1/-167",
		"<-03>3<-02>,M3.5.0/-2,M10.5.0/-1",
		"IST-1GMT0,M10.5.0,M3.5.0/1",
		"<+1030>-10:30<+11>-11,M10.1.0,M4.1.0",
		"EET-2EEST,M3.4.4/50,M10.4.4/50",
	}
	r := rand.New(rand.NewPCG(5, 6))
	for _, rule := range rules {
		loc, err := time.LoadLocationFromTZData(rule, tzif(-5_000_000_000, rule)) // in 1811
		if err != nil {
			t.Fatal(rule, err)
		}
		for _, year := range []int{1811, 1900, 1968, 1969, 2026, 2400} {
			for _, month := range []time.Month{time.January, time.March, time.October} {
				for _, clock := range []int{0, 1, 12, 23} {
					from := time.Date(year, month, 1+r.IntN(5), clock, 0, 0, 0, loc)
					sameDays(t, from, 420, 1)
				}
			}
			sameDays(t, time.Date(year, 1, 1, 0, 0, 0, 0, loc), 4000, 11)
		}
	}
}

func TestIntervalDaysAtTheEnds(t *testing.T) {
	bangkok, err := time.LoadLocation("Asia/Bangkok")
	if err != nil {
		t.Fatal(err)
	}
	apia, err := time.LoadLocation("Pacific/Apia")
	if err != nil {
		t.Fatal(err)
	}
	for _, loc := range []*time.Location{time.UTC, bangkok, apia} {
		for _, year := range []int{-300_000, 300_000} {
			sameDays(t, time.Date(year, 1, 1, 0, 0, 0, 0, loc), 1000, 1)
		}
		sameDays(t, time.Date(2011, 12, 29, 0, 0, 0, 0, loc), 0, 1)
		sameDays(t, time.Date(2011, 12, 29, 0, 0, 0, 0, loc), 3, 1)
		sameDays(t, time.Date(1, 1, 1, 0, 0, 0, 0, loc), 2000*7, 7)
	}
}

var daysSink []time.Time

func BenchmarkIntervalDays(b *testing.B) {
	for _, zone := range []string{"UTC", "Asia/Bangkok", "America/New_York"} {
		loc, err := time.LoadLocation(zone)
		if err != nil {
			b.Fatal(err)
		}
		for _, c := range []struct{ year, count, step int }{
			{2024, 1, 1}, {2024, 7, 1}, {2024, 31, 1}, {2024, 3650, 1}, {1000, 1_000_000, 1},
			{2024, 100, 7}, {2024, 100, 30}, {2024, 100, 365}, {1000, 1000, 365},
		} {
			from := time.Date(c.year, 1, 15, 0, 0, 0, 0, loc)
			i := Interval{from, from.AddDate(0, 0, (c.count-1)*c.step)}
			b.Run(fmt.Sprintf("%s/%d/n=%d/step=%d", zone, c.year, c.count, c.step), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					daysSink, _ = i.Days(c.step)
				}
			})
		}
	}
}

// Days this close to a transition are shifted one by one, after a look at the zone period.
func BenchmarkIntervalDaysAtTransition(b *testing.B) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		b.Fatal(err)
	}
	from := time.Date(2024, 3, 9, 0, 0, 0, 0, loc)
	for _, count := range []int{1, 3} {
		i := Interval{from, from.AddDate(0, 0, count-1)}
		b.Run(fmt.Sprintf("n=%d", count), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				daysSink, _ = i.Days(1)
			}
		})
	}
}
