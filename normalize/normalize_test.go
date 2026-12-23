package normalize

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/internal/paritytest"
	"github.com/andreyors/precisekit-go/internal/uni"
)

const recording = "testdata/parity/text.jsonl"

// The recorder describes schemas as data; these types read it back.
type fieldSpec struct {
	Fn       string                `json:"fn"`
	Record   map[string]*fieldSpec `json:"record"`
	Array    *fieldSpec            `json:"array"`
	Reject   bool                  `json:"reject"`
	FailFast bool                  `json:"failFast"`
	Default  json.RawMessage       `json:"default"`
	Optional bool                  `json:"optional"`
	Nullable bool                  `json:"nullable"`
}

var errPrivate = errors.New("private")

var fields = map[string]Func{
	"text": func(v any) (any, error) {
		if s, ok := v.(string); ok {
			return strings.TrimFunc(s, uni.IsSpace), nil
		}
		return nil, nil
	},
	"same":  func(v any) (any, error) { return v, nil },
	"nil":   func(any) (any, error) { return nil, nil },
	"throw": func(any) (any, error) { return nil, errPrivate },
}

var items = map[string]Func{
	"text": func(v any) (any, error) {
		if s, ok := v.(string); ok {
			return strings.TrimFunc(s, uni.IsSpace), nil
		}
		return nil, errPrivate
	},
	"null":  func(any) (any, error) { return nil, nil },
	"empty": func(any) (any, error) { return nil, &Error{} },
	"throw": func(any) (any, error) { return nil, errPrivate },
}

func schema(t *testing.T, spec map[string]*fieldSpec) Schema {
	s := Schema{}
	for name, f := range spec {
		var field Field
		if f != nil {
			switch {
			case f.Record != nil:
				field.Normalize = RecordFunc(schema(t, f.Record), Options{RejectUnknown: f.Reject})
			case f.Array != nil:
				field.Normalize = ArrayFunc(item(t, f.Array), ArrayOptions{FailFast: f.FailFast})
			default:
				field.Normalize = fields[f.Fn]
			}
			if f.Default != nil {
				field.HasDefault = true
				if err := json.Unmarshal(f.Default, &field.Default); err != nil {
					t.Fatal(err)
				}
			}
			field.Optional, field.Nullable = f.Optional, f.Nullable
		}
		s[name] = field
	}
	return s
}

func item(t *testing.T, spec *fieldSpec) Func {
	if spec.Record != nil {
		return RecordFunc(schema(t, spec.Record), Options{RejectUnknown: spec.Reject})
	}
	return items[spec.Fn]
}

// result shapes a Go result like the recorded one.
func result(t *testing.T, data any, err error) any {
	t.Helper()
	if err == nil {
		return map[string]any{"success": true, "data": data}
	}
	var e *Error
	if !errors.As(err, &e) {
		t.Fatalf("error is %T, want *Error", err)
	}
	issues := make([]any, len(e.Issues))
	for i, issue := range e.Issues {
		issues[i] = map[string]any{"path": issue.Path, "code": issue.Code}
	}
	out := map[string]any{"success": false, "errors": issues}
	if e.Entries != nil {
		entries := make([]any, len(e.Entries))
		for i, entry := range e.Entries {
			entries[i] = map[string]any{"index": entry.Index, "data": entry.Data}
		}
		out["entries"] = entries
	}
	return out
}

func arguments(t *testing.T, args []json.RawMessage, into ...any) {
	t.Helper()
	for i, v := range into {
		if err := json.Unmarshal(args[i], v); err != nil {
			t.Fatal(err)
		}
	}
}

func TestParity(t *testing.T) {
	t.Run("given the recorded records, when normalized, then data and issues agree", func(t *testing.T) {
		paritytest.Run(t, recording, "normalizeRecord", 1505, func(args []json.RawMessage) (any, error, bool) {
			var input any
			var spec map[string]*fieldSpec
			var reject bool
			arguments(t, args, &input, &spec, &reject)
			data, err := Record(input, schema(t, spec), Options{RejectUnknown: reject})
			return result(t, data, err), nil, true
		})
	})
	t.Run("given the recorded lists, when normalized, then data, entries and issues agree", func(t *testing.T) {
		paritytest.Run(t, recording, "normalizeArray", 705, func(args []json.RawMessage) (any, error, bool) {
			var input any
			var spec fieldSpec
			var failFast bool
			arguments(t, args, &input, &spec, &failFast)
			data, err := Array(input, item(t, &spec), ArrayOptions{FailFast: failFast})
			return result(t, data, err), nil, true
		})
	})
}

// issues returns the issues of err as "path CODE" lines.
func issues(t *testing.T, err error) []string {
	t.Helper()
	if err == nil {
		return nil
	}
	return strings.Split(strings.TrimPrefix(err.Error(), "normalize: "), "; ")
}

