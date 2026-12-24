package money_test

import (
	"math/big"
	"testing"

	"github.com/andreyors/precisekit-go/decimal"
)

// exactPayment is the monthly payment of the annuity at a rate above zero, in exact
// fractions, rounded to digits decimals. A rate below 1e-400 counts as one of 1e-400,
// which rounds the same for any principal of the tests.
func exactPayment(t testing.TB, principal string, rate decimal.Decimal, months, digits int, mode decimal.RoundingMode) string {
	t.Helper()
	p, ok := new(big.Rat).SetString(principal)
	if !ok {
		t.Fatalf("bad principal %q", principal)
	}
	coefficient, exp := rate.Coefficient()
	if rate.Exponent() < -400 {
		coefficient, exp = big.NewInt(1), -400
	}
	ten := big.NewInt(10)
	r := new(big.Rat).SetFrac(coefficient, new(big.Int).Exp(ten, big.NewInt(int64(-exp)), nil))
	r.Quo(r, big.NewRat(12, 1))
	n := big.NewInt(int64(months))
	grown := new(big.Int).Add(r.Denom(), r.Num())
	grown.Exp(grown, n, nil)
	flat := new(big.Int).Exp(r.Denom(), n, nil)
	num := new(big.Int).Mul(r.Num(), grown)
	den := flat.Sub(grown, flat).Mul(flat, r.Denom())
	unit := new(big.Int).Exp(ten, big.NewInt(int64(digits)), nil)
	num.Mul(num, p.Num()).Mul(num, unit)
	den.Mul(den, p.Denom())
	units, rest := num.QuoRem(num, den, new(big.Int))
	// The rounding mode only needs to know where the rest lies against one half.
	fraction := "0"
	if rest.Sign() != 0 {
		fraction = [3]string{"25", "5", "75"}[rest.Lsh(rest, 1).Cmp(den)+1]
	}
	rounded, err := dec(t, units.String()+"."+fraction).Round(0, mode)
	if err != nil {
		t.Fatal(err)
	}
	return new(big.Rat).SetFrac(rounded.BigInt(), unit).FloatString(digits)
}
