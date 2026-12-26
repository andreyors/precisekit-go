package locale

import (
	"context"
	"os"
	"path/filepath"

	"github.com/andreyors/precisekit-go/locale/internal/store"
)

// localeDataDir holds the files gen/pack.mjs wrote: $LOCALEDATA, else the published
// localedata directory once it has data, else the few committed for tests.
var localeDataDir = func() string {
	if dir := os.Getenv("LOCALEDATA"); dir != "" {
		return dir
	}
	published := filepath.Join("..", "localedata")
	if found, _ := filepath.Glob(filepath.Join(published, "*.json.gz")); len(found) > 0 {
		return published
	}
	return filepath.Join("testdata", "localedata")
}()

// Locales that are not built in are read from files, never downloaded.
func init() { useTestData() }

func useTestData() {
	store.SetSource(func(_ context.Context, name string) ([]byte, error) {
		return os.ReadFile(filepath.Join(localeDataDir, filepath.Base(name)))
	})
}
