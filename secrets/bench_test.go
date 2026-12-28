package secrets_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/secrets"
)

var (
	key     = []byte("whsec_0123456789abcdef0123456789abcdef")
	message = []byte(`{"id":"evt_000123","type":"payment.succeeded","amount":"1500.00","currency":"THB"}`)
)

// signatures are the valid signatures of message under key, as webhooks write them.
var signatures = func() []struct {
	name, signature string
	o               secrets.HMACOptions
} {
	mac := hmac.New(sha256.New, key)
	mac.Write(message)
	sum := mac.Sum(nil)
	return []struct {
		name, signature string
		o               secrets.HMACOptions
	}{
		{"hex", "sha256=" + hex.EncodeToString(sum), secrets.HMACOptions{Prefix: "sha256="}},
		{"upper", strings.ToUpper(hex.EncodeToString(sum)), secrets.HMACOptions{}},
		{"base64url", base64.RawURLEncoding.EncodeToString(sum), secrets.HMACOptions{Encoding: secrets.Base64URL}},
	}
}()

var encodings = []struct {
	name string
	e    secrets.Encoding
}{{"hex", secrets.Hex}, {"base64url", secrets.Base64URL}}

func BenchmarkVerifyHMACSHA256(b *testing.B) {
	for _, c := range signatures {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if ok, err := secrets.VerifyHMACSHA256(key, message, c.signature, c.o); !ok || err != nil {
					b.Fatal(ok, err)
				}
			}
		})
	}
}

// BenchmarkVerifyHMACSHA256Rejected measures wrong signatures by content and size in bytes.
func BenchmarkVerifyHMACSHA256Rejected(b *testing.B) {
	for _, c := range []struct{ name, unit string }{
		{"ascii", "A"}, {"thai", "ก"}, {"emoji", "😀"}, {"flags", "🇹🇭"}, {"invalid", "\xff"},
	} {
		for _, n := range []int{0, 1, 10, 43, 64, 100, 100_000} {
			// The signature is cut at n bytes, so it may end inside a character.
			signature := strings.Repeat(c.unit, n/len(c.unit)+1)[:n]
			for _, e := range encodings {
				b.Run(fmt.Sprintf("%s/%d/%s", c.name, n, e.name), func(b *testing.B) {
					o := secrets.HMACOptions{Encoding: e.e}
					b.ReportAllocs()
					for b.Loop() {
						if ok, err := secrets.VerifyHMACSHA256(key, message, signature, o); ok || err != nil {
							b.Fatal(ok, err)
						}
					}
				})
			}
		}
	}
}

func BenchmarkToken(b *testing.B) {
	for _, c := range encodings {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := secrets.Token(32, c.e); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
