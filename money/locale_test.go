package money_test

import (
	"context"
	"os"
	"path/filepath"

	"github.com/andreyors/precisekit-go/locale"
)

// vi-VN is not built in: the tests read it from testdata, so that they need no network.
func init() {
	locale.SetSource(func(_ context.Context, name string) ([]byte, error) {
		return os.ReadFile(filepath.Join("..", "locale", "testdata", "localedata", name))
	})
}
