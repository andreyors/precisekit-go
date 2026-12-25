package locale

import (
	"strings"
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/errs"
)

// TestJulianCalendar walks every day up to the Gregorian reform, past 4800 BC where the
// arithmetic turns negative: each day follows the one before in the Julian calendar.
func TestJulianCalendar(t *testing.T) {
	year, month, date := julian(gregorianStart-1, 0, 0, 0)
	if year != 1582 || month != 9 || date != 4 {
		t.Fatalf("the day before the reform is %d-%d-%d, want 1582-10-4 (month from 0: 9)", year, month, date)
	}
	lengths := [12]int{31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}
	y, m, d := julian(-3_000_000, 0, 0, 0)
	for day := -3_000_000 + 1; day < gregorianStart; day++ {
		last := lengths[m]
		if m == 1 && y%4 == 0 {
			last++
		}
		if d++; d > last {
			d = 1
			if m++; m == 12 {
				m, y = 0, y+1
			}
		}
		gy, gm, gd := julian(day, 0, 0, 0)
		if gy != y || gm != m || gd != d {
			t.Fatalf("day %d is %d-%d-%d, want %d-%d-%d", day, gy, gm, gd, y, m, d)
		}
	}
}

// TestLongestInput pins the length past which text is not read at all.
func TestLongestInput(t *testing.T) {
	_, err := ParseNumber(strings.Repeat("1", 600_100), "en-US")
	wantErr(t, err, errs.ErrOverflow)
	_, err = ParseNumber(strings.Repeat("1", 600_101), "en-US")
	wantErr(t, err, errs.ErrOutOfRange)
}

// TestZoneOneMinuteWest keeps the sign of the smallest offset west of Greenwich.
func TestZoneOneMinuteWest(t *testing.T) {
	at := time.Date(2026, time.May, 3, 12, 0, 0, 0, time.UTC).In(time.FixedZone("west", -60))
	got, err := FormatDate(at, "xxx", DateOptions{})
	want(t, got, err, "-00:01")
}

// TestParseLengthLimit counts UTF-16 units, as the original does: an input of exactly the
// limit is read, however many bytes it takes.
func TestParseLengthLimit(t *testing.T) {
	text := "-฿11" + strings.Repeat(",111", 150_024)
	_, err := ParseCurrency(text, "th-TH", CurrencyInput{Currency: "THB"})
	wantErr(t, err, errs.ErrOverflow)
}

// TestLaterYearsRepeat: past the sampled range an instant is read as the same day and time of
// a year from 2101 to 2128 with the same calendar. The 400 years hold every calendar.
func TestLaterYearsRepeat(t *testing.T) {
	for year := 2129; year < 2529; year++ {
		for _, at := range []time.Time{
			time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC),
			time.Date(year, time.December, 31, 23, 0, 0, 0, time.UTC),
		} {
			got := time.Unix(sampled(at.Unix()), 0).UTC()
			if got.Year() < 2101 || got.Year() > 2128 || got.Weekday() != at.Weekday() ||
				got.YearDay() != at.YearDay() || got.Month() != at.Month() || got.Hour() != at.Hour() {
				t.Fatalf("%v is read as %v", at, got)
			}
		}
	}
	last := time.Date(2128, time.December, 31, 23, 59, 59, 0, time.UTC).Unix()
	if got := sampled(last); got != last {
		t.Fatalf("the last sampled instant is read as %d", got)
	}
}

// TestSmallestDurationPart: a part below 1e-300000 is zero, the one above it still counts
// towards the rounding.
func TestSmallestDurationPart(t *testing.T) {
	for zeros, expected := range map[int]time.Duration{299_999: time.Millisecond, 300_000: 0} {
		got, err := ParseDuration("0.4" + strings.Repeat("9", zeros) + "ms 0." + strings.Repeat("0", zeros) + "1ms")
		want(t, got, err, expected)
	}
}
