package locale

// floorDiv divides rounding down; b is positive.
func floorDiv(a, b int64) int64 {
	quotient := a / b
	if a%b < 0 {
		quotient--
	}
	return quotient
}

const (
	// gregorianStart is 1582-10-15, the first day of the Gregorian calendar, in days from 1970.
	gregorianStart = -141_427
	// julianEpochDay is the Julian day number of 1970-01-01.
	julianEpochDay = 2_440_588
)

// julian returns the date of an earlier day in the Julian calendar, which the Buddhist
// calendar uses there. Later days keep the Gregorian fields given. month is 0 to 11.
func julian(day, year, month, date int) (int, int, int) {
	if day >= gregorianStart {
		return year, month, date
	}
	c := int64(day) + julianEpochDay + 32_082
	d := floorDiv(4*c+3, 1461)
	e := c - floorDiv(1461*d, 4)
	m := (5*e + 2) / 153
	return int(d - 4800 + m/10), int(m + 2 - 12*(m/10)), int(e - (153*m+2)/5 + 1)
}

// persianEarly are the years that follow one which is leap by the 33-year rule but not in ICU:
// their first day comes a day early.
var persianEarly = map[int64]bool{}

func init() {
	for _, year := range [...]int64{
		1503, 1602, 1635, 1668, 1701, 1734, 1767, 1800, 1833, 1866, 1899, 1932, 1965, 1998, 2031, 2060, 2064, 2097, 2130, 2159,
		2163, 2192, 2196, 2225, 2229, 2258, 2262, 2291, 2295, 2324, 2328, 2357, 2361, 2390, 2394, 2423, 2427, 2456, 2460, 2489,
		2493, 2522, 2526, 2555, 2559, 2588, 2592, 2621, 2625, 2654, 2658, 2687, 2691, 2720, 2724, 2749, 2753, 2757, 2782, 2786,
		2790, 2819, 2823, 2848, 2852, 2856, 2881, 2885, 2889, 2914, 2918, 2922, 2947, 2951, 2955, 2980, 2984, 2988,
	} {
		persianEarly[year] = true
	}
}

// persianStart is the first day of a Persian year, counted from that of year 1.
func persianStart(year int64) int64 {
	start := 365*(year-1) + floorDiv(8*year+21, 33)
	if persianEarly[year] {
		start--
	}
	return start
}

// persian returns the date of a day from 1970 in the Persian calendar, as ICU counts it.
// month is 0 to 11.
func persian(day int) (int, int, int) {
	const epoch = 1_948_320 // the Julian day number of the first day of year 1
	since := int64(day) + julianEpochDay - epoch
	year := 1 + floorDiv(33*since+3, 12_053)
	if since < persianStart(year) {
		year--
	} else if since >= persianStart(year+1) {
		year++
	}
	// The first six months have 31 days, the next five 30.
	inYear := since - persianStart(year)
	month, before := inYear/31, inYear/31*31
	if inYear >= 216 {
		month = (inYear - 6) / 30
		before = month*30 + 6
	}
	return int(year), int(month), int(inYear - before + 1)
}
