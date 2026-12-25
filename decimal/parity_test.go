package decimal_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/numarg"
	"github.com/andreyors/precisekit-go/internal/paritytest"
)

const recording = "testdata/parity/decimal.jsonl"

// binary replays a function of two numbers.
func binary(op func(a, b decimal.Decimal) (decimal.Decimal, error)) paritytest.Call {
	return func(args []json.RawMessage) (any, error, bool) {
		a, b := numarg.Parse(args[0]), numarg.Parse(args[1])
		if err := numarg.FirstError(a, b); err != nil {
			return nil, err, true
		}
		d, err := op(a.D, b.D)
		got, err := numarg.Result(numarg.Common(a, b), d, err)
		return got, err, true
	}
}

// unary replays a function of one number.
func unary(op func(v numarg.Value) (any, error)) paritytest.Call {
	return func(args []json.RawMessage) (any, error, bool) {
		v := numarg.Parse(args[0])
		if v.Err != nil {
			return nil, v.Err, true
		}
		got, err := op(v)
		return got, err, true
	}
}

func TestParity(t *testing.T) {
	calls := map[string]struct {
		want int
		call paritytest.Call
	}{
		"summary":         {574, binary(decimal.Decimal.Add)},
		"subtract":        {542, binary(decimal.Decimal.Sub)},
		"modulo":          {542, binary(decimal.Decimal.Rem)},
		"gcd":             {738, gcdCall(decimal.GCD)},
		"lcm":             {731, gcdCall(decimal.LCM)},
		"compareNumbers":  {537, compareCall},
		"sign":            {360, unary(func(v numarg.Value) (any, error) { return v.D.Sign(), nil })},
		"isNumeric":       {356, func(args []json.RawMessage) (any, error, bool) { return numarg.Parse(args[0]).Err == nil, nil, true }},
		"toDecimalString": {963, unary(func(v numarg.Value) (any, error) { return numarg.Digest(v.D.String()), nil })},
		"abs":             {355, unary(func(v numarg.Value) (any, error) { return numarg.Result(v.Kind, v.D.Abs(), nil) })},
		"round":           {1174, roundCall},
		"sqrt":            {729, sqrtCall},
		"quo":             {763, quoCall},
		"pow":             {503, powCall},
		"float64":         {418, unary(func(v numarg.Value) (any, error) { f, err := v.D.Float64(); return f, err })},
	}
	// How many calls of each function read text that is no number.
	unreadable := map[string]int{
		"abs":             26,
		"compareNumbers":  157,
		"gcd":             8,
		"lcm":             8,
		"modulo":          157,
		"round":           196,
		"sign":            23,
		"sqrt":            125,
		"subtract":        155,
		"summary":         176,
		"toDecimalString": 25,
	}
	for fn, c := range calls {
		t.Run(fn, func(t *testing.T) {
			paritytest.Run(t, recording, fn, c.want, paritytest.Unreadable(t, "ERR_INVALID_NUMBER", unreadable[fn], c.call))
		})
	}
}

// gcdCall replays gcd and lcm, which return numbers for numbers. Pairs of bigints belong to
// package numeric.
func gcdCall(op func(a, b decimal.Decimal) (decimal.Decimal, error)) paritytest.Call {
	return func(args []json.RawMessage) (any, error, bool) {
		a, b := numarg.Parse(args[0]), numarg.Parse(args[1])
		if err := numarg.FirstError(a, b); err != nil {
			return nil, err, true
		}
		if numarg.Common(a, b) == numarg.Bigint {
			return nil, nil, false
		}
		d, err := op(a.D, b.D)
		got, err := numarg.Result(numarg.Common(a, b), d, err)
		return got, err, true
	}
}

func compareCall(args []json.RawMessage) (any, error, bool) {
	a, b := numarg.Parse(args[0]), numarg.Parse(args[1])
	if err := numarg.FirstError(a, b); err != nil {
		return nil, err, true
	}
	return a.D.Cmp(b.D), nil, true
}

func roundCall(args []json.RawMessage) (any, error, bool) {
	places, mode := 2, decimal.HalfUp
	if len(args) > 1 {
		n, ok := paritytest.IntArg(args[1])
		if !ok {
			return nil, nil, false // a fraction of a place
		}
		places = n
	}
	var modeErr error
	if len(args) > 2 {
		name, _ := paritytest.StringArg(args[2])
		mode, modeErr = decimal.ParseRoundingMode(name)
	}
	v := numarg.Parse(args[0])
	// The original checks places and mode before the value, and returns a bigint unrounded.
	if _, err := decimal.FromInt(0).Round(places, decimal.HalfUp); err != nil {
		return nil, err, true
	}
	if modeErr != nil || v.Err != nil {
		return nil, firstOf(modeErr, v.Err), true
	}
	d := v.D
	var err error
	if v.Kind != numarg.Bigint {
		d, err = d.Round(places, mode)
	}
	got, err := numarg.Result(v.Kind, d, err)
	return got, err, true
}

func firstOf(a, b error) error {
	if a != nil {
		return a
	}
	return b
}

func sqrtCall(args []json.RawMessage) (any, error, bool) {
	precision, ok := numarg.Precision(args, 1)
	if !ok {
		return nil, nil, false
	}
	v := numarg.Parse(args[0])
	// The original checks the precision first.
	if _, err := decimal.FromInt(0).Sqrt(precision); err != nil {
		return nil, err, true
	}
	if v.Err != nil {
		return nil, v.Err, true
	}
	d, err := v.D.Sqrt(precision)
	kind := v.Kind
	if kind != numarg.Number {
		kind = numarg.String
	}
	got, err := numarg.Result(kind, d, err)
	return got, err, true
}

func quoCall(args []json.RawMessage) (any, error, bool) {
	a, b := numarg.Parse(args[0]), numarg.Parse(args[1])
	precision, ok1 := paritytest.IntArg(args[2])
	mode, ok2 := paritytest.IntArg(args[3])
	if !ok1 || !ok2 || numarg.FirstError(a, b) != nil {
		return nil, fmt.Errorf("%w: unreadable recording", errs.ErrInvalidArgType), true
	}
	// decimal.js numbers the modes differently.
	modes := [...]decimal.RoundingMode{decimal.Up, decimal.Down, decimal.Ceil, decimal.Floor, decimal.HalfUp, decimal.HalfDown, decimal.HalfEven}
	d, err := a.D.Quo(b.D, precision, modes[mode])
	got, err := numarg.Result(numarg.String, d, err)
	return got, err, true
}

func powCall(args []json.RawMessage) (any, error, bool) {
	base, exponent := numarg.Parse(args[0]), numarg.Parse(args[1])
	precision := 0
	if len(args) > 2 {
		if n, ok := paritytest.IntArg(args[2]); ok {
			precision = n
		}
	}
	if err := numarg.FirstError(base, exponent); err != nil {
		return nil, err, true
	}
	if base.D.IsZero() && exponent.D.Sign() < 0 && precision != 0 {
		return nil, nil, false // the original's class answers Infinity
	}
	d, err := base.D.Pow(exponent.D, precision)
	got, err := numarg.Result(numarg.String, d, err)
	return got, err, true
}
