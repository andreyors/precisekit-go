package date

import (
	"errors"
	"testing"

	"github.com/andreyors/precisekit-go/errs"
)

func TestParseISODuration(t *testing.T) {
	t.Run("given a full duration, when parsed, then every component comes out", func(t *testing.T) {
		got, err := ParseISODuration("-P1Y2M3W4DT5H6M7,5S")
		want := Duration{Sign: -1, Years: 1, Months: 2, Weeks: 3, Days: 4, Hours: 5, Minutes: 6, Seconds: 7.5}
		if err != nil || got != want {
			t.Errorf("= %+v, %v", got, err)
		}
	})
	t.Run("given malformed text, when parsed, then the format is refused", func(t *testing.T) {
		for _, s := range []string{"", "P", "PT", "-P", "1H", "P1D2Y", "P1.5Y2M", "P1YT", "P1", "P1H", "PT1D", "PT1H1H", "P1.D", "P.5D", "pt1h", "PT1.5H30M", "P1DTT1S"} {
			if _, err := ParseISODuration(s); !errors.Is(err, errs.ErrInvalidFormat) {
				t.Errorf("ParseISODuration(%q) error = %v", s, err)
			}
		}
	})
}

func TestFormatDuration(t *testing.T) {
	t.Run("given components, when formatted, then zero parts are left out", func(t *testing.T) {
		for want, d := range map[string]Duration{
			"PT0S":                     {},
			"-PT1H30M":                 {Sign: -1, Hours: 1, Minutes: 30},
			"P1Y2MT3.5S":               {Sign: 1, Years: 1, Months: 2, Seconds: 3.5},
			"P1000000000000000000000D": {Days: 1e21},
			"PT0.0000001S":             {Seconds: 1e-7},
			"PT0.000001S":              {Seconds: 1e-6},
		} {
			if got, err := d.Format(); err != nil || got != want {
				t.Errorf("%+v.Format() = %q, %v; want %q", d, got, err, want)
			}
		}
	})
	t.Run("given an invalid component, when formatted, then it is refused", func(t *testing.T) {
		for _, c := range []struct {
			d    Duration
			want error
		}{
			{Duration{Sign: 2}, errs.ErrInvalidArgValue},
			{Duration{Days: -1}, errs.ErrOutOfRange},
			{Duration{Years: 1.5, Days: 1}, errs.ErrInvalidArgValue},
		} {
			if _, err := c.d.Format(); !errors.Is(err, c.want) {
				t.Errorf("%+v: error = %v", c.d, err)
			}
		}
	})
}
