package secrets

import (
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"testing"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/paritytest"
)

func TestVerifyHMACParity(t *testing.T) {
	paritytest.Run(t, "testdata/parity/data.jsonl", "verifyHmacSha256", 500, func(args []json.RawMessage) (any, error, bool) {
		secret, _ := paritytest.StringArg(args[0])
		message, _ := paritytest.StringArg(args[1])
		signature, _ := paritytest.StringArg(args[2])
		var o struct{ Encoding, Prefix string }
		if len(args) > 3 {
			if err := json.Unmarshal(args[3], &o); err != nil {
				t.Fatal(err)
			}
		}
		opts := HMACOptions{Prefix: o.Prefix}
		switch o.Encoding {
		case "", "hex":
		case "base64url":
			opts.Encoding = Base64URL
		default:
			opts.Encoding = Encoding(99)
		}
		got, err := VerifyHMACSHA256([]byte(secret), []byte(message), signature, opts)
		return got, err, true
	})
}

func TestToken(t *testing.T) {
	t.Run("given a size at the limits, then that many random bytes", func(t *testing.T) {
		for _, n := range []int{1, 32, 1024} {
			a, err := Token(n, Base64URL)
			b, _ := Token(n, Base64URL)
			raw, decodeErr := base64.RawURLEncoding.DecodeString(a)
			if err != nil || decodeErr != nil || len(raw) != n || n > 8 && a == b {
				t.Fatalf("Token(%d) = %q, %v, %v", n, a, err, decodeErr)
			}
			h, err := Token(n, Hex)
			if raw, decodeErr := hex.DecodeString(h); err != nil || decodeErr != nil || len(raw) != n {
				t.Fatalf("Token(%d, Hex) = %q, %v", n, h, err)
			}
		}
	})
	t.Run("given a size or encoding outside the range, then rejected", func(t *testing.T) {
		for _, n := range []int{-1, 0, 1025} {
			if _, err := Token(n, Hex); !errors.Is(err, errs.ErrOutOfRange) {
				t.Errorf("Token(%d) error = %v", n, err)
			}
		}
		if _, err := Token(1, Encoding(2)); !errors.Is(err, errs.ErrInvalidArgValue) {
			t.Errorf("error = %v", err)
		}
	})
}
