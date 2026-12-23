package locale

import (
	"errors"
	"fmt"
	"math/big"
	"slices"
	"strconv"
	"strings"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/locale/internal/data"
)

var roundingModes = []string{"halfExpand", "halfEven", "ceil", "floor", "expand", "trunc", "halfCeil", "halfFloor", "halfTrunc"}

// digitRules says how many digits a number is rounded to, as ECMA-402 resolves them.
type digitRules struct {
	minInt             int
	minFrac, maxFrac   int
	minSig, maxSig     int
	priority           string // "fraction", "significant", "morePrecision" or "lessPrecision"
	increment          int
	mode               string
	stripIntegerZeroes bool
}

func bounded(name string, value *int, low, high, fallback int) (int, error) {
	if value == nil {
		return fallback, nil
	}
	if *value < low || *value > high {
		return 0, outOfRange("%s must be between %d and %d", name, low, high)
	}
	return *value, nil
}

func newDigitRules(o *Options) (digitRules, error) {
	r := digitRules{increment: max(o.RoundingIncrement, 1)}
	var err error
	if r.minInt, err = bounded("minimumIntegerDigits", o.MinimumIntegerDigits, 1, 21, 1); err != nil {
		return r, err
	}
	if o.RoundingIncrement != 0 && !slices.Contains(increments, o.RoundingIncrement) {
		return r, outOfRange("invalid roundingIncrement %d", o.RoundingIncrement)
	}
	if err := pickAll(
		option{"roundingMode", &o.RoundingMode, roundingModes},
		option{"roundingPriority", &o.RoundingPriority, []string{"auto", "morePrecision", "lessPrecision"}},
		option{"trailingZeroDisplay", &o.TrailingZeroDisplay, []string{"auto", "stripIfInteger"}},
	); err != nil {
		return r, err
	}
	r.mode, r.stripIntegerZeroes = o.RoundingMode, o.TrailingZeroDisplay == "stripIfInteger"
	minDefault, maxDefault := 0, 3
	switch {
	case o.Style == "currency" && o.Notation == "standard":
		minDefault = currencyDigits(o.Currency)
		maxDefault = minDefault
	case o.Style == "percent":
		maxDefault = 0
	}
	significant := o.MinimumSignificantDigits != nil || o.MaximumSignificantDigits != nil
	fraction := o.MinimumFractionDigits != nil || o.MaximumFractionDigits != nil
	needSig, needFrac := true, true
	if o.RoundingPriority == "auto" {
		needSig = significant
		needFrac = !significant && (fraction || o.Notation != "compact")
	}
	if needSig {
		if r.minSig, err = bounded("minimumSignificantDigits", o.MinimumSignificantDigits, 1, 21, 1); err != nil {
			return r, err
		}
		if r.maxSig, err = bounded("maximumSignificantDigits", o.MaximumSignificantDigits, r.minSig, 21, 21); err != nil {
			return r, err
		}
	}
	if needFrac {
		low, err := bounded("minimumFractionDigits", o.MinimumFractionDigits, 0, 100, -1)
		if err != nil {
			return r, err
		}
		high, err := bounded("maximumFractionDigits", o.MaximumFractionDigits, 0, 100, -1)
		if err != nil {
			return r, err
		}
		switch {
		case low < 0 && high < 0:
			low, high = minDefault, maxDefault
		case low < 0:
			low = min(minDefault, high)
		case high < 0:
			high = max(maxDefault, low)
		case low > high:
			return r, outOfRange("minimumFractionDigits %d is above maximumFractionDigits %d", low, high)
		}
		r.minFrac, r.maxFrac = low, high
	}
	switch {
	case !needSig && !needFrac:
		r.minSig, r.maxSig, r.priority = 1, 2, "morePrecision"
	case o.RoundingPriority != "auto":
		r.priority = o.RoundingPriority
	case significant:
		r.priority = "significant"
	default:
		r.priority = "fraction"
	}
	if r.increment != 1 && r.priority != "fraction" {
		return r, fmt.Errorf("locale: roundingIncrement cannot be used with significant digits: %w", errs.ErrInvalidArgType)
	}
	if r.increment != 1 && r.minFrac != r.maxFrac {
		return r, outOfRange("roundingIncrement needs equal fraction digit limits")
	}
	return r, nil
}

// scaled is a magnitude as coefficient × 10^-places.
type scaled struct {
	coef   *big.Int
	places int
}

