package secrets

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/internal/fuzztest"
)

func FuzzVerify(f *testing.F) {
	f.Add([]byte("k"), []byte("m"), "sha256=", false, "x")
	f.Add([]byte("k"), []byte(""), "", true, "")
	reached := fuzztest.RequireKinds(f, "hex", "base64url", "tampered")
	f.Fuzz(func(t *testing.T, secret, message []byte, prefix string, b64 bool, extra string) {
		if len(secret) == 0 {
			return
		}
		mac := hmac.New(sha256.New, secret)
		mac.Write(message)
		o := HMACOptions{Prefix: prefix}
		signature := hex.EncodeToString(mac.Sum(nil))
		if b64 {
			reached("base64url")
			o.Encoding, signature = Base64URL, base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
		} else {
			reached("hex")
			signature = strings.ToUpper(signature)
		}
		if ok, err := VerifyHMACSHA256(secret, message, prefix+signature, o); !ok || err != nil {
			t.Fatalf("the signature was refused: %v", err)
		}
		if extra != "" {
			reached("tampered")
			if ok, _ := VerifyHMACSHA256(secret, message, prefix+signature+extra, o); ok {
				t.Fatalf("accepted with %q added", extra)
			}
		}
	})
}
