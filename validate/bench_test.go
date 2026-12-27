package validate_test

import (
	"testing"

	"github.com/andreyors/precisekit-go/validate"
)

func bench(b *testing.B, f func()) {
	b.ReportAllocs()
	for b.Loop() {
		f()
	}
}

func BenchmarkIsEmail(b *testing.B) {
	bench(b, func() { validate.IsEmail("first.last+tag@mail.example.co.th") })
}
func BenchmarkIsURL(b *testing.B) {
	bench(b, func() { validate.IsURL("https://www.example.com:8443/a/b?c=d&e=f#g") })
}
func BenchmarkIsURLPunycode(b *testing.B) {
	bench(b, func() { validate.IsURL("https://www.xn--bcher-kva.example/a") })
}
func BenchmarkIsUUID(b *testing.B) {
	bench(b, func() { validate.IsUUID("f47ac10b-58cc-4372-a567-0e02b2c3d479") })
}
func BenchmarkIsUUIDVersion(b *testing.B) {
	bench(b, func() { validate.IsUUIDVersion("f47ac10b-58cc-4372-a567-0e02b2c3d479", 4) })
}
func BenchmarkIsValidLuhn(b *testing.B) {
	bench(b, func() { validate.IsValidLuhn("4532 0151 1283 0366") })
}
