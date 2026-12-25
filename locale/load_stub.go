package locale

import (
	"context"
	"fmt"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/locale/internal/data"
	"github.com/andreyors/precisekit-go/locale/internal/store"
)

// Temporary stand-in for load.go of the loader, which replaces it at the merge: delete then.
func localeData(tag string) (*data.Locale, error) {
	if name, err := resolve(tag); err == nil {
		tag = name
	}
	found, err := store.Get(context.Background(), tag)
	if err != nil {
		return nil, fmt.Errorf("locale: unsupported locale %.40q: %w: %w", tag, errs.ErrInvalidArgValue, err)
	}
	named := *found
	named.Tag = tag
	return &named, nil
}
