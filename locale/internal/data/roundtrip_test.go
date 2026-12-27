package data

import (
	"encoding/json"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// fill gives every field of v a value of its own, two elements to lists and tables.
func fill(v reflect.Value, n *int) {
	*n++
	switch v.Kind() {
	case reflect.String:
		v.SetString("s" + strconv.Itoa(*n))
	case reflect.Int:
		v.SetInt(int64(*n))
	case reflect.Pointer:
		v.Set(reflect.New(v.Type().Elem()))
		fill(v.Elem(), n)
	case reflect.Slice:
		v.Set(reflect.MakeSlice(v.Type(), 2, 2))
		fallthrough
	case reflect.Array:
		for i := range v.Len() {
			fill(v.Index(i), n)
		}
	case reflect.Struct:
		for i := range v.NumField() {
			fill(v.Field(i), n)
		}
	}
}

// encode writes v as a data file does: Forms and Tables are objects.
func encode(v reflect.Value) any {
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return nil
		}
		return encode(v.Elem())
	case reflect.Slice, reflect.Array:
		if v.Kind() == reflect.Slice && v.IsNil() {
			return nil
		}
		object := v.Type() == reflect.TypeFor[Forms]() || strings.HasPrefix(v.Type().Name(), "Table[")
		keys, list := map[string]any{}, []any{}
		for i := range v.Len() {
			if element := v.Index(i); object {
				keys[element.Field(0).String()] = encode(element.Field(1))
			} else {
				list = append(list, encode(element))
			}
		}
		if object {
			return keys
		}
		return list
	case reflect.Struct:
		fields := map[string]any{}
		for i := range v.NumField() {
			fields[v.Type().Field(i).Name] = encode(v.Field(i))
		}
		return fields
	}
	return v.Interface()
}

// A field that Decode does not read would be lost without a sound.
func TestDecodeReadsEveryField(t *testing.T) {
	var want Locale
	n := 0
	fill(reflect.ValueOf(&want.Numbers).Elem(), &n)
	fill(reflect.ValueOf(&want.Dates).Elem(), &n)
	fill(reflect.ValueOf(&want.Zones.OffsetDigits).Elem(), &n)
	fill(reflect.ValueOf(&want.Zones.OffsetPatterns).Elem(), &n)
	// json.Marshal writes objects in key order, which Forms keep; the keys given above may not be, as "s9" and "s10".
	sortKeys(reflect.ValueOf(&want.Numbers).Elem())
	sortKeys(reflect.ValueOf(&want.Dates).Elem())

	zones := encode(reflect.ValueOf(want.Zones)).(map[string]any)
	delete(zones, "Rows")
	delete(zones, "Texts")
	zones["Names"] = [][4]string{{"a", "b", "", "a"}}
	want.Zones.Rows, want.Zones.Texts = [][4]uint16{{1, 2, 0, 1}}, []string{"", "a", "b"}

	text, err := json.Marshal(map[string]any{
		"Numbers": encode(reflect.ValueOf(want.Numbers)),
		"Dates":   encode(reflect.ValueOf(want.Dates)),
		"Zones":   zones,
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := Decode(text)
	if err != nil {
		t.Fatal(err)
	}
	for name, pair := range map[string][2]any{
		"numbers": {got.Numbers, want.Numbers}, "dates": {got.Dates, want.Dates}, "zones": {got.Zones, want.Zones},
	} {
		g, w := reflect.ValueOf(pair[0]), reflect.ValueOf(pair[1])
		for i := range g.NumField() {
			if !reflect.DeepEqual(g.Field(i).Interface(), w.Field(i).Interface()) {
				t.Errorf("%s.%s: %v, want %v", name, g.Type().Field(i).Name, g.Field(i), w.Field(i))
			}
		}
	}
}

// sortKeys orders the entries of Forms and Tables by key.
func sortKeys(v reflect.Value) {
	switch v.Kind() {
	case reflect.Pointer:
		if !v.IsNil() {
			sortKeys(v.Elem())
		}
	case reflect.Slice, reflect.Array:
		for i := range v.Len() {
			sortKeys(v.Index(i))
		}
		if v.Type() == reflect.TypeFor[Forms]() || strings.HasPrefix(v.Type().Name(), "Table[") {
			sort.Slice(v.Interface(), func(i, j int) bool { return v.Index(i).Field(0).String() < v.Index(j).Field(0).String() })
		}
	case reflect.Struct:
		for i := range v.NumField() {
			sortKeys(v.Field(i))
		}
	}
}
