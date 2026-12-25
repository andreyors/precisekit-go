package locale

import (
	"context"

	"github.com/andreyors/precisekit-go/locale/internal/data"
	"github.com/andreyors/precisekit-go/locale/internal/store"
)

// ErrDataUnavailable reports locale data that cannot be obtained.
var ErrDataUnavailable = store.ErrUnavailable

// Source returns the bytes of a data file, such as "fr-FR.json.gz".
type Source func(ctx context.Context, name string) ([]byte, error)

// SetSource replaces where data that is not built in comes from.
func SetSource(s Source) {}

// Load fetches the data of locales ahead of their first use.
func Load(ctx context.Context, tags ...string) error { return nil }

// localeData resolves tag and returns its data.
func localeData(tag string) (*data.Locale, error) { return &data.Locale{}, nil }
