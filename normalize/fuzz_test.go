package normalize

// Properties of records and lists built from the fuzz bytes.

import (
	"errors"
	"maps"
	"reflect"
	"slices"
	"testing"

	"github.com/andreyors/precisekit-go/internal/fuzztest"
)

// keys are the names a built record draws from, the unsafe ones included.
var keys = []string{"a", "b", "c", "d", "constructor"}

// values builds a list of JSON-like values from bytes.
func values(data []byte) []any {
	out := make([]any, len(data))
	for i, b := range data {
		out[i] = []any{nil, " x ", "y", 1.0, true, []any{}, map[string]any{"a": " z "}}[int(b)%7]
	}
	return out
}

func record(data []byte) map[string]any {
	out := map[string]any{}
	for i, v := range values(data) {
		out[keys[i%len(keys)]] = v
	}
	return out
}

func schemaOf(data []byte) Schema {
	s := Schema{}
	for i, b := range data[:min(len(data), len(keys))] {
		field := Field{Normalize: fields["text"], Optional: b&1 != 0, Nullable: b&2 != 0, HasDefault: b&4 != 0, Default: " d "}
		if b&8 != 0 {
			field.Normalize = RecordFunc(Schema{"a": {Normalize: fields["text"]}}, Options{})
			field.HasDefault = false
		}
		if b&16 != 0 {
			s[keys[i]] = field
		}
	}
	return s
}

func FuzzRecord(f *testing.F) {
	f.Add([]byte{1, 1}, []byte{16, 16}, false)
	f.Add([]byte{1, 1, 1, 1, 1}, []byte{16}, true)
	f.Add([]byte{6}, []byte{24}, true)
	f.Add([]byte{3}, []byte{16}, false)
	reached := fuzztest.RequireKinds(f, "accepted", "rejected", "nested")
	f.Fuzz(func(t *testing.T, input, shape []byte, reject bool) {
		in, schema, options := record(input), schemaOf(shape), Options{RejectUnknown: reject}
		before := maps.Clone(in)
		out, err := Record(in, schema, options)
		if !reflect.DeepEqual(in, before) {
			t.Fatalf("input changed to %v", in)
		}
		if err != nil {
			reached("rejected")
			var report *Error
			if out != nil || !errors.As(err, &report) || len(report.Issues) == 0 {
				t.Fatalf("got %v, %v", out, err)
			}
			return
		}
		reached("accepted")
		for name, value := range out {
			if _, ok := schema[name]; !ok || unsafe(name) {
				t.Fatalf("%v holds %q, which is not in the schema", out, name)
			}
			if _, ok := value.(map[string]any); ok {
				reached("nested")
			}
		}
		for name, field := range schema {
			if _, ok := out[name]; !ok && !field.Optional {
				t.Fatalf("%v misses %q", out, name)
			}
		}
	})
}

func FuzzArray(f *testing.F) {
	f.Add([]byte{1, 2}, false)
	f.Add([]byte{0, 1, 3}, false)
	f.Add([]byte{0, 1, 3}, true)
	reached := fuzztest.RequireKinds(f, "accepted", "rejected", "fail-fast")
	f.Fuzz(func(t *testing.T, input []byte, failFast bool) {
		list := values(input)
		out, err := Array(list, items["text"], ArrayOptions{FailFast: failFast})
		var good []Entry
		var bad []any
		for i, v := range list {
			if data, itemErr := items["text"](v); itemErr == nil {
				good = append(good, Entry{Index: i, Data: data})
			} else {
				bad = append(bad, i)
				if failFast {
					break
				}
			}
		}
		if len(bad) == 0 {
			reached("accepted")
			if err != nil || len(out) != len(list) {
				t.Fatalf("got %v, %v", out, err)
			}
			return
		}
		reached("rejected")
		if failFast {
			reached("fail-fast")
		}
		var report *Error
		if out != nil || !errors.As(err, &report) || !slices.Equal(report.Entries, good) || len(report.Issues) != len(bad) {
			t.Fatalf("got %v, %v", out, err)
		}
		for i, issue := range report.Issues {
			if !slices.Equal(issue.Path, []any{bad[i]}) || issue.Code != CodeInvalidEntry {
				t.Fatalf("issue %v, want index %v", issue, bad[i])
			}
		}
	})
}
