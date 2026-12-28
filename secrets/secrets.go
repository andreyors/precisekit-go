// Package secrets holds the two crypto helpers Go lacks: verifying a webhook signature
// written as text, and making a random token. For digests and HMAC use crypto/sha256 and
// crypto/hmac, for constant-time comparison crypto/subtle, for base64url
// base64.RawURLEncoding and for UUIDv7 the uuid package.
package secrets

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/andreyors/precisekit-go/errs"
)

// Encoding is the text form of bytes.
type Encoding int

// The encodings. Hex, the zero value, is lower case; Base64URL is unpadded.
const (
	Hex Encoding = iota
	Base64URL
)

func (e Encoding) encode(b []byte) (string, error) {
	switch e {
	case Hex:
		return hex.EncodeToString(b), nil
	case Base64URL:
		return base64.RawURLEncoding.EncodeToString(b), nil
	}
	return "", fmt.Errorf("%w: unknown encoding %d", errs.ErrInvalidArgValue, e)
}

// HMACOptions says how a signature is written.
type HMACOptions struct {
	Encoding Encoding
	// Prefix, such as "sha256=", must start the signature.
	Prefix string
}

// lowerASCII lowers the hex digits A to F only, so that no other letter can turn into one.
func lowerASCII(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'F' {
			return r + 'a' - 'A'
		}
		return r
	}, s)
}

// VerifyHMACSHA256 reports whether signature is the HMAC-SHA256 of message under secret.
// The comparison takes the same time wherever the two differ. Hex may be in either case.
func VerifyHMACSHA256(secret, message []byte, signature string, o HMACOptions) (bool, error) {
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
	// A wrong length can never match, so do not lower-case it first: lowerASCII never
	// shortens, and where it lengthens (invalid UTF-8) it writes bytes no hex digest has.
	// The length of a digest is public, and hmac.Equal returns early on it too.
	if len(candidate) != len(expected) {
		return false, nil
	}
	if o.Encoding == Hex {
		candidate = lowerASCII(candidate)
	}
	return hmac.Equal([]byte(expected), []byte(candidate)), nil
}

// Token returns size random bytes as text; size is from 1 to 1024.
func Token(size int, e Encoding) (string, error) {
	if size < 1 || size > 1024 {
		return "", fmt.Errorf("%w: size must be between 1 and 1024, received %d", errs.ErrOutOfRange, size)
	}
	b := make([]byte, size)
	rand.Read(b)
	return e.encode(b)
}
