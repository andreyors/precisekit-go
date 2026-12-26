package data

// DateData holds the date names, patterns, calendar and relative time patterns of a locale.
type DateData struct {
	Eras         [2][3]string     // before and after year 1; short, long, narrow
	Months       [2][3][12]string // formatting and standalone; short, long, narrow
	Weekdays     [3][7]string     // from Sunday; short, long, narrow
	TinyWeekdays [7]string        // the two-letter form

	DayPeriods, LowerDayPeriods [2]string // AM and PM
	Weeks                       [2]int    // first weekday, Sunday being 0, and minimal days of week 1

	Calendar string // "gregory", "buddhist" or "persian"
	Digits   string // the ten digits of the style patterns; empty for ASCII
	Minus    string // the sign of a year before 0 in a calendar that shows no era
	// Patterns is indexed by dateStyle and timeStyle: none, full, long, medium, short. A field
	// is a {code}; {W0}, {N0}, {G0} and {P0} pick from the lists below.
	Patterns      [5][5]string
	StyleWeekdays [][7]string
	StyleMonths   [][12]string
	StyleEras     [][2]string
	StylePeriods  [][24]string // by hour

	// Relative holds, for year to second, the past and future patterns of each plural
	// category, "#" standing for the count, which reads as a number of NumberData.
	Relative [7][2][6]string
	// RelativePhrases holds the phrases that replace a pattern when numeric is auto.
	// Negative zero reads like zero.
	RelativePhrases [7]map[string]string
}
