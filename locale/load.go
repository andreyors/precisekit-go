package locale

import (
	"context"
	"runtime"
	"slices"
	"sync"

	"github.com/andreyors/precisekit-go/locale/internal/data"
	"github.com/andreyors/precisekit-go/locale/internal/store"
)

// ErrDataUnavailable reports locale data that cannot be obtained: not downloaded, refused by
// the source, or damaged. The error that wraps it also wraps the cause.
var ErrDataUnavailable = store.ErrUnavailable

// Source returns the bytes of a data file, such as "fr.json.gz", as published in the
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
//
// Up to 16 locales are fetched at a time, so a source set with SetSource is called from
// several goroutines. The error is that of the first tag, in argument order, that fails.
// After a failure no further tag is started and the context of the fetches for later tags is
// cancelled; some of them may have been loaded all the same.
func Load(ctx context.Context, tags ...string) error {
	names := make([]string, len(tags))
	for i, tag := range tags {
		name, err := resolve(tag)
		if err != nil {
			return err
		}
		names[i] = name
	}
	cold := names[:0]
	for _, name := range names {
		if !store.Loaded(name) && !slices.Contains(cold, name) {
			cold = append(cold, name)
		}
	}
	switch len(cold) {
	case 0:
		return nil
	case 1:
		_, err := store.Get(ctx, cold[0])
		return err
	}
	return loadAll(ctx, cold)
}

// parallelLoads is the most locales that one Load fetches at a time.
const parallelLoads = 16

// loadAll is Load for several locales that are not in memory: it ends as reading them one by
// one would, with the error, panic or runtime.Goexit of the first one that does not load.
func loadAll(ctx context.Context, names []string) error {
	var (
		mu       sync.Mutex // guards the variables below
		cancels  = make([]context.CancelFunc, len(names))
		first    = len(names) // the lowest index that failed
		firstErr error
		returned bool // the failed Get returned; if not, it panicked or ended its goroutine
		panicked any
		wg       sync.WaitGroup
	)
	slots := make(chan struct{}, parallelLoads)
	for i, name := range names {
		slots <- struct{}{}
		mu.Lock()
		if first < len(names) {
			mu.Unlock()
			break
		}
		ctx, cancel := context.WithCancel(ctx)
		cancels[i] = cancel
		mu.Unlock()
		wg.Go(func() {
			var err error
			ok := false
			defer func() {
				var value any
				if !ok {
					value = recover()
				}
				mu.Lock()
				if (err != nil || !ok) && i < first {
					first, firstErr, returned, panicked = i, err, ok, value
					for _, later := range cancels[i+1:] {
						if later != nil {
							later()
						}
					}
				}
				mu.Unlock()
				cancel()
				<-slots
			}()
			_, err = store.Get(ctx, name)
			ok = true
		})
	}
	wg.Wait()
	if first < len(names) && !returned {
		if panicked != nil {
			panic(panicked)
		}
		runtime.Goexit()
	}
	return firstErr
}

// localeData returns the data of a tag in any letter case, loading it on first use. Every function that
// formats or parses by locale data starts here, so that a loading error reaches its caller.
// The client of the default source bounds the time it takes.
func localeData(tag string) (*data.Locale, error) {
	return store.Get(context.Background(), tag)
}
