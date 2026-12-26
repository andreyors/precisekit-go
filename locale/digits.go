package locale

import (
	"cmp"
	"fmt"
	"math"
	"math/big"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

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
	if err := pick("roundingMode", &o.RoundingMode, roundingModes...); err != nil {
		return r, err
	}
	if err := pick("roundingPriority", &o.RoundingPriority, "auto", "morePrecision", "lessPrecision"); err != nil {
		return r, err
	}
	if err := pick("trailingZeroDisplay", &o.TrailingZeroDisplay, "auto", "stripIfInteger"); err != nil {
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

// scaled is a magnitude as digits × 10^-places. The digits are those of a whole number
// without leading zeros, "0" for zero: rounding them as text needs no big arithmetic.
type scaled struct {
	digits string
	places int
}

func newScaled(value decimal.Decimal) (scaled, error) {
	whole, fraction, _ := strings.Cut(value.Abs().String(), ".")
	s := scaled{whole, len(fraction)}
	switch {
	case fraction == "":
	case whole == "0":
		s.digits = strings.TrimLeft(fraction, "0")
	default:
		s.digits = whole + fraction
	}
	// The whole number of the digits has to be a Decimal, as the limits of the package are
	// those of its exact arithmetic.
	if s.places > decimal.MaxExponent || len(s.digits)-1 > decimal.MaxExponent {
		_, err := decimal.New(big.NewInt(1), decimal.MaxExponent+1)
		return scaled{}, err
	}
	return s, nil
}

func pow10(n int) *big.Int { return new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil) }

func (s scaled) isZero() bool { return s.digits == "0" }

// magnitude is the power of ten of the leading digit; zero has 0.
func (s scaled) magnitude() int {
	if s.isZero() {
		return 0
	}
	return len(s.digits) - 1 - s.places
}

// shift divides by 10^n.
func (s scaled) shift(n int) scaled { return scaled{s.digits, s.places + n} }

// round returns s rounded to a multiple of increment × 10^position, as the digits of a
// count of 10^position.
func (s scaled) round(position, increment int, mode string, neg bool) string {
	kept, rest := s.digits, ""
	drop := position + s.places
	switch {
	case drop >= len(s.digits):
		kept, rest = "0", s.digits
	case drop > 0:
		kept, rest = s.digits[:len(s.digits)-drop], s.digits[len(s.digits)-drop:]
	case !s.isZero():
		kept += strings.Repeat("0", -drop)
	}
	// over is what kept is above a multiple of increment, odd whether that multiple is.
	double := 0
	for i := range len(kept) {
		double = (double*10 + int(kept[i]-'0')) % (2 * increment)
	}
	over, odd := double%increment, double >= increment
	remains := strings.Trim(rest, "0") != ""
	if over == 0 && !remains {
		return kept
	}
	// What lies above the multiple is over and then rest, of drop digits; compare twice that
	// with the increment. Twice rest is below two units: one when it is half or more, and
	// something beyond that unless it is zero or exactly half.
	twice, beyond := 2*over, remains
	if drop > 0 && drop <= len(s.digits) && rest[0] >= '5' {
		twice++
		beyond = rest[0] > '5' || strings.Trim(rest[1:], "0") != ""
	}
	half := cmp.Compare(twice, increment)
	if half == 0 && beyond {
		half = 1
	}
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
		return add(kept, increment-over)
	}
	return add(kept, -over)
}

// add adds delta to the whole number in digits, which is not below -delta.
func add(digits string, delta int) string {
	if delta == 0 {
		return digits
	}
	var small [48]byte
	out := small[:]
	if len(digits)+8 > len(out) {
		out = make([]byte, len(digits)+8)
	}
	at := len(out)
	for i := len(digits) - 1; i >= 0 || delta != 0; i-- {
		if i >= 0 {
			delta += int(digits[i] - '0')
		}
		digit := delta % 10
		delta /= 10
		if digit < 0 {
			digit += 10
			delta--
		}
		at--
		out[at] = byte('0' + digit)
	}
	for at < len(out)-1 && out[at] == '0' {
		at++
	}
	return string(out[at:])
}

