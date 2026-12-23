package locale

import (
	"bufio"
	"encoding/json"
	"errors"
	"math"
	"math/big"
	"os"
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/paritytest"
)

const recording = "testdata/parity/locale.jsonl"

func unmarshal[T any](t *testing.T, raw json.RawMessage) (v T) {
	t.Helper()
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("argument %s: %v", raw, err)
	}
	return v
}

// options reads an argument that the original may leave out.
func options[T any](t *testing.T, args []json.RawMessage, i int) (v T) {
	t.Helper()
	if i < len(args) && args[i][0] == '{' {
		return unmarshal[T](t, args[i])
	}
	return v
}

// amount converts a recorded number, bigint or string the way a Go caller would.
func amount(raw json.RawMessage) (value decimal.Decimal, err error, applies bool) {
	v, err := paritytest.Decode(raw)
	if err != nil {
		return value, err, false
	}
	switch v := v.(type) {
	case string:
		value, err = decimal.Parse(v)
	case float64:
		value, err = decimal.FromFloat(v)
	case *big.Int:
		value, err = decimal.FromBig(v)
	default:
		return value, nil, false // a Decimal holds only numbers
	}
	return value, err, true
}

type jsOptions struct {
	Options
	UseGrouping any
}

func formatOptions(t *testing.T, args []json.RawMessage, i int) Options {
	o := options[jsOptions](t, args, i)
	switch g := o.UseGrouping.(type) {
	case bool:
		o.Options.UseGrouping = map[bool]string{true: "always", false: "false"}[g]
	case string:
		o.Options.UseGrouping = g
	}
	return o.Options
}

// formatter replays a function of a value, then strings, then an optional options object.
func formatter(t *testing.T, names int, fn func(decimal.Decimal, []string, Options) (string, error)) paritytest.Call {
	return func(a []json.RawMessage) (any, error, bool) {
		value, err, applies := amount(a[0])
		if !applies || err != nil {
			return nil, err, applies
		}
		var s []string
		for _, raw := range a[1 : 1+names] {
			s = append(s, unmarshal[string](t, raw))
		}
		got, err := fn(value, s, formatOptions(t, a, 1+names))
		return got, err, true
	}
}

// finiteNumbers leaves out NaN and the infinities, which formatNumber alone prints and a
// Decimal cannot hold.
func finiteNumbers(call paritytest.Call) paritytest.Call {
	return func(a []json.RawMessage) (any, error, bool) {
		if f, ok := paritytest.NumberArg(a[0]); ok && (math.IsNaN(f) || math.IsInf(f, 0)) {
			return nil, nil, false
		}
		return call(a)
	}
}

func parsed(value decimal.Decimal, err error) (any, error, bool) { return value.String(), err, true }

type parityCall struct {
	fn   string
	want int
	call paritytest.Call
}

func replay(t *testing.T, calls []parityCall) {
	for _, c := range calls {
		t.Run(c.fn, func(t *testing.T) {
			paritytest.Run(t, recording, c.fn, c.want, c.call)
			uncodedKinds(t, c)
		})
	}
}

// uncodedKinds checks the kind of the errors Intl threw: they carry no precisekit code, so
// paritytest only sees that the port failed too.
func uncodedKinds(t *testing.T, c parityCall) {
	f, err := os.Open(recording)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	lines := bufio.NewScanner(f)
	lines.Buffer(nil, 1<<24)
	for lines.Scan() {
		var r struct {
			Fn        string            `json:"fn"`
			Args      []json.RawMessage `json:"args"`
			Error     string            `json:"error"`
			ErrorType string            `json:"error_type"`
			Code      string            `json:"code"`
		}
		if err := json.Unmarshal(lines.Bytes(), &r); err != nil {
			t.Fatal(err)
		}
		if r.Fn != c.fn || r.ErrorType == "" || r.Code != "" {
			continue
		}
		var sentinel error
		switch {
		case r.ErrorType == "TypeError":
			sentinel = errs.ErrInvalidArgType
		case strings.Contains(r.Error, "Digits value is out of range"), strings.HasPrefix(r.Error, "roundingIncrement value"):
			sentinel = errs.ErrOutOfRange
		case strings.HasPrefix(r.Error, "Value "), strings.HasPrefix(r.Error, "Invalid unit argument"):
			sentinel = errs.ErrInvalidArgValue
		default:
			t.Fatalf("%s: no sentinel is expected for %q", c.fn, r.Error)
		}
		// Some recorded values are not numbers to a Decimal, so the call stops before the options.
		if _, err, applies := c.call(r.Args); applies && !errors.Is(err, sentinel) && !errors.Is(err, errs.ErrInvalidNumber) {
			t.Fatalf("%s(%.200s): original threw %q, want %v, got %v", c.fn, r.Args, r.Error, sentinel, err)
		}
	}
	if err := lines.Err(); err != nil {
		t.Fatal(err)
	}
}
