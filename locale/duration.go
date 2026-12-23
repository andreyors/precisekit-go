package locale

import (
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/uni"
)

// FormatDuration writes milliseconds as "1h 2m 3s", or "500ms" below a second. maxUnits
// keeps only the largest non-zero units; 0 keeps all. Fractions of a millisecond are dropped.
func FormatDuration(milliseconds decimal.Decimal, maxUnits int) (string, error) {
	if milliseconds.Sign() < 0 {
		return "", outOfRange("milliseconds must be non-negative")
	}
	if maxUnits < 0 {
		return "", outOfRange("maxUnits must be a positive integer")
	}
	total := milliseconds.BigInt()
	if total.Cmp(big.NewInt(1000)) < 0 {
		return total.String() + "ms", nil
	}
	seconds := total.Quo(total, big.NewInt(1000))
	var parts []string
	for _, unit := range []struct {
		label string
		size  int64
	}{{"d", 86400}, {"h", 3600}, {"m", 60}, {"s", 1}} {
		amount, rest := new(big.Int).QuoRem(seconds, big.NewInt(unit.size), new(big.Int))
		seconds = rest
		if amount.Sign() > 0 {
			parts = append(parts, amount.String()+unit.label)
		}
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

// ParseDuration is the inverse of FormatDuration: "1.5h", "2 days, 4 hours" or "500ms" to
// whole milliseconds, rounded half-up. A bare number is milliseconds.
func ParseDuration(text string) (int64, error) {
	invalid := func() (int64, error) {
		return 0, fmt.Errorf(`locale: cannot read %.60q as a duration such as "1h 2m 3s": %w`, text, errs.ErrInvalidFormat)
	}
	overflow := fmt.Errorf("locale: duration exceeds 2^53-1 milliseconds: %w", errs.ErrOverflow)
	source := strings.TrimFunc(text, uni.IsSpace)
	if source == "" {
		return invalid()
	}
	var total decimal.Decimal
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
		amount, err := decimal.Parse(match[1])
		if errors.Is(err, errs.ErrUnderflow) {
			continue
		}
		if err != nil {
			return 0, overflow
		}
		if amount, err = amount.Mul(decimal.FromInt(size)); err != nil {
			return 0, overflow
		}
		if total, err = total.Add(amount); err != nil {
			return 0, overflow
		}
	}
	whole, err := total.Round(0, decimal.HalfUp)
	if err != nil {
		return 0, err
	}
	ms, err := strconv.ParseInt(whole.String(), 10, 64)
	if err != nil || ms > maxSafeInteger {
		return 0, overflow
	}
	return ms, nil
}
