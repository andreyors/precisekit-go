package numeric

import (
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/numarg"
	"github.com/andreyors/precisekit-go/internal/paritytest"
)

const mathRecording = "../decimal/testdata/parity/decimal.jsonl"

// values replays a function of a fixed number of numbers.
func values(n int, op func(d []decimal.Decimal) (decimal.Decimal, error)) paritytest.Call {
	return func(args []json.RawMessage) (any, error, bool) {
		parsed := make([]numarg.Value, n)
		d := make([]decimal.Decimal, n)
		for i := range parsed {
			parsed[i] = numarg.Parse(args[i])
			d[i] = parsed[i].D
		}
		if err := numarg.FirstError(parsed...); err != nil {
			return nil, err, true
		}
		result, err := op(d)
		got, err := numarg.Result(numarg.Common(parsed...), result, err)
		return got, err, true
	}
}

// quotient replays a function whose result is a number for two numbers and a string
// otherwise, bigints included.
func quotient(op func(d []decimal.Decimal) (decimal.Decimal, error)) paritytest.Call {
	return func(args []json.RawMessage) (any, error, bool) {
		a, b := numarg.Parse(args[0]), numarg.Parse(args[1])
		if numarg.Common(a, b) == numarg.Number {
			return values(2, op)(args)
		}
		return text(2, op)(args)
	}
}

// text replays a function whose result is a string whatever the arguments are.
func text(n int, op func(d []decimal.Decimal) (decimal.Decimal, error)) paritytest.Call {
	return func(args []json.RawMessage) (any, error, bool) {
		d := make([]decimal.Decimal, n)
		for i := range d {
			v := numarg.Parse(args[i])
			if v.Err != nil {
				return nil, v.Err, true
			}
			d[i] = v.D
		}
		result, err := op(d)
		got, err := numarg.Result(numarg.String, result, err)
		return got, err, true
	}
}

// exactNumbers reports whether the original takes its native shortcut for two numbers,
// which answers an exact integer quotient whatever the precision.
func exactNumbers(a, b float64) bool {
	const safe = 1<<53 - 1
	return a == float64(int64(a)) && b == float64(int64(b)) && a >= -safe && a <= safe && b >= -safe && b <= safe && b != 0 && int64(a)%int64(b) == 0
}

// shortcutDiffers reports a recorded pair of numbers whose integer quotient keeps more
// digits than the precision: the Go API has no number type to treat differently.
func shortcutDiffers(args []json.RawMessage, precision int) bool {
	a, okA := paritytest.NumberArg(args[0])
	b, okB := paritytest.NumberArg(args[1])
	if !okA || !okB || !exactNumbers(a, b) {
		return false
	}
	quotient := decimal.FromInt(int64(a) / int64(b)).String()
	return precision >= 1 && len(quotient) > precision
}

func divideCall(args []json.RawMessage) (any, error, bool) {
	precision, ok := numarg.Precision(args, 2)
	if !ok || shortcutDiffers(args, precision) {
		return nil, nil, false
	}
	// The original checks the precision first.
	if err := checkPrecision(precision); err != nil {
		return nil, err, true
	}
	return quotient(func(d []decimal.Decimal) (decimal.Decimal, error) { return Divide(d[0], d[1], precision) })(args)
}

func percentageCall(args []json.RawMessage) (any, error, bool) {
	precision, ok := numarg.Precision(args, 2)
	if !ok {
		return nil, nil, false
	}
	if err := checkPrecision(precision); err != nil {
		return nil, err, true
	}
	return quotient(func(d []decimal.Decimal) (decimal.Decimal, error) { return Percentage(d[0], d[1], precision) })(args)
}

func percentageChangeCall(args []json.RawMessage) (any, error, bool) {
	precision, ok := numarg.Precision(args, 2)
	if !ok {
		return nil, nil, false
	}
	if err := checkPrecision(precision); err != nil {
		return nil, err, true
	}
	return text(2, func(d []decimal.Decimal) (decimal.Decimal, error) { return PercentageChange(d[0], d[1], precision) })(args)
}

