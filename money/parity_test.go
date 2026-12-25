package money_test

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"os"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/numarg"
	"github.com/andreyors/precisekit-go/internal/paritytest"
	"github.com/andreyors/precisekit-go/internal/uni"
	"github.com/andreyors/precisekit-go/locale"
	"github.com/andreyors/precisekit-go/money"
)

const recording = "testdata/parity/money.jsonl"

// jsOptions is every options object of the original's money functions.
type jsOptions struct {
	Currency, RoundingMode, FractionDigits, From, To, FromFractionDigits, ToFractionDigits json.RawMessage
	Locale, CurrencyDisplay, CurrencySign, UseGrouping, Mode, CompoundsPerYear             json.RawMessage
}

func readOptions(raw json.RawMessage) (o jsOptions) {
	if err := json.Unmarshal(raw, &o); err != nil {
		panic(err)
	}
	return o
}

// text reads an optional string. ok is false for another type.
func text(raw json.RawMessage) (s string, ok bool) {
	if raw == nil || string(raw) == `{"$undefined":true}` {
		return "", true
	}
	return paritytest.StringArg(raw)
}

// count reads an optional whole number. ok is false when a Go int cannot hold it.
func count(raw json.RawMessage) (*int, bool) {
	if raw == nil || string(raw) == `{"$undefined":true}` {
		return nil, true
	}
	n, ok := paritytest.IntArg(raw)
	return &n, ok
}

// rounding reads a rounding mode. An unknown name becomes a mode that does not exist.
func rounding(raw json.RawMessage) (*decimal.RoundingMode, bool) {
	name, ok := text(raw)
	if !ok || name == "" {
		return nil, ok
	}
	mode, err := decimal.ParseRoundingMode(name)
	if err != nil {
		mode = 99
	}
	return &mode, true
}

func (j jsOptions) options(currency, digits json.RawMessage) (money.Options, bool) {
	code, ok := paritytest.StringArg(currency)
	mode, modeOK := rounding(j.RoundingMode)
	n, digitsOK := count(digits)
	// Difference: the original upper-cases "ßp" by the Unicode rules into SSP and takes it.
	up := uni.ToUpper(code)
	foreign := strings.ContainsFunc(code, func(r rune) bool { return r >= utf8.RuneSelf }) &&
		len(up) == 3 && strings.Trim(up, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") == "" && (locale.IsSupportedCurrency(up) || n != nil)
	return money.Options{Currency: code, Rounding: mode, FractionDigits: n}, ok && modeOK && digitsOK && !foreign
}

func moneyOptions(raw json.RawMessage) (money.Options, bool) {
	j := readOptions(raw)
	return j.options(j.Currency, j.FractionDigits)
}

// valid returns the error the original would report for these options alone.
func valid(o money.Options) error {
	_, err := money.FromMinorUnits(new(big.Int), o)
	return err
}

// amounts parses amounts in order. The original rounds each before it reads the next, so an
// earlier amount that does not fit the currency wins over a later one that does not parse.
func amounts(o money.Options, raws ...json.RawMessage) ([]decimal.Decimal, error) {
	if err := valid(o); err != nil {
		return nil, err
	}
	out := make([]decimal.Decimal, len(raws))
	for i, raw := range raws {
		v := numarg.Parse(raw)
		if v.Err != nil {
			return nil, v.Err
		}
		if _, err := money.ToMinorUnits(v.D, o); err != nil {
			return nil, err
		}
		out[i] = v.D
	}
	return out, nil
}

func list(raw json.RawMessage) []json.RawMessage {
	var items []json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		panic(err)
	}
	return items
}

func decimals(raws []json.RawMessage) ([]decimal.Decimal, error) {
	out := make([]decimal.Decimal, len(raws))
	for i, raw := range raws {
		v := numarg.Parse(raw)
		if v.Err != nil {
			return nil, v.Err
		}
		out[i] = v.D
	}
	return out, nil
}

