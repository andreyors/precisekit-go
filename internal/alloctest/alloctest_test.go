package alloctest_test

import (
	"testing"

	"github.com/andreyors/precisekit-go/internal/alloctest"
)

var sink []byte

func TestAllocsAreCounted(t *testing.T) {
	alloctest.Check(t,
		alloctest.Case{Name: "nothing", Run: func() {}},
		alloctest.Case{Name: "one buffer", Allocs: 1, Bytes: 1024, Run: func() { sink = make([]byte, 1024) }},
	)
}
