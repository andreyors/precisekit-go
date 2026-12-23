package locale

import (
	"github.com/andreyors/precisekit-go/decimal"
)

// FormatDuration writes milliseconds as "1h 2m 3s", or "500ms" below a second. maxUnits
// keeps only the largest non-zero units; 0 keeps all. Fractions of a millisecond are dropped.
func FormatDuration(milliseconds decimal.Decimal, maxUnits int) (string, error) {
	var z0 string
	var z1 error
	return z0, z1
}

// ParseDuration is the inverse of FormatDuration: "1.5h", "2 days, 4 hours" or "500ms" to
// whole milliseconds, rounded half-up. A bare number is milliseconds.
func ParseDuration(text string) (int64, error) {
	var z0 int64
	var z1 error
	return z0, z1
}
