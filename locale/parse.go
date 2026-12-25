package locale

import (
	"fmt"
	"strings"
	"unicode/utf16"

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

// affix is the text around the digits of a positive or a negative number.
type affix struct {
	prefix, suffix string
	negative       bool
}

func isDigit(r rune) bool { return r >= '0' && r <= '9' }

func (f *numberFormat) affixes() ([2]affix, error) {
	var affixes [2]affix
	for i, sample := range []int64{123456, -123456} {
		value, err := decimal.New(decimal.FromInt(sample).BigInt(), -1)
		if err != nil {
			return affixes, err
		}
		text, err := f.format(value)
		if err != nil {
			return affixes, err
		}
		first, last := strings.IndexFunc(text, isDigit), strings.LastIndexFunc(text, isDigit)
		affixes[i] = affix{text[:first], text[last+1:], sample < 0}
	}
	return affixes, nil
}

func malformed(what string) (decimal.Decimal, error) {
	return decimal.Decimal{}, fmt.Errorf("locale: %s: %w", what, errs.ErrInvalidFormat)
}

// checkText rejects a missing locale and text too long to read.
func checkText(text, locale string) error {
	if locale == "" {
		return fmt.Errorf("locale: locale must not be empty: %w", errs.ErrInvalidArgType)
	}
	if len(text) > maxInput && len(utf16.Encode([]rune(text))) > maxInput {
		return outOfRange("localized input is too long")
	}
	return nil
}

func parse(text, locale string, options Options) (decimal.Decimal, error) {
	if err := checkText(text, locale); err != nil {
		return decimal.Decimal{}, err
	}
	f, err := newNumberFormat(locale, options)
	if err != nil {
		return decimal.Decimal{}, err
	}
	affixes, err := f.affixes()
	if err != nil {
		return decimal.Decimal{}, err
	}
	group, point := separators(f.locale)
	separator := func(r rune) bool { return string(r) == group || string(r) == point }
	body, negative, found := "", false, false
	for _, a := range affixes {
		if !strings.HasPrefix(text, a.prefix) || !strings.HasSuffix(text, a.suffix) || len(text) < len(a.prefix)+len(a.suffix) {
			continue
		}
		// The empty affixes of a positive decimal must not take in a negative pattern.
		candidate := text[len(a.prefix) : len(text)-len(a.suffix)]
		if strings.ContainsFunc(candidate, isDigit) &&
			!strings.ContainsFunc(candidate, func(r rune) bool { return !isDigit(r) && !separator(r) }) {
			body, negative, found = candidate, a.negative, true
			break
		}
	}
	if !found {
		return malformed("localized affix or digits do not match the locale")
	}
	whole, fraction, hasPoint := strings.Cut(body, point)
	if whole == "" || hasPoint && (fraction == "" || strings.Contains(fraction, point)) {
		return malformed("malformed localized decimal")
	}
	if strings.ContainsFunc(fraction, separator) {
		return malformed("invalid localized digit")
	}
	groups := strings.Split(whole, group)
	for i, g := range groups {
		switch {
		case g == "":
			return malformed("empty digit group")
		case len(groups) == 1:
		case i == 0 && len(g) > 3, i > 0 && len(g) != 3:
			return malformed("malformed grouping")
		}
	}
	canonical := strings.Join(groups, "")
	if fraction != "" {
		canonical += "." + fraction
	}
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
