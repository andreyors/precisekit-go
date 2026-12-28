package numeric

import (
	"encoding/binary"
	"errors"
	"math/big"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/decimal"
)

// requireSumAsAdds compares Sum with adding the values one by one: the same coefficient,
// exponent, sign of zero and error.
func requireSumAsAdds(t *testing.T, values []decimal.Decimal) {
	t.Helper()
	var want decimal.Decimal
	var wantErr error
	for _, v := range values {
		if want, wantErr = want.Add(v); wantErr != nil {
			want = decimal.Decimal{}
			break
		}
	}
	got, err := Sum(values)
	if (err == nil) != (wantErr == nil) || err != nil && (err.Error() != wantErr.Error() || !errors.Is(err, errors.Unwrap(wantErr))) {
		t.Fatalf("error = %v, want %v", err, wantErr)
	}
	c, e := got.Coefficient()
	wc, we := want.Coefficient()
	if c.Cmp(wc) != 0 || e != we || got.Signbit() != want.Signbit() {
		t.Fatalf("Sum = %v (exp %d), want %v (exp %d)", got, e, want, we)
	}
}

// wideValue is a small or long coefficient, zero and negative zero included, at one of the
// scales around which adding changes how it works.
func wideValue(kind, scale byte, coefficient int64) decimal.Decimal {
	exps := [...]int{0, -2, -6, 3, -19, -99, -100, -101, -102, -108, -200, -201, -1000, -2000, 150, 2000}
	c := big.NewInt(coefficient)
	switch kind % 8 {
	case 0:
		c.SetInt64(0)
	case 1:
		c.Lsh(c, 130)
	}
	d, err := decimal.New(c, exps[int(scale)%len(exps)])
	if err != nil {
		panic(err)
	}
	if kind%8 == 2 {
		d = d.Neg()
	}
	return d
}

func TestSumAsAdds(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 3000 {
		values := make([]decimal.Decimal, r.IntN(30))
		for i := range values {
			switch {
			case i > 0 && r.IntN(6) == 0: // cancel, so that the total starts again
				values[i] = values[i-1].Neg()
			default:
				values[i] = wideValue(byte(r.Uint32()), byte(r.Uint32()), r.Int64N(2001)-1000)
			}
		}
		requireSumAsAdds(t, values)
	}
}

func TestSumAsAddsAtTheLimits(t *testing.T) {
	huge := mustParse("9" + strings.Repeat("0", decimal.MaxExponent))
	tiny := mustParse("1e-300000")
	one := decimal.FromInt(1)
	for _, values := range [][]decimal.Decimal{
		{tiny, huge},
		{huge, tiny},
		{tiny, huge, huge},
		{huge, tiny, huge},
		{tiny, one, one, tiny.Neg(), one},
		{huge, tiny, huge.Neg(), tiny.Neg(), one},
	} {
		requireSumAsAdds(t, values)
	}
}

func FuzzSumAsAdds(f *testing.F) {
	f.Add([]byte("\x03\x0d\x00\x01\x03\x01\x00\x05\x03\x01\x00\x07"))
	f.Fuzz(func(t *testing.T, data []byte) {
		var values []decimal.Decimal
		for ; len(data) >= 4 && len(values) < 32; data = data[4:] {
			values = append(values, wideValue(data[0], data[1], int64(int16(binary.BigEndian.Uint16(data[2:])))))
		}
		requireSumAsAdds(t, values)
	})
}