func powerCall(args []json.RawMessage) (any, error, bool) {
	precision, ok := numarg.Precision(args, 2)
	if !ok {
		return nil, nil, false
	}
	if err := checkPrecision(precision); err != nil {
		return nil, err, true
	}
	base, exponent := numarg.Parse(args[0]), numarg.Parse(args[1])
	if err := numarg.FirstError(base, exponent); err != nil {
		return nil, err, true
	}
	kind := numarg.Common(base, exponent)
	// Two bigints must give a bigint, so the original refuses a negative exponent.
	if kind == numarg.Bigint && exponent.D.Sign() < 0 && exponent.D.IsInteger() {
		return nil, nil, false
	}
	result, err := Power(base.D, exponent.D, precision)
	got, err := numarg.Result(kind, result, err)
	return got, err, true
}

// list parses the recorded array of an aggregate. numbers is false when an element is not a
// JavaScript number.
func list(raw json.RawMessage) (parsed []decimal.Decimal, numbers bool, err error, applies bool) {
	var items []json.RawMessage
	if json.Unmarshal(raw, &items) != nil || items == nil {
		return nil, false, nil, false
	}
	numbers = true
	for _, item := range items {
		v := numarg.Parse(item)
		numbers = numbers && v.Kind == numarg.Number
		if v.Err != nil {
			return nil, numbers, v.Err, true
		}
		parsed = append(parsed, v.D)
	}
	return parsed, numbers, nil, true
}

// aggregate replays a function of an array. kind is what the original returns.
func aggregate(kind numarg.Kind, op func(v []decimal.Decimal) (decimal.Decimal, error)) paritytest.Call {
	return func(args []json.RawMessage) (any, error, bool) {
		parsed, numbers, err, applies := list(args[0])
		if !applies || err == nil && kind == numarg.Number && !numbers {
			return nil, nil, false // the number functions reject other types
		}
		if err != nil {
			return nil, err, true
		}
		result, err := op(parsed)
		got, err := numarg.Result(kind, result, err)
		return got, err, true
	}
}

// average replays averageBig and averageValueInArray.
func average(kind numarg.Kind) paritytest.Call {
	return func(args []json.RawMessage) (any, error, bool) {
		precision, ok := numarg.Precision(args, 1)
		if !ok {
			return nil, nil, false
		}
		if err := checkPrecision(precision); err != nil {
			return nil, err, true
		}
		if parsed, numbers, err, applies := list(args[0]); kind == numarg.Number && applies && err == nil && numbers && len(parsed) > 0 {
			// The same native shortcut as in divide.
			total, err := Sum(parsed)
			a, errA := total.Float64()
			if err == nil && errA == nil && total.IsInteger() && exactNumbers(a, float64(len(parsed))) && len(decimal.FromInt(int64(a)/int64(len(parsed))).String()) > precision {
				return nil, nil, false
			}
		}
		return aggregate(kind, func(v []decimal.Decimal) (decimal.Decimal, error) { return Average(v, precision) })(args)
	}
}

// extreme replays minBig and maxBig, which slices.MinFunc and slices.MaxFunc replace.
func extreme(pick func([]decimal.Decimal, func(a, b decimal.Decimal) int) decimal.Decimal) paritytest.Call {
	return func(args []json.RawMessage) (any, error, bool) {
		parsed, _, err, applies := list(args[0])
		switch {
		case !applies:
			return nil, nil, false
		case err != nil:
			return nil, err, true
		case len(parsed) == 0:
			return nil, nil, true // undefined
		}
		return numarg.Digest(pick(parsed, decimal.Decimal.Cmp).String()), nil, true
	}
}

// stringArg replays a conversion, for text arguments only: other types need no conversion in
// Go.
func stringArg(op func(s string) (any, error)) paritytest.Call {
	return func(args []json.RawMessage) (any, error, bool) {
		s, ok := paritytest.StringArg(args[0])
		if !ok {
			return nil, nil, false
		}
		got, err := op(s)
		return got, err, true
	}
}

