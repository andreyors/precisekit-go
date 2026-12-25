package locale

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/locale/internal/data"
)

// Options mirrors the options of Intl.NumberFormat, with the same names and string values.
// The zero value of a field is its default.
type Options struct {
	Style           string // "decimal", "percent", "currency" or "unit"
	Currency        string // required by the style "currency"
	CurrencyDisplay string // "symbol", "narrowSymbol", "code" or "name"
	CurrencySign    string // "standard" or "accounting"
	Unit            string // required by the style "unit", e.g. "kilometer-per-hour"
	UnitDisplay     string // "short", "narrow" or "long"
	Notation        string // "standard", "scientific", "engineering" or "compact"
	CompactDisplay  string // "short" or "long"
	SignDisplay     string // "auto", "never", "always", "exceptZero" or "negative"
	UseGrouping     string // "auto", "always", "min2" or "false"

	RoundingMode        string // "halfExpand", "halfEven", "ceil", "floor", "expand", "trunc", "halfCeil", "halfFloor", "halfTrunc"
	RoundingPriority    string // "auto", "morePrecision" or "lessPrecision"
	RoundingIncrement   int    // 1, 2, 5, 10, 20, 25, 50, 100, 200, 250, 500, 1000, 2000, 2500 or 5000
	TrailingZeroDisplay string // "auto" or "stripIfInteger"

	// The digit counts are unset when nil, e.g. Options{MaximumFractionDigits: new(0)}.
	MinimumIntegerDigits     *int // 1 to 21
	MinimumFractionDigits    *int // 0 to 100
	MaximumFractionDigits    *int // 0 to 100
	MinimumSignificantDigits *int // 1 to 21
	MaximumSignificantDigits *int // 1 to 21
}

// Columns of the display options of units and compact notation, as data holds them.
var (
	unitDisplays    = []string{"short", "narrow", "long"}
	compactDisplays = []string{"short", "long"}
	increments      = []int{1, 2, 5, 10, 20, 25, 50, 100, 200, 250, 500, 1000, 2000, 2500, 5000}
)

func badOption(name, value string) error {
	return fmt.Errorf("locale: invalid %s %.40q: %w", name, value, errs.ErrInvalidArgValue)
}

func outOfRange(format string, args ...any) error {
	return fmt.Errorf("locale: "+format+": %w", append(args, errs.ErrOutOfRange)...)
}

// pick replaces an empty *value by the first allowed one and rejects any other value.
func pick(name string, value *string, allowed ...string) error {
	if *value == "" {
		*value = allowed[0]
	}
	if !slices.Contains(allowed, *value) {
		return badOption(name, *value)
	}
	return nil
}

// numberFormat is a validated set of options for one locale.
type numberFormat struct {
	locale string
	Options
	digits digitRules
}

func newNumberFormat(locale string, o Options) (*numberFormat, error) {
	locale, err := resolve(locale)
	if err != nil {
		return nil, err
	}
	// Options are checked in the order Intl reads them, so that the first error is the same.
	if err := pickAll(option{"style", &o.Style, []string{"decimal", "percent", "currency", "unit"}}); err != nil {
		return nil, err
	}
	if o.Currency != "" {
		if o.Currency, err = NormalizeCurrency(o.Currency); err != nil {
			return nil, err
		}
	} else if o.Style == "currency" {
		return nil, fmt.Errorf("locale: the currency style needs a currency: %w", errs.ErrInvalidArgType)
	}
	if err := pickAll(
		option{"currencyDisplay", &o.CurrencyDisplay, []string{"symbol", "narrowSymbol", "code", "name"}},
		option{"currencySign", &o.CurrencySign, []string{"standard", "accounting"}},
	); err != nil {
		return nil, err
	}
	if o.Unit != "" {
		if !isUnit(o.Unit) {
			return nil, badOption("unit", o.Unit)
		}
	} else if o.Style == "unit" {
		return nil, fmt.Errorf("locale: the unit style needs a unit: %w", errs.ErrInvalidArgType)
	}
	if err := pickAll(option{"unitDisplay", &o.UnitDisplay, unitDisplays}); err != nil {
		return nil, err
	}
	if err := pickAll(option{"notation", &o.Notation, []string{"standard", "scientific", "engineering", "compact"}}); err != nil {
		return nil, err
	}
	rules, err := newDigitRules(&o)
	if err != nil {
		return nil, err
	}
	if o.UseGrouping == "" {
		o.UseGrouping = "auto"
	}
	if err := pickAll(
		option{"compactDisplay", &o.CompactDisplay, compactDisplays},
		option{"useGrouping", &o.UseGrouping, []string{"auto", "always", "min2", "false"}},
		option{"signDisplay", &o.SignDisplay, []string{"auto", "never", "always", "exceptZero", "negative"}},
	); err != nil {
		return nil, err
	}
	// Compact notation reads "auto" as "min2".
	if o.Notation == "compact" && o.UseGrouping == "auto" {
		o.UseGrouping = "min2"
	}
	return &numberFormat{locale: locale, Options: o, digits: rules}, nil
}

// option is a string option and the values it may take, the default first.
type option struct {
	name    string
	value   *string
	allowed []string
}

func pickAll(options ...option) error {
	for _, o := range options {
		if err := pick(o.name, o.value, o.allowed...); err != nil {
			return err
		}
	}
	return nil
}

// isUnit reports whether unit is a sanctioned unit or two of them joined by "-per-".
func isUnit(unit string) bool {
	simple := data.UnitPatterns["en-US"][0]
	if _, ok := simple[unit]; ok {
		return true
	}
	numerator, denominator, ok := strings.Cut(unit, "-per-")
	_, first := simple[numerator]
	_, second := simple[denominator]
	return ok && first && second
}

