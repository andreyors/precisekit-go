package date

import (
	"fmt"
	"math/bits"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/andreyors/precisekit-go/errs"
)

// The functions of this file read the calendar in the Location of their time.Time, the way the
// original reads it in the zone of the host.

// The original cannot hold instants further than this from 1970.
const limitMillis = 8_640_000_000_000_000

func inRange(t time.Time) bool {
	return !t.Before(time.UnixMilli(-limitMillis)) && !t.After(time.UnixMilli(limitMillis))
}

func offsetAt(t time.Time, loc *time.Location) time.Duration {
	_, seconds := t.In(loc).Zone()
	return time.Duration(seconds) * time.Second
}

// resolve returns the instant at which clocks in loc show what wall shows in UTC. Of a repeated
// time it takes the first; a skipped time moves forward by the length of the gap.
func resolve(wall time.Time, loc *time.Location) time.Time {
	before, after := offsetAt(wall.Add(-48*time.Hour), loc), offsetAt(wall.Add(48*time.Hour), loc)
	a, b := wall.Add(-before), wall.Add(-after)
	if offsetAt(b, loc) == after && (offsetAt(a, loc) != before || b.Before(a)) {
		return b.In(loc)
	}
	return a.In(loc)
}

// resolveLast is resolve, but of a repeated time it takes the last.
func resolveLast(wall time.Time, loc *time.Location) time.Time {
	first := resolve(wall, loc)
	after := offsetAt(wall.Add(48*time.Hour), loc)
	if last := wall.Add(-after); last.After(first) && offsetAt(last, loc) == after {
		return last.In(loc)
	}
	return first
}

// onDate keeps the wall-clock time of t on another date. Days and months overflow into the next.
func onDate(t time.Time, year int, month time.Month, day int) time.Time {
	hour, minute, second := t.Clock()
	return resolve(time.Date(year, month, day, hour, minute, second, t.Nanosecond(), time.UTC), t.Location())
}

// atClock keeps the date of t at another wall-clock time.
func atClock(t time.Time, hour, minute, second, nanos int) time.Time {
	year, month, day := t.Date()
	return resolve(time.Date(year, month, day, hour, minute, second, nanos, time.UTC), t.Location())
}

func shiftDays(t time.Time, amount int) time.Time {
	year, month, day := t.Date()
	return onDate(t, year, month, day+amount)
}

// shiftMonths is false when a day it passes through is outside the range of the original: the
// first of the month, the same day of the target month, or the last day of the target month.
func shiftMonths(t time.Time, amount int) (time.Time, bool) {
	day := t.Day()
	year, month, _ := t.Date()
	first := onDate(t, year, month, 1)
	year, month, today := first.Date()
	moved := onDate(first, year, month+time.Month(amount), today)
	year, month, _ = moved.Date()
	last := resolve(time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC), t.Location())
	ok := inRange(first) && inRange(moved) && inRange(last)
	return onDate(moved, year, month, min(day, daysInMonth(year, int(month)))), ok
}

// months is shiftMonths for callers whose result stays between two instants they were given.
func months(t time.Time, amount int) time.Time {
	result, _ := shiftMonths(t, amount)
	return result
}

var errTimeRange = fmt.Errorf("date: result is outside the range of the original: %w", errs.ErrOutOfRange)

// shifted applies shift when amount is small enough to stay computable, and checks the result.
func shifted(t time.Time, amount, limit int, shift func(time.Time, int) (time.Time, bool)) (time.Time, error) {
	if amount > limit || amount < -limit {
		return time.Time{}, errTimeRange
	}
	result, ok := shift(t, amount)
	if !ok || !inRange(result) {
		return time.Time{}, errTimeRange
	}
	return result, nil
}

// Amounts past these leave the range of the original from any instant inside it.
const (
	maxDays   = 300_000_000
	maxMonths = 10_000_000
)

// AddDays returns t amount calendar days later with the same wall-clock time.
func AddDays(t time.Time, amount int) (time.Time, error) {
	return shifted(t, amount, maxDays, func(t time.Time, n int) (time.Time, bool) { return shiftDays(t, n), true })
}

// SubDays returns t amount calendar days earlier.
func SubDays(t time.Time, amount int) (time.Time, error) {
	return AddDays(t, -amount)
}

// AddWeeks returns t amount weeks later.
func AddWeeks(t time.Time, amount int) (time.Time, error) {
	return shifted(t, amount, maxDays/7, func(t time.Time, n int) (time.Time, bool) { return shiftDays(t, 7*n), true })
}

// SubWeeks returns t amount weeks earlier.
func SubWeeks(t time.Time, amount int) (time.Time, error) {
	return AddWeeks(t, -amount)
}

