package locale

import (
	"cmp"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/locale/internal/data"
	"github.com/andreyors/precisekit-go/timezone"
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

// The original cannot hold instants further than this from 1970.
const limitMillis = 8_640_000_000_000_000

// IsValidDate reports whether t is in the range the functions of this package accept, about
// 270,000 years around 1970.
func IsValidDate(t time.Time) bool {
	return !t.Before(time.UnixMilli(-limitMillis)) && !t.After(time.UnixMilli(limitMillis))
}

// millisOf returns t as the original holds a date: in whole milliseconds.
func millisOf(t time.Time) (int64, error) {
	if !IsValidDate(t) {
		return 0, fmt.Errorf("locale: date out of range: %w", errs.ErrInvalidArgValue)
	}
	return t.UnixMilli(), nil
}

const daySeconds = 86_400

// epochDay is the number of days from 1970-01-01; day may overflow its month.
func epochDay(year int, month time.Month, day int) int {
	// Midnight UTC is a whole number of days, before 1970 too.
	return int(time.Date(year, month, day, 0, 0, 0, 0, time.UTC).Unix() / daySeconds)
}

func weekdayOf(day int) int { return ((day+4)%7 + 7) % 7 }

// startOfWeek is the first day of the week that day falls in.
func startOfWeek(day, first int) int {
	weekday := weekdayOf(day)
	if weekday < first {
		day -= 7
	}
	return day - weekday + first
}

// weeks says which day starts a week and which day of January is always in week 1.
type weeks struct{ first, contains int }

// year is the week-numbering year of a day of the calendar year.
func (w weeks) year(year, day int) int {
	for candidate := year + 1; candidate >= year; candidate-- {
		if day >= startOfWeek(epochDay(candidate, time.January, w.contains), w.first) {
			return candidate
		}
	}
	return year - 1
}

// number is the week of the week-numbering year, from 1.
func (w weeks) number(year, day int) int {
	start := startOfWeek(epochDay(w.year(year, day), time.January, w.contains), w.first)
	return (startOfWeek(day, w.first)-start)/7 + 1
}

var isoWeeks = weeks{first: 1, contains: 4}

// fields are the calendar fields of an instant as one zone shows it.
type fields struct {
	year                                       int
	month, date, hours, minutes, seconds, msec int // month counts from 0
	weekday                                    int
	offset                                     int // whole minutes to add to local time to get UTC
	millis                                     int64
}

// fieldsAt reads the fields at an instant where local time is ahead seconds ahead of UTC.
func fieldsAt(millis int64, ahead, offset int) fields {
	shifted := time.UnixMilli(millis + int64(ahead)*1000).UTC()
	year, month, day := shifted.Date()
	hours, minutes, seconds := shifted.Clock()
	return fields{year, int(month) - 1, day, hours, minutes, seconds, shifted.Nanosecond() / 1e6, int(shifted.Weekday()), offset, millis}
}

func dateFields(t time.Time, zone string) (fields, error) {
	millis, err := millisOf(t)
	if err != nil {
		return fields{}, err
	}
	if zone == "" {
		_, ahead := t.Zone()
		return wholeMinuteFields(millis, ahead), nil
	}
	offset, err := timezone.Offset(t, zone)
	if err != nil {
		return fields{}, err
	}
	return wholeMinuteFields(millis, int(offset/time.Second)), nil
}

// wholeMinuteFields reads the fields with the offset in whole minutes, as
// Date.getTimezoneOffset gives it: the seconds of local mean time are left out.
func wholeMinuteFields(millis int64, ahead int) fields {
	return fieldsAt(millis, ahead, -ahead/60)
}

// jsNumber writes a non-negative number as JavaScript does.
func jsNumber(v float64) string {
	switch {
	case math.IsInf(v, 1):
		return "Infinity"
	case v >= 1e21:
		return strconv.FormatFloat(v, 'e', -1, 64)
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// pad writes value with at least length characters before the sign is added.
func pad(value float64, length int) string {
	text := jsNumber(math.Abs(value))
	text = strings.Repeat("0", max(0, length-len(text))) + text
	if value < 0 {
		return "-" + text
	}
	return text
}

func padInt(value, length int) string { return pad(float64(value), length) }

// zoneSign is the sign of the zone for an offset in minutes west of Greenwich.
func zoneSign(offset int) string {
	if offset > 0 {
		return "-"
	}
	return "+"
}

func zoneShort(offset int) string {
	absolute := max(offset, -offset)
	hours, minutes := strconv.Itoa(absolute/60), absolute%60
	if minutes == 0 {
		return zoneSign(offset) + hours
	}
	return zoneSign(offset) + hours + ":" + padInt(minutes, 2)
}

func zoneFull(offset int, delimiter string) string {
	absolute := max(offset, -offset)
	return zoneSign(offset) + padInt(absolute/60, 2) + delimiter + padInt(absolute%60, 2)
}

// isoZone is the text of the tokens x and X.
func isoZone(offset, length int) string {
	switch {
	case length == 1 && offset%60 == 0:
		return zoneSign(offset) + padInt(max(offset, -offset)/60, 2)
	case length == 1 || length == 2 || length == 4:
		return zoneFull(offset, "")
	}
	return zoneFull(offset, ":")
}

// quoted returns the end of the quoted literal that starts before at.
func quoted(pattern string, at int) int {
	if at < len(pattern) && pattern[at] == '\'' {
		return at + 1
	}
	for at < len(pattern) {
		c := pattern[at]
		at++
		if c != '\'' {
			continue
		}
		if at >= len(pattern) || pattern[at] != '\'' {
			break
		}
		at++
	}
	return at
}

func isWord(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c|0x20 >= 'a' && c|0x20 <= 'z'
}

// run returns the end of the run of c that starts at at.
func run(pattern string, at int, c byte) int {
	for at < len(pattern) && pattern[at] == c {
		at++
	}
	return at
}

// tokenize splits a pattern into quoted literals, runs of a letter and single bytes. With long
// set, only P and p runs are grouped.
func tokenize(pattern string, long bool) []string {
	var pieces []string
	for at := 0; at < len(pattern); {
		start := at
		c := pattern[at]
		at++
		switch {
		case c == '\'':
			at = quoted(pattern, at)
		case long && (c == 'P' || c == 'p'):
			at = run(pattern, at, c)
			if c == 'P' {
				at = run(pattern, at, 'p')
			}
		case !long && strings.IndexByte("yYQqMLwIdDecihHKkms", c) >= 0 && at < len(pattern) && pattern[at] == 'o':
			at++
		case !long && isWord(c):
			at = run(pattern, at, c)
		case c == '\n' || c == '\r':
			continue
		case strings.HasPrefix(pattern[start:], "\u2028") || strings.HasPrefix(pattern[start:], "\u2029"):
			at = start + len("\u2028")
			continue
		}
		pieces = append(pieces, pattern[start:at])
	}
	return pieces
}

// The long formats of P and p. They are English in every locale.
var (
	longDates     = [4]string{"MM/dd/yyyy", "MMM d, y", "MMMM do, y", "EEEE, MMMM do, y"}
	longTimes     = [4]string{"h:mm a", "h:mm:ss a", "h:mm:ss a z", "h:mm:ss a zzzz"}
	longDateTimes = [4]string{"{{date}}, {{time}}", "{{date}}, {{time}}", "{{date}} 'at' {{time}}", "{{date}} 'at' {{time}}"}
)

// expandLong replaces a P, p or Pp token by the pattern it stands for.
func expandLong(token string) string {
	width := func(count int) int { return min(count, 4) - 1 }
	if token[0] == 'p' {
		return longTimes[width(len(token))]
	}
	at := strings.IndexByte(token, 'p')
	if at < 0 {
		return longDates[width(len(token))]
	}
	text := strings.Replace(longDateTimes[width(at)], "{{date}}", longDates[width(at)], 1)
	return strings.Replace(text, "{{time}}", longTimes[width(len(token)-at)], 1)
}

// FormatDate formats t with Unicode date tokens such as "yyyy-MM-dd HH:mm" or "EEEE, MMMM do".
// Literal text goes in single quotes. The year is Gregorian in every locale.
func FormatDate(t time.Time, pattern string, options DateOptions) (string, error) {
	name, err := resolve(cmp.Or(options.Locale, "en-US"))
	if err != nil {
		return "", err
	}
	f, err := dateFields(t, options.TimeZone)
	if err != nil {
		return "", err
	}
	w := weeks{first: 0, contains: 1}
	if name != "en-US" {
		w = weeks{data.Weeks[name][0], data.Weeks[name][1]}
	}
	if options.WeekStartsOn != nil {
		w.first = int(*options.WeekStartsOn)
	}
	w.contains = cmp.Or(options.FirstWeekContainsDate, w.contains)
	if w.first < 0 || w.first > 6 {
		return "", outOfRange("weekStartsOn must be between 0 and 6")
	}
	if w.contains < 1 || w.contains > 7 {
		return "", outOfRange("firstWeekContainsDate must be between 1 and 7")
	}

	var expanded strings.Builder
	for _, piece := range tokenize(pattern, true) {
		if piece[0] == 'P' || piece[0] == 'p' {
			piece = expandLong(piece)
		}
		expanded.WriteString(piece)
	}
	pieces := tokenize(expanded.String(), false)
	for _, piece := range pieces {
		if isWord(piece[0]) && piece[0] > '9' && piece[0] != '_' && !strings.Contains("GyYuRQqMLwIdDEeciabBhHKkmsSXxOztT", piece[:1]) {
			return "", badOption("format token", piece[:1])
		}
	}

	r := renderer{fields: f, weeks: w, names: names{name}}
	var b strings.Builder
	for _, piece := range pieces {
		switch {
		case piece == "''":
			b.WriteByte('\'')
		case piece[0] == '\'':
			text := piece[1:]
			if len(piece) > 1 {
				text = strings.TrimSuffix(text, "'")
			}
			b.WriteString(strings.ReplaceAll(text, "''", "'"))
		case !isWord(piece[0]) || piece[0] <= '9' || piece[0] == '_':
			b.WriteString(piece)
		case !options.UseAdditionalWeekYearTokens && (piece == "YY" || piece == "YYYY"):
			return "", badOption("format token (use y for years, or allow week years)", piece)
		case !options.UseAdditionalDayOfYearTokens && (piece == "D" || piece == "DD"):
			return "", badOption("format token (use d for days, or allow days of the year)", piece)
		default:
			b.WriteString(r.render(piece))
		}
	}
	return b.String(), nil
}

// renderer writes the tokens of one instant.
type renderer struct {
	fields
	weeks weeks
	names names
}

// Name widths, as data orders them.
const (
	short = iota
	wide
	narrow
	tiny // the two-letter weekday of EEEEEE
)

// widthOf maps the length of a token; longer runs than documented are wide.
func widthOf(length int) int {
	switch {
	case length <= 3:
		return short
	case length == 5:
		return narrow
	}
	return wide
}

func (r renderer) render(token string) string {
	letter, length := token[0], len(token)
	ordinalToken := length == 2 && token[1] == 'o'
	// numeric writes a value as digits or, for the o tokens, as an ordinal.
	numeric := func(value int) string {
		if ordinalToken {
			return r.names.ordinal(value)
		}
		return padInt(value, length)
	}
	day := epochDay(r.year, time.Month(r.month+1), r.date)
	eraYear := r.year
	if eraYear <= 0 {
		eraYear = 1 - eraYear
	}
	weekday := func() string {
		width := widthOf(length)
		if length == 6 {
			width = tiny
		}
		return r.names.weekday(r.weekday, width)
	}
	switch letter {
	case 'G':
		era := 0
		if r.year > 0 {
			era = 1
		}
		return r.names.era(era, widthOf(length))
	case 'y':
		if token == "yy" {
			return padInt(eraYear%100, length)
		}
		return numeric(eraYear)
	case 'Y':
		year := r.weeks.year(r.year, day)
		if year <= 0 {
			year = 1 - year
		}
		if token == "YY" {
			return padInt(year%100, 2)
		}
		return numeric(year)
	case 'R':
		return padInt(isoWeeks.year(r.year, day), length)
	case 'u':
		return padInt(r.year, length)
	case 'Q', 'q':
		quarter := r.month/3 + 1
		if ordinalToken || length <= 2 {
			return numeric(quarter)
		}
		return r.names.quarter(quarter, widthOf(length))
	case 'M', 'L':
		if ordinalToken || length <= 2 {
			return numeric(r.month + 1)
		}
		return r.names.month(r.month, widthOf(length), letter == 'L')
	case 'w':
		return numeric(r.weeks.number(r.year, day))
	case 'I':
		return numeric(isoWeeks.number(r.year, day))
	case 'd':
		return numeric(r.date)
	case 'D':
		return numeric(day - epochDay(r.year, time.January, 1) + 1)
	case 'E':
		return weekday()
	case 'i':
		if ordinalToken || length <= 2 {
			return numeric(cmp.Or(r.weekday, 7))
		}
		return weekday()
	case 'e', 'c':
		if ordinalToken || length <= 2 {
			return numeric(cmp.Or((r.weekday-r.weeks.first+8)%7, 7))
		}
		return weekday()
	case 'a', 'b', 'B':
		return r.period(letter, length)
	case 'h':
		return numeric(cmp.Or(r.hours%12, 12))
	case 'H':
		return numeric(r.hours)
	case 'K':
		return numeric(r.hours % 12)
	case 'k':
		return numeric(cmp.Or(r.hours, 24))
	case 'm':
		return numeric(r.minutes)
	case 's':
		return numeric(r.seconds)
	case 'S':
		// math.Pow is not correctly rounded; parsing is, as JavaScript's power of ten is.
		// Past the float64 range it gives +Inf.
		power, _ := strconv.ParseFloat("1e"+strconv.Itoa(length-3), 64)
		return pad(math.Trunc(float64(r.msec)*power), length)
	case 'X', 'x':
		if letter == 'X' && r.offset == 0 {
			return "Z"
		}
		return isoZone(r.offset, length)
	case 'O', 'z':
		if length >= 4 {
			return "GMT" + zoneFull(r.offset, ":")
		}
		return "GMT" + zoneShort(r.offset)
	case 't':
		return pad(float64(r.millis/1000), length)
	}
	return pad(float64(r.millis), length) // T
}

// period writes the tokens a (AM, PM), b (also noon and midnight) and B (time of day).
func (r renderer) period(letter byte, length int) string {
	period := am
	if r.hours >= 12 {
		period = pm
	}
	switch {
	case letter == 'b' && r.hours == 12:
		period = noon
	case letter == 'b' && r.hours == 0:
		period = midnight
	case letter == 'B':
		switch {
		case r.hours >= 17:
			period = evening
		case r.hours >= 12:
			period = afternoon
		case r.hours >= 4:
			period = morning
		default:
			period = night
		}
		return r.names.dayPeriod(period, widthOf(length))
	}
	switch {
	case length <= 2:
		return r.names.dayPeriod(period, short)
	case length == 3:
		return strings.ToLower(r.names.dayPeriod(period, short))
	case length == 5:
		return r.names.dayPeriod(period, narrow)
	}
	return r.names.dayPeriod(period, wide)
}
