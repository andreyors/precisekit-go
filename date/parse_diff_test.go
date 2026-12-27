package date

import (
	"math/bits"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// The patterns and the readers built on them that the hand-written readers of local.go
// replaced, kept as their specification.

func regexpOf(pattern string) func() *regexp.Regexp {
	return sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(pattern) })
}

var (
	isoBreak  = regexpOf(`[T ]`)
	isoUTC    = regexpOf(`(?i)[Z ]`)
	isoTail   = regexpOf(`^[^Z+-]*([Z+-][^\n\r\x{2028}\x{2029}]*)$`)
	isoYear   = regexpOf(`^(?:(\d{4}|[+-]\d{6})|(\d{2}|[+-]\d{4})$)`)
	isoDay    = regexpOf(`^-?(?:(\d{3})|(\d{2})(?:-?(\d{2}))?|W(\d{2})(?:-?(\d))?|)$`)
	isoClock  = regexpOf(`^(\d{2}(?:[.,]\d*)?)(?::?(\d{2}(?:[.,]\d*)?))?(?::?(\d{2}(?:[.,]\d*)?))?$`)
	isoOffset = regexpOf(`^([+-])(\d{2})(?::?(\d{2}))?$`)
)

// number reads an optional field of a date, which counts as 1 when absent.
func regexpNumber(s string) int {
	if s == "" {
		return 1
	}
	n, _ := strconv.Atoi(s)
	return n
}

// parseDay returns the day since 1970 that text names within year.
func regexpParseDay(text string, year int) (int, bool) {
	m := isoDay().FindStringSubmatch(text)
	if m == nil || text == "-" {
		return 0, false
	}
	leap := year%400 == 0 || (year%4 == 0 && year%100 != 0)
	ordinal, month, day := regexpNumber(m[1]), regexpNumber(m[2]), regexpNumber(m[3])
	if m[4] != "" {
		week, weekday := regexpNumber(m[4]), regexpNumber(m[5])
		// 28 December is always in the last week of its year.
		_, weeks := time.Date(year, time.December, 28, 0, 0, 0, 0, time.UTC).ISOWeek()
		if week < 1 || week > weeks || weekday < 1 || weekday > 7 {
			return 0, false
		}
		fourth := dayOf(year, 1, 4)
		monday := int(weekdayOf(fourth))
		if monday == 0 {
			monday = 7
		}
		return fourth + (week-1)*7 + weekday - monday, true
	}
	length := 365
	if leap {
		length = 366
	}
	if month < 1 || month > 12 || day < 1 || day > daysInMonth(year, month) || ordinal < 1 || ordinal > length {
		return 0, false
	}
	return dayOf(year, month, max(ordinal, day)), true
}

// parseClock returns the milliseconds since midnight that text names, cut off below one
// millisecond, and whether anything was cut off. It counts in integers: a float loses the
// millisecond of 08.024.
func regexpParseClock(text string) (ms int64, more, ok bool) {
	m := isoClock().FindStringSubmatch(text)
	if m == nil {
		return 0, false, false
	}
	var whole [3]int
	var rest uint64 // parts of fractionScale of a millisecond
	tail := false   // a digit that is not zero follows those counted
	for i, unit := range [...]uint64{3_600_000, 60_000, 1000} {
		integer, fraction, _ := strings.Cut(strings.Replace(m[i+1], ",", ".", 1), ".")
		whole[i], _ = strconv.Atoi(integer) // absent is 0
		ms += int64(whole[i]) * int64(unit)
		var scaled uint64
		for n := range fractionDigits {
			scaled *= 10
			if n < len(fraction) {
				scaled += uint64(fraction[n] - '0')
			}
		}
		if len(fraction) > fractionDigits {
			tail = tail || strings.Trim(fraction[fractionDigits:], "0") != ""
		}
		high, low := bits.Mul64(scaled, unit)
		quotient, remainder := bits.Div64(high, low, fractionScale)
		ms += int64(quotient)
		if rest += remainder; rest >= fractionScale {
			rest -= fractionScale
			ms++
		}
	}
	hours, minutes, seconds := whole[0], whole[1], whole[2]
	more = rest > 0 || tail
	// 24:00 is the end of the day; nothing lies beyond it.
	ok = seconds < 60 && minutes < 60 && (hours < 24 || ms == 24*3_600_000 && !more)
	return ms, more, ok
}

// parseOffset returns the milliseconds to add to reach UTC. It refuses text that is
// neither Z nor an offset.
func regexpParseOffset(text string) (int64, bool) {
	if text == "Z" {
		return 0, true
	}
	m := isoOffset().FindStringSubmatch(text)
	if m == nil {
		return 0, false
	}
	hours, _ := strconv.Atoi(m[2])
	minutes, _ := strconv.Atoi(m[3]) // absent is 0
	ms := int64(hours)*3_600_000 + int64(minutes)*60_000
	if m[1] == "+" {
		ms = -ms
	}
	return ms, hours <= 23 && minutes <= 59
}

