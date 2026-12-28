package object_test

import (
	"strconv"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/andreyors/precisekit-go/object"
)

func tree(n int) map[string]any {
	out := map[string]any{}
	for i := range n {
		out["item"+strconv.Itoa(i)] = map[string]any{"id": i, "name": "x", "price": 12.5, "tags": []any{"a", "b"},
			"meta": map[string]any{"ok": true, "note": nil}}
	}
	return out
}

func sizes(b *testing.B, f func(a, c map[string]any)) {
	for _, n := range []int{1, 200} {
		a, c := tree(n), tree(n)
		c["item0"].(map[string]any)["name"] = "y"
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				f(a, c)
			}
		})
	}
}

func BenchmarkEqual(b *testing.B) {
	sizes(b, func(a, c map[string]any) { object.Equal(a, a["item0"]); object.Equal(a, c) })
}
func BenchmarkEqualSame(b *testing.B) {
	for _, n := range []int{1, 200} {
		x, y := tree(n), tree(n)
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				object.Equal(x, y)
			}
		})
	}
}
func BenchmarkClone(b *testing.B) { sizes(b, func(a, _ map[string]any) { object.Clone(a) }) }
func BenchmarkDeepMerge(b *testing.B) {
	sizes(b, func(a, c map[string]any) { _, _ = object.DeepMerge(a, c) })
}
func BenchmarkDiff(b *testing.B) {
	sizes(b, func(a, c map[string]any) { _, _ = object.Diff(a, c, object.DiffOptions{}) })
}
func BenchmarkFlatten(b *testing.B) {
	sizes(b, func(a, _ map[string]any) { _, _ = object.Flatten(a, object.FlattenOptions{Arrays: true}) })
}
func BenchmarkUnflatten(b *testing.B) {
	for _, n := range []int{1, 200} {
		flat, _ := object.Flatten(tree(n), object.FlattenOptions{})
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := object.Unflatten(flat, object.UnflattenOptions{}); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
func BenchmarkMapValues(b *testing.B) {
	sizes(b, func(a, _ map[string]any) { object.MapValues(a, func(v any, _ string) any { return v }) })
}
func BenchmarkSetGet(b *testing.B) {
	a := tree(20)
	path := object.ParsePath("item3.tags[1]")
	b.ReportAllocs()
	for b.Loop() {
		out, _ := object.Set(a, path, "z")
		object.Get(out, path, nil)
		_, _ = object.Delete(out, path)
	}
}
func BenchmarkHas(b *testing.B) {
	a := tree(20)
	path := object.ParsePath("item3.tags[1]")
	b.ReportAllocs()
	for b.Loop() {
		object.Has(a, path)
	}
}
func BenchmarkIsEmpty(b *testing.B) {
	a := tree(20)
	b.ReportAllocs()
	for b.Loop() {
		object.IsEmpty(a)
	}
}
func BenchmarkPick(b *testing.B) {
	sizes(b, func(a, _ map[string]any) { object.Pick(a, "item0", "item100", "missing") })
}
func BenchmarkOmit(b *testing.B) {
	sizes(b, func(a, _ map[string]any) { object.Omit(a, "item0", "item100", "missing") })
}
func BenchmarkPickBy(b *testing.B) {
	sizes(b, func(a, _ map[string]any) {
		object.PickBy(a, func(_ any, k string) bool { return k != "item0" })
	})
}
func BenchmarkGetString(b *testing.B) {
	for _, in := range []struct{ name, unit string }{{"ascii", "a"}, {"thai", "ก"}, {"astral", "😀"}} {
		for _, size := range []int{16, 1 << 20} {
			s := strings.Repeat(in.unit, size/len(in.unit))
			units := len(utf16.Encode([]rune(s)))
			for _, at := range []struct{ name, key string }{
				{"first", "1"}, {"middle", strconv.Itoa(units / 2)}, {"last", strconv.Itoa(units - 1)}, {"length", "length"},
			} {
				path := []string{at.key}
				b.Run(in.name+"/"+strconv.Itoa(size)+"/"+at.name, func(b *testing.B) {
					b.ReportAllocs()
					for b.Loop() {
						object.Get(s, path, nil)
					}
				})
			}
		}
	}
}
