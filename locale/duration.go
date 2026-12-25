package locale

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/uni"
)

// FormatDuration writes d as "1h 2m 3s", or "500ms" below a second. maxUnits keeps only the
// largest non-zero units; 0 keeps all. Fractions of a millisecond are dropped.
func FormatDuration(d time.Duration, maxUnits int) (string, error) {
	if d < 0 {
		return "", outOfRange("duration must be non-negative")
	}
	if maxUnits < 0 {
		return "", outOfRange("maxUnits must be a positive integer")
	}
	if d < time.Second {
		return strconv.FormatInt(d.Milliseconds(), 10) + "ms", nil
	}
	var parts []string
	for _, unit := range []struct {
		label string
		size  time.Duration
	}{{"d", 24 * time.Hour}, {"h", time.Hour}, {"m", time.Minute}, {"s", time.Second}} {
		if amount := d / unit.size; amount > 0 {
			parts = append(parts, strconv.FormatInt(int64(amount), 10)+unit.label)
		}
		d %= unit.size
	}
	if maxUnits > 0 && maxUnits < len(parts) {
		parts = parts[:maxUnits]
	}
	return strings.Join(parts, " "), nil
}

// durationUnit returns the milliseconds of a unit name, in any letter case.
func durationUnit(name string) (int64, bool) {
	switch strings.ToLower(name) {
	case "", "ms", "msec", "msecs", "millisecond", "milliseconds":
		return 1, true
	case "s", "sec", "secs", "second", "seconds":
		return 1000, true
	case "m", "min", "mins", "minute", "minutes":
		return 60_000, true
	case "h", "hr", "hrs", "hour", "hours":
		return 3_600_000, true
	case "d", "day", "days":
		return 86_400_000, true
	case "w", "wk", "wks", "week", "weeks":
		return 604_800_000, true
	}
	return 0, false
}

// space is what \s matches in JavaScript.
const space = `[\t\n\v\f\r\x{2028}\x{2029}\x{feff}\p{Zs}]*`

var durationPart = regexp.MustCompile(`^` + space + `(?:,|\b[aA][nN][dD]\b)?` + space + `([0-9]*\.?[0-9]+)` + space + `([a-zA-Z]*)`)

// durationSum adds parts digit by digit, so that the work stays linear in the text however
// long its numbers are. Both slices hold column sums, carried once at the end; whole[0]
// counts units and fraction[0] tenths.
type durationSum struct {
	whole, fraction []uint64
}

// add adds amount × size, where amount is digits with at most one point.
func (s *durationSum) add(amount string, size uint64) {
	whole, fraction, _ := strings.Cut(amount, ".")
	whole = strings.TrimLeft(whole, "0")
	// An amount below the smallest Decimal is zero, as upstream reads it.
	if whole == "" && len(fraction)-len(strings.TrimLeft(fraction, "0")) >= decimal.MaxExponent {
		return
	}
	for len(s.whole) < len(whole) {
		s.whole = append(s.whole, 0)
	}
	for i := range len(whole) {
		s.whole[len(whole)-1-i] += uint64(whole[i]-'0') * size
	}
	for len(s.fraction) < len(fraction) {
		s.fraction = append(s.fraction, 0)
	}
	for i := range len(fraction) {
		s.fraction[i] += uint64(fraction[i]-'0') * size
	}
}

// maxMillis is the most whole milliseconds a time.Duration holds.
const maxMillis = math.MaxInt64 / int64(time.Millisecond)

// round returns the sum rounded half-up, and false when it exceeds maxMillis.
func (s *durationSum) round() (int64, bool) {
	var carry, tenths uint64
	for i := len(s.fraction) - 1; i >= 0; i-- {
		column := s.fraction[i] + carry
		tenths, carry = column%10, column/10
	}
	total, scale := uint64(0), uint64(1)
	for i := 0; i < len(s.whole) || carry > 0; i++ {
		column := carry
		if i < len(s.whole) {
			column += s.whole[i]
		}
		digit := column % 10
		carry = column / 10
		if digit != 0 {
			// 10^13 is already above the limit.
			if i >= 13 {
				return 0, false
			}
			total += digit * scale
		}
		if i < 13 {
			scale *= 10
		}
	}
	if tenths >= 5 {
		total++
	}
	return int64(total), total <= uint64(maxMillis)
}

// ParseDuration is the inverse of FormatDuration: it reads "1.5h", "2 days, 4 hours" or
// "500ms". A bare number is milliseconds. The sum is rounded half-up to a whole millisecond,
// so "0.4ms" is 0; a sum beyond a time.Duration (about 292 years) is errs.ErrOutOfRange.
func ParseDuration(text string) (time.Duration, error) {
	invalid := func() (time.Duration, error) {
		return 0, fmt.Errorf(`locale: cannot read %.60q as a duration such as "1h 2m 3s": %w`, text, errs.ErrInvalidFormat)
	}
	source := strings.TrimFunc(text, uni.IsSpace)
	if source == "" {
		return invalid()
	}
	var total durationSum
	for position, parts := 0, 0; position < len(source); parts++ {
		match := durationPart.FindStringSubmatch(source[position:])
		if match == nil {
			return invalid()
		}
		position += len(match[0])
		size, ok := durationUnit(match[2])
		// A bare number means milliseconds only when it is the whole text.
		if !ok || match[2] == "" && (parts > 0 || position < len(source)) {
			return invalid()
		}
		total.add(match[1], uint64(size))
	}
	ms, ok := total.round()
	if !ok {
		return 0, outOfRange("duration %.60q does not fit a time.Duration", text)
	}
	return time.Duration(ms) * time.Millisecond, nil
}
