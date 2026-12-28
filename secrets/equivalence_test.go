package secrets

import (
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/errs"
)

// referenceVerify is VerifyHMACSHA256 without shortcuts: it always lower-cases the whole
// hex candidate and compares it.
func referenceVerify(secret, message []byte, signature string, o HMACOptions) (bool, error) {
	mac := hmac.New(sha256.New, secret)
	mac.Write(message)
	expected, err := o.Encoding.encode(mac.Sum(nil))
	if err != nil {
		return false, err
	}
	if len(secret) == 0 {
		return false, fmt.Errorf("%w: secret must not be empty", errs.ErrInvalidArgValue)
	}
	candidate, ok := strings.CutPrefix(signature, o.Prefix)
	if !ok {
		return false, nil
	}
	if o.Encoding == Hex {
		candidate = lowerASCII(candidate)
	}
	return hmac.Equal([]byte(expected), []byte(candidate)), nil
}

func checkAgainstReference(t *testing.T, secret, message []byte, signature string, o HMACOptions) {
	t.Helper()
	want, wantErr := referenceVerify(secret, message, signature, o)
	got, err := VerifyHMACSHA256(secret, message, signature, o)
	if got != want || fmt.Sprint(err) != fmt.Sprint(wantErr) || errors.Unwrap(err) != errors.Unwrap(wantErr) {
		t.Fatalf("VerifyHMACSHA256(%q, %q, %q, %+v) = %v, %v, want %v, %v", secret, message, signature, o, got, err, want, wantErr)
	}
}

func TestVerifyMatchesReference(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	pieces := []string{"", "a", "A", "f", "F", "g", "G", "0", "=", "-", "_", " ", "\x00", "\x80", "\xff", "\xc3", "é", "ก", "Ａ", "😀", "🇹🇭", "\ufffd", "sha256="}
	for range 100_000 {
		secret, message := []byte("k"), []byte{byte(r.IntN(4))}
		if r.IntN(20) == 0 {
			secret = nil
		}
		o := HMACOptions{Encoding: Encoding(r.IntN(3)), Prefix: []string{"", "sha256=", "v1,", "\xff"}[r.IntN(4)]}
		mac := hmac.New(sha256.New, secret)
		mac.Write(message)
		signature, err := o.Encoding.encode(mac.Sum(nil))
		if err != nil {
			signature = pieces[r.IntN(len(pieces))]
		}
		if r.IntN(2) == 0 {
			signature = strings.ToUpper(signature)
		}
		// Cut a span and put random pieces there, so lengths land below, on and above the right one.
		for range r.IntN(3) {
			i := r.IntN(len(signature) + 1)
			j := min(len(signature), i+r.IntN(4))
			signature = signature[:i] + pieces[r.IntN(len(pieces))] + signature[j:]
		}
		if r.IntN(10) != 0 {
			signature = o.Prefix + signature
		}
		checkAgainstReference(t, secret, message, signature, o)
	}
}

func FuzzVerifyMatchesReference(f *testing.F) {
	f.Add([]byte("k"), []byte("m"), "", "x", uint8(0))
	f.Add([]byte("k"), []byte("m"), "sha256=", "sha256="+strings.Repeat("A", 64), uint8(0))
	f.Add([]byte("k"), []byte("m"), "", strings.Repeat("\xff", 22), uint8(0))
	f.Add([]byte("k"), []byte("m"), "", strings.Repeat("A", 43), uint8(1))
	f.Add([]byte(""), []byte("m"), "", "", uint8(2))
	f.Fuzz(func(t *testing.T, secret, message []byte, prefix, signature string, encoding uint8) {
		o := HMACOptions{Encoding: Encoding(encoding % 3), Prefix: prefix}
		checkAgainstReference(t, secret, message, signature, o)
		checkAgainstReference(t, secret, message, prefix+signature, o)
	})
}
