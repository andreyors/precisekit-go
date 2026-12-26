package normalize

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Error lists the codes and paths of the issues, never the rejected values.
func (e *Error) Error() string {
	lines := make([]string, len(e.Issues))
	for i, issue := range e.Issues {
		var line strings.Builder
		for j, segment := range issue.Path {
			if j > 0 {
				line.WriteByte('.')
			}
			fmt.Fprint(&line, segment)
		}
		if len(issue.Path) > 0 {
			line.WriteByte(' ')
		}
		line.WriteString(issue.Code)
		lines[i] = line.String()
	}
	return "normalize: " + strings.Join(lines, "; ")
}

func (e *Error) add(code string, path ...any) {
	if path == nil {
		path = []any{}
	}
	e.Issues = append(e.Issues, Issue{Path: path, Code: code})
}

// nest adds the issues err carries under segment. It reports false if err carries none.
func (e *Error) nest(segment any, err error) bool {
	var nested *Error
	if !errors.As(err, &nested) || len(nested.Issues) == 0 {
		return false
	}
	for _, issue := range nested.Issues {
		e.add(issue.Code, append([]any{segment}, issue.Path...)...)
	}
	return true
}

// unsafe lists the keys that would reach the prototype of a JavaScript object.
func unsafe(key string) bool {
	return key == "__proto__" || key == "constructor" || key == "prototype"
}

// Record normalizes a map[string]any according to schema and drops the keys the schema does
// not name. The input is not changed. A rejected record gives a nil map and an *Error, with
// the issues of the schema fields first, both they and the input keys in sorted order.
func Record(input any, schema Schema, options Options) (map[string]any, error) {
	record, ok := input.(map[string]any)
	// The report stays on the stack: only a rejection copies it out.
	var report Error
	if !ok {
		report.add(CodeInvalidRecord)
		return nil, rejected(report)
	}
	data := make(map[string]any, len(schema))
	keys := slices.AppendSeq(make([]string, 0, len(schema)), maps.Keys(schema))
	slices.Sort(keys)
	for _, key := range keys {
		field := schema[key]
		switch {
		case unsafe(key):
			report.add(CodeUnsafeSchemaKey)
		case field.Normalize == nil:
			report.add(CodeInvalidSchema, key)
		default:
			report.apply(record, key, field, data)
		}
	}
	if options.RejectUnknown {
		var unknown []string
		for key := range record {
			if _, known := schema[key]; !known {
				unknown = append(unknown, key)
			}
		}
		slices.Sort(unknown)
		for _, key := range unknown {
			report.add(CodeUnknownField, key)
		}
	}
	if len(report.Issues) > 0 {
		return nil, rejected(report)
	}
	return data, nil
}

func rejected(report Error) error { return &report }

// apply normalizes one field of record into data.
func (e *Error) apply(record map[string]any, key string, field Field, data map[string]any) {
	value, present := record[key]
	if !present {
		if !field.HasDefault {
			if !field.Optional {
				e.add(CodeMissingField, key)
			}
			return
		}
		value = field.Default
	}
	if value == nil && field.Nullable {
		data[key] = nil
		return
	}
	normalized, err := field.Normalize(value)
	switch {
	case err != nil:
		if !e.nest(key, err) {
			e.add(CodeInvalidField, key)
		}
	case normalized == nil:
		e.add(CodeInvalidField, key)
	default:
		data[key] = normalized
	}
}

// Array normalizes every entry of a []any with item. A rejected list gives a nil slice and
// an *Error that also holds the entries that did fit.
func Array(input any, item Func, options ArrayOptions) ([]any, error) {
	list, ok := input.([]any)
	var report Error
	if !ok || item == nil {
		report.add(CodeInvalidArray)
		report.Entries = []Entry{}
		return nil, rejected(report)
	}
	// The entries that fit are collected as the result until one does not; only then are
	// they listed with their indexes.
	data := make([]any, 0, len(list))
	for index, value := range list {
		normalized, err := item(value)
		switch {
		case err == nil:
			if report.Entries == nil {
				data = append(data, normalized)
			} else {
				report.Entries = append(report.Entries, Entry{Index: index, Data: normalized})
			}
		default:
			if report.Entries == nil {
				report.Entries = entries(data)
			}
			if !report.nest(index, err) {
				report.add(CodeInvalidEntry, index)
			}
		}
		if options.FailFast && len(report.Issues) > 0 {
			break
		}
	}
	if len(report.Issues) > 0 {
		return nil, rejected(report)
	}
	return data, nil
}

// entries lists data as the first entries of a list.
func entries(data []any) []Entry {
	out := make([]Entry, len(data))
	for i, v := range data {
		out[i] = Entry{Index: i, Data: v}
	}
	return out
}

// RecordFunc returns Record with a fixed schema, for use as a nested field or a list item.
func RecordFunc(schema Schema, options Options) Func {
	return func(value any) (any, error) {
		data, err := Record(value, schema, options)
		if err != nil {
			return nil, err
		}
		return data, nil
	}
}

// ArrayFunc returns Array with a fixed item normalizer, for use as a nested field.
func ArrayFunc(item Func, options ArrayOptions) Func {
	return func(value any) (any, error) {
		data, err := Array(value, item, options)
		if err != nil {
			return nil, err
		}
		return data, nil
	}
}
