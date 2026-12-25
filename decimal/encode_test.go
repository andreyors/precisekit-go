package decimal_test

import (
	"database/sql"
	"database/sql/driver"
	"encoding"
	"encoding/json"
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/errs"
)

var (
	_ encoding.TextMarshaler   = decimal.Decimal{}
	_ encoding.TextUnmarshaler = (*decimal.Decimal)(nil)
	_ json.Marshaler           = decimal.Decimal{}
	_ json.Unmarshaler         = (*decimal.Decimal)(nil)
	_ sql.Scanner              = (*decimal.Decimal)(nil)
	_ driver.Valuer            = decimal.Decimal{}
)

type invoice struct {
	Total decimal.Decimal `json:"total"`
}

// longest is the longest text Parse reads.
const longest = 2*decimal.MaxExponent + 100

// parseError is the sentinel Parse reports for text that is not a number.
func parseError(t *testing.T) error {
	t.Helper()
	_, err := decimal.Parse("x")
	if err == nil {
		t.Fatal(`Parse("x") accepted`)
	}
	return errors.Unwrap(err)
}

func TestMarshal(t *testing.T) {
	for _, c := range []struct {
		name string
		in   decimal.Decimal
		want string
	}{
		{"given the zero value", decimal.Decimal{}, "0"},
		{"given a negative zero", parsed(t, "-0"), "0"},
		{"given more digits than a float64 holds", parsed(t, "-12345678901234567890.000000000000000001"), "-12345678901234567890.000000000000000001"},
		{"given trailing zeros", parsed(t, "1.50e-3"), "0.0015"},
	} {
		t.Run(c.name+", when written as JSON, text or SQL, then it is its plain text", func(t *testing.T) {
			out, err := json.Marshal(invoice{c.in})
			if want := `{"total":"` + c.want + `"}`; err != nil || string(out) != want {
				t.Errorf("Marshal = %s, %v, want %s", out, err, want)
			}
			if text, err := c.in.MarshalText(); err != nil || string(text) != c.want {
				t.Errorf("MarshalText = %q, %v, want %q", text, err, c.want)
			}
			if v, err := c.in.Value(); err != nil || v != c.want {
				t.Errorf("Value = %#v, %v, want %q", v, err, c.want)
			}
		})
	}
}

func TestUnmarshalJSON(t *testing.T) {
	invalid := parseError(t)
	t.Run("given a string or a number, when read, then it holds that value", func(t *testing.T) {
		for in, want := range map[string]string{
			`"19.90"`: "19.9", `19.90`: "19.9", `0.1000000000000000000001`: "0.1000000000000000000001",
			`-1.5e3`: "-1500", `"\u0031"`: "1", `0`: "0", `"-0"`: "0",
			`"` + strings.Repeat("0", longest-1) + `1"`: "1",
		} {
			got := invoice{parsed(t, "7")}
			if err := json.Unmarshal([]byte(`{"total":`+in+`}`), &got); err != nil || got.Total.String() != want {
				t.Errorf("Unmarshal(%.30s) = %s, %v, want %s", in, got.Total, err, want)
			}
		}
	})
	t.Run("given magnitudes at the limits, when read, then they are accepted", func(t *testing.T) {
		for in, want := range map[string]int{`1e300000`: decimal.MaxExponent, `"-1e-300000"`: -decimal.MaxExponent} {
			var got decimal.Decimal
			if err := got.UnmarshalJSON([]byte(in)); err != nil || got.Exponent() != want {
				t.Errorf("UnmarshalJSON(%s) has exponent %d, %v, want %d", in, got.Exponent(), err, want)
			}
		}
	})
	t.Run("given null or an absent field, when read, then the value is unchanged", func(t *testing.T) {
		for _, in := range []string{`{"total":null}`, `{}`} {
			got := invoice{parsed(t, "7")}
			if err := json.Unmarshal([]byte(in), &got); err != nil || got.Total.String() != "7" {
				t.Errorf("Unmarshal(%s) = %s, %v", in, got.Total, err)
			}
		}
	})
	t.Run("given null and a nil pointer, when read, then it stays nil", func(t *testing.T) {
		var got struct{ Total *decimal.Decimal }
		if err := json.Unmarshal([]byte(`{"total":null}`), &got); err != nil || got.Total != nil {
			t.Errorf("Unmarshal = %v, %v", got.Total, err)
		}
	})
	t.Run("given what Parse refuses, when read, then it fails as Parse does and the value is unchanged", func(t *testing.T) {
		for _, c := range []struct {
			in   string
			want error
		}{
			{``, invalid}, {`""`, invalid}, {`" 1"`, invalid}, {`"1,5"`, invalid}, {`"null"`, invalid},
			{`true`, invalid}, {`{}`, invalid}, {`[1]`, invalid},
			{`"1`, errs.ErrInvalidFormat}, {`"1" "2"`, errs.ErrInvalidFormat},
			{`1e300001`, errs.ErrOverflow}, {`"1e-300001"`, errs.ErrUnderflow},
			{`"` + strings.Repeat("0", longest+1) + `"`, errs.ErrOverflow},
		} {
			got := parsed(t, "7")
			if err := got.UnmarshalJSON([]byte(c.in)); !errors.Is(err, c.want) || got.String() != "7" {
				t.Errorf("UnmarshalJSON(%.20s) = %s, %v, want %v", c.in, got, err, c.want)
			}
		}
	})
	t.Run("given a string cut off after its opening quote, when read, then the JSON syntax error is reported", func(t *testing.T) {
		got := parsed(t, "7")
		var syntax *json.SyntaxError
		if err := got.UnmarshalJSON([]byte(`"`)); !errors.Is(err, errs.ErrInvalidFormat) || !errors.As(err, &syntax) {
			t.Errorf("UnmarshalJSON = %v, want a JSON syntax error", err)
		}
	})
	t.Run("given a refused field, when a struct is read, then the error reaches the caller", func(t *testing.T) {
		var got invoice
		if err := json.Unmarshal([]byte(`{"total":1e300001}`), &got); !errors.Is(err, errs.ErrOverflow) {
			t.Errorf("Unmarshal = %v", err)
		}
	})
}