// rounded is a magnitude rounded by digitRules: the digits before and after the point.
type rounded struct {
	whole, fraction string
}

// split writes digits × 10^position with at least minFraction and no other trailing zeros.
func split(digits string, position, minFraction int) rounded {
	if position >= 0 {
		if digits != "0" {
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
	// The whole part can be a slice of the digits, and is the whole text of a number without
	// separators; it must not keep many more of them than it shows.
	if len(s.digits)-len(result.whole) > 64 {
		result.whole = strings.Clone(result.whole)
	}
	return result
}

// percent reports whether Intl writes the style with the separators of percentages: the
// percent style, and the unit "percent" unless spelled out, whatever it is per. Abbreviated,
// both have the separators of decimals.
func (f *numberFormat) percent() bool {
	if f.Notation == "compact" {
		return false
	}
	if f.Style != "unit" || f.UnitDisplay == "long" {
		return f.Style == "percent"
	}
	numerator, _, _ := strings.Cut(f.Unit, "-per-")
	return numerator == "percent"
}

// symbols are the separators of the style.
func (f *numberFormat) symbols() data.Symbols {
	var own *data.Symbols
	switch {
	case f.percent():
		own = f.data.Percent
	case f.Style != "currency":
	case f.CurrencyDisplay == "name":
		own = f.data.Name
		if currency := f.data.Currencies.Of(f.Currency); currency.Separators != nil && f.Notation != "compact" {
			own = currency.Separators
		}
	default:
		kind := f.sheet()
		if f.Notation == "compact" {
			kind = 0
		}
		if override, ok := f.override(kind); ok && override.Symbols != nil {
			own = override.Symbols
		} else {
			own = [2]*data.Symbols{f.data.Money, f.data.Accounting}[kind]
		}
	}
	if own == nil {
		own = &f.data.Decimal
	}
	s := *own
	s.Decimal = cmp.Or(s.Decimal, ".")
	s.Group = cmp.Or(s.Group, ",")
	s.Primary = cmp.Or(s.Primary, 3)
	s.Secondary = cmp.Or(s.Secondary, s.Primary)
	s.Minimum = cmp.Or(s.Minimum, 1)
	return s
}

// grouped is the number of integer digits from which the locale separates them.
func (f *numberFormat) grouped(s data.Symbols) int {
	switch f.UseGrouping {
	case "false":
		return math.MaxInt
	case "always":
		return s.Primary + 1
	case "min2":
		return s.Primary + max(s.Minimum, 2)
	}
	return s.Primary + s.Minimum
}

// native writes ASCII digits with those of the locale.
func (f *numberFormat) native(digits string) string { return nativeDigits(digits, f.data.Zero) }

// writeNative appends ASCII digits to b as those of the numbering system of zero.
func writeNative(b *strings.Builder, digits string, zero rune) {
	if zero == '0' {
		b.WriteString(digits)
		return
	}
	for i := range len(digits) {
		b.WriteRune(rune(digits[i]-'0') + zero)
	}
}

// write joins the digits with the separators of the locale.
func (f *numberFormat) write(r rounded) string {
	s := f.symbols()
	whole, rest := r.whole, 0
	// The last group starts at rest; the ones before it are s.Secondary long.
	if len(whole) >= f.grouped(s) {
		rest = len(whole) - s.Primary
	}
	if rest == 0 && r.fraction == "" {
		return f.native(whole)
	}
	var b strings.Builder
	// Every digit of a locale is as long as its zero.
	width, zero := 1, '0'
	if f.data.Zero != "" {
		width = len(f.data.Zero)
		zero, _ = utf8.DecodeRuneInString(f.data.Zero)
	}
	size := (len(whole)+len(r.fraction))*width + len(s.Decimal)
	if rest > 0 {
		size += ((rest-1)/s.Secondary + 1) * len(s.Group)
	}
	b.Grow(size)
	if rest > 0 {
		for from, to := 0, (rest-1)%s.Secondary+1; from < rest; from, to = to, to+s.Secondary {
			writeNative(&b, whole[from:to], zero)
			b.WriteString(s.Group)
		}
		whole = whole[rest:]
	}
	writeNative(&b, whole, zero)
	if r.fraction != "" {
		b.WriteString(s.Decimal)
		writeNative(&b, r.fraction, zero)
	}
	return b.String()
}

// number rounds value and writes it in the notation of f.
func (f *numberFormat) number(value decimal.Decimal) (number, error) {
	s, err := newScaled(value)
	if err != nil {
		return number{}, err
	}
	return f.numberOf(s, value.Signbit()), nil
}

// numberOf is number for a magnitude and its sign.
func (f *numberFormat) numberOf(s scaled, neg bool) number {
	n := number{neg: neg}
	if f.Style == "percent" && !s.isZero() {
		s = s.shift(-2)
	}
	suffix := ""
	switch f.Notation {
	case "standard":
		n.value = f.digits.apply(s, n.neg)
	case "scientific", "engineering":
		n.value, n.exponent = f.exponential(s, n.neg)
		mark, digits := cmp.Or(f.data.Exponent, "E"), strconv.Itoa(n.exponent)
		if n.exponent < 0 {
			mark, digits = cmp.Or(f.data.NegativeExponent, "E-"), digits[1:]
		}
		suffix = mark + f.native(digits)
	case "compact":
		n.value, n.exponent, n.compact = f.compact(s, n.neg)
		if f.Style == "unit" || f.Style == "percent" || f.Style == "currency" && f.CurrencyDisplay == "name" {
			n.full = f.digits.apply(s, n.neg)
			n.fullOne = n.full.isOne()
		}
	}
	n.zero = n.value.isZero()
	n.text = f.write(n.value) + suffix
	// Intl picks the plural form from the last 18 digits.
	n.one = n.value.isOne() && (f.Notation == "compact" || n.exponent == 0)
	return n
}

// isOne reports whether r shows as exactly "1".
func (r rounded) isOne() bool {
	return r.fraction == "" && strings.TrimLeft(r.whole[max(len(r.whole)-18, 0):], "0") == "1"
}

// scaled reads rounded digits back as a magnitude.
func (r rounded) scaled() scaled {
	return scaled{cmp.Or(strings.TrimLeft(r.whole+r.fraction, "0"), "0"), len(r.fraction)}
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

// exponential rounds the mantissa and returns it with the exponent.
func (f *numberFormat) exponential(s scaled, neg bool) (rounded, int) {
	step := 1
	if f.Notation == "engineering" {
		step = 3
	}
	return f.digits.scale(s, neg, func(magnitude int) int {
		return magnitude - ((magnitude%step)+step)%step
	})
}

// compactRows are the compact units of the style, for magnitudes 3 and up.
func (f *numberFormat) compactRows() []data.Compact {
	long := 0
	if f.CompactDisplay == "long" {
		long = 1
	}
	// Money shown with a symbol or a code is always abbreviated the short way.
	if f.Style == "currency" && f.CurrencyDisplay != "name" {
		symbol := f.symbol(f.Currency, f.CurrencyDisplay)
		if f.data.AlphaCompact != nil && lettered(symbol, compactSides(f.data.CurrencyCompact)) {
			return f.data.AlphaCompact
		}
		return f.data.CurrencyCompact
	}
	if f.data.Compact[long] == nil {
		long = 0
	}
	return f.data.Compact[long]
}

// compact rounds to the unit of the magnitude, such as thousands, and returns the forms of
// that unit.
func (f *numberFormat) compact(s scaled, neg bool) (rounded, int, data.Forms) {
	rows := f.compactRows()
	row := func(magnitude int) data.Compact {
		if magnitude < 3 || len(rows) == 0 {
			return data.Compact{}
		}
		return rows[min(magnitude-3, len(rows)-1)]
	}
	r, exponent := f.digits.scale(s, neg, func(magnitude int) int { return row(magnitude).Exponent })
	// The unit is named after the rounded value, which may be beyond the one that divided it.
	magnitude := exponent
	if !r.isZero() {
		magnitude += r.magnitude()
	}
	return r, exponent, row(magnitude).Forms
}
