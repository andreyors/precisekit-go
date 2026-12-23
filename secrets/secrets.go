// Package secrets holds the two crypto helpers Go lacks: verifying a webhook signature
// written as text, and making a random token. For digests and HMAC use crypto/sha256 and
// crypto/hmac, for constant-time comparison crypto/subtle, for base64url
// base64.RawURLEncoding and for UUIDv7 the uuid package.
package secrets

import ()

// Encoding is the text form of bytes.
type Encoding int

// The encodings. Hex, the zero value, is lower case; Base64URL is unpadded.
const (
	Hex Encoding = iota
	Base64URL
)

func (e Encoding) encode(b []byte) (string, error) {
	var r0 string
	var r1 error
	return r0, r1
}

// HMACOptions says how a signature is written.
type HMACOptions struct {
	Encoding Encoding
	// Prefix, such as "sha256=", must start the signature.
	Prefix string
}

// lowerASCII lowers A to Z only, so that no other letter can turn into a hex digit.
func lowerASCII(s string) string {
	var r0 string
	return r0
}

// VerifyHMACSHA256 reports whether signature is the HMAC-SHA256 of message under secret.
// The comparison takes the same time wherever the two differ. Hex may be in either case.
func VerifyHMACSHA256(secret, message []byte, signature string, o HMACOptions) (bool, error) {
	var r0 bool
	var r1 error
	return r0, r1
}

// Token returns size random bytes as text; size is from 1 to 1024.
func Token(size int, e Encoding) (string, error) {
	var r0 string
	var r1 error
	return r0, r1
}
