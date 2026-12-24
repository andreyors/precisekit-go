package locale

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/errs"
)

var sample = time.Date(2026, time.May, 3, 12, 30, 5, 7e6, time.UTC)

func TestFormatDate(t *testing.T) {
	t.Run("Given date-fns tokens, When formatted, Then each locale names the parts", func(t *testing.T) {
		got, err := FormatDate(sample, "yyyy-MM-dd HH:mm:ss.SSS 'at' xxx", DateOptions{})
		want(t, got, err, "2026-05-03 12:30:05.007 at +00:00")
		got, err = FormatDate(sample, "EEEE, MMMM do", DateOptions{Locale: "en-US"})
		want(t, got, err, "Sunday, May 3rd")
		got, err = FormatDate(sample, "yyyy MMMM", DateOptions{Locale: "th-TH"})
		want(t, got, err, "2026 พฤษภาคม")
		got, err = FormatDate(sample, "HH:mm", DateOptions{TimeZone: "Asia/Bangkok"})
		want(t, got, err, "19:30")
		got, err = FormatDate(sample.In(time.FixedZone("", 7*3600)), "HH:mm", DateOptions{})
		want(t, got, err, "19:30")
	})
	t.Run("Given week options, When a week number is formatted, Then they are applied", func(t *testing.T) {
		got, err := FormatDate(sample, "w e", DateOptions{})
		want(t, got, err, "19 1")
		got, err = FormatDate(sample, "w e", DateOptions{WeekStartsOn: new(time.Monday), FirstWeekContainsDate: 4})
		want(t, got, err, "18 7")
		got, err = FormatDate(sample, "YY D", DateOptions{UseAdditionalWeekYearTokens: true, UseAdditionalDayOfYearTokens: true})
		want(t, got, err, "26 123")
	})
	t.Run("Given a misused token or option, When formatting, Then it is rejected", func(t *testing.T) {
		for _, pattern := range []string{"YYYY", "D", "n"} {
			_, err := FormatDate(sample, pattern, DateOptions{})
			wantErr(t, err, errs.ErrInvalidArgValue)
		}
		for _, options := range []DateOptions{{Locale: "de-DE"}, {TimeZone: "Mars/Base"}} {
			_, err := FormatDate(sample, "yyyy", options)
			wantErr(t, err, errs.ErrInvalidArgValue)
		}
		_, err := FormatDate(time.UnixMilli(8.64e15+1), "yyyy", DateOptions{})
		wantErr(t, err, errs.ErrInvalidArgValue)
		want(t, IsValidDate(time.UnixMilli(8.64e15)), nil, true)
		want(t, IsValidDate(time.UnixMilli(-8.64e15-1)), nil, false)
	})
}

func TestFormatRelativeTime(t *testing.T) {
	t.Run("Given two instants, When compared, Then whole units of the largest size are written", func(t *testing.T) {
		got, err := FormatRelativeTime(sample.Add(-3*time.Hour), sample, RelativeOptions{})
		want(t, got, err, "3 hours ago")
		got, err = FormatRelativeTime(sample.Add(36*time.Hour), sample, RelativeOptions{})
		want(t, got, err, "tomorrow")
		got, err = FormatRelativeTime(sample.Add(36*time.Hour), sample, RelativeOptions{Numeric: "always"})
		want(t, got, err, "in 1 day")
		got, err = FormatRelativeTime(sample.Add(-time.Millisecond), sample, RelativeOptions{Numeric: "always", Locale: "en-US"})
		want(t, got, err, "0 seconds ago")
	})
	t.Run("Given a bad locale or style, When formatting, Then it is rejected", func(t *testing.T) {
		for _, options := range []RelativeOptions{{Locale: "de-DE"}, {Numeric: "x"}} {
			_, err := FormatRelativeTime(sample, sample, options)
			wantErr(t, err, errs.ErrInvalidArgValue)
		}
		far := time.UnixMilli(8.64e15 + 1)
		_, err := FormatRelativeTime(far, sample, RelativeOptions{})
		wantErr(t, err, errs.ErrInvalidArgValue)
		_, err = FormatRelativeTime(sample, far, RelativeOptions{})
		wantErr(t, err, errs.ErrInvalidArgValue)
	})
}

