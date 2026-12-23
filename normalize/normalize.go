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
	report := &Error{}
	if !ok {
		report.add(CodeInvalidRecord)
		return nil, report
	}
	data := make(map[string]any, len(schema))
	for _, key := range slices.Sorted(maps.Keys(schema)) {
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
		for _, key := range slices.Sorted(maps.Keys(record)) {
			if _, known := schema[key]; !known {
				report.add(CodeUnknownField, key)
			}
		}
	}
	if len(report.Issues) > 0 {
		return nil, report
	}
	return data, nil
}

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
	report := &Error{Entries: []Entry{}}
	if !ok || item == nil {
		report.add(CodeInvalidArray)
		return nil, report
	}
	for index, value := range list {
		normalized, err := item(value)
		switch {
		case err == nil:
			report.Entries = append(report.Entries, Entry{Index: index, Data: normalized})
		case !report.nest(index, err):
			report.add(CodeInvalidEntry, index)
		}
		if options.FailFast && len(report.Issues) > 0 {
			break
		}
	}
	if len(report.Issues) > 0 {
		return nil, report
	}
	data := make([]any, len(report.Entries))
	for i, entry := range report.Entries {
		data[i] = entry.Data
	}
	return data, nil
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
