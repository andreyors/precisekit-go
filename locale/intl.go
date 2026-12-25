package locale

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/locale/internal/data"
	"github.com/andreyors/precisekit-go/timezone"
)

// RelativeOptions configures FormatRelativeTime.
type RelativeOptions struct {
	Locale  string // default en-US
	Numeric string // "auto" (default) gives "yesterday"; "always" gives "1 day ago"
}

// relativeUnits are the lengths in milliseconds of year, month, week, day, hour, minute and
// second, in the order data holds them.
var relativeUnits = [7]float64{31_557_600_000, 2_629_800_000, 604_800_000, 86_400_000, 3_600_000, 60_000, 1000}

// FormatRelativeTime writes how far t is from now, such as "3 hours ago" or "tomorrow", in
// whole units of the largest one that fits.
func FormatRelativeTime(t, now time.Time, options RelativeOptions) (string, error) {
	then, err := millisOf(t)
	if err != nil {
		return "", err
	}
	reference, err := millisOf(now)
	if err != nil {
		return "", err
	}
	name := options.Locale
	if name == "" {
		name = "en-US"
	}
	found, err := localeData(name)
	if err != nil {
		return "", err
	}
	if name, err = resolve(name); err != nil {
		return "", err
	}
	numeric := options.Numeric
	if err := pick("numeric", &numeric, "auto", "always"); err != nil {
		return "", err
	}
	difference := float64(then) - float64(reference)
	unit := 0
	for unit < len(relativeUnits)-1 && math.Abs(difference) < relativeUnits[unit] {
		unit++
	}
	// Trunc keeps the sign: a negative difference below one unit is -0, which reads as the past.
	count := math.Trunc(difference / relativeUnits[unit])
	if numeric == "auto" {
		if phrase, ok := data.RelativePhrases[name][unit][strconv.Itoa(int(count))]; ok {
			return phrase, nil
		}
	}
	variant := 0
	if math.Abs(count) != 1 {
		variant = 1
	}
	if !math.Signbit(count) {
		variant += 2
	}
	f := &numberFormat{data: &found.Numbers, Options: Options{UseGrouping: "auto"}}
	text := f.write(rounded{whole: strconv.FormatFloat(math.Abs(count), 'f', 0, 64)})
	return strings.Replace(data.Relative[name][unit][variant], "#", text, 1), nil
}

// The columns of data.ZoneNames, followed by the offset styles, which need no data.
var zoneStyles = []string{"short", "long", "shortGeneric", "longGeneric", "shortOffset", "longOffset"}

// offsetName writes an offset in seconds as "GMT+7" or, long, as "GMT+07:00".
func offsetName(offset int, long bool) string {
	sign := "+"
	if offset < 0 {
		sign, offset = "-", -offset
	}
	hours, minutes, seconds := offset/3600, offset/60%60, offset%60
	text := fmt.Sprintf("GMT%s%d", sign, hours)
	if long {
		text = fmt.Sprintf("GMT%s%02d", sign, hours)
	}
	if long || minutes != 0 || seconds != 0 {
		text += fmt.Sprintf(":%02d", minutes)
	}
	if seconds != 0 {
		text += fmt.Sprintf(":%02d", seconds)
	}
	return text
}

// sampled returns the instant of the sampled range whose names unix repeats: after 2128 the
// rules recur, so a year reads as the year of 2101 to 2128 that has the same calendar. The
// table holds what follows the year 9999 separately.
func sampled(unix int64) int64 {
	const after, beyond = 5_017_593_600, 253_402_300_800 // 2129-01-01 and 10000-01-01
	if unix < after || unix >= beyond {
		return unix
	}
	newYear := func(year int) time.Time { return time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC) }
	year := time.Unix(unix, 0).UTC().Year()
	start := newYear(year)
	length := newYear(year + 1).Sub(start)
	like := 2101
	for newYear(like).Weekday() != start.Weekday() || newYear(like+1).Sub(newYear(like)) != length {
		like++
	}
	return newYear(like).Unix() + unix - start.Unix()
}

// zoneName is the name a zone shows at an instant in a column of zoneStyles.
func zoneName(locale, zone string, unix int64, offset, style int) string {
	long := style%2 == 1
	if i, ok := data.Zones[strings.ToLower(zone)]; ok && style < 4 {
		periods := data.ZonePeriods[i]
		unix = sampled(unix)
		// The first period reaches back without bound.
		at := 0
		for at+1 < len(periods) && periods[at+1].From <= unix {
			at++
		}
		offsets := periods[at].Offsets
		for j := 0; j < len(offsets); j += 2 {
			if offsets[j] != offset {
				continue
			}
			column := slices.Index(Supported(), locale)
			if name := data.ZoneNames[offsets[j+1]][column][style]; name != "" {
				return name
			}
		}
	}
	return offsetName(offset, long)
}

