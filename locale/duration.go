package locale

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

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
	// The longest text, of the longest Duration, is 19 bytes.
	var buf [32]byte
	out, parts := buf[:0], 0
	for _, unit := range [4]struct {
		label byte
		size  time.Duration
	}{{'d', 24 * time.Hour}, {'h', time.Hour}, {'m', time.Minute}, {'s', time.Second}} {
		if amount := d / unit.size; amount > 0 && (maxUnits == 0 || parts < maxUnits) {
			if parts > 0 {
				out = append(out, ' ')
			}
			out = append(strconv.AppendInt(out, int64(amount), 10), unit.label)
			parts++
		}
		d %= unit.size
	}
	return string(out), nil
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

// isDurationSpace reports what \s matches in JavaScript.
func isDurationSpace(r rune) bool {
	switch {
	case r == ' ', r >= '\t' && r <= '\r':
		return true
	case r < utf8.RuneSelf:
		return false
	}
	return r == '\u2028' || r == '\u2029' || r == '\ufeff' || unicode.Is(unicode.Zs, r)
}

func skipSpace(s string, at int) int {
	for at < len(s) {
		r, size := utf8.DecodeRuneInString(s[at:])
		if !isDurationSpace(r) {
			break
		}
		at += size
	}
	return at
}

func skipDigits(s string, at int) int {
	for at < len(s) && s[at] >= '0' && s[at] <= '9' {
		at++
	}
	return at
}

func isLetter(c byte) bool { return c|0x20 >= 'a' && c|0x20 <= 'z' }

// durationPart reads one part from the start of s, as the regular expression
// ^\s*(?:,|\b[aA][nN][dD]\b)?\s*([0-9]*\.?[0-9]+)\s*([a-zA-Z]*) with JavaScript's \s does,
// and returns the two groups and the length of the match.
func durationPart(s string) (amount, unit string, length int, ok bool) {
	at := skipSpace(s, 0)
	switch {
	case at < len(s) && s[at] == ',':
		at++
	case len(s)-at >= 3 && s[at]|0x20 == 'a' && s[at+1]|0x20 == 'n' && s[at+2]|0x20 == 'd':
		// "and" is a word of its own; anything else starting so is not a number either.
		if end := at + 3; end == len(s) || !isWord(s[end]) {
			at = end
		}
	}
	at = skipSpace(s, at)
	start := at
	at = skipDigits(s, at)
	if at < len(s) && s[at] == '.' {
		if end := skipDigits(s, at+1); end > at+1 {
			at = end
		}
	}
	if at == start {
		return "", "", 0, false
	}
	amount = s[start:at]
	start = skipSpace(s, at)
	for at = start; at < len(s) && isLetter(s[at]); at++ {
	}
	return amount, s[start:at], at, true
}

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
	// The arrays hold the columns of all but very long numbers without allocating.
	var whole, fraction [24]uint64
	total := durationSum{whole[:0], fraction[:0]}
	for position, parts := 0, 0; position < len(source); parts++ {
		amount, unit, length, ok := durationPart(source[position:])
		if !ok {
			return invalid()
		}
		position += length
		size, ok := durationUnit(unit)
		// A bare number means milliseconds only when it is the whole text.
		if !ok || unit == "" && (parts > 0 || position < len(source)) {
			return invalid()
		}
		total.add(amount, uint64(size))
	}
	ms, ok := total.round()
	if !ok {
		return 0, outOfRange("duration %.60q does not fit a time.Duration", text)
	}
	return time.Duration(ms) * time.Millisecond, nil
}
