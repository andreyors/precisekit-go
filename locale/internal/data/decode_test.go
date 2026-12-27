package data

import (
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestDecodeFollowsJSON(t *testing.T) {
	l, err := Decode([]byte(`{"Unknown":[1,{"a":true}],"Numbers":{"Zero":"a\n\"\\\ud83d\ude00\u0e01",
		"Money":null,"Overrides":{},"Currencies":{"USD":{"Symbol":"US$"},"EUR":{"Plural":{"one":"euro"}}}},
		"Zones":{"Names":[["a","","b",""],["","","",""],["a","","b",""]]}}`))
	if err != nil {
		t.Fatal(err)
	}
	if want := "a\n\"\\\U0001F600ก"; l.Numbers.Zero != want {
		t.Errorf("escapes: %q, want %q", l.Numbers.Zero, want)
	}
	if l.Numbers.Money != nil {
		t.Error("null gave a value")
	}
	usd, eur := l.Numbers.Currencies.Of("USD"), l.Numbers.Currencies.Of("EUR")
	if usd.Symbol != "US$" || eur.Plural.Of("one") != "euro" {
		t.Errorf("keys out of order: %+v %+v", usd, eur)
	}
	if _, ok := l.Numbers.Currencies.Get("GBP"); ok {
		t.Error("found an absent key")
	}
	for index, want := range [][4]string{{"a", "", "b", ""}, {}, {"a", "", "b", ""}} {
		for column := range want {
			if got := l.Zones.Name(index, column); got != want[column] {
				t.Errorf("name %d, %d: %q, want %q", index, column, got, want[column])
			}
		}
	}
}

func TestDecodeRejectsMalformedData(t *testing.T) {
	for _, text := range []string{
		``, `{`, `{"Numbers":`, `{"Numbers":{"Zero":"a`, `{"Numbers":{"Zero":"\u12`, `{"Numbers":{"Zero":1}}`,
		`{"Numbers":{}} x`, `{"Numbers" {}}`, `{"Numbers":{"Plural":"\x"}}`,
		`{"Numbers":{"Zero":"\`, `{"Numbers":{"Zero":"\n`, `{"Numbers":{"Zero":"\uzzzz"}}`,
		`{"X":}`, `{"X":`, `{"X":?}`, `{"X":` + strings.Repeat("[", 20) + strings.Repeat("]", 20) + `}`,
		`{"Dates":{"Weeks":[-]}}`, `{"Dates":{"Weeks":[`, `{"Dates":{"Weeks":["1"]}}`,
	} {
		if _, err := Decode([]byte(text)); err == nil {
			t.Errorf("Decode(%q) succeeded", text)
		}
	}
}

func TestDecodeEscapes(t *testing.T) {
	for text, want := range map[string]string{
		`\b\f\n\r\t\/`:    "\b\f\n\r\t/",
		`a\ud83d`:         "a\ufffd",
		`\ud83dx`:         "\ufffdx",
		`\ud83d\u0041`:    "\ufffdA",
		`\ude00\n`:        "\ufffd\n",
		`\u0e01 after \\`: "\u0e01 after \\",
	} {
		l, err := Decode([]byte(`{"Numbers":{"Zero":"` + text + `"}}`))
		if err != nil || l.Numbers.Zero != want {
			t.Errorf("%s: %q, %v, want %q", text, l.Numbers.Zero, err, want)
		}
	}
}

// Every object of the schema skips a key it does not know, null is the zero value, and what
// is beyond a fixed length is ignored.
func TestDecodeUnknownKeysAndNulls(t *testing.T) {
	const unknown = `"New":[{"a":-1.5e+3,"b":"x","c":false,"d":null}]`
	l, err := Decode([]byte(`{` + unknown + `,
		"Numbers":{` + unknown + `,"Plural":null,"Percent":{` + unknown + `,"Primary":-2,"Secondary":null},
			"Name":null,"CurrencyName":{},"Units":[null,{},{"day":null,"hour":{"one":"h"}}],
			"Overrides":{"USD symbol standard":{` + unknown + `,"Symbols":null}},
			"Compact":[[{` + unknown + `,"Exponent":3}],null],"AlphaCompact":[],
			"Currencies":{"USD":{` + unknown + `,"Symbol":null,"Plural":null}}},
		"Dates":{` + unknown + `,"Weeks":[1,4,9],"TinyWeekdays":null,"StyleEras":[]},
		"Zones":{` + unknown + `,"Names":[[null,"a","","a","b"]]}}`))
	if err != nil {
		t.Fatal(err)
	}
	wantNumbers := NumberData{
		Percent:      &Symbols{Primary: -2},
		CurrencyName: Forms{},
		Units:        [3]Table[Forms]{nil, {}, {{Key: "day"}, {Key: "hour", Value: Forms{{Key: "one", Value: "h"}}}}},
		Overrides:    Table[Override]{{Key: "USD symbol standard"}},
		Compact:      [2][]Compact{{{Exponent: 3}}, nil},
		AlphaCompact: []Compact{},
		Currencies:   Table[Currency]{{Key: "USD"}},
	}
	if !reflect.DeepEqual(l.Numbers, wantNumbers) {
		t.Errorf("numbers: %+v", l.Numbers)
	}
	if want := (DateData{Weeks: [2]int{1, 4}, StyleEras: [][2]string{}}); !reflect.DeepEqual(l.Dates, want) {
		t.Errorf("dates: %+v", l.Dates)
	}
	for column, want := range []string{"", "a", "", "a"} {
		if got := l.Zones.Name(0, column); got != want {
			t.Errorf("zone name %d: %q, want %q", column, got, want)
		}
	}
}

// A row refers to a name by 16 bits, the first of which is the empty one.
func TestDecodeRefusesMoreZoneNamesThanItCanNumber(t *testing.T) {
	var b strings.Builder
	b.WriteString(`{"Zones":{"Names":[`)
	for i := range 1 << 16 {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(`["` + strconv.Itoa(i) + `"]`)
	}
	b.WriteString(`]}}`)
	if _, err := Decode([]byte(b.String())); err == nil {
		t.Error("Decode succeeded")
	}
}