func safely[T any](value T, ok bool) (any, error) {
	if !ok {
		return nil, nil // null
	}
	return value, nil
}

func safeDecimalStringCall(args []json.RawMessage) (any, error, bool) {
	s, ok := paritytest.StringArg(args[0])
	if !ok {
		// A number or bigint is written out first, as a Go caller would.
		v := numarg.Parse(args[0])
		if v.Err != nil {
			return nil, nil, true
		}
		s = v.D.String()
	}
	got, err := safely(SafeToDecimalString(s))
	return numarg.Digest(got), err, true
}

func randomIntCall(args []json.RawMessage) (any, error, bool) {
	var draws []json.RawMessage
	if err := json.Unmarshal(args[2], &draws); err != nil {
		return nil, fmt.Errorf("%w: draws", errs.ErrInvalidArgType), true
	}
	floats := make([]float64, len(draws))
	for i := range draws {
		floats[i], _ = paritytest.NumberArg(draws[i])
	}
	next := -1
	source := func() float64 { next++; return floats[next%len(floats)] }
	if low, ok := paritytest.BigArg(args[0]); ok {
		high, _ := paritytest.BigArg(args[1])
		got, err := RandomBig(low, high, source)
		if err != nil {
			return nil, err, true
		}
		return numarg.Digest(got), nil, true
	}
	low, ok1 := paritytest.IntArg(args[0])
	high, ok2 := paritytest.IntArg(args[1])
	if !ok1 || !ok2 {
		return nil, nil, false
	}
	got, err := RandomInt(int64(low), int64(high), source)
	return got, err, true
}

// fixed leaves out the recorded calls that pin an upstream bug the port does not repeat.
type fixed struct {
	reason  string
	want    int // how many recorded calls the rule leaves out
	affects func(args []json.RawMessage) bool
}

// underflows reports text of a non-zero number that a float64 holds as zero.
func underflows(args []json.RawMessage) bool {
	s, ok := paritytest.StringArg(args[0])
	mantissa, _, _ := strings.Cut(strings.ToLower(s), "e")
	f, err := strconv.ParseFloat(s, 64)
	return ok && err == nil && f == 0 && strings.ContainsAny(mantissa, "123456789")
}

// overwide reports number bounds that hold 2^53+1 integers.
func overwide(args []json.RawMessage) bool {
	low, ok1 := paritytest.IntArg(args[0])
	high, ok2 := paritytest.IntArg(args[1])
	return ok1 && ok2 && int64(high)-int64(low) == maxSpan
}

// hugeReciprocal reports a negative power just past 1e300000 of a base below 1, which the
// original computes as the reciprocal of an underflowed zero.
func hugeReciprocal(args []json.RawMessage) bool {
	base, errBase := numarg.Parse(args[0]).D.Float64()
	times, errTimes := numarg.Parse(args[1]).D.Float64()
	size := math.Log10(math.Abs(base)) * times
	return errBase == nil && errTimes == nil && times < 0 && size > decimal.MaxExponent && size <= decimal.MaxExponent+1
}

// roundedExponent reports a finite power whose exponent no float64 holds, so that the
// original raised to a neighbouring one.
func roundedExponent(args []json.RawMessage) bool {
	base, errBase := numarg.Parse(args[0]).D.Float64()
	exponent := numarg.Parse(args[1]).D
	times, errTimes := exponent.Float64()
	if errBase != nil || errTimes != nil || !(math.Abs(times*math.Log10(math.Abs(base))) <= decimal.MaxExponent) {
		return false
	}
	nearest, _ := big.NewFloat(times).Int(nil)
	return exponent.IsInteger() && nearest.Cmp(exponent.BigInt()) != 0
}

