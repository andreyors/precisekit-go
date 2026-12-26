package locale

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/andreyors/precisekit-go/decimal"
)

type numberCase struct {
	Fn string
	V  string
	O  json.RawMessage
}

// got makes the recorded call and returns what it gave, nil for an error.
func (c numberCase) got(t *testing.T, tag string, text string) *string {
	t.Helper()
	var out string
	var err error
	switch c.Fn {
	case "format", "bytes":
		value, e := decimal.Parse(c.V)
		if e != nil {
			t.Fatal(e)
		}
		if c.Fn == "bytes" {
			out, err = FormatBytes(value, BytesOptions{Locale: tag})
		} else {
			// Intl takes false for no grouping, which Options spells "false".
			o := bytes.Replace(c.O, []byte(`"useGrouping":false`), []byte(`"useGrouping":"false"`), 1)
			out, err = FormatNumber(value, tag, unmarshal[Options](t, o))
		}
	case "symbol":
		out, err = CurrencySymbol(c.V, tag, unmarshal[struct{ Display string }](t, c.O).Display)
	case "name":
		out, err = CurrencyName(c.V, tag)
	default:
		var value decimal.Decimal
		switch c.Fn {
		case "parseNumber":
			value, err = ParseNumber(text, tag)
		case "parsePercent":
			value, err = ParsePercent(text, tag)
		default:
			o := unmarshal[CurrencyInput](t, c.O)
			value, err = ParseCurrency(text, tag, o)
		}
		out = value.String()
	}
	if err != nil {
		return nil
	}
	return &out
}

// Every call that gen recorded for every locale of Node gives what Node gave. Locales without
// a data file are left out; the published directory has to hold them all.
func TestNumberParity(t *testing.T) {
	f, err := os.Open(filepath.Join("testdata", "parity", "numbers.jsonl.gz"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	unzipped, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	lines := bufio.NewScanner(unzipped)
	lines.Buffer(nil, 1<<20)
	if !lines.Scan() {
		t.Fatal("empty recording")
	}
	cases := unmarshal[struct{ Cases []numberCase }](t, lines.Bytes()).Cases

	locales, compared := 0, 0
	differing := make([]int, len(cases))
	for lines.Scan() {
		record := unmarshal[struct {
			Tag string
			OK  []json.RawMessage
		}](t, lines.Bytes())
		locales++
		if _, err := localeData(record.Tag); err != nil {
			if localeDataDir != filepath.Join("testdata", "localedata") {
				t.Errorf("%s: %v", record.Tag, err)
			}
			continue
		}
		compared++
		for i, c := range cases {
			text, want := "", new(string)
			if c.Fn == "parseNumber" || c.Fn == "parsePercent" || c.Fn == "parseCurrency" {
				pair := unmarshal[[]*string](t, record.OK[i])
				text, want = *pair[0], pair[1]
			} else {
				want = unmarshal[*string](t, record.OK[i])
			}
			got := c.got(t, record.Tag, text)
			if (got == nil) != (want == nil) || got != nil && *got != *want {
				if differing[i]++; differing[i] <= 2 {
					t.Errorf("%s %s(%q %s %q) = %s, want %s", record.Tag, c.Fn, c.V, c.O, text, shown(got), shown(want))
				}
			}
		}
	}
	if err := lines.Err(); err != nil {
		t.Fatal(err)
	}
	for i, n := range differing {
		if n > 0 {
			t.Logf("%d locales differ in call %d: %s %q %s", n, i, cases[i].Fn, cases[i].V, cases[i].O)
		}
	}
	if compared < 3 {
		t.Fatalf("compared %d of %d locales", compared, locales)
	}
	t.Logf("compared %d of %d locales, %d calls each", compared, locales, len(cases))
}

func shown(s *string) string {
	if s == nil {
		return "error"
	}
	out := strconv.QuoteToASCII(*s)
	return out
}
