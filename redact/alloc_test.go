package redact_test

import (
	"regexp"
	"testing"

	"github.com/andreyors/precisekit-go/internal/alloctest"
	"github.com/andreyors/precisekit-go/redact"
)

func TestAllocsFields(t *testing.T) {
	small, large := payload(1), payload(200)
	keys := redact.Options{Keys: []string{"password", "token", "secret", "authorization"}}
	pattern := redact.Options{Keys: []string{"password"}, Patterns: []*regexp.Regexp{regexp.MustCompile(`(?i)token|secret`)}}
	alloctest.Check(t,
		alloctest.Case{Name: "keys/1", Allocs: 10, Bytes: 1104, Run: func() { _, _ = redact.Fields(small, keys) }},
		alloctest.Case{Name: "keys/200", Allocs: 828, Bytes: 113128, Run: func() { _, _ = redact.Fields(large, keys) }},
		alloctest.Case{Name: "pattern/1", Allocs: 10, Bytes: 1104, Run: func() { _, _ = redact.Fields(small, pattern) }},
		alloctest.Case{Name: "pattern/200", Allocs: 928, Bytes: 113453, Run: func() { _, _ = redact.Fields(large, pattern) }},
	)
}