// AddMonths returns t amount calendar months later, clamped to the end of the month.
func AddMonths(t time.Time, amount int) (time.Time, error) {
	return shifted(t, amount, maxMonths, shiftMonths)
}

// SubMonths returns t amount calendar months earlier.
func SubMonths(t time.Time, amount int) (time.Time, error) {
	return AddMonths(t, -amount)
}

// AddYears returns t amount calendar years later, clamping 29 February.
func AddYears(t time.Time, amount int) (time.Time, error) {
	return shifted(t, amount, maxMonths/12, func(t time.Time, n int) (time.Time, bool) { return shiftMonths(t, 12*n) })
}

// SubYears returns t amount calendar years earlier.
func SubYears(t time.Time, amount int) (time.Time, error) {
	return AddYears(t, -amount)
}

// startOfDate returns the first instant of a calendar date in loc. A day past the end of a month
// overflows into the next.
func startOfDate(year int, month time.Month, day int, loc *time.Location) time.Time {
	return resolve(time.Date(year, month, day, 0, 0, 0, 0, time.UTC), loc)
}

// endOfDate returns the last millisecond of a calendar date in loc, or of the day before it when
// clocks skip the whole date.
func endOfDate(year int, month time.Month, day int, loc *time.Location) time.Time {
	wall := time.Date(year, month, day, 23, 59, 59, 999_000_000, time.UTC)
	end := resolveLast(wall, loc)
	if end.Day() != wall.Day() { // the gap reaches past midnight
		jump, _ := end.ZoneBounds()
		return jump.Add(-time.Millisecond)
	}
	return end
}

// StartOfDay returns 00:00:00.000 of the day of t.
func StartOfDay(t time.Time) time.Time {
	year, month, day := t.Date()
	return startOfDate(year, month, day, t.Location())
}

// EndOfDay returns 23:59:59.999 of the day of t, the second time where clocks show it twice.
// Where clocks skip it, the day ends just before they jump.
func EndOfDay(t time.Time) time.Time {
	year, month, day := t.Date()
	return endOfDate(year, month, day, t.Location())
}

// daysIntoWeek counts the days from the latest first up to the day of t.
func daysIntoWeek(t time.Time, first time.Weekday) (int, error) {
	if first < time.Sunday || first > time.Saturday {
		return 0, fmt.Errorf("date: first day of week %d is not from 0 through 6: %w", int(first), errs.ErrInvalidArgValue)
	}
	return (int(t.Weekday()-first) + 7) % 7, nil
}

// StartOfWeek returns the start of the week of t that begins on first.
func StartOfWeek(t time.Time, first time.Weekday) (time.Time, error) {
	into, err := daysIntoWeek(t, first)
	if err != nil {
		return time.Time{}, err
	}
	year, month, day := t.Date()
	return startOfDate(year, month, day-into, t.Location()), nil
}

// EndOfWeek returns the end of the week of t that begins on first.
func EndOfWeek(t time.Time, first time.Weekday) (time.Time, error) {
	into, err := daysIntoWeek(t, first)
	if err != nil {
		return time.Time{}, err
	}
	year, month, day := t.Date()
	return endOfDate(year, month, day-into+6, t.Location()), nil
}

// StartOfISOWeek returns the start of the week of t, Monday to Sunday.
func StartOfISOWeek(t time.Time) time.Time {
	start, _ := StartOfWeek(t, time.Monday)
	return start
}

// EndOfISOWeek returns the end of the week of t, Monday to Sunday.
func EndOfISOWeek(t time.Time) time.Time {
	end, _ := EndOfWeek(t, time.Monday)
	return end
}

// StartOfMonth returns the start of the first day of the month of t.
func StartOfMonth(t time.Time) time.Time {
	year, month, _ := t.Date()
	return startOfDate(year, month, 1, t.Location())
}

// EndOfMonth returns the end of the last day of the month of t.
func EndOfMonth(t time.Time) time.Time {
	year, month, _ := t.Date()
	return endOfDate(year, month+1, 0, t.Location())
}

// StartOfYear returns the start of 1 January of the year of t.
func StartOfYear(t time.Time) time.Time {
	return startOfDate(t.Year(), time.January, 1, t.Location())
}

// EndOfYear returns the last millisecond of the year of t.
func EndOfYear(t time.Time) time.Time {
	return endOfDate(t.Year(), time.December, 31, t.Location())
}

// DaysInMonth returns the number of days in the month of t.
func DaysInMonth(t time.Time) int {
	year, month, _ := t.Date()
	return daysInMonth(year, int(month))
}

