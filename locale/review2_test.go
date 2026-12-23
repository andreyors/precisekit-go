package locale

import (
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/errs"
)

// The expected texts were produced by precisekit 1.3.3 on Node 26.15.1.
func TestZoneNameAtPeriodStart(t *testing.T) {
	at := time.Date(2025, time.October, 28, 12, 0, 0, 0, time.UTC)
	for style, expected := range map[string]string{
		"long":        "Eastern European Summer Time",
		"longGeneric": "Eastern European Time (Egypt)",
	} {
		got, err := TimeZoneName(at, "Africa/Cairo", "en-US", style)
		want(t, got, err, expected)
	}
}

func TestHugeValuePlural(t *testing.T) {
	for value, expected := range map[string]string{
		"1000000000000000001": "1,000,000,000,000,000,001 meter",
		"2000000000000000001": "2,000,000,000,000,000,001 meter",
		"100000000000000001":  "100,000,000,000,000,001 meters",
		"1000000000000000002": "1,000,000,000,000,000,002 meters",
	} {
		got, err := FormatUnit(dec(t, value), "meter", "en-US", Options{UnitDisplay: "long"})
		want(t, got, err, expected)
	}
}

func TestMissingNameBeforeDisplay(t *testing.T) {
	_, err := FormatNumber(dec(t, "1"), "en-US", Options{Style: "currency", CurrencyDisplay: "bad"})
	wantErr(t, err, errs.ErrInvalidArgType)
	_, err = FormatNumber(dec(t, "1"), "en-US", Options{Style: "unit", UnitDisplay: "bad"})
	wantErr(t, err, errs.ErrInvalidArgType)
}
