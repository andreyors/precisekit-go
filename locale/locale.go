// Package locale formats and parses numbers, money, sizes, durations and dates for the
// locales en-US, vi-VN and th-TH. Any other locale is an error.
//
// The text is what Intl of Node 26.15.1 produces (CLDR 48.0, ICU 78.3).
package locale

import (
	"fmt"
	"slices"
	"strings"

	"github.com/andreyors/precisekit-go/errs"
)

// Supported lists the locales this package knows.
func Supported() []string { return []string{"en-US", "vi-VN", "th-TH"} }

// resolve returns the canonical spelling of a supported locale tag.
func resolve(tag string) (string, error) {
	locales := Supported()
	// A tag folds ASCII letters only: Unicode folding would also take U+017F for "s".
	i := slices.IndexFunc(locales, func(l string) bool { return len(l) == len(tag) && strings.EqualFold(l, tag) })
	if i < 0 {
		return "", fmt.Errorf("locale: unsupported locale %.40q: %w", tag, errs.ErrInvalidArgValue)
	}
	return locales[i], nil
}