// FormatNumber formats value as Intl.NumberFormat does.
func FormatNumber(value decimal.Decimal, locale string, options Options) (string, error) {
	f, err := newNumberFormat(locale, options)
	if err != nil {
		return "", err
	}
	return f.format(value)
}

// FormatCompactNumber abbreviates magnitudes, 1200 giving "1.2K", with at most one decimal
// unless the options say otherwise.
func FormatCompactNumber(value decimal.Decimal, locale string, options Options) (string, error) {
	if options.MaximumFractionDigits == nil {
		options.MaximumFractionDigits = new(1)
	}
	options.Notation = "compact"
	return FormatNumber(value, locale, options)
}

// FormatPercent formats a ratio, 0.125 giving "12.5%", with at most two decimals unless the
// options say otherwise.
func FormatPercent(value decimal.Decimal, locale string, options Options) (string, error) {
	if options.MaximumFractionDigits == nil {
		options.MaximumFractionDigits = new(2)
	}
	options.Style = "percent"
	return FormatNumber(value, locale, options)
}

// FormatCurrency formats an amount of a three-letter currency code, keeping every digit the
// currency shows. Options that ask for another style, currency or a unit are refused.
func FormatCurrency(value decimal.Decimal, currency, locale string, options Options) (string, error) {
	currency, err := NormalizeCurrency(currency)
	if err != nil {
		return "", err
	}
	if options.Style != "" && options.Style != "currency" {
		return "", badOption("style", options.Style)
	}
	// The letters check keeps out what only Unicode folds to ASCII.
	if code := options.Currency; code != "" && (!letters(code, 3) || !strings.EqualFold(code, currency)) {
		return "", badOption("currency", code)
	}
	if options.Unit != "" {
		return "", badOption("unit", options.Unit)
	}
	options.Style, options.Currency = "currency", currency
	return FormatNumber(value, locale, options)
}

// FormatUnit formats a value with a unit such as "kilometer-per-hour".
func FormatUnit(value decimal.Decimal, unit, locale string, options Options) (string, error) {
	// An empty unit is a unit that does not exist, not a missing one.
	if unit == "" {
		return "", badOption("unit", unit)
	}
	options.Style, options.Unit = "unit", unit
	return FormatNumber(value, locale, options)
}

// number is the text of a rounded magnitude, before the style is put around it.
type number struct {
	text   string // digits with separators and any exponent or compact suffix
	neg    bool
	zero   bool // the rounded value is zero
	single bool // shown as exactly "1", which English calls singular
	// abbreviated numbers end in a compact unit such as "K".
	abbreviated bool
}

func (f *numberFormat) format(value decimal.Decimal) (string, error) {
	n, err := f.number(value)
	if err != nil {
		return "", err
	}
	sign := ""
	switch f.SignDisplay {
	case "auto":
		if n.neg {
			sign = "-"
		}
	case "always", "exceptZero":
		if n.zero && f.SignDisplay == "exceptZero" {
			break
		}
		sign = "+"
		if n.neg {
			sign = "-"
		}
	case "negative":
		if n.neg && !n.zero {
			sign = "-"
		}
	}
	plural := 1
	if n.single {
		plural = 0
	}
	switch f.Style {
	case "percent":
		return sign + n.text + "%", nil
	case "unit":
		return strings.Replace(f.unitPattern(plural), "#", sign+n.text, 1), nil
	case "currency":
		return f.money(n, sign, plural), nil
	}
	return sign + n.text, nil
}

func (f *numberFormat) unitPattern(plural int) string {
	display := slices.Index(unitDisplays, f.UnitDisplay)
	simple := data.UnitPatterns[f.locale][display]
	if pattern, ok := simple[f.Unit]; ok {
		return pattern[plural]
	}
	if pattern, ok := data.CompoundPatterns[f.locale][display][f.Unit]; ok {
		return pattern[plural]
	}
	numerator, denominator, _ := strings.Cut(f.Unit, "-per-")
	around := data.PerUnitAffixes[f.locale][display][denominator]
	return around[0] + simple[numerator][plural] + around[1]
}

// money puts a number into the currency pattern of the sign.
func (f *numberFormat) money(n number, sign string, plural int) string {
	text := n.text
	kind, column := 0, symbolColumn
	// An abbreviated amount has no accounting form.
	if f.CurrencySign == "accounting" && !n.abbreviated {
		kind = 1
	}
	symbol := f.Currency
	switch f.CurrencyDisplay {
	case "symbol":
		symbol = currencyText(f.locale, f.Currency, column)
	case "narrowSymbol":
		symbol = currencyText(f.locale, f.Currency, narrowColumn)
	case "name":
		kind, symbol = 2, currencyText(f.locale, f.Currency, singularColumn+plural)
	}
	variant := 0
	switch sign {
	case "-":
		variant = 1
	case "+":
		variant = 2
	}
	pattern := data.CurrencyPatterns[f.locale][kind][variant]
	before, after, _ := strings.Cut(pattern, "#")
	// CLDR puts a no-break space between a digit and a letter of the currency.
	if rest, ok := strings.CutSuffix(before, "¤"); ok {
		if last, _ := utf8.DecodeLastRuneInString(symbol); spaced(last) && text[0] >= '0' && text[0] <= '9' {
			before = rest + "¤\u00a0"
		}
	}
	return strings.Replace(before, "¤", symbol, 1) + text + strings.Replace(after, "¤", symbol, 1)
}

// spaced reports whether a currency character next to a digit needs a space.
func spaced(r rune) bool { return !unicode.IsSymbol(r) && !unicode.Is(unicode.Z, r) }
