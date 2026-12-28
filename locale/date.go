package locale

import (
	"cmp"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/andreyors/precisekit-go/errs"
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

// writeInt writes value as pad does, without the cost of a float.
func writeInt(b *strings.Builder, value, length int) {
	var buf [20]byte
	digits := strconv.AppendInt(buf[:0], int64(value), 10)
	if value < 0 {
		b.WriteByte('-')
		digits = digits[1:]
	}
	for i := len(digits); i < length; i++ {
		b.WriteByte('0')
	}
	b.Write(digits)
}

func padInt(value, length int) string {
	var b strings.Builder
	writeInt(&b, value, length)
	return b.String()
}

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

// nextToken returns the end of the token of a pattern that starts at at: a quoted literal, a
// run of a letter or a single byte. With long set, only P and p runs are grouped.
func nextToken(pattern string, at int, long bool) int {
	c := pattern[at]
	at++
	switch {
	case c == '\'':
		return quoted(pattern, at)
	case long && (c == 'P' || c == 'p'):
		at = run(pattern, at, c)
		if c == 'P' {
			at = run(pattern, at, 'p')
		}
	case !long && strings.IndexByte("yYQqMLwIdDecihHKkms", c) >= 0 && at < len(pattern) && pattern[at] == 'o':
		at++
	case !long && isWord(c):
		at = run(pattern, at, c)
	}
	return at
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

// expand replaces the P, p and Pp tokens of a pattern.
func expand(pattern string) string {
	if strings.IndexByte(pattern, 'P') < 0 && strings.IndexByte(pattern, 'p') < 0 {
		return pattern
	}
	var expanded strings.Builder
	expanded.Grow(len(pattern) + 64)
	for at := 0; at < len(pattern); {
		end := nextToken(pattern, at, true)
		piece := pattern[at:end]
		at = end
		if piece[0] == 'P' || piece[0] == 'p' {
			piece = expandLong(piece)
		}
		expanded.WriteString(piece)
	}
	return expanded.String()
}

// FormatDate formats t with Unicode date tokens such as "yyyy-MM-dd HH:mm" or "EEEE, MMMM do".
// Literal text goes in single quotes. The year is Gregorian in every locale.
func FormatDate(t time.Time, pattern string, options DateOptions) (string, error) {
	locale, err := localeData(cmp.Or(options.Locale, "en-US"))
	if err != nil {
		return "", err
	}
	f, err := dateFields(t, options.TimeZone)
	if err != nil {
		return "", err
	}
	words := names{&locale.Dates, locale.Tag == "en" || locale.Tag == "en-US"}
	w := weeks{first: 0, contains: 1}
	if !words.english {
		w = weeks{words.data.Weeks[0], words.data.Weeks[1]}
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

	pattern = expand(pattern)
	r := renderer{fields: f, weeks: w, names: words}
	var b strings.Builder
	b.Grow(len(pattern) + 24)
	// A token that is not one is reported before one that was not allowed.
	var refused error
	for at := 0; at < len(pattern); {
		end := nextToken(pattern, at, false)
		piece := pattern[at:end]
		at = end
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
		case strings.IndexByte("GyYuRQqMLwIdDEeciabBhHKkmsSXxOztT", piece[0]) < 0:
			return "", badOption("format token", piece[:1])
		case !options.UseAdditionalWeekYearTokens && (piece == "YY" || piece == "YYYY"):
			if refused == nil {
				refused = badOption("format token (use y for years, or allow week years)", piece)
			}
		case !options.UseAdditionalDayOfYearTokens && (piece == "D" || piece == "DD"):
			if refused == nil {
				refused = badOption("format token (use d for days, or allow days of the year)", piece)
			}
		default:
			r.render(&b, piece)
		}
	}
	if refused != nil {
		return "", refused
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

func (r renderer) render(b *strings.Builder, token string) {
	letter, length := token[0], len(token)
	ordinalToken := length == 2 && token[1] == 'o'
	// numeric writes a value as digits or, for the o tokens, as an ordinal.
	numeric := func(value int) {
		if ordinalToken {
			b.WriteString(r.names.ordinal(value))
			return
		}
		writeInt(b, value, length)
	}
	day := epochDay(r.year, time.Month(r.month+1), r.date)
	eraYear := r.year
	if eraYear <= 0 {
		eraYear = 1 - eraYear
	}
	weekday := func() {
		width := widthOf(length)
		if length == 6 {
			width = tiny
		}
		b.WriteString(r.names.weekday(r.weekday, width))
	}
	switch letter {
	case 'G':
		era := 0
		if r.year > 0 {
			era = 1
		}
		b.WriteString(r.names.era(era, widthOf(length)))
		return
	case 'y':
		if token == "yy" {
			writeInt(b, eraYear%100, length)
			return
		}
		numeric(eraYear)
		return
	case 'Y':
		year := r.weeks.year(r.year, day)
		if year <= 0 {
			year = 1 - year
		}
		if token == "YY" {
			writeInt(b, year%100, 2)
			return
		}
		numeric(year)
		return
	case 'R':
		writeInt(b, isoWeeks.year(r.year, day), length)
		return
	case 'u':
		writeInt(b, r.year, length)
		return
	case 'Q', 'q':
		quarter := r.month/3 + 1
		if ordinalToken || length <= 2 {
			numeric(quarter)
			return
		}
		b.WriteString(r.names.quarter(quarter, widthOf(length)))
		return
	case 'M', 'L':
		if ordinalToken || length <= 2 {
			numeric(r.month + 1)
			return
		}
		b.WriteString(r.names.month(r.month, widthOf(length), letter == 'L'))
		return
	case 'w':
		numeric(r.weeks.number(r.year, day))
		return
	case 'I':
		numeric(isoWeeks.number(r.year, day))
		return
	case 'd':
		numeric(r.date)
		return
	case 'D':
		numeric(day - epochDay(r.year, time.January, 1) + 1)
		return
	case 'E':
		weekday()
		return
	case 'i':
		if ordinalToken || length <= 2 {
			numeric(cmp.Or(r.weekday, 7))
			return
		}
		weekday()
		return
	case 'e', 'c':
		if ordinalToken || length <= 2 {
			numeric(cmp.Or((r.weekday-r.weeks.first+8)%7, 7))
			return
		}
		weekday()
		return
	case 'a', 'b', 'B':
		b.WriteString(r.period(letter, length))
		return
	case 'h':
		numeric(cmp.Or(r.hours%12, 12))
		return
	case 'H':
		numeric(r.hours)
		return
	case 'K':
		numeric(r.hours % 12)
		return
	case 'k':
		numeric(cmp.Or(r.hours, 24))
		return
	case 'm':
		numeric(r.minutes)
		return
	case 's':
		numeric(r.seconds)
		return
	case 'S':
		// math.Pow is not correctly rounded; parsing is, as JavaScript's power of ten is.
		// Past the float64 range it gives +Inf.
		power, _ := strconv.ParseFloat("1e"+strconv.Itoa(length-3), 64)
		b.WriteString(pad(math.Trunc(float64(r.msec)*power), length))
		return
	case 'X', 'x':
		if letter == 'X' && r.offset == 0 {
			b.WriteString("Z")
			return
		}
		b.WriteString(isoZone(r.offset, length))
		return
	case 'O', 'z':
		if length >= 4 {
			b.WriteString("GMT" + zoneFull(r.offset, ":"))
			return
		}
		b.WriteString("GMT" + zoneShort(r.offset))
		return
	case 't':
		b.WriteString(pad(float64(r.millis/1000), length))
		return
	}
	b.WriteString(pad(float64(r.millis), length)) // T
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
		return r.names.lowerDayPeriod(period)
	case length == 5:
		return r.names.dayPeriod(period, narrow)
	}
	return r.names.dayPeriod(period, wide)
}
