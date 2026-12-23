package numeric

// Parity with the original: testdata/parity holds what precisekit 1.3.3 (6867b6a) returned or
// threw for each call, recorded with go-anything v0.5.1.

import (
	"bufio"
	"encoding/json"
	"errors"
	"math"
	"math/big"
	"os"
	"strconv"
	"strings"
	"testing"
)

type parityCase struct {
	Fn        string            `json:"fn"`
	Args      []json.RawMessage `json:"args"`
	OK        json.RawMessage   `json:"ok"`
	Error     string            `json:"error"`
	ErrorType string            `json:"error_type"`
}

// bigArg reads an argument recorded from a JavaScript bigint.
func bigArg(raw json.RawMessage) (*big.Int, bool) {
	var v struct {
		BigInt string `json:"$bigint"`
	}
	if json.Unmarshal(raw, &v) != nil || v.BigInt == "" {
		return nil, false
	}
	return new(big.Int).SetString(v.BigInt, 10)
}

// numberArg reads an argument recorded from a JavaScript number.
func numberArg(raw json.RawMessage) (float64, bool) {
	var special struct {
		Num string `json:"$num"`
	}
	if json.Unmarshal(raw, &special) == nil && special.Num != "" {
		f, err := strconv.ParseFloat(special.Num, 64)
		return f, err == nil
	}
	text := string(raw)
	if text == "" || !strings.ContainsRune("-0123456789", rune(text[0])) {
		return 0, false
	}
	f, err := strconv.ParseFloat(text, 64)
	return f, err == nil
}

// intArg reads a number argument that a Go int can hold.
func intArg(raw json.RawMessage) (int, bool) {
	f, ok := numberArg(raw)
	if !ok || f != math.Trunc(f) || math.Abs(f) > 1<<53 {
		return 0, false
	}
	return int(f), true
}

// checkParity replays every recorded call of fn. call returns false when the Go API cannot
// express the arguments (another type, or a decimal string). want pins how many calls were
// compared, so that a change cannot silently skip cases.
func checkParity(t *testing.T, fn string, want int, call func(args []json.RawMessage) (got any, err error, applies bool)) {
	t.Helper()
	file, err := os.Open("testdata/parity/integer.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	lines := bufio.NewScanner(file)
	lines.Buffer(nil, 1<<20)
	compared, skipped := 0, 0
	for lines.Scan() {
		var c parityCase
		if err := json.Unmarshal(lines.Bytes(), &c); err != nil {
			t.Fatal(err)
		}
		if c.Fn != fn {
			continue
		}
		got, err, applies := call(c.Args)
		if !applies {
			skipped++
			continue
		}
		compared++
		if msg := mismatch(c, got, err); msg != "" {
			t.Fatalf("%s(%.80s): %s", fn, c.Args, msg)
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

func mismatch(c parityCase, got any, err error) string {
	if c.ErrorType != "" {
		if c.ErrorType != "NumericRangeError" {
			return "unexpected recorded error class " + c.ErrorType
		}
		if !errors.Is(err, ErrOutOfRange) && !errors.Is(err, ErrOverflow) {
			return "original threw " + c.Error + ", Go returned no range error"
		}
		return ""
	}
	if err != nil {
		return "unexpected error " + err.Error()
	}
	switch v := got.(type) {
	case *big.Int:
		if want, ok := bigArg(c.OK); ok && v.Cmp(want) == 0 {
			return ""
		}
	case float64:
		if want, ok := numberArg(c.OK); ok && v == want {
			return ""
		}
	case bool:
		if string(c.OK) == strconv.FormatBool(v) {
			return ""
		}
	}
	return "result differs from " + truncate(string(c.OK))
}

func truncate(s string) string {
	if len(s) > 80 {
		return s[:80] + "..."
	}
	return s
}