// places is the number of decimals of the currency of valid options.
func places(o money.Options) int {
	units, err := money.ToMinorUnits(decimal.FromInt(1), o)
	if err != nil {
		panic(err)
	}
	return len(units.String()) - 1
}

// fixed writes an amount as the original did, with exactly digits decimals. One with more
// decimals is not an amount of the currency: it is written in full, so that it matches
// nothing instead of being rounded into place.
func fixed(d decimal.Decimal, digits int) string {
	if d.DecimalPlaces() > digits {
		return fmt.Sprintf("more than %d decimals: %v", digits, d)
	}
	return d.StringFixed(digits)
}

// plain turns a result into what the recording holds: amounts as the original wrote them,
// with exactly digits decimals.
func plain(v any, digits int) any {
	amount := func(d decimal.Decimal) any { return numarg.Digest(fixed(d, digits)) }
	switch v := v.(type) {
	case decimal.Decimal:
		return amount(v)
	case []decimal.Decimal:
		out := make([]any, len(v))
		for i, d := range v {
			out[i] = amount(d)
		}
		return out
	case money.TaxResult:
		return map[string]any{"subtotal": amount(v.Subtotal), "tax": amount(v.Tax), "total": amount(v.Total)}
	case money.DiscountResult:
		return map[string]any{"original": amount(v.Original), "discount": amount(v.Discount), "final": amount(v.Final)}
	case money.Interest:
		return map[string]any{"principal": amount(v.Principal), "interest": amount(v.Interest), "total": amount(v.Total)}
	case money.Loan:
		return map[string]any{
			"principal": amount(v.Principal), "monthlyPayment": amount(v.MonthlyPayment),
			"totalPayment": amount(v.TotalPayment), "totalInterest": amount(v.TotalInterest),
			"schedule": schedule(v.Schedule, digits),
		}
	}
	return numarg.Digest(v)
}

func schedule(rows []money.Installment, digits int) any {
	written := func(d decimal.Decimal) string { return fixed(d, digits) }
	if len(rows) > 24 {
		var all strings.Builder
		for _, r := range rows {
			fmt.Fprintf(&all, "%d|%s|%s|%s|%s\n", r.Period, written(r.Payment), written(r.Principal), written(r.Interest), written(r.Balance))
		}
		return map[string]any{"rows": len(rows), "sha256": fmt.Sprintf("%x", sha256.Sum256([]byte(all.String())))}
	}
	out := make([]any, len(rows))
	for i, r := range rows {
		out[i] = map[string]any{"period": r.Period, "payment": numarg.Digest(written(r.Payment)), "principal": numarg.Digest(written(r.Principal)), "interest": numarg.Digest(written(r.Interest)), "balance": numarg.Digest(written(r.Balance))}
	}
	return out
}

// result keeps the value of a successful call; written or writtenIn then makes it plain.
func result[T any](v T, err error) (any, error, bool) {
	if err != nil {
		return nil, err, true
	}
	return v, nil, true
}

// writtenIn makes a result plain, writing amounts with digits decimals.
func writtenIn(digits int) func(any, error, bool) (any, error, bool) {
	return func(v any, err error, applies bool) (any, error, bool) {
		if applies && err == nil {
			v = plain(v, digits)
		}
		return v, err, applies
	}
}

// written is writtenIn with the decimals of the currency of the options.
func written(o money.Options) func(any, error, bool) (any, error, bool) {
	return func(v any, err error, applies bool) (any, error, bool) {
		if !applies || err != nil {
			return v, err, applies
		}
		return writtenIn(places(o))(v, err, applies)
	}
}

func fail(err error) (any, error, bool) { return nil, err, true }

var outside = func() (any, error, bool) { return nil, nil, false }

// one replays a function of an amount and options.
func one[T any](f func(decimal.Decimal, money.Options) (T, error)) paritytest.Call {
	return func(args []json.RawMessage) (any, error, bool) {
		o, ok := moneyOptions(args[1])
		if !ok {
			return outside()
		}
		a, err := amounts(o, args[0])
		if err != nil {
			return fail(err)
		}
		return written(o)(result(f(a[0], o)))
	}
}

