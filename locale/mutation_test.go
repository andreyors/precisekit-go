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
