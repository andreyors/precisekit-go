package redact_test

import (
	"regexp"
	"strconv"
	"testing"

	"github.com/andreyors/precisekit-go/redact"
)

func payload(n int) map[string]any {
	items := make([]any, n)
	for i := range items {
		items[i] = map[string]any{"id": i, "name": "item " + strconv.Itoa(i), "Password": "x", "amount": 12.5, "tags": []any{"a", "b"}}
	}
	return map[string]any{"user": map[string]any{"email": "a@example.com", "token": "t"}, "items": items}
}

func BenchmarkFields(b *testing.B) {
	for _, n := range []int{1, 200} {
		in := payload(n)
		for _, c := range []struct {
			name string
			o    redact.Options
		}{
			{"keys", redact.Options{Keys: []string{"password", "token", "secret", "authorization"}}},
			{"pattern", redact.Options{Keys: []string{"password"}, Patterns: []*regexp.Regexp{regexp.MustCompile(`(?i)token|secret`)}}},
		} {
			b.Run(c.name+"/"+strconv.Itoa(n), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					if _, err := redact.Fields(in, c.o); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}