func newScaled(value decimal.Decimal) (scaled, error) {
	places := value.DecimalPlaces()
	shift, err := decimal.New(big.NewInt(1), places)
	if err != nil {
		return scaled{}, err
	}
	whole, err := value.Abs().Mul(shift)
	if err != nil {
		return scaled{}, err
	}
	return scaled{whole.BigInt(), places}, nil
}

func pow10(n int) *big.Int { return new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil) }

// magnitude is the power of ten of the leading digit; zero has 0.
func (s scaled) magnitude() int {
	if s.coef.Sign() == 0 {
		return 0
	}
	return len(s.coef.String()) - 1 - s.places
}

// shift divides by 10^n.
func (s scaled) shift(n int) scaled { return scaled{s.coef, s.places + n} }

// round returns s rounded to a multiple of increment × 10^position, as a count of
// 10^position.
func (s scaled) round(position, increment int, mode string, neg bool) *big.Int {
	kept, rest, unit := new(big.Int), new(big.Int), big.NewInt(1)
	if drop := position + s.places; drop > 0 {
		unit = pow10(drop)
		kept.QuoRem(s.coef, unit, rest)
	} else {
		kept.Mul(s.coef, pow10(-drop))
	}
	step := big.NewInt(int64(increment))
	over := new(big.Int).Mod(kept, step)
	kept.Sub(kept, over)
	// over × unit + rest is what lies above the multiple; compare twice that with a step.
	above := new(big.Int).Mul(over, unit)
	above.Add(above, rest)
	if above.Sign() == 0 {
		return kept
	}
	half := above.Lsh(above, 1).Cmp(new(big.Int).Mul(step, unit))
	odd := new(big.Int).Quo(kept, step).Bit(0) == 1
	up := false
	switch mode {
	case "expand":
		up = true
	case "trunc":
	case "ceil":
		up = !neg
	case "floor":
		up = neg
	default:
		up = half > 0 || half == 0 && (mode == "halfExpand" || mode == "halfEven" && odd ||
			mode == "halfCeil" && !neg || mode == "halfFloor" && neg)
	}
	if up {
		kept.Add(kept, step)
	}
	return kept
}

// rounded is a magnitude rounded by digitRules: the digits before and after the point.
type rounded struct {
	whole, fraction string
}

// split writes count × 10^position with at least minFraction and no other trailing zeros.
func split(count *big.Int, position, minFraction int) rounded {
	digits := count.String()
	if position >= 0 {
		if count.Sign() != 0 {
			digits += strings.Repeat("0", position)
		}
		return rounded{digits, strings.Repeat("0", minFraction)}
	}
	digits = strings.Repeat("0", max(0, 1-position-len(digits))) + digits
	point := len(digits) + position
	fraction := strings.TrimRight(digits[point:], "0")
	return rounded{digits[:point], fraction + strings.Repeat("0", max(0, minFraction-len(fraction)))}
}

// magnitude is the power of ten of the leading digit; zero has 0.
func (r rounded) magnitude() int {
	// minimumIntegerDigits pads with zeros that do not count.
	if digits := strings.TrimLeft(r.whole, "0"); digits != "" {
		return len(digits) - 1
	}
	if i := strings.IndexFunc(r.fraction, func(c rune) bool { return c != '0' }); i >= 0 {
		return -i - 1
	}
	return 0
}

func (r rounded) isZero() bool {
	return strings.Trim(r.whole, "0") == "" && strings.Trim(r.fraction, "0") == ""
}

// apply rounds the magnitude s of a number whose sign is neg.
func (d digitRules) apply(s scaled, neg bool) rounded {
	var bySignificance, byFraction rounded
	significantAt, fractionAt := 0, -d.maxFrac
	if d.priority != "fraction" {
		position := s.magnitude() - d.maxSig + 1
		count := s.round(position, 1, d.mode, neg)
		magnitude := split(count, position, 0).magnitude()
		bySignificance = split(count, position, max(0, d.minSig-1-magnitude))
		significantAt = magnitude - d.maxSig + 1
	}
	if d.priority != "significant" {
		byFraction = split(s.round(fractionAt, d.increment, d.mode, neg), fractionAt, d.minFrac)
	}
	result := byFraction
	switch {
	case d.priority == "significant",
		d.priority == "morePrecision" && significantAt <= fractionAt,
		d.priority == "lessPrecision" && significantAt > fractionAt:
		result = bySignificance
	}
	if d.stripIntegerZeroes && strings.Trim(result.fraction, "0") == "" {
		result.fraction = ""
	}
	result.whole = strings.Repeat("0", max(0, d.minInt-len(result.whole))) + result.whole
	return result
}

