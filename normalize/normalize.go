package normalize

// Error lists the codes and paths of the issues, never the rejected values.
func (e *Error) Error() string { return "" }

// Record normalizes a map[string]any according to schema.
func Record(input any, schema Schema, options Options) (map[string]any, error) { return nil, nil }

// Array normalizes every entry of a []any with item.
func Array(input any, item Func, options ArrayOptions) ([]any, error) { return nil, nil }

// RecordFunc returns Record with a fixed schema, for use as a nested field or a list item.
func RecordFunc(schema Schema, options Options) Func {
	return func(any) (any, error) { return nil, nil }
}

// ArrayFunc returns Array with a fixed item normalizer, for use as a nested field.
func ArrayFunc(item Func, options ArrayOptions) Func {
	return func(any) (any, error) { return nil, nil }
}
