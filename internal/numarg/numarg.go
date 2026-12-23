// Package numarg turns the recorded arguments of precisekit's number functions into
// decimals, for the parity tests of packages decimal and numeric.
package numarg

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"math/big"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/paritytest"
)

// Kind is the JavaScript type of a NumericInput.
type Kind int

// The kinds of NumericInput. Other covers every value the functions reject by type.
const (
	Other Kind = iota
	Number
	Bigint
	String
)

// Value is one recorded argument, parsed as the original parses it.
type Value struct {
	Kind Kind
	D    decimal.Decimal
	Err  error // why the original would reject it
}

// Parse reads one recorded argument.
func Parse(raw json.RawMessage) Value {
	v, err := paritytest.Decode(raw)
	if err != nil {
		panic(err)
	}
	var out Value
	switch v := v.(type) {
	case float64:
		out.Kind = Number
		out.D, out.Err = decimal.FromFloat(v)
	case *big.Int:
		out.Kind = Bigint
		out.D, out.Err = decimal.FromBig(v)
	case string:
		out.Kind = String
		out.D, out.Err = decimal.Parse(v)
	default:
		out.Err = fmt.Errorf("%w: %T", errs.ErrInvalidNumber, v)
	}
	return out
}

// Common returns the kind all values share, or String, which is how the original picks the
// type of its result.
func Common(values ...Value) Kind {
	for _, v := range values {
		if v.Kind != values[0].Kind || v.Kind == Other {
			return String
		}
	}
	return values[0].Kind
}

// FirstError returns the error of the first value that has one.
func FirstError(values ...Value) error {
	for _, v := range values {
		if v.Err != nil {
			return v.Err
		}
	}
	return nil
}

// Result converts a result to the type the original returns for kind.
func Result(kind Kind, d decimal.Decimal, err error) (any, error) {
	if err != nil {
		return nil, err
	}
	switch kind {
	case Number:
		return d.Float64()
	case Bigint:
		n := d.BigInt()
		if _, err := decimal.FromBig(n); err != nil {
			return nil, err
		}
		return Digest(n), nil
	}
	return Digest(d.String()), nil
}

// Digest replaces a string or *big.Int of more than 2000 characters by its length and hash,
// as the recorder does, and returns other values as they are.
func Digest(v any) any {
	var text string
	switch v := v.(type) {
	case string:
		text = v
	case *big.Int:
		text = v.String()
	default:
		return v
	}
	if len(text) <= 2000 {
		return v
	}
	return map[string]any{"digits": len(text), "sha256": fmt.Sprintf("%x", sha256.Sum256([]byte(text)))}
}

// Precision reads the optional {"precision": n} argument at index i. applies is false for a
// precision that a Go int cannot hold.
func Precision(args []json.RawMessage, i int) (precision int, applies bool) {
	if len(args) <= i {
		return decimal.DefaultPrecision, true
	}
	var options map[string]json.RawMessage
	if json.Unmarshal(args[i], &options) != nil {
		return 0, false
	}
	raw, ok := options["precision"]
	if !ok {
		return decimal.DefaultPrecision, true
	}
	if v, err := paritytest.Decode(raw); err == nil && v == nil {
		return decimal.DefaultPrecision, true
	}
	f, ok := paritytest.NumberArg(raw)
	if !ok || f != math.Trunc(f) || math.Abs(f) > 1<<40 {
		return 0, false
	}
	return int(f), true
}
