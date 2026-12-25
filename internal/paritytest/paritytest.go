// Package paritytest replays results recorded from precisekit 1.3.3 (6867b6a) against the
// port. A recording is a file of JSON lines, one call each:
//
//	{"fn":"gcd","args":[1,2],"ok":1}
//	{"fn":"gcd","args":[1,"x"],"error":"…","error_type":"NumericTypeError","code":"ERR_INVALID_NUMBER"}
//
// JavaScript values that JSON cannot hold are objects: {"$bigint":"5"}, {"$num":"NaN"}
// (also "Infinity", "-Infinity" and "-0") and {"$undefined":true}.
package paritytest

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/errs"
)

// Call runs the port with the recorded arguments. It returns applies=false when the Go API
// cannot express them. got must be plain data: nil, bool, string, any integer or float,
// *big.Int, or slices and string-keyed maps of these.
type Call func(args []json.RawMessage) (got any, err error, applies bool)

type record struct {
	Fn        string            `json:"fn"`
	Args      []json.RawMessage `json:"args"`
	OK        json.RawMessage   `json:"ok"`
	Error     string            `json:"error"`
	ErrorType string            `json:"error_type"`
	Code      string            `json:"code"`
}

// Run replays every recorded call of fn in file. want pins how many calls were compared, so
// that a change cannot silently skip cases.
func Run(t *testing.T, file, fn string, want int, call Call) {
	t.Helper()
	f, err := os.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	lines := bufio.NewScanner(f)
	lines.Buffer(nil, 1<<24)
	compared, skipped := 0, 0
	for lines.Scan() {
		var r record
		if err := json.Unmarshal(lines.Bytes(), &r); err != nil {
			t.Fatal(err)
		}
		if r.Fn != fn {
			continue
		}
		got, err, applies := call(r.Args)
		if !applies {
			skipped++
			continue
		}
		compared++
		if msg := mismatch(r, got, err); msg != "" {
			t.Fatalf("%s(%.200s): %s", fn, r.Args, msg)
		}
	}
	if err := lines.Err(); err != nil {
		t.Fatal(err)
	}
	t.Logf("%s: %d compared, %d outside the Go API", fn, compared, skipped)
	if compared != want {
		t.Fatalf("%s: compared %d recorded calls, want %d", fn, compared, want)
	}
}

// Unreadable names an intended difference: the port reports text it cannot read as
// errs.ErrInvalidFormat where the original threw code. want pins how many calls of call are
// converted.
func Unreadable(t *testing.T, code string, want int, call Call) Call {
	converted := 0
	t.Cleanup(func() {
		if converted != want {
			t.Errorf("converted %d calls from ErrInvalidFormat to %s, want %d", converted, code, want)
		}
	})
	return func(args []json.RawMessage) (any, error, bool) {
		got, err, applies := call(args)
		if applies && errors.Is(err, errs.ErrInvalidFormat) {
			converted++
			err = fmt.Errorf("%w: %v", errs.ByCode(code), err)
		}
		return got, err, applies
	}
}

func mismatch(r record, got any, err error) string {
	if r.ErrorType != "" || r.Code != "" {
		switch sentinel := errs.ByCode(r.Code); {
		case err == nil:
			return fmt.Sprintf("original threw %q, Go returned %.200v", r.Error, got)
		case r.Code != "" && !errors.Is(err, sentinel):
			return fmt.Sprintf("original threw %s, Go returned %v", r.Code, err)
		case r.Code == "" && r.ErrorType == "NumericRangeError" && !isRange(err):
			return fmt.Sprintf("original threw %q, Go returned %v", r.Error, err)
		}
		return ""
	}
	if err != nil {
		return "unexpected error " + err.Error()
	}
	want, err := Decode(r.OK)
	if err != nil {
		return err.Error()
	}
	if !equal(reflect.ValueOf(got), want) {
		return fmt.Sprintf("got %.200v, want %.200s", got, r.OK)
	}
	return ""
}

// isRange covers recordings that carry the error class but no code.
func isRange(err error) bool {
	for _, target := range []error{errs.ErrOutOfRange, errs.ErrOverflow, errs.ErrUnderflow, errs.ErrDivisionByZero, errs.ErrPrecisionLoss} {
		if errors.Is(err, target) {
			return true
		}
	}
	return false
}

