package locale

import (
	"time"
)

// DateOptions configures FormatDate. The zero value formats in English in the Location of the
// time.
type DateOptions struct {
	Locale   string // month, weekday and era names; default en-US
	TimeZone string // zone to read the fields in; default the Location of the time
	// WeekStartsOn and FirstWeekContainsDate (1 to 7, 0 meaning unset) default to the locale.
	WeekStartsOn                 *time.Weekday
	FirstWeekContainsDate        int
	UseAdditionalWeekYearTokens  bool // allow YY and YYYY
	UseAdditionalDayOfYearTokens bool // allow D and DD
}

// IsValidDate reports whether t is in the range the functions of this package accept, about
// 270,000 years around 1970.
func IsValidDate(t time.Time) bool {
	var z0 bool
	return z0
}

// FormatDate formats t with Unicode date tokens such as "yyyy-MM-dd HH:mm" or "EEEE, MMMM do".
// Literal text goes in single quotes. The year is Gregorian in every locale.
func FormatDate(t time.Time, pattern string, options DateOptions) (string, error) {
	var z0 string
	var z1 error
	return z0, z1
}
