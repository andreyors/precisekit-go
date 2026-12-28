package locale

import (
	"fmt"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/uni"
)

// CurrencyInput says how the money text given to ParseCurrency was written.
type CurrencyInput struct {
	Currency    string
	Display     string // "symbol" (default), "code" or "narrowSymbol"
	Sign        string // "standard" (default) or "accounting"
	AllowCustom bool   // accept three-letter codes that are not legal tender
}

// maxInput is the longest localized text read, in UTF-16 units.
const maxInput = 2*decimal.MaxExponent + 100

// ParseNumber reads locale decimal text such as "1.234,5". The separators and the grouping
// must be exactly those of the locale; nothing is rounded.
func ParseNumber(text, locale string) (decimal.Decimal, error) {
	return parse(text, locale, Options{})
}

// ParsePercent reads a percentage with its sign and returns the ratio: "12%" gives 0.12.
func ParsePercent(text, locale string) (decimal.Decimal, error) {
	return parse(text, locale, Options{Style: "percent"})
}

// ParseCurrency reads money text written for a known currency; it never guesses one.
func ParseCurrency(text, locale string, input CurrencyInput) (decimal.Decimal, error) {
	// The text is checked first, as upstream does.
	if err := checkText(text, locale); err != nil {
		return decimal.Decimal{}, err
	}
	code := uni.ToUpper(input.Currency)
	if !IsSupportedCurrency(code) {
		if !input.AllowCustom {
			return decimal.Decimal{}, outOfRange("unsupported currency %.40q", input.Currency)
		}
		if !letters(code, 3) {
			return decimal.Decimal{}, badOption("currency", input.Currency)
		}
	}
	switch input.Display {
	case "", "symbol", "code", "narrowSymbol":
	default:
		return decimal.Decimal{}, outOfRange("invalid currencyDisplay %.40q", input.Display)
	}
	switch input.Sign {
	case "", "standard", "accounting":
	default:
		return decimal.Decimal{}, outOfRange("invalid currencySign %.40q", input.Sign)
	}
	return parse(text, locale, Options{Style: "currency", Currency: code, CurrencyDisplay: input.Display, CurrencySign: input.Sign})
}

// digitsMark stands for the digits where the affixes of a pattern are read.
const digitsMark = "\x00"

// affixes returns the text around the digits of a positive or, with sign "-", a negative
// number.
func (f *numberFormat) affixes(sign string) (prefix, suffix string) {
	text := f.styled(number{text: digitsMark, value: rounded{"12345", "6"}}, sign)
	prefix, suffix, _ = strings.Cut(text, digitsMark)
	return prefix, suffix
}

func malformed(what string) (decimal.Decimal, error) {
	return decimal.Decimal{}, fmt.Errorf("locale: %s: %w", what, errs.ErrInvalidFormat)
}

// checkText rejects a missing locale and text too long to read.
func checkText(text, locale string) error {
	if locale == "" {
		return fmt.Errorf("locale: locale must not be empty: %w", errs.ErrInvalidArgType)
	}
	if len(text) > maxInput && longer(text, maxInput) {
		return outOfRange("localized input is too long")
	}
	return nil
}

// longer reports whether text has more than limit UTF-16 units.
func longer(text string, limit int) bool {
	// A unit takes at most three bytes, so most of the over-long text needs no count.
	if len(text) > 3*limit {
		return true
	}
	units := 0
	for _, r := range text {
		if units += utf16.RuneLen(r); units > limit {
			return true
		}
	}
	return false
}

func parse(text, locale string, options Options) (decimal.Decimal, error) {
	if err := checkText(text, locale); err != nil {
		return decimal.Decimal{}, err
	}
	f, err := newNumberFormat(locale, options)
	if err != nil {
		return decimal.Decimal{}, err
	}
	symbols := f.symbols()
	zero := '0'
	if f.data.Zero != "" {
		zero, _ = utf8.DecodeRuneInString(f.data.Zero)
	}
	isDigit := func(r rune) bool { return r >= zero && r <= zero+9 }
	separator := func(r rune) bool { return string(r) == symbols.Group || string(r) == symbols.Decimal }
	body, negative, found := "", false, false
	for _, sign := range [2]string{"", "-"} {
		prefix, suffix := f.affixes(sign)
		if !strings.HasPrefix(text, prefix) || !strings.HasSuffix(text, suffix) || len(text) < len(prefix)+len(suffix) {
			continue
		}
		// The empty affixes of a positive decimal must not take in a negative pattern.
		candidate := text[len(prefix) : len(text)-len(suffix)]
		if strings.ContainsFunc(candidate, isDigit) &&
			!strings.ContainsFunc(candidate, func(r rune) bool { return !isDigit(r) && !separator(r) }) {
			body, negative, found = candidate, sign == "-", true
			break
		}
	}
	if !found {
		return malformed("localized affix or digits do not match the locale")
	}
	whole, fraction, hasPoint := strings.Cut(body, symbols.Decimal)
	if whole == "" || hasPoint && (fraction == "" || strings.Contains(fraction, symbols.Decimal)) {
		return malformed("malformed localized decimal")
	}
	if strings.ContainsFunc(fraction, separator) {
		return malformed("invalid localized digit")
	}
	// canonical collects the number in ASCII; the array holds all but very long ones.
	var buf [64]byte
	digits := buf[:0]
	appendASCII := func(text string) {
		for _, r := range text {
			digits = append(digits, byte(r-zero+'0'))
		}
	}
	groups, total := 0, 0
	for rest, more := whole, true; more; groups++ {
		var g string
		g, rest, more = strings.Cut(rest, symbols.Group)
		if strings.ContainsFunc(g, func(r rune) bool { return !isDigit(r) }) {
			return malformed("invalid localized digit")
		}
		before := len(digits)
		appendASCII(g)
		size := len(digits) - before
		total += size
		switch {
		case g == "":
			return malformed("empty digit group")
		case groups == 0 && !more:
		case !more && size != symbols.Primary,
			groups == 0 && size > symbols.Secondary,
			groups > 0 && more && size != symbols.Secondary:
			return malformed("malformed grouping")
		}
	}
	// Some locales do not group four digits.
	if groups > 1 && total < f.grouped(symbols) {
		return malformed("grouping not used at this magnitude")
	}
	if fraction != "" {
		digits = append(digits, '.')
		appendASCII(fraction)
	}
	canonical := string(digits)
	value, err := decimal.Parse(canonical)
	if err != nil {
		return decimal.Decimal{}, err
	}
	if value.IsZero() {
		return decimal.Decimal{}, nil
	}
	if f.Style == "percent" {
		if value, err = decimal.Parse(value.String() + "e-2"); err != nil {
			return decimal.Decimal{}, err
		}
	}
	if negative {
		value = value.Neg()
	}
	return value, nil
}