func TestMathParity(t *testing.T) {
	median := func(v []decimal.Decimal) (decimal.Decimal, error) { return Median(v) }
	unary := func(op func(decimal.Decimal) (decimal.Decimal, error)) paritytest.Call {
		return text(1, func(d []decimal.Decimal) (decimal.Decimal, error) { return op(d[0]) })
	}
	calls := map[string]struct {
		want int
		call paritytest.Call
	}{
		"multiply":            {552, values(2, func(d []decimal.Decimal) (decimal.Decimal, error) { return Multiply(d[0], d[1]) })},
		"divide":              {670, divideCall},
		"power":               {965, powerCall},
		"percentage":          {527, percentageCall},
		"percentageChange":    {514, percentageChangeCall},
		"clamp":               {524, values(3, func(d []decimal.Decimal) (decimal.Decimal, error) { return Clamp(d[0], d[1], d[2]) })},
		"percentToRate":       {357, unary(PercentToRate)},
		"rateToPercent":       {358, unary(RateToPercent)},
		"basisPointsToRate":   {353, unary(BasisPointsToRate)},
		"rateToBasisPoints":   {352, unary(RateToBasisPoints)},
		"sumValueInArray":     {380, aggregate(numarg.Number, Sum)},
		"sumBig":              {330, aggregate(numarg.String, Sum)},
		"averageValueInArray": {378, average(numarg.Number)},
		"averageBig":          {326, average(numarg.String)},
		"median":              {376, aggregate(numarg.Number, median)},
		"medianBig":           {328, aggregate(numarg.String, median)},
		"minBig":              {326, extreme(slices.MinFunc)},
		"maxBig":              {326, extreme(slices.MaxFunc)},
		"randomInt":           {670, randomIntCall},
		"toNumber":            {353, stringArg(func(s string) (any, error) { f, err := ToNumber(s); return f, err })},
		"safeToNumber":        {354, stringArg(func(s string) (any, error) { return safely(SafeToNumber(s)) })},
		"safeToInteger":       {353, stringArg(func(s string) (any, error) { return safely(SafeToInteger(s)) })},
		"safeToBigInt":        {353, stringArg(func(s string) (any, error) { got, err := safely(SafeToBigInt(s)); return numarg.Digest(got), err })},
		"safeToDecimalString": {739, safeDecimalStringCall},
	}
	fixes := map[string]fixed{
		"toNumber":  {"text that underflows to zero is errs.ErrUnderflow", 6, underflows},
		"randomInt": {"a range of 2^53+1 integers is errs.ErrOutOfRange", 1, overwide},
		"power": {"an overflowing reciprocal is errs.ErrOverflow and an exponent keeps every digit", 2, func(args []json.RawMessage) bool {
			return hugeReciprocal(args) || roundedExponent(args)
		}},
	}
	// How many calls of each function read text that is no number.
	unreadable := map[string]int{
		"averageBig":        7,
		"basisPointsToRate": 25,
		"clamp":             11,
		"divide":            184,
		"maxBig":            9,
		"medianBig":         10,
		"minBig":            10,
		"multiply":          161,
		"percentToRate":     20,
		"percentage":        165,
		"percentageChange":  163,
		"power":             1,
		"rateToBasisPoints": 23,
		"rateToPercent":     26,
		"sumBig":            13,
		"toNumber":          106,
	}
	for fn, c := range calls {
		t.Run(fn, func(t *testing.T) {
			code := "ERR_INVALID_NUMBER"
			if fn == "toNumber" {
				code = "ERR_INVALID_ARG_TYPE"
			}
			call := paritytest.Unreadable(t, code, unreadable[fn], c.call)
			rule, excluded := fixes[fn], 0
			paritytest.Run(t, mathRecording, fn, c.want, func(args []json.RawMessage) (any, error, bool) {
				if rule.affects != nil && rule.affects(args) {
					excluded++
					return nil, nil, false
				}
				return call(args)
			})
			if excluded != rule.want {
				t.Errorf("left out %d recorded calls, want %d: %s", excluded, rule.want, rule.reason)
			}
		})
	}
}
