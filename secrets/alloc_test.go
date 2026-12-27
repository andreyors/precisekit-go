package secrets_test

import (
	"testing"

	"github.com/andreyors/precisekit-go/internal/alloctest"
	"github.com/andreyors/precisekit-go/secrets"
)

func TestAllocsVerifyHMACSHA256(t *testing.T) {
	alloctest.Check(t,
		alloctest.Case{Name: "hex", Allocs: 8, Bytes: 640, Run: func() { _, _ = secrets.VerifyHMACSHA256(key, message, signatures[0].signature, signatures[0].o) }},
		alloctest.Case{Name: "upper", Allocs: 9, Bytes: 720, Run: func() { _, _ = secrets.VerifyHMACSHA256(key, message, signatures[1].signature, signatures[1].o) }},
		alloctest.Case{Name: "base64url", Allocs: 8, Bytes: 608, Run: func() { _, _ = secrets.VerifyHMACSHA256(key, message, signatures[2].signature, signatures[2].o) }},
	)
}

func TestAllocsToken(t *testing.T) {
	alloctest.Check(t,
		alloctest.Case{Name: "hex", Allocs: 2, Bytes: 128, Run: func() { _, _ = secrets.Token(32, secrets.Hex) }},
		alloctest.Case{Name: "base64url", Allocs: 2, Bytes: 96, Run: func() { _, _ = secrets.Token(32, secrets.Base64URL) }},
	)
}