// IsLeapYear reports whether t falls in a leap year.
func IsLeapYear(t time.Time) bool {
	year := t.Year()
	return year%400 == 0 || (year%4 == 0 && year%100 != 0)
}

// IsSameDay reports whether b is on the day of a, both read in the Location of a.
func IsSameDay(a, b time.Time) bool {
	return IsSameMonth(a, b) && a.Day() == b.In(a.Location()).Day()
}

// IsSameMonth reports whether b is in the month of a.
func IsSameMonth(a, b time.Time) bool {
	return IsSameYear(a, b) && a.Month() == b.In(a.Location()).Month()
}

// IsSameYear reports whether b is in the year of a.
func IsSameYear(a, b time.Time) bool {
	return a.Year() == b.In(a.Location()).Year()
}

// IsToday reports whether t is on the day of now.
func IsToday(t, now time.Time) bool {
	return IsSameDay(t, now)
}

// IsYesterday reports whether t is on the day before now.
func IsYesterday(t, now time.Time) bool {
	return IsSameDay(t, shiftDays(now.In(t.Location()), -1))
}

// IsTomorrow reports whether t is on the day after now.
func IsTomorrow(t, now time.Time) bool {
	return IsSameDay(t, shiftDays(now.In(t.Location()), 1))
}

func epochDayOf(t time.Time) int {
	year, month, day := t.Date()
	return dayOf(year, int(month), day)
}

// DifferenceInCalendarDays counts the midnights from start to end, negative when end is before
// start. The other differences count in the same direction.
func DifferenceInCalendarDays(start, end time.Time) int {
	return epochDayOf(end.In(start.Location())) - epochDayOf(start)
}

// whole drops the last of count periods when shifting start by all of them passes end. The
// periods count in the direction of sign.
func whole(end, start time.Time, count, sign int, shift func(time.Time, int) time.Time) int {
	if candidate := shift(start, count); sign > 0 && candidate.After(end) || sign < 0 && candidate.Before(end) {
		return count - sign
	}
	return count
}

func signOf(n int) int { return min(max(n, -1), 1) }

// DifferenceInDays counts the whole days from start to end.
func DifferenceInDays(start, end time.Time) int {
	end = end.In(start.Location())
	sign := end.Compare(start)
	if sign == 0 {
		return 0
	}
	days := DifferenceInCalendarDays(start, end)
	return whole(end, start, sign*max(days, -days), sign, shiftDays)
}

// DifferenceInCalendarMonths counts the month boundaries from start to end.
func DifferenceInCalendarMonths(start, end time.Time) int {
	end = end.In(start.Location())
	return (end.Year()-start.Year())*12 + int(end.Month()-start.Month())
}

// DifferenceInMonths counts the whole months from start to end.
func DifferenceInMonths(start, end time.Time) int {
	count := DifferenceInCalendarMonths(start, end)
	return whole(end.In(start.Location()), start, count, signOf(count), months)
}

// DifferenceInYears counts the whole years from start to end.
func DifferenceInYears(start, end time.Time) int {
	end = end.In(start.Location())
	years := end.Year() - start.Year()
	return whole(end, start, years, signOf(years), func(t time.Time, n int) time.Time { return months(t, 12*n) })
}

// Interval is a span of time that includes both ends.
type Interval struct{ Start, End time.Time }

func (i Interval) check() error {
	if i.Start.After(i.End) {
		return fmt.Errorf("date: interval starts after it ends: %w", errs.ErrInvalidArgValue)
	}
	return nil
}

// Contains reports whether t is inside the interval.
func (i Interval) Contains(t time.Time) (bool, error) {
	if err := i.check(); err != nil {
		return false, err
	}
	return !t.Before(i.Start) && !t.After(i.End), nil
}

// Clamp returns t, or the end of the interval that t is beyond.
func (i Interval) Clamp(t time.Time) (time.Time, error) {
	if err := i.check(); err != nil {
		return time.Time{}, err
	}
	switch {
	case t.Before(i.Start):
		return i.Start.In(t.Location()), nil
	case t.After(i.End):
		return i.End.In(t.Location()), nil
	}
	return t, nil
}

// Overlaps reports whether the intervals share time. Intervals that only touch count when
// inclusive is true.
func (i Interval) Overlaps(other Interval, inclusive bool) (bool, error) {
	if err := i.check(); err != nil {
		return false, err
	}
	if err := other.check(); err != nil {
		return false, err
	}
	if inclusive {
		return !i.Start.After(other.End) && !other.Start.After(i.End), nil
	}
	return i.Start.Before(other.End) && other.Start.Before(i.End), nil
}