// two replays a function of two amounts.
func two[T any](f func(a, b decimal.Decimal, o money.Options) (T, error)) paritytest.Call {
	return func(args []json.RawMessage) (any, error, bool) {
		o, ok := moneyOptions(args[2])
		if !ok {
			return outside()
		}
		a, err := amounts(o, args[0], args[1])
		if err != nil {
			return fail(err)
		}
		return written(o)(result(f(a[0], a[1], o)))
	}
}

// scaled replays a function of an amount and a number that is not an amount.
func scaled(f func(a, n decimal.Decimal, o money.Options) (decimal.Decimal, error)) paritytest.Call {
	return func(args []json.RawMessage) (any, error, bool) {
		o, ok := moneyOptions(args[2])
		if !ok {
			return outside()
		}
		a, err := amounts(o, args[0])
		if err != nil {
			return fail(err)
		}
		n := numarg.Parse(args[1])
		if n.Err != nil {
			return fail(n.Err)
		}
		return written(o)(result(f(a[0], n.D, o)))
	}
}

// listed replays a function of a list of amounts.
func listed(f func([]decimal.Decimal, money.Options) (decimal.Decimal, error)) paritytest.Call {
	return func(args []json.RawMessage) (any, error, bool) {
		o, ok := moneyOptions(args[1])
		if !ok {
			return outside()
		}
		a, err := amounts(o, list(args[0])...)
		if err != nil {
			return fail(err)
		}
		// Difference: the original takes amounts of any length.
		if slices.ContainsFunc(a, func(d decimal.Decimal) bool { return d.Exponent() >= money.MaxAmountDigits-2 }) {
			return outside()
		}
		return written(o)(result(f(a, o)))
	}
}

func fromMinorUnits(args []json.RawMessage) (any, error, bool) {
	o, ok := moneyOptions(args[1])
	if !ok {
		return outside()
	}
	units, isBig := paritytest.BigArg(args[0])
	if !isBig {
		// The original also takes integer text, which big.Int reads for a Go caller.
		s, isText := paritytest.StringArg(args[0])
		if !isText {
			return outside()
		}
		if units, isBig = new(big.Int).SetString(s, 10); !isBig {
			return outside()
		}
	}
	return written(o)(result(money.FromMinorUnits(units, o)))
}

func allocate(args []json.RawMessage) (any, error, bool) {
	o, ok := moneyOptions(args[2])
	if !ok {
		return outside()
	}
	a, err := amounts(o, args[0])
	if err != nil {
		return fail(err)
	}
	ratios, err := decimals(list(args[1]))
	if err != nil {
		return fail(err)
	}
	// Difference: the original takes ratios of any spread.
	if slices.ContainsFunc(ratios, func(r decimal.Decimal) bool { return r.Exponent() >= money.MaxRatioDigits }) {
		return outside()
	}
	return written(o)(result(money.Allocate(a[0], ratios, o)))
}

func split(args []json.RawMessage) (any, error, bool) {
	o, ok := moneyOptions(args[2])
	parts, partsOK := paritytest.IntArg(args[1])
	if !ok || !partsOK {
		return outside()
	}
	v := numarg.Parse(args[0])
	if v.Err != nil {
		return fail(v.Err)
	}
	return written(o)(result(money.Split(v.D, parts, o)))
}

func prorate(args []json.RawMessage) (any, error, bool) {
	o, ok := moneyOptions(args[3])
	if !ok {
		return outside()
	}
	a, err := amounts(o, args[0])
	if err != nil {
		return fail(err)
	}
	n, err := decimals(args[1:3])
	if err != nil {
		return fail(err)
	}
	return written(o)(result(money.Prorate(a[0], n[0], n[1], o)))
}

