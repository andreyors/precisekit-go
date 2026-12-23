package date

import "time"

// Calendar tells which days are not business days. The zero Calendar rests on Saturday and
// Sunday and has no holidays.
type Calendar struct {
	// Weekend lists the weekly days of rest. Nil means Saturday and Sunday; an empty slice
	// means none.
	Weekend []time.Weekday
	// Holidays lists dates as YYYY-MM-DD.
	Holidays []string
}

// IsValidCalendarDate reports whether s is a Gregorian date as YYYY-MM-DD.
func IsValidCalendarDate(s string) bool { return false }

// CompareCalendarDates returns -1, 0 or 1 as a is before, equal to or after b.
func CompareCalendarDates(a, b string) (int, error) { return 0, nil }

// DifferenceInCalendarDateDays returns the number of days from earlier to later.
func DifferenceInCalendarDateDays(later, earlier string) (int, error) { return 0, nil }

// AddCalendarDays returns the date amount days later.
func AddCalendarDays(date string, amount int) (string, error) { return "", nil }

// SubCalendarDays returns the date amount days earlier.
func SubCalendarDays(date string, amount int) (string, error) { return "", nil }

// AddCalendarMonths returns the date amount months later, clamped to the end of the month.
func AddCalendarMonths(date string, amount int) (string, error) { return "", nil }

// SubCalendarMonths returns the date amount months earlier, clamped to the end of the month.
func SubCalendarMonths(date string, amount int) (string, error) { return "", nil }

// AddCalendarYears returns the date amount years later, clamping 29 February.
func AddCalendarYears(date string, amount int) (string, error) { return "", nil }

// SubCalendarYears returns the date amount years earlier, clamping 29 February.
func SubCalendarYears(date string, amount int) (string, error) { return "", nil }

// IsBusinessDay reports whether date is neither a day of rest nor a holiday.
func (c Calendar) IsBusinessDay(date string) (bool, error) { return false, nil }

// AddBusinessDays returns the business day amount business days after date, not counting
// date itself. A negative amount goes back; zero returns date.
func (c Calendar) AddBusinessDays(date string, amount int) (string, error) { return "", nil }

// NextBusinessDay returns the first business day after date.
func (c Calendar) NextBusinessDay(date string) (string, error) { return "", nil }

// PreviousBusinessDay returns the last business day before date.
func (c Calendar) PreviousBusinessDay(date string) (string, error) { return "", nil }

// DifferenceInBusinessDays counts the business days in [start, end). Reversed arguments
// negate the result.
func (c Calendar) DifferenceInBusinessDays(start, end string) (int, error) { return 0, nil }

// ListBusinessDays returns the business days in [start, end], none when start is after end.
func (c Calendar) ListBusinessDays(start, end string) ([]string, error) { return nil, nil }
