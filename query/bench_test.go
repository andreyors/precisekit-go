package query_test

import (
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/query"
)

func BenchmarkBuild(b *testing.B) {
	fields := []query.Field{{Key: "q", Value: "hello world & more"}, {Key: "page", Value: 2}, {Key: "tags", Value: []string{"a", "b", "c"}},
		{Key: "price", Value: 12.5}, {Key: "name", Value: "Zürich"}, {Key: "ok", Value: true}}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := query.Build(fields...); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParse(b *testing.B) {
	for _, c := range []struct{ name, s string }{
		{"plain", "?amount=100&currency=THB&ref=INV-42&channel=web&lang=th"},
		{"escaped", "q=hello+world%20%26&name=Z%C3%BCrich&bad=%zz&tags=a&tags=b"},
		{"large", strings.Repeat("key=value+with%20spaces&", 500)},
	} {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := query.Parse(c.s); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