// parseISO splits s and reads it. offset is nil for text that names no zone.
func regexpParseISO(s string) (wall int64, offset *int64, ok bool) {
	pieces := isoBreak().Split(s, -1)
	if len(pieces) > 2 || strings.Contains(pieces[0], ":") {
		return 0, nil, false
	}
	dateText, timeText := pieces[0], ""
	if len(pieces) == 2 {
		timeText = pieces[1]
	}
	if at := isoUTC().FindStringIndex(dateText); at != nil {
		dateText = dateText[:at[0]]
		timeText = s[len(dateText):]
	}
	zoneText := ""
	if m := isoTail().FindStringSubmatch(timeText); m != nil {
		zoneText = m[1]
		timeText = strings.Replace(timeText, zoneText, "", 1)
	}
	m := isoYear().FindStringSubmatch(dateText)
	if m == nil {
		return 0, nil, false
	}
	var year int
	if m[1] != "" {
		year, _ = strconv.Atoi(m[1])
	} else {
		century, _ := strconv.Atoi(m[2])
		year = century * 100
	}
	day, ok := regexpParseDay(dateText[len(m[1])+len(m[2]):], year)
	if !ok {
		return 0, nil, false
	}
	wall = int64(day) * 86_400_000
	var more bool
	if timeText != "" {
		clock, cut, ok := regexpParseClock(timeText)
		if !ok {
			return 0, nil, false
		}
		wall, more = wall+clock, cut
	}
	if zoneText != "" {
		ms, ok := regexpParseOffset(zoneText)
		if !ok {
			return 0, nil, false
		}
		offset = &ms
	}
	// The original cuts what lies below a millisecond toward 1970.
	total := wall
	if offset != nil {
		total += *offset
	}
	if more && total < 0 {
		wall++
	}
	return wall, offset, true
}

func sameISO(t *testing.T, s string) {
	t.Helper()
	wall, offset, zoned, ok := parseISO(s)
	wantWall, wantOffset, wantOK := regexpParseISO(s)
	var want int64
	if wantOffset != nil {
		want = *wantOffset
	}
	if wall != wantWall || ok != wantOK || zoned != (wantOffset != nil) || offset != want {
		t.Fatalf("parseISO(%q) = %d, %d, %v, %v, want %d, %d, %v, %v",
			s, wall, offset, zoned, ok, wantWall, want, wantOffset != nil, wantOK)
	}
}

func sameClock(t *testing.T, s string) {
	t.Helper()
	ms, more, ok := parseClock(s)
	wantMS, wantMore, wantOK := regexpParseClock(s)
	if ms != wantMS || more != wantMore || ok != wantOK {
		t.Fatalf("parseClock(%q) = %d, %v, %v, want %d, %v, %v", s, ms, more, ok, wantMS, wantMore, wantOK)
	}
}

// words calls f with every string of up to length pieces of the alphabet.
func words(alphabet []string, length int, prefix string, f func(string)) {
	f(prefix)
	if length == 0 {
		return
	}
	for _, c := range alphabet {
		words(alphabet, length-1, prefix+c, f)
	}
}

func TestISOReadersAgainstPatterns(t *testing.T) {
	t.Run("given every short clock text, then the readers agree with the patterns", func(t *testing.T) {
		words([]string{"0", "12", "5", "99", ".", ",", ":", "x"}, 7, "", func(s string) { sameClock(t, s) })
	})
	t.Run("given every short date and zone, then the readers agree with the patterns", func(t *testing.T) {
		words([]string{"2024", "02", "1", "-", "+", "W", "T", " ", "Z"}, 6, "", func(s string) { sameISO(t, s) })
		words([]string{"0", "07", "24", "60", ":", "+", "-", "Z", "z", "\n", "\u2028"}, 5, "", func(s string) {
			sameISO(t, "2024-06-15T12"+s)
			ms, ok := parseOffset(s)
			wantMS, wantOK := regexpParseOffset(s)
			if ok != wantOK || ok && ms != wantMS {
				t.Fatalf("parseOffset(%q) = %d, %v, want %d, %v", s, ms, ok, wantMS, wantOK)
			}
		})
	})
	t.Run("given every short mix of breaks, zones and line ends, then the readers agree with the patterns", func(t *testing.T) {
		words([]string{"2024", "-06", "-15", "T", " ", "Z", "z", ":", "+07", "00", "\n", "\u2029", "\xe2\x80"}, 5, "",
			func(s string) { sameISO(t, s) })
	})
}

func FuzzISOReaders(f *testing.F) {
	for _, s := range []string{"2024-06-15T12:34:56.789Z", "+002024W246 1234,5-07:00", "20240615T123456123456+0700", "24.000000", "12.345656:00",
		"-000000-01-01Z", "-0001 12", "20Z", "2024-06-15Zz", "2024-06-15z", "2024:Z", "2024-06-15T12+07:00\u2028", "2024-06-15T12Z\xe2\x80", "2024-06-15T12 T"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		sameISO(t, s)
		sameClock(t, s)
	})
}