func TestZoneText(t *testing.T) {
	t.Run("Given a zone, When its name is asked, Then the locale's name or offset results", func(t *testing.T) {
		got, err := TimeZoneName(sample, "America/New_York", "en-US", "short")
		want(t, got, err, "EDT")
		got, err = TimeZoneName(sample, "Asia/Bangkok", "en-US", "short")
		want(t, got, err, "GMT+7")
		got, err = TimeZoneName(sample, "Asia/Bangkok", "en-US", "longOffset")
		want(t, got, err, "GMT+07:00")
		got, err = TimeZoneName(sample, "Asia/Bangkok", "en-US", "long")
		want(t, got, err, "Indochina Time")
	})
	t.Run("Given the year 9999 has passed, When a shared zone name is asked, Then the offset results", func(t *testing.T) {
		got, err := TimeZoneName(time.UnixMilli(1e15), "Pacific/Apia", "en-US", "long")
		want(t, got, err, "GMT+13:00")
	})
	t.Run("Given date and time styles, When formatted in a zone, Then th-TH uses the Buddhist year", func(t *testing.T) {
		got, err := FormatInTimeZone(sample, "Asia/Bangkok", "th-TH", InZoneOptions{DateStyle: "long"})
		want(t, got, err, "3 พฤษภาคม 2569")
		got, err = FormatInTimeZone(sample, "Asia/Bangkok", "en-US", InZoneOptions{})
		want(t, got, err, "May 3, 2026, 7:30:05 PM")
	})
	t.Run("Given a bad zone, locale or style, When formatting, Then it is rejected", func(t *testing.T) {
		_, err := TimeZoneName(sample, "Mars/Base", "en-US", "short")
		wantErr(t, err, errs.ErrInvalidArgValue)
		_, err = TimeZoneName(sample, "UTC", "de-DE", "short")
		wantErr(t, err, errs.ErrInvalidArgValue)
		_, err = TimeZoneName(sample, "UTC", "en-US", "x")
		wantErr(t, err, errs.ErrInvalidArgValue)
		_, err = FormatInTimeZone(sample, "UTC", "en-US", InZoneOptions{DateStyle: "x"})
		wantErr(t, err, errs.ErrInvalidArgValue)
		_, err = FormatInTimeZone(sample, "UTC", "en-US", InZoneOptions{TimeStyle: "x"})
		wantErr(t, err, errs.ErrInvalidArgValue)
	})
}

type jsDate struct {
	DateOptions
	WeekStartsOn *int
}

func dateArgs(t *testing.T, a []json.RawMessage, zone *time.Location) (any, error, bool) {
	o := options[jsDate](t, a, 2)
	if len(a) > 2 && strings.Contains(string(a[2]), `"timeZone":""`) {
		return nil, nil, false // an empty TimeZone means the Location of the time
	}
	if o.WeekStartsOn != nil {
		o.DateOptions.WeekStartsOn = new(time.Weekday(*o.WeekStartsOn))
	}
	got, err := FormatDate(instant(t, a[0]).In(zone), unmarshal[string](t, a[1]), o.DateOptions)
	return got, err, true
}

func instant(t *testing.T, raw json.RawMessage) time.Time {
	return time.UnixMilli(int64(unmarshal[float64](t, raw)))
}

var fractionalOffset = regexp.MustCompile(`[+-](\d{1,2}:\d*\d|\d{3,})\.\d`)

// buddhistEra reports a result that names the Buddhist era beside a Gregorian year.
func buddhistEra(_ []json.RawMessage, ok string) bool {
	return strings.Contains(ok, "พ.ศ.") || strings.Contains(ok, "พุทธ")
}

// lostLineBreak reports a result with fewer line breaks than its pattern.
func lostLineBreak(a []json.RawMessage, ok string) bool {
	var pattern string
	if err := json.Unmarshal(a[1], &pattern); err != nil {
		return false
	}
	count := func(s string) (n int) {
		for _, r := range s {
			if r == '\n' || r == '\r' || r == '\u2028' || r == '\u2029' {
				n++
			}
		}
		return n
	}
	return count(ok) < count(pattern)
}

func TestDateParity(t *testing.T) {
	replay(t, []parityCall{
		{"formatDate", 4512, leftOut(t, "a dropped line break", "formatDate", 189, lostLineBreak, leftOut(t, "the Buddhist era beside a Gregorian year", "formatDate", 41, buddhistEra, leftOut(t, "a fraction of a minute in an offset", "formatDate", 23,
			func(a []json.RawMessage, ok string) bool { return fractionalOffset.MatchString(ok) },
			func(a []json.RawMessage) (any, error, bool) { return dateArgs(t, a, time.UTC) })))},
		{"formatDateLocal", 1387, leftOut(t, "a dropped line break", "formatDateLocal", 99, lostLineBreak, leftOut(t, "the Buddhist era beside a Gregorian year", "formatDateLocal", 14, buddhistEra, func(a []json.RawMessage) (any, error, bool) {
			zone, err := time.LoadLocation(unmarshal[string](t, a[3]))
			if err != nil {
				t.Fatal(err)
			}
			return dateArgs(t, a, zone)
		}))},
		{"formatRelativeTime", 3380, func(a []json.RawMessage) (any, error, bool) {
			o := options[struct {
				Now             float64
				Locale, Numeric string
			}](t, a, 1)
			got, err := FormatRelativeTime(instant(t, a[0]), time.UnixMilli(int64(o.Now)),
				RelativeOptions{o.Locale, o.Numeric})
			return got, err, true
		}},
		{"getTimeZoneName", 5004, func(a []json.RawMessage) (any, error, bool) {
			got, err := TimeZoneName(instant(t, a[0]), unmarshal[string](t, a[1]), unmarshal[string](t, a[2]),
				unmarshal[string](t, a[3]))
			return got, err, true
		}},
		{"formatInTimeZone", 3170, func(a []json.RawMessage) (any, error, bool) {
			got, err := FormatInTimeZone(instant(t, a[0]), unmarshal[string](t, a[1]), unmarshal[string](t, a[2]),
				options[InZoneOptions](t, a, 3))
			return got, err, true
		}},
		{"isValidDate", 4, func(a []json.RawMessage) (any, error, bool) {
			return IsValidDate(instant(t, a[0])), nil, true
		}},
	})
}