// Decode turns a recorded value into nil, bool, string, float64, *big.Int, []any or
// map[string]any.
func Decode(raw json.RawMessage) (any, error) {
	if len(raw) == 0 {
		return nil, nil // JSON drops an undefined result
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, err
	}
	return decode(v)
}

func decode(v any) (any, error) {
	switch v := v.(type) {
	case []any:
		for i := range v {
			d, err := decode(v[i])
			if err != nil {
				return nil, err
			}
			v[i] = d
		}
	case map[string]any:
		if s, ok := v["$bigint"].(string); ok && len(v) == 1 {
			n, ok := new(big.Int).SetString(s, 10)
			if !ok {
				return nil, fmt.Errorf("bad $bigint %q", s)
			}
			return n, nil
		}
		if s, ok := v["$num"].(string); ok && len(v) == 1 {
			return strconv.ParseFloat(s, 64)
		}
		if _, ok := v["$undefined"]; ok && len(v) == 1 {
			return nil, nil
		}
		for k := range v {
			d, err := decode(v[k])
			if err != nil {
				return nil, err
			}
			v[k] = d
		}
	}
	return v, nil
}

// equal compares a Go result with a decoded value. Numbers must be identical, including the
// sign of zero, and NaN equals NaN.
func equal(got reflect.Value, want any) bool {
	if !got.IsValid() {
		return want == nil
	}
	if n, ok := got.Interface().(*big.Int); ok {
		w, ok := want.(*big.Int)
		return ok && n != nil && n.Cmp(w) == 0
	}
	switch got.Kind() {
	case reflect.Interface, reflect.Pointer:
		if got.IsNil() {
			return want == nil
		}
		return equal(got.Elem(), want)
	case reflect.Bool:
		w, ok := want.(bool)
		return ok && got.Bool() == w
	case reflect.String:
		w, ok := want.(string)
		return ok && got.String() == w
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		w, ok := want.(float64)
		return ok && w == float64(got.Int()) && int64(w) == got.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		w, ok := want.(float64)
		return ok && w == float64(got.Uint()) && uint64(w) == got.Uint()
	case reflect.Float32, reflect.Float64:
		w, ok := want.(float64)
		return ok && (math.Float64bits(w) == math.Float64bits(got.Float()) || math.IsNaN(w) && math.IsNaN(got.Float()))
	case reflect.Slice, reflect.Array:
		w, ok := want.([]any)
		if !ok || len(w) != got.Len() {
			return false
		}
		for i := range w {
			if !equal(got.Index(i), w[i]) {
				return false
			}
		}
		return true
	case reflect.Map:
		w, ok := want.(map[string]any)
		if !ok || len(w) != got.Len() {
			return false
		}
		for k, v := range w {
			item := got.MapIndex(reflect.ValueOf(k).Convert(got.Type().Key()))
			if !item.IsValid() || !equal(item, v) {
				return false
			}
		}
		return true
	}
	return false
}

// BigArg reads an argument recorded from a JavaScript bigint.
func BigArg(raw json.RawMessage) (*big.Int, bool) {
	v, err := Decode(raw)
	n, ok := v.(*big.Int)
	return n, ok && err == nil
}

// NumberArg reads an argument recorded from a JavaScript number.
func NumberArg(raw json.RawMessage) (float64, bool) {
	v, err := Decode(raw)
	f, ok := v.(float64)
	return f, ok && err == nil
}

// Int64Arg reads a number argument that a Go int holds exactly.
func Int64Arg(raw json.RawMessage) (int64, bool) {
	f, ok := NumberArg(raw)
	if !ok || f != math.Trunc(f) || math.Abs(f) > 1<<53 {
		return 0, false
	}
	return int64(f), true
}

// IntArg is Int64Arg as an int. A value no 32-bit int holds becomes the end of int, which the
// functions taking it refuse just the same.
func IntArg(raw json.RawMessage) (int, bool) {
	n, ok := Int64Arg(raw)
	return int(min(max(n, math.MinInt), math.MaxInt)), ok
}

// StringArg reads a string argument.
func StringArg(raw json.RawMessage) (string, bool) {
	if !strings.HasPrefix(string(raw), `"`) {
		return "", false
	}
	var s string
	return s, json.Unmarshal(raw, &s) == nil
}