// zoneAt validates a zone, a locale and an instant, and returns the offset in seconds.
func zoneAt(t time.Time, zone, locale string) (string, int, error) {
	if _, err := timezone.Location(zone); err != nil {
		return "", 0, err
	}
	name, err := resolve(locale)
	if err != nil {
		return "", 0, err
	}
	offset, err := timezone.Offset(t, zone)
	if err != nil {
		return "", 0, fmt.Errorf("locale: date out of range: %w", errs.ErrInvalidArgValue)
	}
	return name, int(offset / time.Second), nil
}

// TimeZoneName returns the name of a zone at t, such as "GMT+7" or "Indochina Time". style is
// "short" (the default when empty), "long", "shortOffset", "longOffset", "shortGeneric" or
// "longGeneric".
func TimeZoneName(t time.Time, zone, locale, style string) (string, error) {
	if err := pick("style", &style, zoneStyles...); err != nil {
		return "", err
	}
	locale, offset, err := zoneAt(t, zone, locale)
	if err != nil {
		return "", err
	}
	column := slices.Index(zoneStyles, style)
	return zoneName(locale, zone, t.Unix(), offset, column), nil
}

// InZoneOptions are the styles of FormatInTimeZone: "full", "long", "medium", "short" or
// empty to leave the part out. Both empty means medium for both.
type InZoneOptions struct {
	DateStyle, TimeStyle string
}

var dateStyles = []string{"", "full", "long", "medium", "short"}

// thaiYearOffset is added to a Gregorian year to give the Buddhist one of th-TH.
const thaiYearOffset = 543

// FormatInTimeZone formats the instant t as clocks in the zone show it, in the locale's date
// and time styles. th-TH shows the Buddhist year.
func FormatInTimeZone(t time.Time, zone, locale string, options InZoneOptions) (string, error) {
	if options == (InZoneOptions{}) {
		options = InZoneOptions{"medium", "medium"}
	}
	date, clock := slices.Index(dateStyles, options.DateStyle), slices.Index(dateStyles, options.TimeStyle)
	if date < 0 {
		return "", badOption("dateStyle", options.DateStyle)
	}
	if clock < 0 {
		return "", badOption("timeStyle", options.TimeStyle)
	}
	locale, offset, err := zoneAt(t, zone, locale)
	if err != nil {
		return "", err
	}
	millis, err := millisOf(t)
	if err != nil {
		return "", err
	}
	f := fieldsAt(millis, offset, 0)
	if locale == "th-TH" {
		f.year, f.month, f.date = julian(epochDay(f.year, time.Month(f.month+1), f.date), f.year, f.month, f.date)
	}
	var b strings.Builder
	for pattern := data.StylePatterns[locale][date][clock]; pattern != ""; {
		literal, rest, found := strings.Cut(pattern, "{")
		b.WriteString(literal)
		if !found {
			break
		}
		code, after, _ := strings.Cut(rest, "}")
		pattern = after
		b.WriteString(styleField(locale, zone, code, f, t.Unix(), offset))
	}
	return b.String(), nil
}

// gregorianStart is 1582-10-15, the first day of the Gregorian calendar, in days from 1970.
const gregorianStart = -141_427

// julian returns the date of an earlier day in the Julian calendar, which the Buddhist
// calendar of th-TH uses there. Later days keep the Gregorian fields given. month is 0 to 11.
func julian(day, year, month, date int) (int, int, int) {
	if day >= gregorianStart {
		return year, month, date
	}
	floor := func(a, b int) int {
		if a < 0 {
			return -((-a + b - 1) / b)
		}
		return a / b
	}
	c := day + 2_440_588 + 32_082
	d := floor(4*c+3, 1461)
	e := c - floor(1461*d, 4)
	m := (5*e + 2) / 153
	return d - 4800 + m/10, m + 2 - 12*(m/10), e - (153*m+2)/5 + 1
}

// styleField writes one {code} of a style pattern.
func styleField(locale, zone, code string, f fields, unix int64, offset int) string {
	year := f.year
	if locale == "th-TH" {
		year += thaiYearOffset
	} else if year <= 0 {
		year = 1 - year
	}
	two := func(value int) string { return padInt(value, len(code)) }
	switch code[0] {
	case 'W':
		return data.StyleWeekdays[locale][code[1]-'0'][f.weekday]
	case 'N':
		return data.StyleMonths[locale][code[1]-'0'][f.month]
	case 'G':
		return data.Eras[locale][1][short]
	case 'M':
		return two(f.month + 1)
	case 'd':
		return two(f.date)
	case 'y':
		if code == "yy" {
			return padInt(year%100, 2)
		}
		return strconv.Itoa(year)
	case 'h':
		hour := f.hours % 12
		if hour == 0 {
			hour = 12
		}
		return two(hour)
	case 'H':
		return two(f.hours)
	case 'm':
		return two(f.minutes)
	case 's':
		return two(f.seconds)
	case 'a':
		return data.DayPeriods[locale][f.hours/12]
	case 'z':
		style := 0
		if code == "zzzz" {
			style = 1
		}
		return zoneName(locale, zone, unix, offset, style)
	}
	panic("locale: unknown pattern field " + code)
}
