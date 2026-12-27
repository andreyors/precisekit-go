package jsonsafe_test

import (
	"testing"

	"github.com/andreyors/precisekit-go/internal/alloctest"
	"github.com/andreyors/precisekit-go/jsonsafe"
)

func TestAllocsParse(t *testing.T) {
	small, large, depth := document(1), document(500), 16
	strip := jsonsafe.Options{MaxDepth: &depth, ProtoPolicy: jsonsafe.Strip}
	alloctest.Check(t,
		alloctest.Case{Name: "preserve/1", Allocs: 36, Bytes: 2032, Run: func() { _, _ = jsonsafe.Parse(small, jsonsafe.Options{}) }},
		alloctest.Case{Name: "preserve/500", Allocs: 10024, Bytes: 337290, Run: func() { _, _ = jsonsafe.Parse(large, jsonsafe.Options{}) }},
		alloctest.Case{Name: "strip/1", Allocs: 57, Bytes: 3528, Run: func() { _, _ = jsonsafe.Parse(small, strip) }},
		alloctest.Case{Name: "strip/500", Allocs: 14056, Bytes: 678329, Run: func() { _, _ = jsonsafe.Parse(large, strip) }},
	)
}
