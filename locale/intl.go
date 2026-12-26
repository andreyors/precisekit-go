package locale

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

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

// pluralCategories are those of CLDR, in the order data holds patterns for them.
var pluralCategories = [6]string{"zero", "one", "two", "few", "many", "other"}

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
	locale, err := localeData(cmp.Or(options.Locale, "en-US"))
	if err != nil {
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
	d := &locale.Dates
	if numeric == "auto" {
		if phrase, ok := d.RelativePhrases[unit].Get(strconv.Itoa(int(count))); ok {
			return phrase, nil
		}
	}
	direction := 0
	if !math.Signbit(count) {
		direction = 1
	}
	// The count reads as a number of the locale does, in its digits, grouping and plural form.
	f := numberFormat{data: &locale.Numbers, Options: Options{UseGrouping: "auto"}}
	n := int64(math.Abs(count))
	category := slices.Index(pluralCategories[:], f.plural(operands{i: n}))
	pattern := d.Relative[unit][direction][category]
	return strings.Replace(pattern, "#", f.write(rounded{whole: strconv.FormatInt(n, 10)}), 1), nil
}

// nativeDigits replaces ASCII digits by those of a numbering system, given as its zero or as
// its ten digits, which are consecutive characters; empty leaves text as it is.
func nativeDigits(text, digits string) string {
	if digits == "" {
		return text
	}
	zero, _ := utf8.DecodeRuneInString(digits)
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r - '0' + zero
		}
		return r
	}, text)
}

// The columns of data.ZoneData.Names, followed by the offset styles, which are patterns.
var zoneStyles = []string{"short", "long", "shortGeneric", "longGeneric", "shortOffset", "longOffset"}

// offsetName writes an offset in seconds as the locale does, such as "GMT+7" or, long,
// "GMT+07:00".
func offsetName(z *data.ZoneData, offset int, long bool) string {
	width, negative := 0, 0
	if long {
		width = 1
	}
	if offset < 0 {
		negative, offset = 1, -offset
	}
	hours, minutes, seconds := offset/3600, offset/60%60, offset%60
	shape := 0
	switch {
	case seconds != 0:
		shape = 2
	case minutes != 0 || long:
		shape = 1
	}
	two := func(value int) string { return nativeDigits(padInt(value, 2), z.OffsetDigits) }
	hour := strconv.Itoa(hours)
	if long {
		hour = padInt(hours, 2)
	}
	pattern := z.OffsetPatterns[width][negative][shape]
	var b strings.Builder
	for {
		literal, rest, found := strings.Cut(pattern, "{")
		b.WriteString(literal)
		if !found {
			return b.String()
		}
		switch rest[0] {
		case 'h':
			b.WriteString(nativeDigits(hour, z.OffsetDigits))
		case 'm':
			b.WriteString(two(minutes))
		case 's':
			b.WriteString(two(seconds))
		}
		pattern = rest[2:]
	}
}

// sampled returns the instant of the sampled range whose names unix repeats: after 2128 the
// rules recur, so a year reads as the year of 2101 to 2128 that has the same calendar. The
// table holds what follows the end of 9999 separately.
func sampled(unix int64) int64 {
	const after, beyond = 5_017_593_600, 253_402_300_740 // 2129-01-01 and 9999-12-31T23:59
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
func zoneName(z *data.ZoneData, zone string, unix int64, offset, style int) string {
	long := style%2 == 1
	// Intl knows one zero offset zone, however it is written.
	if offset == 0 && (zone[0] == '+' || zone[0] == '-') {
		zone = "+00:00"
	}
	// The table is keyed in lower case. Lowering into the array, which holds every name,
	// does not allocate.
	var buf [64]byte
	lower := buf[:0]
	for i := range len(zone) {
		c := zone[i]
		if c >= utf8.RuneSelf {
			lower = append(buf[:0], strings.ToLower(zone)...)
			break
		}
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		lower = append(lower, c)
	}
	if i, ok := data.Zones[string(lower)]; ok && style < 4 {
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
			if shown := z.Name(offsets[j+1], style); shown != "" {
				return shown
			}
		}
	}
	return offsetName(z, offset, long)
}