func tax(args []json.RawMessage) (any, error, bool) {
	o, ok := moneyOptions(args[2])
	mode, modeOK := text(readOptions(args[2]).Mode)
	if !ok || !modeOK {
		return outside()
	}
	a, err := amounts(o, args[0])
	if err != nil {
		return fail(err)
	}
	rate := numarg.Parse(args[1])
	if rate.Err != nil {
		return fail(rate.Err)
	}
	return written(o)(result(money.CalculateTax(a[0], rate.D, money.TaxMode(mode), o)))
}

func discount(args []json.RawMessage) (any, error, bool) {
	o, ok := moneyOptions(args[2])
	var d struct {
		Type  string
		Value json.RawMessage
	}
	if !ok || json.Unmarshal(args[1], &d) != nil {
		return outside()
	}
	a, err := amounts(o, args[0])
	if err != nil {
		return fail(err)
	}
	value := numarg.Parse(d.Value)
	got, err := money.ApplyDiscount(a[0], money.Discount{Type: money.DiscountType(d.Type), Value: value.D}, o)
	if err == nil {
		err = value.Err
	}
	return written(o)(result(got, err))
}

func convertArgs(raw json.RawMessage) (money.ConvertOptions, bool) {
	j := readOptions(raw)
	from, fromOK := j.options(j.From, j.FromFractionDigits)
	to, toOK := j.options(j.To, j.ToFractionDigits)
	return money.ConvertOptions{From: from.Currency, To: to.Currency, Rounding: from.Rounding, FromFractionDigits: from.FractionDigits, ToFractionDigits: to.FractionDigits}, fromOK && toOK
}

func convert(args []json.RawMessage) (any, error, bool) {
	o, ok := convertArgs(args[2])
	if !ok {
		return outside()
	}
	from := money.Options{Currency: o.From, Rounding: o.Rounding, FractionDigits: o.FromFractionDigits}
	// Zero at a rate of one succeeds unless the options are bad.
	if _, err := money.Convert(decimal.Decimal{}, decimal.FromInt(1), o); err != nil {
		return fail(err)
	}
	a, err := amounts(from, args[0])
	if err != nil {
		return fail(err)
	}
	rate := numarg.Parse(args[1])
	if rate.Err != nil {
		return fail(rate.Err)
	}
	target := money.Options{Currency: o.To, FractionDigits: o.ToFractionDigits}
	return written(target)(result(money.Convert(a[0], rate.D, o)))
}

// formatArgs reads format options. Other locales than the three are outside the port.
func formatArgs(raw json.RawMessage) (money.FormatOptions, bool) {
	j := readOptions(raw)
	o, ok := moneyOptions(raw)
	f := money.FormatOptions{Options: o}
	var localeOK, displayOK, signOK bool
	f.Locale, localeOK = text(j.Locale)
	f.CurrencyDisplay, displayOK = text(j.CurrencyDisplay)
	f.CurrencySign, signOK = text(j.CurrencySign)
	switch string(j.UseGrouping) {
	case "true":
		f.UseGrouping = "always"
	case "false":
		f.UseGrouping = "false"
	default:
		grouping, groupingOK := text(j.UseGrouping)
		f.UseGrouping, ok = grouping, ok && groupingOK
	}
	switch {
	case f.Locale == "xx", string(j.Locale) == `""`:
		ok = false
	}
	return f, ok && localeOK && displayOK && signOK
}

func format(args []json.RawMessage) (any, error, bool) {
	o, ok := formatArgs(args[1])
	if !ok {
		return outside()
	}
	v := numarg.Parse(args[0])
	if v.Err != nil {
		return fail(v.Err)
	}
	got, err := money.Format(v.D, o)
	// Upstream prints "∞" for an amount beyond a float64; the port writes it in full.
	if _, overflow := v.D.Float64(); err == nil && errors.Is(overflow, errs.ErrOverflow) {
		return outside()
	}
	return result(got, err)
}

