package numeric

import (
	"encoding/json"
	"errors"
	"math"
	"math/big"
	"testing"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/paritytest"
)

func bigText(t *testing.T, s string) *big.Int {
	t.Helper()
	n, ok := new(big.Int).SetString(s, 10)
	if !ok {
		t.Fatalf("bad integer %q", s)
	}
	return n
}

func TestIsPrime(t *testing.T) {
	check := func(t *testing.T, want bool, values ...string) {
		t.Helper()
		for _, s := range values {
			n := bigText(t, s)
			got, err := IsPrime(n)
			if err != nil || got != want {
				t.Errorf("IsPrime(%s) = %v, %v; want %v", s, got, err, want)
			}
			if n.String() != s {
				t.Errorf("IsPrime(%s) changed its argument to %v", s, n)
			}
		}
	}
	t.Run("given a prime, when tested, then it is prime", func(t *testing.T) {
		check(t, true, "2", "3", "5", "41", "71", "73", "999983", "1000003", "2147483647",
			"618970019642690137449562111" /* 2^89-1 */)
	})
	t.Run("given nothing below two, when tested, then nothing is prime", func(t *testing.T) {
		check(t, false, "1", "0", "-1", "-2", "-7")
	})
	t.Run("given a composite that fools weaker tests, when tested, then it is composite", func(t *testing.T) {
		check(t, false, "4", "9", "25", "561", "994009", "1018081", "3215031751", "3825123056546413051",
			"318665857834031151167461", "3317044064679887385961981")
	})
	t.Run("given more than 2048 bits, when tested, then it is out of range", func(t *testing.T) {
		tooBig := new(big.Int).Lsh(big.NewInt(1), 2048)
		if _, err := IsPrime(tooBig); !errors.Is(err, errs.ErrOutOfRange) {
			t.Errorf("error = %v, want errs.ErrOutOfRange", err)
		}
		if got, err := IsPrime(new(big.Int).Sub(tooBig, big.NewInt(1))); err != nil || got {
			t.Errorf("IsPrime(2^2048-1) = %v, %v", got, err)
		}
	})
	t.Run("given a huge negative, when tested, then it is just not prime", func(t *testing.T) {
		if got, err := IsPrime(new(big.Int).Neg(pow10(300_000))); err != nil || got {
			t.Errorf("IsPrime(-10^300000) = %v, %v", got, err)
		}
	})
}

func TestIsPrimeFloat(t *testing.T) {
	t.Run("given an integral value, when tested, then it answers as an integer", func(t *testing.T) {
		for n, want := range map[float64]bool{2: true, 4: false, 999983: true, 1000003: true, 9007199254740881: true} {
			if got := IsPrimeFloat(n); got != want {
				t.Errorf("IsPrimeFloat(%v) = %v", n, got)
			}
		}
	})
	t.Run("given a value that is no safe integer above one, when tested, then it is not prime", func(t *testing.T) {
		for _, n := range []float64{math.NaN(), math.Inf(1), math.Inf(-1), -7, 0, 1, 2.5, 1<<53 + 2, 1e300} {
			if IsPrimeFloat(n) {
				t.Errorf("IsPrimeFloat(%v) = true", n)
			}
		}
	})
}

func TestIsPrimeParity(t *testing.T) {
	paritytest.Run(t, recording, "isPrime", 1404, func(args []json.RawMessage) (any, error, bool) {
		if n, ok := paritytest.BigArg(args[0]); ok {
			got, err := IsPrime(n)
			return got, err, true
		}
		if n, ok := paritytest.NumberArg(args[0]); ok {
			return IsPrimeFloat(n), nil, true
		}
		return nil, nil, false
	})
}

// The proof below provenBound holds only for the first primes as bases, and a wrong base
// changes the answer for too few numbers to show up in the scenarios above.
func TestWitnesses(t *testing.T) {
	next := int64(2)
	for i, base := range witnesses {
		for !trialDivision(next) {
			next++
		}
		if base != uint64(next) {
			t.Fatalf("witnesses[%d] = %d, want the prime %d", i, base, next)
		}
		next++
	}
}