// MaxDays is the most days that Interval.Days returns.
const MaxDays = 1_000_000

// Days returns the start of every step-th day of the interval.
func (i Interval) Days(step int) ([]time.Time, error) {
	if step < 1 {
		return nil, fmt.Errorf("date: step %d is not positive: %w", step, errs.ErrOutOfRange)
	}
	if err := i.check(); err != nil {
		return nil, err
	}
	start := StartOfDay(i.Start)
	count := DifferenceInCalendarDays(start, StartOfDay(i.End.In(start.Location())))
	count = count/step + 1
	if count > MaxDays {
		return nil, fmt.Errorf("date: interval has %d steps, more than %d: %w", count, MaxDays, errs.ErrOutOfRange)
	}
	days := make([]time.Time, count)
	for n := range days {
		days[n] = shiftDays(start, n*step)
	}
	return days, nil
}

// lazyRegexp compiles pattern on first use, so that importing the package costs nothing.
func lazyRegexp(pattern string) func() *regexp.Regexp {
	return sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(pattern) })
}

var (
	isoBreak  = lazyRegexp(`[T ]`)
	isoUTC    = lazyRegexp(`(?i)[Z ]`)
	isoTail   = lazyRegexp(`^[^Z+-]*([Z+-][^\n\r\x{2028}\x{2029}]*)$`)
	isoYear   = lazyRegexp(`^(?:(\d{4}|[+-]\d{6})|(\d{2}|[+-]\d{4})$)`)
	isoDay    = lazyRegexp(`^-?(?:(\d{3})|(\d{2})(?:-?(\d{2}))?|W(\d{2})(?:-?(\d))?|)$`)
	isoClock  = lazyRegexp(`^(\d{2}(?:[.,]\d*)?)(?::?(\d{2}(?:[.,]\d*)?))?(?::?(\d{2}(?:[.,]\d*)?))?$`)
	isoOffset = lazyRegexp(`^([+-])(\d{2})(?::?(\d{2}))?$`)
)

// number reads an optional field of a date, which counts as 1 when absent.
func number(s string) int {
	if s == "" {
		return 1
	}
	n, _ := strconv.Atoi(s)
	return n
}

// parseDay returns the day since 1970 that text names within year.
func parseDay(text string, year int) (int, bool) {
	m := isoDay().FindStringSubmatch(text)
	if m == nil || text == "-" {
		return 0, false
	}
	leap := year%400 == 0 || (year%4 == 0 && year%100 != 0)
	ordinal, month, day := number(m[1]), number(m[2]), number(m[3])
	if m[4] != "" {
		week, weekday := number(m[4]), number(m[5])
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

// Only this many fraction digits are counted. Later ones only mark that something was cut off,
// so a millisecond that needs them to be complete is lost: 00.00000027777777777777777778
// hours, just over 1 ms, reads as 0.
const (
	fractionDigits = 18
	fractionScale  = 1_000_000_000_000_000_000
)

// parseClock returns the milliseconds since midnight that text names, cut off below one
// millisecond, and whether anything was cut off. It counts in integers: a float loses the
// millisecond of 08.024.
func parseClock(text string) (ms int64, more, ok bool) {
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
func parseOffset(text string) (int64, bool) {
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
func parseISO(s string) (wall int64, offset *int64, ok bool) {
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
	day, ok := parseDay(dateText[len(m[1])+len(m[2]):], year)
	if !ok {
		return 0, nil, false
	}
	wall = int64(day) * 86_400_000
	var more bool
	if timeText != "" {
		clock, cut, ok := parseClock(timeText)
		if !ok {
			return 0, nil, false
		}
		wall, more = wall+clock, cut
	}
	if zoneText != "" {
		ms, ok := parseOffset(zoneText)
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

// ParseISO reads an ISO 8601 date or date and time. Text without an offset is read in loc.
func ParseISO(s string, loc *time.Location) (time.Time, error) {
	wall, offset, ok := parseISO(s)
	if offset != nil {
		wall += *offset
	}
	if ok = ok && wall >= -limitMillis && wall <= limitMillis; ok {
		t := time.UnixMilli(wall).In(loc)
		if offset == nil {
			// The original sets the date on 1970-01-01 and the clock afterwards.
			at := t.UTC()
			year, month, day := at.Date()
			dated := onDate(time.UnixMilli(0).In(loc), year, month, day)
			hour, minute, second := at.Clock()
			t = atClock(dated, hour, minute, second, at.Nanosecond())
		}
		if inRange(t) {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("date: %.40q is not an ISO 8601 date: %w", s, errs.ErrInvalidFormat)
}