func compound(args []json.RawMessage) (any, error, bool) {
	base, ok := moneyOptions(args[3])
	periods, periodsOK := count(readOptions(args[3]).CompoundsPerYear)
	if !ok || !periodsOK {
		return outside()
	}
	o := money.CompoundOptions{Options: base, CompoundsPerYear: periods}
	var in [3]decimal.Decimal // zero stands for a value that does not parse
	var parseErr error
	for i := range in {
		v := numarg.Parse(args[i])
		if v.Err != nil {
			parseErr = v.Err
			break
		}
		in[i] = v.D
	}
	got, err := money.CompoundInterest(in[0], in[1], in[2], o)
	if err == nil {
		err = parseErr
	}
	return written(base)(result(got, err))
}

func loan(args []json.RawMessage) (money.Loan, error, bool) {
	o, ok := moneyOptions(args[3])
	months, monthsOK := paritytest.IntArg(args[2])
	if !ok || !monthsOK {
		return money.Loan{}, nil, false
	}
	var in [2]decimal.Decimal
	var parseErr error
	for i := range in {
		v := numarg.Parse(args[i])
		if v.Err != nil {
			parseErr = v.Err
			break
		}
		in[i] = v.D
	}
	// Difference: the original takes a principal of any length.
	if in[0].Exponent() >= money.MaxAmountDigits {
		return money.Loan{}, nil, false
	}
	got, err := money.AmortizeLoan(in[0], in[1], months, o)
	if err == nil {
		err = parseErr
	}
	return got, err, true
}

// amortize is loan with the original's errors in the monthly payment set aside. It lost the
// digits of a small rate - below 1e-50 it took the payment of a free loan, and from there
// up it subtracted two close powers - and rounded a payment next to a whole or half unit by
// the error of 60 digits. A recorded payment that is not the annuity is outside, once Go's
// is checked to be. At a rate below 1e-20 every payment is checked.
func amortize(t *testing.T) paritytest.Call {
	recorded := recordedPayments(t)
	return func(args []json.RawMessage) (any, error, bool) {
		got, err, applies := loan(args)
		o, _ := moneyOptions(args[3])
		if !applies {
			return outside()
		}
		if err != nil {
			return fail(err)
		}
		rate := numarg.Parse(args[1]).D
		if rate.Sign() <= 0 || got.Principal.Sign() <= 0 {
			return written(o)(result(got, nil))
		}
		digest, err := json.Marshal(numarg.Digest(fixed(got.MonthlyPayment, places(o))))
		if err != nil {
			t.Fatal(err)
		}
		changed := recorded[fmt.Sprintf("%s", args)] != string(digest)
		tiny := rate.Exponent() < -20
		if !changed && !tiny {
			return written(o)(result(got, nil))
		}
		mode := decimal.HalfEven
		if m, _ := rounding(readOptions(args[3]).RoundingMode); m != nil {
			mode = *m
		}
		months, _ := paritytest.IntArg(args[2])
		digits := places(o)
		want := exactPayment(t, fixed(got.Principal, digits), rate, months, digits, mode)
		payment := fixed(got.MonthlyPayment, digits)
		// Go works to 60 significant digits, so a longer payment agrees in its first 55.
		same := len(payment) == len(want) && payment[:min(55, len(want))] == want[:min(55, len(want))]
		if !same && tiny {
			return nil, fmt.Errorf("monthlyPayment %s, the annuity is %s", payment, want), true
		}
		if same && changed {
			return outside()
		}
		return written(o)(result(got, nil))
	}
}

// recordedPayments is the monthlyPayment of every loan the original computed, by its
// arguments.
func recordedPayments(t *testing.T) map[string]string {
	file, err := os.ReadFile(recording)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for line := range strings.Lines(string(file)) {
		var r struct {
			Fn   string
			Args []json.RawMessage
			OK   struct{ MonthlyPayment json.RawMessage }
		}
		if !strings.Contains(line, `"fn":"amortizeLoan"`) {
			continue
		}
		if err := json.Unmarshal([]byte(line), &r); err != nil {
			continue // a payment in a result of another shape
		}
		out[fmt.Sprintf("%s", r.Args)] = string(r.OK.MonthlyPayment)
	}
	return out
}

