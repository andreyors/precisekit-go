package locale

import (
	"encoding/json"
	"testing"

	"github.com/andreyors/precisekit-go/errs"
)

func TestBytes(t *testing.T) {
	t.Run("Given a byte count, When formatted, Then the largest fitting unit is used", func(t *testing.T) {
		got, err := FormatBytes(dec(t, "1500"), BytesOptions{})
		want(t, got, err, "1.5 kB")
		got, err = FormatBytes(dec(t, "1536"), BytesOptions{Base: 1024, Locale: "vi-VN"})
		want(t, got, err, "1,5 KiB")
		got, err = FormatBytes(dec(t, "999999"), BytesOptions{Decimals: new(0)})
		want(t, got, err, "1 MB")
	})
	t.Run("Given size text, When parsed, Then whole bytes are rounded half-up", func(t *testing.T) {
		got, err := ParseBytes("1.5 GB", 0)
		want(t, got, err, int64(1_500_000_000))
		got, err = ParseBytes("512 KiB", 0)
		want(t, got, err, int64(524_288))
		got, err = ParseBytes("0.5", 1024)
		want(t, got, err, int64(1))
		huge, err := ParseBytesBig("1 QB", 0)
		want(t, huge.String(), err, "1000000000000000000000000000000")
	})
	t.Run("Given limits and bad input, When used, Then the matching error is returned", func(t *testing.T) {
		got, err := ParseBytes("9007199254740991", 0)
		want(t, got, err, int64(9_007_199_254_740_991))
		_, err = ParseBytes("9007199254740992", 0)
		wantErr(t, err, errs.ErrOverflow)
		_, err = ParseBytes("1 XB", 0)
		wantErr(t, err, errs.ErrInvalidFormat)
		_, err = ParseBytes("1", 512)
		wantErr(t, err, errs.ErrOutOfRange)
		_, err = FormatBytes(dec(t, "-1"), BytesOptions{})
		wantErr(t, err, errs.ErrOutOfRange)
		_, err = FormatBytes(dec(t, "1"), BytesOptions{Base: 2})
		wantErr(t, err, errs.ErrOutOfRange)
		_, err = FormatBytes(dec(t, "1"), BytesOptions{Decimals: new(21)})
		wantErr(t, err, errs.ErrOutOfRange)
		_, err = FormatBytes(dec(t, "1"), BytesOptions{Locale: "de-DE"})
		wantErr(t, err, errs.ErrInvalidArgValue)
	})
}

func TestDuration(t *testing.T) {
	t.Run("Given milliseconds, When formatted, Then compact units result", func(t *testing.T) {
		got, err := FormatDuration(dec(t, "3723000"), 0)
		want(t, got, err, "1h 2m 3s")
		got, err = FormatDuration(dec(t, "3723000"), 2)
		want(t, got, err, "1h 2m")
		got, err = FormatDuration(dec(t, "999.9"), 0)
		want(t, got, err, "999ms")
	})
	t.Run("Given duration text, When parsed, Then exact milliseconds result", func(t *testing.T) {
		got, err := ParseDuration("1.5h")
		want(t, got, err, int64(5_400_000))
		got, err = ParseDuration("2 days, 4 hours and 1 ms")
		want(t, got, err, int64(187_200_001))
		got, err = ParseDuration(" 500 ")
		want(t, got, err, int64(500))
	})
	t.Run("Given limits and bad input, When used, Then the matching error is returned", func(t *testing.T) {
		_, err := FormatDuration(dec(t, "-1"), 0)
		wantErr(t, err, errs.ErrOutOfRange)
		_, err = FormatDuration(dec(t, "1"), -1)
		wantErr(t, err, errs.ErrOutOfRange)
		for _, text := range []string{"", "5 5", "-1", "1y", "1h,"} {
			_, err = ParseDuration(text)
			wantErr(t, err, errs.ErrInvalidFormat)
		}
		_, err = ParseDuration("9007199254740992ms")
		wantErr(t, err, errs.ErrOverflow)
	})
}

func TestSizeParity(t *testing.T) {
	replay(t, []parityCall{
		{"formatBytes", 1569, leftOut(t, "infinity for an exact number", "formatBytes", 26, printsInfinity, func(a []json.RawMessage) (any, error, bool) {
			value, err, applies := amount(a[0])
			if !applies || err != nil {
				return nil, err, applies
			}
			got, err := FormatBytes(value, options[BytesOptions](t, a, 1))
			return got, err, true
		})},
		{"parseBytes", 2607, func(a []json.RawMessage) (any, error, bool) {
			o := options[struct {
				Bigint bool
				Base   int
			}](t, a, 1)
			text := unmarshal[string](t, a[0])
			if o.Bigint {
				got, err := ParseBytesBig(text, o.Base)
				return got, err, true
			}
			got, err := ParseBytes(text, o.Base)
			return got, err, true
		}},
		{"formatDuration", 754, func(a []json.RawMessage) (any, error, bool) {
			value, err, applies := amount(a[0])
			if !applies || err != nil {
				return nil, err, applies
			}
			o := options[struct{ MaxUnits *int }](t, a, 1)
			units := 0
			if o.MaxUnits != nil {
				if units = *o.MaxUnits; units == 0 {
					return nil, nil, false // 0 keeps every unit in Go
				}
			}
			got, err := FormatDuration(value, units)
			return got, err, true
		}},
		{"parseDuration", 2515, func(a []json.RawMessage) (any, error, bool) {
			got, err := ParseDuration(unmarshal[string](t, a[0]))
			return got, err, true
		}},
	})
}
