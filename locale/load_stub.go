package locale

import (
	"context"
	_ "embed"
	"fmt"
	"io/fs"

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

// Until the loader downloads it, vi-VN, which the tests of other packages use, comes from
// the test data.
//
//go:embed testdata/localedata/vi-VN.json.gz
var stubVietnamese []byte

func init() {
	store.SetSource(func(_ context.Context, name string) ([]byte, error) {
		if name != "vi-VN.json.gz" {
			return nil, fs.ErrNotExist
		}
		return stubVietnamese, nil
	})
}
