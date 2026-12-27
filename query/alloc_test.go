package query_test

import (
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/internal/alloctest"
	"github.com/andreyors/precisekit-go/query"
)

func TestAllocsQuery(t *testing.T) {
	fields := []query.Field{{Key: "q", Value: "hello world & more"}, {Key: "page", Value: 2}, {Key: "tags", Value: []string{"a", "b", "c"}},
		{Key: "price", Value: 12.5}, {Key: "name", Value: "Zürich"}, {Key: "ok", Value: true}}
	large := strings.Repeat("key=value+with%20spaces&", 500)
	alloctest.Check(t,
		alloctest.Case{Name: "Build", Allocs: 2, Bytes: 132, Run: func() { _, _ = query.Build(fields...) }},
		alloctest.Case{Name: "Parse/plain", Allocs: 7, Bytes: 480, Run: func() { _, _ = query.Parse("?amount=100&currency=THB&ref=INV-42&channel=web&lang=th") }},
		alloctest.Case{Name: "Parse/escaped", Allocs: 10, Bytes: 544, Run: func() { _, _ = query.Parse("q=hello+world%20%26&name=Z%C3%BCrich&bad=%zz&tags=a&tags=b") }},
		alloctest.Case{Name: "Parse/large", Allocs: 514, Bytes: 33576, Run: func() { _, _ = query.Parse(large) }},
	)
}
