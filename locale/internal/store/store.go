// Package store finds, checks and decodes locale data.
package store

import (
	"bytes"
	"compress/gzip"
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/andreyors/precisekit-go/locale/internal/data"
)

//go:embed embedded
var embedded embed.FS

// entry is one locale of the index.
type entry struct{ tag, file string }

// Source returns the bytes of a data file, such as "fr-FR.json.gz".
type Source func(ctx context.Context, name string) ([]byte, error)

var (
	mu     sync.Mutex
	source Source
	loaded = map[string]*data.Locale{}
)

// SetSource sets where data that is not built in comes from.
func SetSource(s Source) {
	mu.Lock()
	defer mu.Unlock()
	source = s
}

// Get returns the data of a canonical tag, reading it on first use.
func Get(ctx context.Context, tag string) (*data.Locale, error) {
	mu.Lock()
	defer mu.Unlock()
	if l, ok := loaded[tag]; ok {
		return l, nil
	}
	name := tag + ".json.gz"
	raw, err := embedded.ReadFile("embedded/" + name)
	if err != nil {
		if source == nil {
			return nil, fmt.Errorf("locale: no data source for %q", tag)
		}
		if raw, err = source(ctx, name); err != nil {
			return nil, err
		}
	}
	r, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("locale: data of %q: %w", tag, err)
	}
	l := &data.Locale{}
	if err := json.NewDecoder(r).Decode(l); err != nil {
		return nil, fmt.Errorf("locale: data of %q: %w", tag, err)
	}
	loaded[tag] = l
	return l, nil
}
