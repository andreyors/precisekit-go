package locale

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/locale/internal/store"
)

func TestUnknownLocaleIsRefused(t *testing.T) {
	_, err := FormatBytes(decimal.FromInt(1), BytesOptions{Locale: "xx"})
	wantErr(t, err, errs.ErrInvalidArgValue)
	_, err = CurrencySymbol("USD", "xx", "")
	wantErr(t, err, errs.ErrInvalidArgValue)
	_, err = FormatInTimeZone(sample, "UTC", "xx", InZoneOptions{})
	wantErr(t, err, errs.ErrInvalidArgValue)
}

func TestNumberOptionAndInputErrors(t *testing.T) {
	_, err := FormatNumber(decimal.FromInt(1), "en-US", Options{Style: "bogus"})
	wantErr(t, err, errs.ErrInvalidArgValue)
	_, err = ParseCurrency("$1", "en-US", CurrencyInput{Currency: "U1", AllowCustom: true})
	wantErr(t, err, errs.ErrInvalidArgValue)
	_, err = ParseNumber("1.2,3", "en-US")
	wantErr(t, err, errs.ErrInvalidFormat)
}

// The value is within the limits of a Decimal, but the whole number of its digits is not.
func TestMoreDigitsThanADecimalHolds(t *testing.T) {
	value, err := decimal.Parse(strings.Repeat("1", 200_000) + "." + strings.Repeat("1", 200_000))
	if err != nil {
		t.Fatal(err)
	}
	_, err = FormatNumber(value, "en-US", Options{})
	wantErr(t, err, errs.ErrOverflow)
}

func TestRoundingCarriesThroughALongNumber(t *testing.T) {
	value, err := decimal.Parse(strings.Repeat("9", 60) + ".9999")
	if err != nil {
		t.Fatal(err)
	}
	got, err := FormatNumber(value, "en-US", Options{MaximumFractionDigits: new(0), UseGrouping: "false"})
	want(t, got, err, "1"+strings.Repeat("0", 60))
}

// U+212A, the Kelvin sign, lowers to "k", so the name is a zone, and it has the same names.
func TestZoneNameOfANameThatFoldsToASCII(t *testing.T) {
	got, err := TimeZoneName(sample, "Asia/Bang\u212aok", "en-US", "longGeneric")
	want(t, got, err, "Indochina Time")
}

// The recorded dates are those of Node 26.15.1. These years start a day before the 33-year
// rule says.
func TestPersianYearsThatStartEarly(t *testing.T) {
	for _, c := range []struct {
		gregorian        time.Time
		year, month, day int
	}{
		{time.Date(2124, 3, 19, 0, 0, 0, 0, time.UTC), 1502, 12, 29},
		{time.Date(2124, 3, 20, 0, 0, 0, 0, time.UTC), 1503, 1, 1},
		{time.Date(2619, 3, 20, 0, 0, 0, 0, time.UTC), 1997, 12, 29},
		{time.Date(2619, 3, 21, 0, 0, 0, 0, time.UTC), 1998, 1, 1},
	} {
		year, month, day := persian(int(c.gregorian.Unix() / 86400))
		if year != c.year || month+1 != c.month || day != c.day {
			t.Errorf("%s: %d-%d-%d, want %d-%d-%d", c.gregorian.Format(time.DateOnly), year, month+1, day, c.year, c.month, c.day)
		}
	}
}

func TestSetSourceNilRestoresTheDefault(t *testing.T) {
	// The default source reads the cache of the user before the network, so a cache filled
	// here keeps the test offline.
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", home)
	t.Setenv("LocalAppData", home)
	cache, err := os.UserCacheDir()
	if err != nil || !strings.HasPrefix(cache, home) {
		t.Skip("the cache directory cannot be moved here")
	}
	t.Cleanup(useTestData)

	offline, name := errors.New("offline"), ""
	SetSource(func(_ context.Context, asked string) ([]byte, error) {
		name = asked
		return nil, offline
	})
	wantErr(t, Load(t.Context(), "fr-FR"), offline)
	raw, err := os.ReadFile(filepath.Join(localeDataDir, name))
	if err != nil {
		t.Fatal(err)
	}
	// data-v0.2.0 is the data tag of the store; another one would make this test download.
	path := filepath.Join(cache, "precisekit-go", "data-v0.2.0", name)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}

	SetSource(nil)
	if _, err := store.Get(t.Context(), "fr-FR"); err != nil {
		t.Errorf("the default source was not restored: %v", err)
	}
}