// helper replays a method of the helper made from the first argument.
func helper(f func(h *money.Helper, args []json.RawMessage) (any, error, bool)) paritytest.Call {
	return func(args []json.RawMessage) (any, error, bool) {
		o, ok := formatArgs(args[0])
		if !ok {
			return outside()
		}
		h, err := money.NewHelper(o)
		if err != nil {
			return fail(err)
		}
		return writtenIn(h.FractionDigits())(f(h, args[1:]))
	}
}

// method replays a helper method of one amount.
func method[T any](f func(*money.Helper, decimal.Decimal) (T, error)) paritytest.Call {
	return helper(func(h *money.Helper, args []json.RawMessage) (any, error, bool) {
		v := numarg.Parse(args[0])
		if v.Err != nil {
			return fail(v.Err)
		}
		return result(f(h, v.D))
	})
}

// numbers replays a helper method of several numbers.
func numbers[T any](f func(*money.Helper, []decimal.Decimal) (T, error), raws func([]json.RawMessage) []json.RawMessage) paritytest.Call {
	return helper(func(h *money.Helper, args []json.RawMessage) (any, error, bool) {
		n, err := decimals(raws(args))
		if err != nil {
			return fail(err)
		}
		return result(f(h, n))
	})
}

func all(args []json.RawMessage) []json.RawMessage   { return args }
func first(args []json.RawMessage) []json.RawMessage { return list(args[0]) }

