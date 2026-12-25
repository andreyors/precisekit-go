package locale

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type dateCall struct {
	Fn   string            `json:"fn"`
	Args []json.RawMessage `json:"args"`
	OK   string            `json:"ok"`
}

// run makes the recorded call and returns the locale it names.
func (c dateCall) run(t *testing.T) (locale, got string, err error) {
	t.Helper()
	at := time.UnixMilli(unmarshal[int64](t, c.Args[0]))
	switch c.Fn {
	case "formatDate":
		o := unmarshal[struct{ Locale, TimeZone string }](t, c.Args[2])
		got, err = FormatDate(at, unmarshal[string](t, c.Args[1]), DateOptions{Locale: o.Locale, TimeZone: o.TimeZone})
		return o.Locale, got, err
	case "formatRelativeTime":
		o := unmarshal[struct {
			Now             int64
			Locale, Numeric string
		}](t, c.Args[1])
		got, err = FormatRelativeTime(at, time.UnixMilli(o.Now), RelativeOptions{Locale: o.Locale, Numeric: o.Numeric})
		return o.Locale, got, err
	case "formatInTimeZone":
		locale = unmarshal[string](t, c.Args[2])
		got, err = FormatInTimeZone(at, unmarshal[string](t, c.Args[1]), locale, unmarshal[InZoneOptions](t, c.Args[3]))
		return locale, got, err
	case "getTimeZoneName":
		locale = unmarshal[string](t, c.Args[2])
		got, err = TimeZoneName(at, unmarshal[string](t, c.Args[1]), locale, unmarshal[string](t, c.Args[3]))
		return locale, got, err
	}
	t.Fatalf("unknown function %q", c.Fn)
	return "", "", nil
}

// Every language tag of Intl, and every region that writes dates differently, has a sample.
// Locales without a data file are left out and counted; the published directory has to hold them all.
func TestEveryLocaleDateParity(t *testing.T) {
	t.Run("Given the recorded samples of every locale, When replayed, Then they are what Intl writes", func(t *testing.T) {
		f, err := os.Open(filepath.Join("testdata", "parity", "dates.jsonl.gz"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		z, err := gzip.NewReader(f)
		if err != nil {
			t.Fatal(err)
		}
		lines := bufio.NewScanner(z)
		compared, missing, different := 0, 0, 0
		for lines.Scan() {
			var c dateCall
			if err := json.Unmarshal(lines.Bytes(), &c); err != nil {
				t.Fatal(err)
			}
			locale, got, err := c.run(t)
			if errors.Is(err, os.ErrNotExist) && localeDataDir == filepath.Join("testdata", "localedata") {
				missing++
				continue
			}
			compared++
			if err != nil || got != c.OK {
				if different++; different <= 20 {
					t.Errorf("%s %s %s: got %q, %v; want %q", locale, c.Fn, c.Args, got, err, c.OK)
				}
			}
		}
		if err := lines.Err(); err != nil {
			t.Fatal(err)
		}
		t.Logf("%d compared, %d different, %d without data", compared, different, missing)
		if different > 0 {
			t.Errorf("%d of %d calls differ", different, compared)
		}
		if compared == 0 {
			t.Error("nothing was compared")
		}
	})
}
