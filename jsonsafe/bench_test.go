package jsonsafe_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/jsonsafe"
)

func document(n int) string {
	items := make([]string, n)
	for i := range items {
		items[i] = `{"id":` + strconv.Itoa(i) + `,"name":"item é\n","price":12.5,"ok":true,"none":null,"tags":["a","b"]}`
	}
	return `{"items":[` + strings.Join(items, ",") + `],"__proto__":{"x":1}}`
}

func BenchmarkParse(b *testing.B) {
	depth := 16
	for _, n := range []int{1, 500} {
		text := document(n)
		for _, c := range []struct {
			name string
			o    jsonsafe.Options
		}{
			{"preserve", jsonsafe.Options{}},
			{"strip", jsonsafe.Options{MaxDepth: &depth, ProtoPolicy: jsonsafe.Strip}},
		} {
			b.Run(c.name+"/"+strconv.Itoa(n), func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(int64(len(text)))
				for b.Loop() {
					if _, err := jsonsafe.Parse(text, c.o); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}