func TestParity(t *testing.T) {
	calls := map[string]struct {
		want int
		call paritytest.Call
	}{
		"toMinorUnits":      {1191, one(money.ToMinorUnits)},
		"fromMinorUnits":    {967, fromMinorUnits},
		"addMoney":          {730, two(money.Add)},
		"subtractMoney":     {701, two(money.Subtract)},
		"compareMoney":      {700, two(money.Compare)},
		"multiplyMoney":     {701, scaled(money.Multiply)},
		"percentageOfMoney": {700, scaled(money.PercentageOf)},
		"absMoney":          {700, one(money.Abs)},
		"negateMoney":       {702, one(money.Negate)},
		"isZeroMoney":       {700, one(money.IsZero)},
		"isPositiveMoney":   {735, one(money.IsPositive)},
		"isNegativeMoney":   {700, one(money.IsNegative)},
		"roundMoney":        {814, one(money.Round)},
		"sumMoney":          {507, listed(money.Sum)},
		"minMoney":          {507, listed(money.Min)},
		"maxMoney":          {507, listed(money.Max)},
		"allocateMoney":     {917, allocate},
		"splitMoney":        {637, split},
		"prorateMoney":      {610, prorate},
		"calculateTax":      {712, tax},
		"applyDiscount":     {718, discount},
		"convertMoney":      {712, convert},
		"formatMoney":       {2750, format},
		"compoundInterest":  {735, compound},
		"amortizeLoan":      {504, amortize(t)},

		"helper.toMinorUnits": {100, method((*money.Helper).ToMinorUnits)},
		"helper.fromMinorUnits": {100, helper(func(h *money.Helper, args []json.RawMessage) (any, error, bool) {
			units, ok := paritytest.BigArg(args[0])
			if !ok {
				return outside()
			}
			return result(h.FromMinorUnits(units))
		})},
		"helper.add":      {103, numbers(func(h *money.Helper, n []decimal.Decimal) (decimal.Decimal, error) { return h.Add(n[0], n[1]) }, all)},
		"helper.subtract": {100, numbers(func(h *money.Helper, n []decimal.Decimal) (decimal.Decimal, error) { return h.Subtract(n[0], n[1]) }, all)},
		"helper.sum":      {100, numbers((*money.Helper).Sum, first)},
		"helper.compare":  {100, numbers(func(h *money.Helper, n []decimal.Decimal) (int, error) { return h.Compare(n[0], n[1]) }, all)},
		"helper.multiply": {100, numbers(func(h *money.Helper, n []decimal.Decimal) (decimal.Decimal, error) { return h.Multiply(n[0], n[1]) }, all)},
		"helper.allocate": {100, helper(func(h *money.Helper, args []json.RawMessage) (any, error, bool) {
			a, err := decimals(args[:1])
			if err != nil {
				return fail(err)
			}
			ratios, err := decimals(list(args[1]))
			if err != nil {
				return fail(err)
			}
			return result(h.Allocate(a[0], ratios))
		})},
		"helper.split": {100, helper(func(h *money.Helper, args []json.RawMessage) (any, error, bool) {
			a, err := decimals(args[:1])
			if err != nil {
				return fail(err)
			}
			parts, ok := paritytest.IntArg(args[1])
			if !ok {
				return outside()
			}
			return result(h.Split(a[0], parts))
		})},
		"helper.prorate": {100, numbers(func(h *money.Helper, n []decimal.Decimal) (decimal.Decimal, error) {
			return h.Prorate(n[0], n[1], n[2])
		}, all)},
		"helper.percentageOf": {100, numbers(func(h *money.Helper, n []decimal.Decimal) (decimal.Decimal, error) { return h.PercentageOf(n[0], n[1]) }, all)},
		"helper.calculateTax": {100, helper(func(h *money.Helper, args []json.RawMessage) (any, error, bool) {
			n, err := decimals(args[:2])
			if err != nil {
				return fail(err)
			}
			mode, _ := paritytest.StringArg(args[2])
			return result(h.CalculateTax(n[0], n[1], money.TaxMode(mode)))
		})},
		"helper.applyDiscount": {100, helper(func(h *money.Helper, args []json.RawMessage) (any, error, bool) {
			var d struct {
				Type  string
				Value json.RawMessage
			}
			if json.Unmarshal(args[1], &d) != nil {
				return outside()
			}
			n, err := decimals([]json.RawMessage{args[0], d.Value})
			if err != nil {
				return fail(err)
			}
			return result(h.ApplyDiscount(n[0], money.Discount{Type: money.DiscountType(d.Type), Value: n[1]}))
		})},
		"helper.abs":        {100, method((*money.Helper).Abs)},
		"helper.negate":     {100, method((*money.Helper).Negate)},
		"helper.min":        {100, numbers((*money.Helper).Min, first)},
		"helper.max":        {100, numbers((*money.Helper).Max, first)},
		"helper.isZero":     {100, method((*money.Helper).IsZero)},
		"helper.isPositive": {100, method((*money.Helper).IsPositive)},
		"helper.isNegative": {100, method((*money.Helper).IsNegative)},
		"helper.convert": {100, helper(func(h *money.Helper, args []json.RawMessage) (any, error, bool) {
			n, err := decimals(args[:2])
			if err != nil {
				return fail(err)
			}
			to, _ := paritytest.StringArg(args[2])
			return written(money.Options{Currency: to})(result(h.Convert(n[0], n[1], to)))
		})},
		"helper.round":  {100, method((*money.Helper).Round)},
		"helper.format": {100, method((*money.Helper).Format)},
	}
	// How many calls of each function read text that is no number.
	unreadable := map[string]int{
		"allocateMoney":    3,
		"amortizeLoan":     2,
		"applyDiscount":    1,
		"calculateTax":     2,
		"compoundInterest": 3,
		"convertMoney":     1,
		"formatMoney":      6,
		"isPositiveMoney":  6,
		"maxMoney":         2,
		"minMoney":         2,
		"prorateMoney":     2,
		"sumMoney":         2,
		"toMinorUnits":     24,
	}
	for fn, c := range calls {
		t.Run(fn, func(t *testing.T) {
			call := c.call
			if n := unreadable[fn]; n > 0 {
				call = paritytest.Unreadable(t, "ERR_INVALID_NUMBER", n, call)
			}
			paritytest.Run(t, recording, fn, c.want, call)
		})
	}
}
