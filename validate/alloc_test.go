package validate_test

import (
	"testing"

	"github.com/andreyors/precisekit-go/internal/alloctest"
	"github.com/andreyors/precisekit-go/validate"
)

func TestAllocsValidate(t *testing.T) {
	alloctest.Check(t,
		alloctest.Case{Name: "IsEmail", Run: func() { validate.IsEmail("first.last+tag@mail.example.co.th") }},
		alloctest.Case{Name: "IsURL", Allocs: 2, Bytes: 164, Run: func() { validate.IsURL("https://www.example.com:8443/a/b?c=d&e=f#g") }},
		alloctest.Case{Name: "IsURL/punycode", Allocs: 9, Bytes: 336, Run: func() { validate.IsURL("https://www.xn--bcher-kva.example/a") }},
		alloctest.Case{Name: "IsUUID", Run: func() { validate.IsUUID("f47ac10b-58cc-4372-a567-0e02b2c3d479") }},
		alloctest.Case{Name: "IsUUIDVersion", Run: func() { validate.IsUUIDVersion("f47ac10b-58cc-4372-a567-0e02b2c3d479", 4) }},
		alloctest.Case{Name: "IsValidLuhn", Run: func() { validate.IsValidLuhn("4532 0151 1283 0366") }},
	)
}
