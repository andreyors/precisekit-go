package locale

import (
	"strconv"
	"unicode/utf8"

	"github.com/andreyors/precisekit-go/locale/internal/data"
)

// Day periods.
const (
	am = iota
	pm
	midnight
	noon
	morning
	afternoon
	evening
	night
)

// names are the words FormatDate uses: English ones built in, those of Intl for the others.
type names struct{ locale string }

func (n names) english() bool { return n.locale == "en-US" }

var (
	englishMonths = [12]string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}
	englishDays   = [7]string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
	// Each period has its abbreviated, wide and narrow name.
	englishPeriods = [8][3]string{
		{"AM", "a.m.", "a"},
		{"PM", "p.m.", "p"},
		{"midnight", "midnight", "mi"},
		{"noon", "noon", "n"},
		{"in the morning", "in the morning", "in the morning"},
		{"in the afternoon", "in the afternoon", "in the afternoon"},
		{"in the evening", "in the evening", "in the evening"},
		{"at night", "at night", "at night"},
	}
)

// cut shortens an English name to the width.
func cut(name string, width int) string {
	switch width {
	case narrow:
		return name[:1]
	case tiny:
		return name[:2]
	case short:
		return name[:3]
	}
	return name
}

// thaiChristianEras are the th-TH names of the Gregorian eras, in the widths of data.Eras.
// FormatDate writes Gregorian years, so it cannot use the Buddhist era name of data.Eras.
var thaiChristianEras = [2][3]string{
	{"ก่อน ค.ศ.", "ปีก่อนคริสตกาล", "ก่อน ค.ศ."},
	{"ค.ศ.", "คริสต์ศักราช", "ค.ศ."},
}

func (n names) era(era, width int) string {
	if n.locale == "th-TH" {
		return thaiChristianEras[era][width]
	}
	if !n.english() {
		return data.Eras[n.locale][era][width]
	}
	switch width {
	case wide:
		return [2]string{"Before Christ", "Anno Domini"}[era]
	case narrow:
		return [2]string{"B", "A"}[era]
	}
	return [2]string{"BC", "AD"}[era]
}

// ordinal is "1st", "2nd" and so on in English and the plain number elsewhere.
func (n names) ordinal(value int) string {
	text := strconv.Itoa(value)
	if !n.english() {
		return text
	}
	if rest := value % 100; rest > 20 || rest < 10 {
		switch rest % 10 {
		case 1:
			return text + "st"
		case 2:
			return text + "nd"
		case 3:
			return text + "rd"
		}
	}
	return text + "th"
}

// quarter is English in every locale.
func (n names) quarter(quarter, width int) string {
	switch width {
	case wide:
		return names{"en-US"}.ordinal(quarter) + " quarter"
	case narrow:
		return strconv.Itoa(quarter)
	}
	return "Q" + strconv.Itoa(quarter)
}

// month returns the name of the month counted from 0.
func (n names) month(month, width int, standalone bool) string {
	if n.english() {
		return cut(englishMonths[month], width)
	}
	context := 0
	if standalone {
		context = 1
	}
	return data.Months[n.locale][context][width][month]
}

// weekday returns the name of the weekday counted from Sunday.
func (n names) weekday(day, width int) string {
	if n.english() {
		return cut(englishDays[day], width)
	}
	if width != tiny {
		return data.Weekdays[n.locale][width][day]
	}
	// The two-letter form is the start of the short name.
	name := data.Weekdays[n.locale][short][day]
	_, first := utf8.DecodeRuneInString(name)
	_, second := utf8.DecodeRuneInString(name[first:])
	return name[:first+second]
}

// dayPeriod has names of Intl for AM and PM only; the others stay English.
func (n names) dayPeriod(period, width int) string {
	if period <= pm && !n.english() {
		return data.DayPeriods[n.locale][period]
	}
	return englishPeriods[period][width]
}
