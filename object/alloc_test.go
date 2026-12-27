package object_test

import (
	"testing"

	"github.com/andreyors/precisekit-go/internal/alloctest"
	"github.com/andreyors/precisekit-go/object"
)

func TestAllocsObject(t *testing.T) {
	a, c := tree(200), tree(200)
	c["item0"].(map[string]any)["name"] = "y"
	same := tree(200)
	flat, err := object.Flatten(a, object.FlattenOptions{})
	if err != nil {
		t.Fatal(err)
	}
	small := tree(20)
	path := object.ParsePath("item3.tags[1]")
	alloctest.Check(t,
		alloctest.Case{Name: "Equal", Run: func() { object.Equal(a, a["item0"]); object.Equal(a, c) }},
		alloctest.Case{Name: "EqualSame", Run: func() { object.Equal(a, same) }},
		alloctest.Case{Name: "Clone", Allocs: 1232, Bytes: 195832, Run: func() { object.Clone(a) }},
		alloctest.Case{Name: "DeepMerge", Allocs: 2004, Bytes: 345560, Run: func() { _, _ = object.DeepMerge(a, c) }},
		alloctest.Case{Name: "Diff", Allocs: 1022, Bytes: 139160, Run: func() { _, _ = object.Diff(a, c, object.DiffOptions{}) }},
		alloctest.Case{Name: "Flatten", Allocs: 2223, Bytes: 215704, Run: func() { _, _ = object.Flatten(a, object.FlattenOptions{Arrays: true}) }},
		alloctest.Case{Name: "Unflatten", Allocs: 830, Bytes: 192720, Run: func() { _, _ = object.Unflatten(flat, object.UnflattenOptions{}) }},
		alloctest.Case{Name: "MapValues", Allocs: 5, Bytes: 13016, Run: func() { object.MapValues(a, func(v any, _ string) any { return v }) }},
		alloctest.Case{Name: "ParsePath", Allocs: 1, Bytes: 48, Run: func() { object.ParsePath("item3.tags[1]") }},
		alloctest.Case{Name: "Get", Run: func() { object.Get(small, path, nil) }},
		alloctest.Case{Name: "Set", Allocs: 8, Bytes: 1632, Run: func() { _, _ = object.Set(small, path, "z") }},
		alloctest.Case{Name: "Delete", Allocs: 8, Bytes: 1632, Run: func() { _, _ = object.Delete(small, path) }},
		alloctest.Case{Name: "Has", Run: func() { object.Has(small, path) }},
		alloctest.Case{Name: "IsEmpty", Run: func() { object.IsEmpty(small) }},
		alloctest.Case{Name: "Pick", Run: func() { object.Pick(a, "item0", "item100", "missing") }},
		alloctest.Case{Name: "Omit", Allocs: 14, Bytes: 22328, Run: func() { object.Omit(a, "item0", "item100", "missing") }},
		alloctest.Case{Name: "PickBy", Allocs: 14, Bytes: 22328, Run: func() { object.PickBy(a, func(_ any, k string) bool { return k != "item0" }) }},
	)
}