func TestScenarios(t *testing.T) {
	text, same := fields["text"], fields["same"]
	t.Run("given a fitting record, when normalized, then unknown keys are dropped", func(t *testing.T) {
		data, err := Record(map[string]any{"name": " Minh ", "x": 1}, Schema{"name": {Normalize: text}}, Options{})
		if err != nil || len(data) != 1 || data["name"] != "Minh" {
			t.Errorf("got %v, %v", data, err)
		}
	})
	t.Run("given several faults, when normalized, then they are listed by schema key and then input key", func(t *testing.T) {
		data, err := Record(map[string]any{"b": 1, "z": 1, "y": 1}, Schema{
			"c": {Normalize: text}, "a": {}, "b": {Normalize: text}, "constructor": {Normalize: same},
		}, Options{RejectUnknown: true})
		want := []string{"a INVALID_SCHEMA", "b INVALID_FIELD", "c MISSING_FIELD", "UNSAFE_SCHEMA_KEY", "y UNKNOWN_FIELD", "z UNKNOWN_FIELD"}
		if data != nil || !slices.Equal(issues(t, err), want) {
			t.Errorf("got %v, %q", data, issues(t, err))
		}
	})
	t.Run("given an input that is no record, when normalized, then the whole record is rejected", func(t *testing.T) {
		data, err := Record([]any{}, Schema{}, Options{})
		if data != nil || !slices.Equal(issues(t, err), []string{"INVALID_RECORD"}) {
			t.Errorf("got %v, %q", data, issues(t, err))
		}
	})
	t.Run("given absent fields, when defaulted or optional, then the default is normalized and the other left out", func(t *testing.T) {
		data, err := Record(map[string]any{}, Schema{
			"a": {Normalize: text, HasDefault: true, Default: " d "},
			"b": {Normalize: text, Optional: true},
		}, Options{})
		if err != nil || len(data) != 1 || data["a"] != "d" {
			t.Errorf("got %v, %v", data, err)
		}
	})
	t.Run("given nil, when the field is nullable, then nil is kept", func(t *testing.T) {
		data, err := Record(map[string]any{"a": nil}, Schema{"a": {Normalize: text, Nullable: true}}, Options{})
		if value, ok := data["a"]; err != nil || !ok || value != nil {
			t.Errorf("got %v, %v", data, err)
		}
	})
	t.Run("given a nested fault, when normalized, then the path leads to it", func(t *testing.T) {
		list := ArrayFunc(RecordFunc(Schema{"sku": {Normalize: text}}, Options{}), ArrayOptions{})
		_, err := Record(map[string]any{"items": []any{map[string]any{"sku": 1}}}, Schema{"items": {Normalize: list}}, Options{})
		var e *Error
		if !errors.As(err, &e) || len(e.Issues) != 1 || !slices.Equal(e.Issues[0].Path, []any{"items", 0, "sku"}) {
			t.Errorf("got %v", err)
		}
	})
	t.Run("given a list with a bad entry, when normalized, then the good ones are reported", func(t *testing.T) {
		data, err := Array([]any{"a", 1, "b"}, items["text"], ArrayOptions{})
		var e *Error
		if data != nil || !errors.As(err, &e) || !slices.Equal(e.Entries, []Entry{{0, "a"}, {2, "b"}}) {
			t.Errorf("got %v, %v", data, err)
		}
	})
	t.Run("given fail-fast, when an entry is bad, then the rest is not read", func(t *testing.T) {
		data, err := Array([]any{1, "b"}, items["text"], ArrayOptions{FailFast: true})
		var e *Error
		if data != nil || !errors.As(err, &e) || len(e.Entries) != 0 || !slices.Equal(issues(t, err), []string{"0 INVALID_ENTRY"}) {
			t.Errorf("got %v, %v", data, err)
		}
	})
	t.Run("given an input that is no list, when normalized, then it is rejected", func(t *testing.T) {
		data, err := Array("a", items["text"], ArrayOptions{})
		if data != nil || !slices.Equal(issues(t, err), []string{"INVALID_ARRAY"}) {
			t.Errorf("got %v, %q", data, issues(t, err))
		}
	})
	t.Run("given no item normalizer, when normalized, then the list is rejected", func(t *testing.T) {
		data, err := Array([]any{}, nil, ArrayOptions{})
		if data != nil || !slices.Equal(issues(t, err), []string{"INVALID_ARRAY"}) {
			t.Errorf("got %v, %q", data, issues(t, err))
		}
	})
	t.Run("given an empty list, when normalized, then the result is empty and not nil", func(t *testing.T) {
		data, err := Array([]any{}, items["text"], ArrayOptions{})
		if err != nil || data == nil || len(data) != 0 {
			t.Errorf("got %#v, %v", data, err)
		}
	})
}

func TestErrorMessage(t *testing.T) {
	t.Run("given nested and pathless issues, when printed, then paths are dotted", func(t *testing.T) {
		err := &Error{Issues: []Issue{{Path: []any{"a", 0, "b"}, Code: "X"}, {Code: "Y"}}}
		if got, want := err.Error(), "normalize: a.0.b X; Y"; got != want {
			t.Errorf("Error() = %q, want %q", got, want)
		}
	})
}