// separators returns the group and decimal separators of a locale.
func separators(locale string) (group, point string) {
	if locale == "vi-VN" {
		return ".", ","
	}
	return ",", "."
}

// write joins the digits with the separators of the locale.
func (f *numberFormat) write(r rounded) string {
	group, point := separators(f.locale)
	whole := r.whole
	least := 4
	if f.UseGrouping == "min2" {
		least = 5
	}
	if f.UseGrouping != "false" && len(whole) >= least {
		first := (len(whole)-1)%3 + 1
		var b strings.Builder
		b.WriteString(whole[:first])
		for i := first; i < len(whole); i += 3 {
			b.WriteString(group)
			b.WriteString(whole[i : i+3])
		}
		whole = b.String()
	}
	if r.fraction == "" {
		return whole
	}
	return whole + point + r.fraction
}

// number rounds value and writes it in the notation of f.
func (f *numberFormat) number(value decimal.Decimal) (number, error) {
	n := number{neg: value.Signbit()}
	// Intl reads its input as a double first, so what rounds to infinity shows as infinity.
	if _, err := value.Float64(); errors.Is(err, errs.ErrOverflow) {
		n.text = "∞"
		return n, nil
	}
	s, err := newScaled(value)
	if err != nil {
		return n, err
	}
	if f.Style == "percent" && s.coef.Sign() != 0 {
		s = s.shift(-2)
	}
	var r rounded
	suffix := ""
	switch f.Notation {
	case "standard":
		r = f.digits.apply(s, n.neg)
	case "scientific", "engineering":
		r, suffix = f.exponential(s, n.neg)
	case "compact":
		r, suffix = f.compact(s, n.neg)
	}
	n.zero = r.isZero()
	n.text = f.write(r) + suffix
	// Intl picks the plural form from the last 18 digits.
	n.single = strings.TrimLeft(r.whole[max(len(r.whole)-18, 0):], "0") == "1" && r.fraction == "" && (suffix == "" || suffix == "E0")
	n.abbreviated = f.Notation == "compact" && suffix != ""
	return n, nil
}

// scaled reads rounded digits back as a magnitude.
func (r rounded) scaled() scaled {
	coef, _ := new(big.Int).SetString(r.whole+r.fraction, 10)
	return scaled{coef, len(r.fraction)}
}

// scale divides s by 10^exponent and rounds it, choosing the exponent as ICU does: when the
// rounded value gains a digit, the exponent becomes that of the next power of ten above s,
// however far the value went, and the rounded value is rounded once more.
func (d digitRules) scale(s scaled, neg bool, exponentOf func(int) int) (rounded, int) {
	magnitude := s.magnitude()
	exponent := exponentOf(magnitude)
	r := d.apply(s.shift(exponent), neg)
	if !r.isZero() && r.magnitude() > magnitude-exponent {
		if next := exponentOf(magnitude + 1); next != exponent {
			r = d.apply(r.scaled().shift(next-exponent), neg)
			exponent = next
		}
	}
	return r, exponent
}

// exponential rounds the mantissa and returns the exponent as the suffix.
func (f *numberFormat) exponential(s scaled, neg bool) (rounded, string) {
	step := 1
	if f.Notation == "engineering" {
		step = 3
	}
	r, exponent := f.digits.scale(s, neg, func(magnitude int) int {
		return magnitude - ((magnitude%step)+step)%step
	})
	return r, "E" + strconv.Itoa(exponent)
}

// compact rounds to the unit of the magnitude, such as thousands, and returns its suffix.
func (f *numberFormat) compact(s scaled, neg bool) (rounded, string) {
	patterns := data.CompactPatterns[f.locale][slices.Index(compactDisplays, f.CompactDisplay)]
	// Money shown with a symbol or a code is always abbreviated the short way.
	if f.Style == "currency" && f.CurrencyDisplay != "name" {
		patterns = data.CompactPatterns[f.locale][0]
	}
	row := func(magnitude int) data.Compact {
		if magnitude < 3 {
			return data.Compact{}
		}
		return patterns[min(magnitude, len(patterns)+2)-3]
	}
	r, exponent := f.digits.scale(s, neg, func(magnitude int) int { return row(magnitude).Exponent })
	// The unit is named after the rounded value, which may be beyond the one that divided it.
	magnitude := exponent
	if !r.isZero() {
		magnitude += r.magnitude()
	}
	return r, row(magnitude).Suffix
}
