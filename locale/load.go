package locale

import (
	"context"

	"github.com/andreyors/precisekit-go/locale/internal/data"
	"github.com/andreyors/precisekit-go/locale/internal/store"
)

// ErrDataUnavailable reports locale data that cannot be obtained: not downloaded, refused by
// the source, or damaged. The error that wraps it also wraps the cause.
var ErrDataUnavailable = store.ErrUnavailable

// Source returns the bytes of a data file, such as "fr-FR.json.gz", as published in the
// localedata directory of this module's repository.
type Source func(ctx context.Context, name string) ([]byte, error)

// SetSource replaces the download of the data that is not built in, for a mirror, for files
// on disk or to stay offline; nil restores it. Bytes that are not those this version of the
// package was built with are refused. The source may be called from several goroutines, and
// it replaces the cache as well as the network. Data already loaded is forgotten.
func SetSource(s Source) {
	if s == nil {
		store.SetSource(nil)
		return
	}
	store.SetSource(store.Verified(store.Source(s)))
}

// Load fetches the data of locales ahead of their first use, which would otherwise do it.
// An unknown tag is errs.ErrInvalidArgValue and fetches nothing; data that cannot be obtained
// is ErrDataUnavailable. The built-in locales, en-US, de-DE and th-TH, need no loading.
func Load(ctx context.Context, tags ...string) error {
	names := make([]string, len(tags))
	for i, tag := range tags {
		name, err := resolve(tag)
		if err != nil {
			return err
		}
		names[i] = name
	}
	for _, name := range names {
		if _, err := store.Get(ctx, name); err != nil {
			return err
		}
	}
	return nil
}

// localeData resolves tag and returns its data, loading it on first use. Every function that
// formats or parses by locale data starts here, so that a loading error reaches its caller.
// The client of the default source bounds the time it takes.
func localeData(tag string) (*data.Locale, error) {
	name, err := resolve(tag)
	if err != nil {
		return nil, err
	}
	return store.Get(context.Background(), name)
}
