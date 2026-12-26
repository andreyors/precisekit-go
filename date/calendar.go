package date

import (
	"fmt"
	"slices"
	"time"

	"github.com/andreyors/precisekit-go/errs"
)

// Calendar tells which days are not business days. The zero Calendar rests on Saturday and
// Sunday and has no holidays.
type Calendar struct {
	// Weekend lists the weekly days of rest. Nil means Saturday and Sunday; an empty slice
	// means none.
	Weekend []time.Weekday
	// Holidays lists dates as YYYY-MM-DD.
	Holidays []string
}

// Days are counted from 1970-01-01.
const (
	minDay  = -719528 // 0000-01-01
	maxDay  = 2932896 // 9999-12-31
	maxSafe = 1<<53 - 1
)

func dayOf(year, month, day int) int {
	return int(time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC).Unix() / 86400)
}

var monthDays = [12]int{31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}

// daysInMonth takes a month from 1 through 12.
func daysInMonth(year, month int) int {
	if month == 2 && year%4 == 0 && (year%100 != 0 || year%400 == 0) {
		return 29
	}
	return monthDays[month-1]
}

func weekdayOf(day int) time.Weekday { return time.Weekday(((day+4)%7 + 7) % 7) }

// fields splits a YYYY-MM-DD date and reports whether it is on the calendar.
func fields(s string) (year, month, day int, ok bool) {
	if len(s) != 10 || s[4] != '-' || s[7] != '-' {
		return 0, 0, 0, false
	}
	var v [3]int
	for i, part := range [...]string{s[:4], s[5:7], s[8:]} {
		for _, c := range []byte(part) {
			if c < '0' || c > '9' {
				return 0, 0, 0, false
			}
			v[i] = v[i]*10 + int(c-'0')
		}
	}
	year, month, day = v[0], v[1], v[2]
	ok = month >= 1 && month <= 12 && day >= 1 && day <= daysInMonth(year, month)
	return year, month, day, ok
}

func parseDate(s string) (int, error) {
	year, month, day, ok := fields(s)
	if !ok {
		return 0, fmt.Errorf("date: %.40q is not a YYYY-MM-DD date: %w", s, errs.ErrInvalidFormat)
	}
	return dayOf(year, month, day), nil
}

var errCalendarRange = fmt.Errorf("date: result outside years 0000 through 9999: %w", errs.ErrOutOfRange)

func formatDay(day int) (string, error) {
	if day < minDay || day > maxDay {
		return "", errCalendarRange
	}
	return dateText(day), nil
}

// dateText writes a day from minDay through maxDay as YYYY-MM-DD.
func dateText(day int) string {
	year, month, dom := time.Unix(int64(day)*86400, 0).UTC().Date()
	return isoDate(year, int(month), dom)
}

// isoDate writes a date of the years 0000 through 9999 as YYYY-MM-DD.
func isoDate(year, month, day int) string {
	b := [10]byte{
		byte('0' + year/1000), byte('0' + year/100%10), byte('0' + year/10%10), byte('0' + year%10), '-',
		byte('0' + month/10), byte('0' + month%10), '-', byte('0' + day/10), byte('0' + day%10),
	}
	return string(b[:])
}

func checkAmount(amount int) error {
	if int64(amount) > maxSafe || int64(amount) < -maxSafe {
		return fmt.Errorf("date: amount %d is not a safe integer: %w", amount, errs.ErrInvalidArgValue)
	}
	return nil
}

// IsValidCalendarDate reports whether s is a Gregorian date as YYYY-MM-DD.
func IsValidCalendarDate(s string) bool {
	_, _, _, ok := fields(s)
	return ok
}

// CompareCalendarDates returns -1, 0 or 1 as a is before, equal to or after b.
func CompareCalendarDates(a, b string) (int, error) {
	d, err := DifferenceInCalendarDateDays(b, a)
	return min(max(d, -1), 1), err
}

// DifferenceInCalendarDateDays returns the number of days from start to end, negative when end
// is before start.
func DifferenceInCalendarDateDays(start, end string) (int, error) {
	a, err := parseDate(start)
	if err != nil {
		return 0, err
	}
	b, err := parseDate(end)
	if err != nil {
		return 0, err
	}
	return b - a, nil
}

// AddCalendarDays returns the date amount days later.
func AddCalendarDays(date string, amount int) (string, error) {
	start, err := parseDate(date)
	if err != nil {
		return "", err
	}
	if err := checkAmount(amount); err != nil {
		return "", err
	}
	return formatDay(start + amount)
}

// SubCalendarDays returns the date amount days earlier.
func SubCalendarDays(date string, amount int) (string, error) {
	if err := checkAmount(amount); err != nil {
		return "", err
	}
	return AddCalendarDays(date, -amount)
}

// AddCalendarMonths returns the date amount months later, clamped to the end of the month.
func AddCalendarMonths(date string, amount int) (string, error) {
	year, month, day, err := split(date, amount)
	if err != nil {
		return "", err
	}
	total := year*12 + month - 1 + amount
	if total < 0 || total > 9999*12+11 {
		return "", errCalendarRange
	}
	return clamped(total/12, total%12+1, day), nil
}

// SubCalendarMonths returns the date amount months earlier, clamped to the end of the month.
func SubCalendarMonths(date string, amount int) (string, error) {
	if err := checkAmount(amount); err != nil {
		return "", err
	}
	return AddCalendarMonths(date, -amount)
}

// AddCalendarYears returns the date amount years later, clamping 29 February.
func AddCalendarYears(date string, amount int) (string, error) {
	year, month, day, err := split(date, amount)
	if err != nil {
		return "", err
	}
	if year+amount < 0 || year+amount > 9999 {
		return "", errCalendarRange
	}
	return clamped(year+amount, month, day), nil
}

