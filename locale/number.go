package locale

import (
	"cmp"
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
	data *data.NumberData
	Options
	digits digitRules
}

// newNumberFormat stays small enough to be inlined, so that the format of a single call
// does not leave the stack.
func newNumberFormat(locale string, o Options) (*numberFormat, error) {
	f := &numberFormat{Options: o}
	return f, f.resolve(locale)
}

// resolve checks the options of f, fills in their defaults and reads its locale.
func (f *numberFormat) resolve(locale string) error {
	o := &f.Options
	found, err := localeData(locale)
	if err != nil {
		return err
	}
	// Options are checked in the order Intl reads them, so that the first error is the same.
	if err := pick("style", &o.Style, "decimal", "percent", "currency", "unit"); err != nil {
		return err
	}
	if o.Currency != "" {
		if o.Currency, err = NormalizeCurrency(o.Currency); err != nil {
			return err
		}
	} else if o.Style == "currency" {
		return fmt.Errorf("locale: the currency style needs a currency: %w", errs.ErrInvalidArgType)
	}
	if err := pick("currencyDisplay", &o.CurrencyDisplay, "symbol", "narrowSymbol", "code", "name"); err != nil {
		return err
	}
	if err := pick("currencySign", &o.CurrencySign, "standard", "accounting"); err != nil {
		return err
	}
	if o.Unit != "" {
		if !isUnit(o.Unit) {
			return badOption("unit", o.Unit)
		}
	} else if o.Style == "unit" {
		return fmt.Errorf("locale: the unit style needs a unit: %w", errs.ErrInvalidArgType)
	}
	if err := pick("unitDisplay", &o.UnitDisplay, unitDisplays...); err != nil {
		return err
	}
	if err := pick("notation", &o.Notation, "standard", "scientific", "engineering", "compact"); err != nil {
		return err
	}
	rules, err := newDigitRules(o)
	if err != nil {
		return err
	}
	if o.UseGrouping == "" {
		o.UseGrouping = "auto"
	}
	if err := pick("compactDisplay", &o.CompactDisplay, compactDisplays...); err != nil {
		return err
	}
	if err := pick("useGrouping", &o.UseGrouping, "auto", "always", "min2", "false"); err != nil {
		return err
	}
	if err := pick("signDisplay", &o.SignDisplay, "auto", "never", "always", "exceptZero", "negative"); err != nil {
		return err
	}
	// Compact notation reads "auto" as "min2".
	if o.Notation == "compact" && o.UseGrouping == "auto" {
		o.UseGrouping = "min2"
	}
	f.data, f.digits = &found.Numbers, rules
	return nil
}

var units = strings.Fields(data.Units)