// zoneAt validates a zone, a locale and an instant, and returns the offset in seconds.
func zoneAt(t time.Time, zone, tag string) (*data.Locale, int, error) {
	if _, err := timezone.Location(zone); err != nil {
		return nil, 0, err
	}
	locale, err := localeData(tag)
	if err != nil {
		return nil, 0, err
	}
	offset, err := timezone.Offset(t, zone)
	if err != nil {
		return nil, 0, fmt.Errorf("locale: date out of range: %w", errs.ErrInvalidArgValue)
	}
	return locale, int(offset / time.Second), nil
}

// TimeZoneName returns the name of a zone at t, such as "GMT+7" or "Indochina Time". style is
// "short" (the default when empty), "long", "shortOffset", "longOffset", "shortGeneric" or
// "longGeneric".
func TimeZoneName(t time.Time, zone, locale, style string) (string, error) {
	if err := pick("style", &style, zoneStyles...); err != nil {
		return "", err
	}
	data, offset, err := zoneAt(t, zone, locale)
	if err != nil {
		return "", err
	}
	column := slices.Index(zoneStyles, style)
	return zoneName(&data.Zones, zone, t.Unix(), offset, column), nil
}

// InZoneOptions are the styles of FormatInTimeZone: "full", "long", "medium", "short" or
// empty to leave the part out. Both empty means medium for both.
type InZoneOptions struct {
	DateStyle, TimeStyle string
}

var dateStyles = []string{"", "full", "long", "medium", "short"}

// buddhistYearOffset is added to a Gregorian or Julian year to give the Buddhist one.
const buddhistYearOffset = 543

// FormatInTimeZone formats the instant t as clocks in the zone show it, in the locale's date
// and time styles and in its calendar, which may be the Buddhist or the Persian one.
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
	found, offset, err := zoneAt(t, zone, locale)
	if err != nil {
		return "", err
	}
	millis, err := millisOf(t)
	if err != nil {
		return "", err
	}
	f := fieldsAt(millis, offset, 0)
	day := epochDay(f.year, time.Month(f.month+1), f.date)
	switch found.Dates.Calendar {
	case "buddhist":
		f.year, f.month, f.date = julian(day, f.year, f.month, f.date)
		f.year += buddhistYearOffset
	case "persian":
		f.year, f.month, f.date = persian(day)
	}
	var b strings.Builder
	for pattern := found.Dates.Patterns[date][clock]; pattern != ""; {
		literal, rest, more := strings.Cut(pattern, "{")
		b.WriteString(literal)
		if !more {
			break
		}
		code, after, _ := strings.Cut(rest, "}")
		pattern = after
		if code[0] == 'z' {
			b.WriteString(zoneName(&found.Zones, zone, t.Unix(), offset, len(code)/4))
			continue
		}
		writeStyleField(&b, &found.Dates, code, f)
	}
	return b.String(), nil
}

// writeStyleField writes one {code} of a style pattern, but for the zone, from the fields of the
// calendar of d.
func writeStyleField(b *strings.Builder, d *data.DateData, code string, f fields) {
	number := func(value int) {
		if d.Digits == "" {
			writeInt(b, value, len(code))
			return
		}
		b.WriteString(nativeDigits(padInt(value, len(code)), d.Digits))
	}
	// The second letter of a list code is its index.
	list := func() int {
		index, _ := strconv.Atoi(code[1:])
		return index
	}
	switch code[0] {
	case 'W':
		b.WriteString(d.StyleWeekdays[list()][f.weekday])
		return
	case 'N':
		b.WriteString(d.StyleMonths[list()][f.month])
		return
	case 'G':
		era := 0
		if f.year > 0 {
			era = 1
		}
		b.WriteString(d.StyleEras[list()][era])
		return
	case 'P':
		b.WriteString(d.StylePeriods[list()][f.hours])
		return
	case 'M':
		number(f.month + 1)
		return
	case 'd':
		number(f.date)
		return
	case 'y':
		year, sign := f.year, ""
		switch {
		case d.Calendar == "gregory" && year <= 0:
			year = 1 - year
		case year < 0:
			sign, year = d.Minus, -year
		}
		if code == "yy" {
			year %= 100
		}
		b.WriteString(sign)
		number(year)
		return
	case 'h':
		number(cmp.Or(f.hours%12, 12))
		return
	case 'K':
		number(f.hours % 12)
		return
	case 'H':
		number(f.hours)
		return
	case 'k':
		number(cmp.Or(f.hours, 24))
		return
	case 'm':
		number(f.minutes)
		return
	case 's':
		number(f.seconds)
		return
	}
	panic("locale: unknown pattern field " + code)
}
