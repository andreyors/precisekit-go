package data

import "testing"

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
	} {
		if _, err := Decode([]byte(text)); err == nil {
			t.Errorf("Decode(%q) succeeded", text)
		}
	}
}