// isUnit reports whether unit is a sanctioned unit or two of them joined by "-per-".
func isUnit(unit string) bool {
	if slices.Contains(units, unit) {
		return true
	}
	numerator, denominator, ok := strings.Cut(unit, "-per-")
	return ok && slices.Contains(units, numerator) && slices.Contains(units, denominator)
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

// number is a rounded magnitude and its text, before the style is put around it.
type number struct {
	text  string // native digits with separators and any exponent
	value rounded
	// exponent is the power of ten that the text leaves to an exponent or a compact unit.
	exponent int
	neg      bool
	zero     bool // the rounded value is zero
	one      bool // shown as exactly "1"
	// compact are the forms of the compact unit; nil writes the number in full.
	compact data.Forms
	// full is the number before the compact unit divided it, which names units and
	// currencies; it is set only where compact notation needs such a name.
	full    rounded
	fullOne bool // full is exactly "1"
}

// category is the plural category of the value shown.
func (f *numberFormat) category(n number) (category string, one bool) {
	if f.Notation == "compact" {
		return f.plural(newOperands(n.full, 0)), n.fullOne
	}
	return f.plural(newOperands(n.value, n.exponent)), n.one
}

// amount is the number inside a unit or a currency name, and the sign left for around it. A
// compact unit that begins with a word keeps the sign next to the digits.
func (f *numberFormat) amount(n number, sign string) (text, outer string) {
	text = f.abbreviate(n, "")
	if n.compact != nil {
		category := f.plural(newOperands(n.value, 0))
		_, signed := n.compact.Get(sign + category)
		if !signed {
			_, signed = n.compact.Get(sign + "other")
		}
		if before, _, _ := strings.Cut(text, n.text); signed && sign != "" || strings.IndexFunc(before, unicode.IsLetter) >= 0 {
			return f.abbreviate(n, sign), ""
		}
	}
	return text, sign
}

func (f *numberFormat) plural(o operands) string {
	if rule, ok := pluralRules[f.data.Plural]; ok {
		return rule(o)
	}
	return "other"
}

// pattern returns the pattern of p for the sign, which is "", "-" or "+".
func (f *numberFormat) pattern(p data.Signed, sign string) string {
	switch {
	case sign == "-" && p[1] != "":
		return p[1]
	case sign == "+" && p[2] != "":
		return p[2]
	}
	return f.signed(p[0], sign)
}

// signed puts the sign of the locale on the number of a pattern.
func (f *numberFormat) signed(pattern, sign string) string {
	around := ""
	switch sign {
	case "":
		return pattern
	case "-":
		around = cmp.Or(f.data.Negative, "-"+data.NumberMark)
	case "+":
		around = cmp.Or(f.data.Plus, "+"+data.NumberMark)
	}
	if pattern == data.NumberMark {
		return around
	}
	return strings.Replace(pattern, data.NumberMark, around, 1)
}

// form picks the pattern of a plural category and a sign.
func (f *numberFormat) form(forms data.Forms, category string, one bool, sign string) string {
	keys := [3]string{"=1", category, "other"}
	from := 1
	if one {
		from = 0
	}
	for _, key := range keys[from:] {
		if sign != "" {
			if pattern, ok := forms.Get(sign + key); ok {
				return pattern
			}
		}
		if pattern, ok := forms.Get(key); ok {
			return f.signed(pattern, sign)
		}
	}
	return f.signed(data.NumberMark, sign)
}

// sign is "", "-" or "+" as signDisplay asks.
func (f *numberFormat) sign(n number) string {
	plus := false
	switch f.SignDisplay {
	case "never":
		return ""
	case "negative":
		if n.zero {
			return ""
		}
	case "exceptZero":
		if n.zero {
			return ""
		}
		plus = true
	case "always":
		plus = true
	}
	switch {
	case n.neg:
		return "-"
	case plus:
		return "+"
	}
	return ""
}

func (f *numberFormat) format(value decimal.Decimal) (string, error) {
	n, err := f.number(value)
	if err != nil {
		return "", err
	}
	return f.styled(n, f.sign(n)), nil
}

// styled puts the style, the compact unit and the sign around the text of a number.
func (f *numberFormat) styled(n number, sign string) string {
	switch f.Style {
	case "currency":
		return f.money(n, sign)
	case "percent":
		// Intl writes an abbreviated percentage as the unit.
		if f.Notation == "compact" {
			return f.unit(n, sign, "short", "percent")
		}
		return strings.Replace(f.pattern(f.data.PercentPattern, sign), data.NumberMark, f.abbreviate(n, ""), 1)
	case "unit":
		return f.unit(n, sign, f.UnitDisplay, f.Unit)
	}
	return f.abbreviate(n, sign)
}

// abbreviate puts the number into its compact unit, if it has one.
func (f *numberFormat) abbreviate(n number, sign string) string {
	if n.compact == nil {
		if sign == "" {
			return n.text
		}
		return strings.Replace(f.signed(data.NumberMark, sign), data.NumberMark, n.text, 1)
	}
	return strings.Replace(f.form(n.compact, f.plural(newOperands(n.value, 0)), n.one, sign), data.NumberMark, n.text, 1)
}

func (f *numberFormat) unit(n number, sign, unitDisplay, unit string) string {
	display := slices.Index(unitDisplays, unitDisplay)
	category, one := f.category(n)
	amount, sign := f.amount(n, sign)
	fill := func(forms data.Forms) string {
		return strings.Replace(f.form(forms, category, one, sign), data.NumberMark, amount, 1)
	}
	numerator, denominator, compound := strings.Cut(unit, "-per-")
	// An abbreviated percentage has patterns of its own and keeps its denominator.
	abbreviated := numerator == "percent" && f.Notation == "compact"
	if !abbreviated {
		if forms, ok := f.data.Units[display].Get(unit); ok {
			return fill(forms)
		}
		if forms, ok := f.data.Compounds[display].Get(unit); ok {
			return fill(forms)
		}
	}
	forms := f.data.Units[display].Of(numerator)
	if abbreviated && unitDisplay != "long" && f.data.CompactPercent != nil {
		forms = f.data.CompactPercent[display]
	}
	if !compound {
		return fill(forms)
	}
	around := f.data.Per[display].Of(denominator)
	return around[0] + fill(forms) + around[1]
}

// currencyName is the name of the currency after a number of the category.
func (f *numberFormat) currencyName(code, category string, one, abbreviated bool) string {
	currency := f.data.Currencies.Of(code)
	name := cmp.Or(currency.Plural.Of(category), currency.Plural.Of("other"), currency.Name, code)
	if exact, ok := currency.Plural.Get("=1"); ok && one {
		name = exact
	}
	if !abbreviated {
		return currency.Trail + name
	}
	return name
}

func (f *numberFormat) symbol(code, display string) string {
	return currencySymbol(f.data, code, display)
}

func currencySymbol(numbers *data.NumberData, code, display string) string {
	currency := numbers.Currencies.Of(code)
	switch display {
	case "symbol":
		return cmp.Or(currency.Symbol, code)
	case "narrowSymbol":
		return cmp.Or(currency.Narrow, currency.Symbol, code)
	}
	return code
}

// lettered reports whether the side of symbol next to the number needs the patterns of
// letters.
func lettered(symbol string, patterns data.Signed) bool {
	var r rune
	if strings.Index(patterns[0], data.CurrencyMark) < strings.Index(patterns[0], data.NumberMark) {
		r, _ = utf8.DecodeLastRuneInString(symbol)
	} else {
		r, _ = utf8.DecodeRuneInString(symbol)
	}
	return !unicode.IsSymbol(r) && !unicode.Is(unicode.Z, r)
}

// compactSides is a compact pattern that shows on which side of the number the currency
// stands, which may differ from the side in full amounts.
func compactSides(rows []data.Compact) data.Signed {
	for _, row := range rows {
		if pattern := row.Forms.Of("other"); strings.Contains(pattern, data.CurrencyMark) {
			return data.Signed{pattern}
		}
	}
	return data.Signed{}
}

// sheet is the index of the currency patterns: standard or accounting. An amount that never
// shows its sign has no accounting form.
func (f *numberFormat) sheet() int {
	if f.CurrencySign == "accounting" && f.SignDisplay != "never" {
		return 1
	}
	return 0
}

func (f *numberFormat) override(sign int) (data.Override, bool) {
	if len(f.data.Overrides) == 0 {
		return data.Override{}, false
	}
	override, ok := f.data.Overrides.Get(f.Currency + " " + f.CurrencyDisplay + " " + [2]string{"standard", "accounting"}[sign])
	return override, ok
}

// compactTrail is the right-to-left mark that closes a symbol in full amounts, which the
// compact patterns, being shared by all currencies, leave out.
func (f *numberFormat) compactTrail(pattern string) string {
	const closed = data.CurrencyMark + "\u200f"
	override, ok := f.override(0)
	if ok && strings.HasSuffix(override.Pattern[0], closed) && !strings.HasSuffix(f.data.Currency[0][0], closed) &&
		strings.HasSuffix(pattern, data.CurrencyMark) {
		return "\u200f"
	}
	return ""
}

// money puts a number into the currency pattern of the sign.
func (f *numberFormat) money(n number, sign string) string {
	if f.CurrencyDisplay == "name" {
		category, one := f.category(n)
		amount, sign := f.amount(n, sign)
		// Intl leaves this part out only where a compact unit stands in for the digits.
		if n.compact == nil {
			amount = f.data.Currencies.Of(f.Currency).Lead + amount
		}
		text := strings.Replace(f.form(f.data.CurrencyName, category, one, sign), data.NumberMark, amount, 1)
		// Where compact amounts drop a part of the name, a plain space follows their suffix.
		if n.compact != nil && f.data.Currencies.Of(f.Currency).Trail != "" {
			text = strings.Replace(text, "\u00a0"+data.CurrencyMark, " "+data.CurrencyMark, 1)
		}
		return strings.Replace(text, data.CurrencyMark, f.currencyName(f.Currency, category, one, n.compact != nil), 1)
	}
	symbol := f.symbol(f.Currency, f.CurrencyDisplay)
	text := n.text
	var pattern string
	if n.compact != nil {
		pattern = f.form(n.compact, f.plural(newOperands(n.value, 0)), n.one, sign)
		pattern += f.compactTrail(pattern)
	} else {
		kind := f.sheet()
		if f.Notation == "compact" && n.exponent != 0 {
			kind = 0
		}
		if override, ok := f.override(kind); ok {
			pattern = f.pattern(override.Pattern, sign)
		} else if lettered(symbol, f.data.Currency[kind]) && f.data.Alpha != [2]data.Signed{} {
			pattern = f.pattern(f.data.Alpha[kind], sign)
		} else {
			pattern = f.pattern(f.data.Currency[kind], sign)
		}
	}
	before, after, found := strings.Cut(pattern, data.NumberMark)
	head, first, tail := around(before, symbol)
	if !found {
		return head + first + tail
	}
	middle, second, end := around(after, symbol)
	return head + first + tail + text + middle + second + end
}

// around splits a part of a currency pattern at its mark, to be joined with the symbol.
func around(part, symbol string) (before, mark, after string) {
	before, after, found := strings.Cut(part, data.CurrencyMark)
	if !found {
		symbol = ""
	}
	return before, symbol, after
}
