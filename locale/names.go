package locale

import (
	"strconv"
	"strings"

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

// names are the words FormatDate uses: English ones built in for en and en-US, those of Intl
// for every other locale.
type names struct {
	data    *data.DateData
	english bool
}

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

func (n names) era(era, width int) string {
	if !n.english {
		return n.data.Eras[era][width]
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
	if !n.english {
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
		return names{english: true}.ordinal(quarter) + " quarter"
	case narrow:
		return strconv.Itoa(quarter)
	}
	return "Q" + strconv.Itoa(quarter)
}

// month returns the name of the month counted from 0.
func (n names) month(month, width int, standalone bool) string {
	if n.english {
		return cut(englishMonths[month], width)
	}
	context := 0
	if standalone {
		context = 1
	}
	return n.data.Months[context][width][month]
}

// weekday returns the name of the weekday counted from Sunday.
func (n names) weekday(day, width int) string {
	switch {
	case n.english:
		return cut(englishDays[day], width)
	case width == tiny:
		return n.data.TinyWeekdays[day]
	}
	return n.data.Weekdays[width][day]
}

// dayPeriod has names of Intl for AM and PM only; the others stay English.
func (n names) dayPeriod(period, width int) string {
	if period <= pm && !n.english {
		return n.data.DayPeriods[period]
	}
	return englishPeriods[period][width]
}

// lowerDayPeriod is the abbreviated name in lower case, as JavaScript lowers it.
func (n names) lowerDayPeriod(period int) string {
	if period <= pm && !n.english {
		return n.data.LowerDayPeriods[period]
	}
	return strings.ToLower(englishPeriods[period][short])
}
