// Package locale formats and parses numbers, money, sizes, durations and dates for every
// locale of Node's Intl. Any other locale is an error.
//
// The data of en-US, de-DE and th-TH is built in. That of another locale is downloaded from
// this module's repository on first use and cached in the user's cache directory; see Load
// and SetSource.
//
// The text is what Intl of Node 26.15.1 produces (CLDR 48.0, ICU 78.3).
package locale

import (
	"fmt"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/locale/internal/store"
)

// Supported lists the locales this package knows.
func Supported() []string { return store.Tags() }

// resolve returns the canonical spelling of a supported locale tag.
func resolve(tag string) (string, error) {
	name, ok := store.Resolve(tag)
	if !ok {
		return "", fmt.Errorf("locale: unsupported locale %.40q: %w", tag, errs.ErrInvalidArgValue)
	}
	return name, nil
}
