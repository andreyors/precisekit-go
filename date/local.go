package date

import "time"

// AddDays returns t amount calendar days later with the same wall-clock time.
func AddDays(t time.Time, amount int) (time.Time, error) { return time.Time{}, nil }

// SubDays returns t amount calendar days earlier.
func SubDays(t time.Time, amount int) (time.Time, error) { return time.Time{}, nil }

// AddWeeks returns t amount weeks later.
func AddWeeks(t time.Time, amount int) (time.Time, error) { return time.Time{}, nil }

// SubWeeks returns t amount weeks earlier.
func SubWeeks(t time.Time, amount int) (time.Time, error) { return time.Time{}, nil }

// AddMonths returns t amount calendar months later, clamped to the end of the month.
func AddMonths(t time.Time, amount int) (time.Time, error) { return time.Time{}, nil }

// SubMonths returns t amount calendar months earlier.
func SubMonths(t time.Time, amount int) (time.Time, error) { return time.Time{}, nil }

// AddYears returns t amount calendar years later, clamping 29 February.
func AddYears(t time.Time, amount int) (time.Time, error) { return time.Time{}, nil }

// SubYears returns t amount calendar years earlier.
func SubYears(t time.Time, amount int) (time.Time, error) { return time.Time{}, nil }

// StartOfDay returns 00:00:00.000 of the day of t.
func StartOfDay(t time.Time) time.Time { return time.Time{} }

// EndOfDay returns 23:59:59.999 of the day of t.
func EndOfDay(t time.Time) time.Time { return time.Time{} }

// StartOfWeek returns the start of the week of t that begins on first.
func StartOfWeek(t time.Time, first time.Weekday) (time.Time, error) { return time.Time{}, nil }

// EndOfWeek returns the end of the week of t that begins on first.
func EndOfWeek(t time.Time, first time.Weekday) (time.Time, error) { return time.Time{}, nil }

// StartOfISOWeek returns the start of the week of t, Monday to Sunday.
func StartOfISOWeek(t time.Time) time.Time { return time.Time{} }

// EndOfISOWeek returns the end of the week of t, Monday to Sunday.
func EndOfISOWeek(t time.Time) time.Time { return time.Time{} }

// StartOfMonth returns the start of the first day of the month of t.
func StartOfMonth(t time.Time) time.Time { return time.Time{} }

// EndOfMonth returns the end of the last day of the month of t.
func EndOfMonth(t time.Time) time.Time { return time.Time{} }

// StartOfYear returns the start of 1 January of the year of t.
func StartOfYear(t time.Time) time.Time { return time.Time{} }

// EndOfYear returns the last millisecond of the year of t.
func EndOfYear(t time.Time) time.Time { return time.Time{} }

// DaysInMonth returns the number of days in the month of t.
func DaysInMonth(t time.Time) int { return 0 }

// IsLeapYear reports whether t falls in a leap year.
func IsLeapYear(t time.Time) bool { return false }

// IsSameDay reports whether b is on the day of a, both read in the Location of a.
func IsSameDay(a, b time.Time) bool { return false }

// IsSameMonth reports whether b is in the month of a.
func IsSameMonth(a, b time.Time) bool { return false }

// IsSameYear reports whether b is in the year of a.
func IsSameYear(a, b time.Time) bool { return false }

// IsToday reports whether t is on the day of now.
func IsToday(t, now time.Time) bool { return false }

// IsYesterday reports whether t is on the day before now.
func IsYesterday(t, now time.Time) bool { return false }

// IsTomorrow reports whether t is on the day after now.
func IsTomorrow(t, now time.Time) bool { return false }

// DifferenceInCalendarDays counts the midnights between earlier and later.
func DifferenceInCalendarDays(later, earlier time.Time) int { return 0 }

// DifferenceInDays counts the whole days from earlier to later.
func DifferenceInDays(later, earlier time.Time) int { return 0 }

// DifferenceInCalendarMonths counts the month boundaries between earlier and later.
func DifferenceInCalendarMonths(later, earlier time.Time) int { return 0 }

// DifferenceInMonths counts the whole months from earlier to later.
func DifferenceInMonths(later, earlier time.Time) int { return 0 }

// DifferenceInYears counts the whole years from earlier to later.
func DifferenceInYears(later, earlier time.Time) int { return 0 }

// Interval is a span of time that includes both ends.
type Interval struct{ Start, End time.Time }

// Contains reports whether t is inside the interval.
func (i Interval) Contains(t time.Time) (bool, error) { return false, nil }

// Clamp returns t, or the end of the interval that t is beyond.
func (i Interval) Clamp(t time.Time) (time.Time, error) { return time.Time{}, nil }

// Overlaps reports whether the intervals share time. Intervals that only touch count when
// inclusive is true.
func (i Interval) Overlaps(other Interval, inclusive bool) (bool, error) { return false, nil }

// Days returns the start of every step-th day of the interval.
func (i Interval) Days(step int) ([]time.Time, error) { return nil, nil }

// ParseISO reads an ISO 8601 date or date and time. Text without an offset is read in loc.
func ParseISO(s string, loc *time.Location) (time.Time, error) { return time.Time{}, nil }