// SubCalendarYears returns the date amount years earlier, clamping 29 February.
func SubCalendarYears(date string, amount int) (string, error) {
	if err := checkAmount(amount); err != nil {
		return "", err
	}
	return AddCalendarYears(date, -amount)
}

func split(date string, amount int) (year, month, day int, err error) {
	if _, err = parseDate(date); err != nil {
		return 0, 0, 0, err
	}
	year, month, day, _ = fields(date)
	return year, month, day, checkAmount(amount)
}

func clamped(year, month, day int) string {
	return isoDate(year, month, min(day, daysInMonth(year, month)))
}

// rules is a checked Calendar.
type rules struct {
	rest     [7]bool
	workdays int   // per week
	holidays []int // sorted, unique, none on a day of rest
}

func (c Calendar) rules() (rules, error) {
	r := rules{workdays: 7}
	weekend := c.Weekend
	if weekend == nil {
		weekend = []time.Weekday{time.Sunday, time.Saturday}
	}
	for _, day := range weekend {
		if day < time.Sunday || day > time.Saturday {
			return rules{}, fmt.Errorf("date: weekend day %d is not from 0 through 6: %w", int(day), errs.ErrInvalidArgValue)
		}
		if !r.rest[day] {
			r.rest[day] = true
			r.workdays--
		}
	}
	if r.workdays == 0 {
		return rules{}, fmt.Errorf("date: calendar must contain a working weekday: %w", errs.ErrInvalidArgValue)
	}
	if len(c.Holidays) > 0 {
		r.holidays = make([]int, 0, len(c.Holidays))
	}
	for _, h := range c.Holidays {
		day, err := parseDate(h)
		if err != nil {
			return rules{}, err
		}
		if !r.rest[weekdayOf(day)] {
			r.holidays = append(r.holidays, day)
		}
	}
	slices.Sort(r.holidays)
	r.holidays = slices.Compact(r.holidays)
	return r, nil
}

func (r *rules) business(day int) bool {
	if r.rest[weekdayOf(day)] {
		return false
	}
	_, holiday := slices.BinarySearch(r.holidays, day)
	return !holiday
}

// count returns the number of business days in [start, end), where start <= end.
func (r *rules) count(start, end int) int {
	length := end - start
	total := length / 7 * r.workdays
	for i := range length % 7 {
		if !r.rest[weekdayOf(start+i)] {
			total++
		}
	}
	lo, _ := slices.BinarySearch(r.holidays, start)
	hi, _ := slices.BinarySearch(r.holidays, end)
	return total - (hi - lo)
}

// IsBusinessDay reports whether date is neither a day of rest nor a holiday.
func (c Calendar) IsBusinessDay(date string) (bool, error) {
	r, err := c.rules()
	if err != nil {
		return false, err
	}
	day, err := parseDate(date)
	if err != nil {
		return false, err
	}
	return r.business(day), nil
}

// AddBusinessDays returns the business day amount business days after date, not counting
// date itself. A negative amount goes back; zero returns date.
func (c Calendar) AddBusinessDays(date string, amount int) (string, error) {
	start, err := parseDate(date)
	if err != nil {
		return "", err
	}
	r, err := c.rules()
	if err != nil {
		return "", err
	}
	if err := checkAmount(amount); err != nil {
		return "", err
	}
	if amount == 0 {
		return date, nil
	}
	step, target, available := 1, amount, maxDay-start
	if amount < 0 {
		step, target, available = -1, -amount, start-minDay
	}
	// The smallest distance that holds target business days.
	count := func(distance int) int {
		if step > 0 {
			return r.count(start+1, start+distance+1)
		}
		return r.count(start-distance, start)
	}
	// Where int is 32 bits, negating math.MinInt32 leaves it negative.
	if target < 0 || count(available) < target {
		return "", errCalendarRange
	}
	low, high := 1, available
	for low < high {
		if mid := (low + high) / 2; count(mid) >= target {
			high = mid
		} else {
			low = mid + 1
		}
	}
	return formatDay(start + step*low)
}

// NextBusinessDay returns the first business day after date.
func (c Calendar) NextBusinessDay(date string) (string, error) { return c.AddBusinessDays(date, 1) }

// PreviousBusinessDay returns the last business day before date.
func (c Calendar) PreviousBusinessDay(date string) (string, error) {
	return c.AddBusinessDays(date, -1)
}

// bounds parses both ends of a range and then checks the calendar.
func (c Calendar) bounds(start, end string) (a, b int, r rules, err error) {
	if a, err = parseDate(start); err != nil {
		return 0, 0, rules{}, err
	}
	if b, err = parseDate(end); err != nil {
		return 0, 0, rules{}, err
	}
	r, err = c.rules()
	return a, b, r, err
}

// DifferenceInBusinessDays counts the business days in [start, end). Reversed arguments
// negate the result.
func (c Calendar) DifferenceInBusinessDays(start, end string) (int, error) {
	a, b, r, err := c.bounds(start, end)
	if err != nil {
		return 0, err
	}
	if a <= b {
		return r.count(a, b), nil
	}
	return -r.count(b, a), nil
}

// ListBusinessDays returns the business days in [start, end], none when start is after end.
func (c Calendar) ListBusinessDays(start, end string) ([]string, error) {
	from, to, r, err := c.bounds(start, end)
	if err != nil {
		return nil, err
	}
	if from > to {
		return nil, nil
	}
	count := r.count(from, to+1)
	if count == 0 {
		return nil, nil
	}
	days := make([]string, 0, count)
	for day := from; day <= to; day++ {
		if r.business(day) {
			days = append(days, dateText(day))
		}
	}
	return days, nil
}
