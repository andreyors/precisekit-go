package normalize_test

import (
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/internal/alloctest"
	"github.com/andreyors/precisekit-go/normalize"
)

func TestAllocsRecord(t *testing.T) {
	str := func(v any) (any, error) { return strings.TrimSpace(v.(string)), nil }
	keep := func(v any) (any, error) { return v, nil }
	schema := normalize.Schema{
		"name": {Normalize: str}, "email": {Normalize: str}, "amount": {Normalize: keep}, "currency": {Normalize: str, Default: "THB", HasDefault: true},
		"note": {Normalize: str, Optional: true}, "ref": {Normalize: str, Nullable: true},
		"items": {Normalize: normalize.ArrayFunc(keep, normalize.ArrayOptions{})},
	}
	input := map[string]any{"name": " a ", "email": "a@b.co", "amount": 12.5, "ref": nil, "items": []any{1, 2, 3, 4, 5, 6, 7, 8}, "extra": 1}
	alloctest.Check(t,
		alloctest.Case{Name: "Record", Allocs: 8, Bytes: 648, Run: func() { _, _ = normalize.Record(input, schema, normalize.Options{}) }},
	)
}

func TestAllocsArray(t *testing.T) {
	input := make([]any, 500)
	for i := range input {
		input[i] = i
	}
	keep := func(v any) (any, error) { return v, nil }
	alloctest.Check(t,
		alloctest.Case{Name: "Array", Allocs: 1, Bytes: 8192, Run: func() { _, _ = normalize.Array(input, keep, normalize.ArrayOptions{}) }},
	)
}