func TestUnmarshalText(t *testing.T) {
	t.Run("given a number, when read, then it holds that value", func(t *testing.T) {
		got := parsed(t, "7")
		if err := got.UnmarshalText([]byte("-1.5e-3")); err != nil || got.String() != "-0.0015" {
			t.Errorf("UnmarshalText = %s, %v", got, err)
		}
	})
	t.Run("given empty or malformed text, when read, then it is refused and the value is unchanged", func(t *testing.T) {
		for _, in := range [][]byte{nil, {}, []byte("x"), []byte("null"), []byte(`"1"`)} {
			got := parsed(t, "7")
			if err := got.UnmarshalText(in); !errors.Is(err, parseError(t)) || got.String() != "7" {
				t.Errorf("UnmarshalText(%q) = %s, %v", in, got, err)
			}
		}
	})
}

func TestScan(t *testing.T) {
	t.Run("given a supported source, when scanned, then it holds that value", func(t *testing.T) {
		for _, c := range []struct {
			src  any
			want string
		}{
			{"12.30", "12.3"}, {[]byte("-4e2"), "-400"}, {int64(0), "0"},
			{int64(math.MinInt64), "-9223372036854775808"}, {int64(math.MaxInt64), "9223372036854775807"},
			{0.1, "0.1"}, {math.Copysign(0, -1), "0"}, {-math.SmallestNonzeroFloat64, "-0." + strings.Repeat("0", 323) + "5"},
		} {
			got := parsed(t, "7")
			if err := got.Scan(c.src); err != nil || got.String() != c.want {
				t.Errorf("Scan(%#v) = %s, %v, want %s", c.src, got, err, c.want)
			}
		}
	})
	t.Run("given a driver buffer, when it is reused after the scan, then the value stays", func(t *testing.T) {
		buffer := []byte("12.5")
		var got decimal.Decimal
		if err := got.Scan(buffer); err != nil {
			t.Fatal(err)
		}
		copy(buffer, "9999")
		if got.String() != "12.5" {
			t.Errorf("got %s", got)
		}
	})
	t.Run("given NULL, another type or a bad value, when scanned, then it is refused and the value is unchanged", func(t *testing.T) {
		invalid := parseError(t)
		for _, c := range []struct {
			src  any
			want error
		}{
			{nil, errs.ErrInvalidArgType}, {true, errs.ErrInvalidArgType}, {int32(1), errs.ErrInvalidArgType},
			{"", invalid}, {[]byte(nil), invalid}, {"x", invalid},
			{math.NaN(), errs.ErrInvalidNumber}, {math.Inf(1), errs.ErrInvalidNumber}, {math.Inf(-1), errs.ErrInvalidNumber},
			{"1e300001", errs.ErrOverflow},
		} {
			got := parsed(t, "7")
			if err := got.Scan(c.src); !errors.Is(err, c.want) || got.String() != "7" {
				t.Errorf("Scan(%#v) = %s, %v, want %v", c.src, got, err, c.want)
			}
		}
	})
	t.Run("given a NULL column, when scanned into sql.Null, then it is not valid", func(t *testing.T) {
		got := sql.Null[decimal.Decimal]{Valid: true}
		if err := got.Scan(nil); err != nil || got.Valid {
			t.Errorf("Scan(nil) = %v, %v", got.Valid, err)
		}
		if err := got.Scan("1.5"); err != nil || !got.Valid || got.V.String() != "1.5" {
			t.Errorf("Scan(1.5) = %v %s, %v", got.Valid, got.V, err)
		}
	})
}

// Whatever JSON is read, writing it and reading it back gives the same value by every route.
func FuzzJSONRoundTrip(f *testing.F) {
	for _, seed := range []string{
		`0`, `-0`, `"19.90"`, `-1.5e-30`, `"1e300000"`, `"1e-300000"`,
		`"123456789012345678901234567890.5"`, `null`, `"x"`, `true`,
	} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		var d decimal.Decimal
		if d.UnmarshalJSON(data) != nil {
			return
		}
		out, err := json.Marshal(invoice{d})
		if err != nil {
			t.Fatal(err)
		}
		var back invoice
		if err := json.Unmarshal(out, &back); err != nil || !back.Total.Equal(d) {
			t.Fatalf("%.80s read back as %.80s, %v", out, back.Total, err)
		}
		value, err := d.Value()
		if err != nil {
			t.Fatal(err)
		}
		var scanned decimal.Decimal
		if err := scanned.Scan(value); err != nil || !scanned.Equal(d) {
			t.Fatalf("Scan(%.80v) = %.80s, %v", value, scanned, err)
		}
	})
}
