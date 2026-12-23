package memo_test

import (
	"testing"

	"github.com/andreyors/precisekit-go/memo"
)

func TestAsyncCacheAcceptsANanosecondLife(t *testing.T) {
	if _, err := memo.NewAsyncCache[int, int](1, 1); err != nil {
		t.Fatal(err)
	}
}
