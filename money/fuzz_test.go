package money_test

// Properties that hold for every input. Each target builds valid values from the fuzz bytes,
// and its seed corpus must reach every kind of input it names.

import (
	"math/big"
	"slices"
	"testing"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/internal/fuzztest"
	"github.com/andreyors/precisekit-go/money"
)

// currencies have 0, 2 and 3 decimals.
var currencies = []struct {
	code   string
	digits int
}{{"JPY", 0}, {"USD", 2}, {"BHD", 3}}

var modes = []decimal.RoundingMode{decimal.HalfUp, decimal.HalfDown, decimal.HalfEven, decimal.Up, decimal.Down, decimal.Ceil, decimal.Floor}

// amountOf returns units minor units of a currency as an amount.
func amountOf(t *testing.T, units *big.Int, digits int) decimal.Decimal {
	d, err := decimal.New(new(big.Int).Set(units), -digits)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// units reads a rendered amount back as minor units; it has to carry digits decimals.
func units(t *testing.T, text string, digits int) *big.Int {
	d := dec(t, text)
	n, err := money.ToMinorUnits(d, money.Options{Currency: "XTS", FractionDigits: &digits})
	if err != nil {
		t.Fatalf("%q: %v", text, err)
	}
	if digits > 0 && (len(text) <= digits || text[len(text)-digits-1] != '.') {
		t.Fatalf("%q does not carry %d decimals", text, digits)
	}
	return n
}

func total(t *testing.T, digits int, texts ...string) *big.Int {
	sum := new(big.Int)
	for _, text := range texts {
		sum.Add(sum, units(t, text, digits))
	}
	return sum
}

func signed(magnitude []byte, negative bool) *big.Int {
	n := new(big.Int).SetBytes(magnitude[:min(len(magnitude), 40)])
	if negative {
		n.Neg(n)
	}
	return n
}

func FuzzMinorUnits(f *testing.F) {
	for _, m := range [][]byte{nil, {1}, {99}, {1, 0}, {255, 255, 255, 255, 255, 255, 255, 255, 255}} {
		for c := range currencies {
			f.Add(m, len(m)%2 == 0, m, uint8(c))
		}
	}
	f.Add([]byte{5}, true, []byte{7}, uint8(1))
	reached := fuzztest.RequireKinds(f, "negative", "zero", "below one", "huge")
	f.Fuzz(func(t *testing.T, a []byte, negative bool, b []byte, c uint8) {
		currency := currencies[int(c)%len(currencies)]
		o := money.Options{Currency: currency.code}
		x, y := signed(a, negative), signed(b, false)
		switch {
		case x.Sign() == 0:
			reached("zero")
		case x.Sign() < 0:
			reached("negative")
		}
		if x.CmpAbs(big.NewInt(100)) < 0 {
			reached("below one")
		}
		if x.BitLen() > 64 {
			reached("huge")
		}
		text, err := money.FromMinorUnits(x, o)
		if err != nil {
			t.Fatal(err)
		}
		if got := units(t, text, currency.digits); got.Cmp(x) != 0 {
			t.Fatalf("%v printed %q reads %v", x, text, got)
		}
		sum, err := money.Add(dec(t, text), amountOf(t, y, currency.digits), o)
		if err != nil {
			t.Fatal(err)
		}
		if got := units(t, sum, currency.digits); got.Cmp(new(big.Int).Add(x, y)) != 0 {
			t.Fatalf("%v + %v = %q", x, y, sum)
		}
		back, err := money.Subtract(dec(t, sum), amountOf(t, y, currency.digits), o)
		if err != nil || back != text {
			t.Fatalf("adding then subtracting %v from %q gives %q, %v", y, text, back, err)
		}
	})
}

// FuzzRounding checks every mode against math/big: the result is a neighbour of the exact
// value, on the side the mode names.
// nearest rounds an exact value to a whole number.
func nearest(x *big.Rat, mode decimal.RoundingMode) *big.Int {
	q, r := new(big.Int).QuoRem(x.Num(), x.Denom(), new(big.Int))
	if r.Sign() == 0 {
		return q
	}
	half := r.Abs(r).Lsh(r, 1).Cmp(x.Denom())
	var away bool
	switch mode {
	case decimal.Up:
		away = true
	case decimal.Ceil:
		away = x.Sign() > 0
	case decimal.Floor:
		away = x.Sign() < 0
	case decimal.HalfUp:
		away = half >= 0
	case decimal.HalfDown:
		away = half > 0
	case decimal.HalfEven:
		away = half > 0 || half == 0 && q.Bit(0) == 1
	}
	if away {
		q.Add(q, big.NewInt(int64(x.Sign())))
	}
	return q
}

func FuzzRounding(f *testing.F) {
	for mode := range modes {
		for _, a := range [][2]int64{{25, 5}, {-25, 5}, {35, 5}, {-35, 5}, {1, 4}, {-1, 6}, {100, 10}, {5, 50}, {-5, 50}, {15, 50}, {7, 40}} {
			f.Add(a[0], a[1], uint8(2), uint8(mode))
		}
	}
	reached := fuzztest.RequireKinds(f, "exact", "tie", "below half", "above half", "negative")
	f.Fuzz(func(t *testing.T, amount, factor int64, places, m uint8) {
		mode := modes[int(m)%len(modes)]
		scale := int(places % 6)
		o := money.Options{Currency: "USD", Rounding: &mode}
		multiplier := amountOf(t, big.NewInt(factor), scale)
		text, err := money.Multiply(amountOf(t, big.NewInt(amount), 2), multiplier, o)
		if err != nil {
			t.Fatal(err)
		}
		got := new(big.Rat).SetInt(units(t, text, 2))
		exact := new(big.Rat).SetFrac(
			new(big.Int).Mul(big.NewInt(amount), big.NewInt(factor)),
			new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(scale)), nil))
		off := new(big.Rat).Sub(got, exact)
		truncated := new(big.Int).Quo(exact.Num(), exact.Denom())
		grew := got.Num().CmpAbs(truncated) > 0
		// The fraction of the exact value decides the direction of the half modes.
		fraction := new(big.Rat).Sub(exact, new(big.Rat).SetInt(truncated))
		fraction.Abs(fraction)
		half := big.NewRat(1, 2)
		if exact.Sign() < 0 {
			reached("negative")
		}
		if exact.IsInt() {
			reached("exact")
			if off.Sign() != 0 {
				t.Fatalf("%v became %s", exact, text)
			}
			return
		}
		if new(big.Rat).Abs(off).Cmp(big.NewRat(1, 1)) >= 0 {
			t.Fatalf("%v became %s, a unit or more away", exact, text)
		}
		var ok bool
		switch mode {
		case decimal.Up:
			ok = grew
		case decimal.Down:
			ok = !grew
		case decimal.Ceil:
			ok = off.Sign() > 0
		case decimal.Floor:
			ok = off.Sign() < 0
		default:
			switch fraction.Cmp(half) {
			case -1:
				reached("below half")
				ok = !grew
			case 0:
				reached("tie")
				ok = mode == decimal.HalfUp && grew || mode == decimal.HalfDown && !grew ||
					mode == decimal.HalfEven && got.Num().Bit(0) == 0
			case 1:
				reached("above half")
				ok = grew
			}
		}
		if !ok {
			t.Fatalf("mode %d: %v became %s", mode, exact, text)
		}
	})
}

func FuzzAllocate(f *testing.F) {
	f.Add([]byte{100}, false, []byte{1, 1, 1}, uint8(1))
	f.Add([]byte{1}, true, []byte{0, 7, 3}, uint8(0))
	f.Add([]byte{0}, false, []byte{5}, uint8(2))
	f.Add([]byte{1, 0, 0}, true, []byte{255, 1, 0, 9, 9, 9, 9}, uint8(2))
	f.Add([]byte{5}, false, []byte{3, 8}, uint8(1))
	f.Add([]byte{1}, false, []byte{1, 1}, uint8(1))
	reached := fuzztest.RequireKinds(f, "negative", "zero ratio", "left over", "even")
	f.Fuzz(func(t *testing.T, a []byte, negative bool, weights []byte, c uint8) {
		weights = weights[:min(len(weights), 50)]
		sum := 0
		ratios := make([]decimal.Decimal, len(weights))
		for i, w := range weights {
			sum += int(w)
			ratios[i] = amountOf(t, big.NewInt(int64(w)), int(c)/len(currencies)%3)
		}
		if sum == 0 {
			t.Skip("no positive ratio")
		}
		currency := currencies[int(c)%len(currencies)]
		x := signed(a, negative)
		shares, err := money.Allocate(amountOf(t, x, currency.digits), ratios, money.Options{Currency: currency.code})
		if err != nil || len(shares) != len(weights) {
			t.Fatalf("Allocate = %v, %v", shares, err)
		}
		if x.Sign() < 0 {
			reached("negative")
		}
		if got := total(t, currency.digits, shares...); got.Cmp(x) != 0 {
			t.Fatalf("shares %v add up to %v, not %v", shares, got, x)
		}
		// Each share is its proportion cut to whole units, or one unit more. The units
		// left over go to the largest remainders, and to the earlier of equal ones.
		whole := big.NewInt(int64(sum))
		remainders := make([]*big.Int, len(shares))
		up := make([]bool, len(shares))
		for i, share := range shares {
			got := units(t, share, currency.digits)
			if got.Sign()*x.Sign() < 0 {
				t.Fatalf("share %d of %v has the wrong sign", i, shares)
			}
			product := new(big.Int).Abs(x)
			product.Mul(product, big.NewInt(int64(weights[i])))
			floor, remainder := product.QuoRem(product, whole, new(big.Int))
			remainders[i] = remainder
			extra := got.Abs(got).Sub(got, floor)
			if !extra.IsInt64() || extra.Int64() != 0 && extra.Int64() != 1 {
				t.Fatalf("share %d of %v is a unit or more from its ratio", i, shares)
			}
			up[i] = extra.Int64() == 1
			switch {
			case weights[i] == 0:
				reached("zero ratio")
				if up[i] {
					t.Fatalf("a zero ratio got %s", share)
				}
			case remainder.Sign() == 0:
				reached("even")
			default:
				reached("left over")
			}
		}
		for i := range shares {
			for j := range shares {
				c := remainders[i].Cmp(remainders[j])
				if up[i] && !up[j] && (c < 0 || c == 0 && i > j) {
					t.Fatalf("share %d was rounded up before share %d: %v", i, j, shares)
				}
			}
		}
	})
}

func FuzzSplit(f *testing.F) {
	f.Add([]byte{100}, false, uint16(3), uint8(1))
	f.Add([]byte{100}, true, uint16(3), uint8(1))
	f.Add([]byte{100}, false, uint16(4), uint8(0))
	f.Add([]byte{1}, false, uint16(9), uint8(2))
	reached := fuzztest.RequireKinds(f, "negative", "even", "uneven", "more parts than units")
	f.Fuzz(func(t *testing.T, a []byte, negative bool, n uint16, c uint8) {
		parts := 1 + int(n)%2000
		currency := currencies[int(c)%len(currencies)]
		x := signed(a, negative)
		shares, err := money.Split(amountOf(t, x, currency.digits), parts, money.Options{Currency: currency.code})
		if err != nil || len(shares) != parts {
			t.Fatalf("Split = %d shares, %v", len(shares), err)
		}
		if got := total(t, currency.digits, shares...); got.Cmp(x) != 0 {
			t.Fatalf("shares add up to %v, not %v", got, x)
		}
		if x.Sign() < 0 {
			reached("negative")
		}
		if x.CmpAbs(big.NewInt(int64(parts))) < 0 {
			reached("more parts than units")
		}
		sizes := make([]*big.Int, parts)
		for i, share := range shares {
			sizes[i] = units(t, share, currency.digits)
			sizes[i].Abs(sizes[i])
		}
		// Larger shares come first and differ from the others by one unit.
		if !slices.IsSortedFunc(sizes, func(a, b *big.Int) int { return b.Cmp(a) }) {
			t.Fatalf("shares are not in order: %v", shares)
		}
		switch new(big.Int).Sub(sizes[0], sizes[parts-1]).Int64() {
		case 0:
			reached("even")
		case 1:
			reached("uneven")
		default:
			t.Fatalf("shares differ by more than a unit: %v", shares)
		}
	})
}

func FuzzTaxAndDiscount(f *testing.F) {
	f.Add(int64(1000), uint16(8), true, uint8(2))
	f.Add(int64(-1000), uint16(7), false, uint8(4))
	f.Add(int64(999), uint16(50), false, uint8(3))
	f.Add(int64(0), uint16(0), true, uint8(0))
	f.Add(int64(1000), uint16(8), false, uint8(2))
	reached := fuzztest.RequireKinds(f, "inclusive", "exclusive", "refund", "discounted")
	f.Add(int64(1), uint16(100), false, uint8(3))
	f.Fuzz(func(t *testing.T, amount int64, percent uint16, inclusive bool, m uint8) {
		mode := modes[int(m)%len(modes)]
		o := money.Options{Currency: "USD", Rounding: &mode}
		x := big.NewInt(amount)
		price := amountOf(t, x, 2)
		kind := money.Exclusive
		if inclusive {
			kind = money.Inclusive
		}
		reached(string(kind))
		tax, err := money.CalculateTax(price, amountOf(t, big.NewInt(int64(percent)), 2), kind, o)
		if err != nil {
			t.Fatal(err)
		}
		if total(t, 2, tax.Subtotal, tax.Tax).Cmp(units(t, tax.Total, 2)) != 0 {
			t.Fatalf("parts do not add up: %+v", tax)
		}
		if kept := map[bool]string{true: tax.Total, false: tax.Subtotal}[inclusive]; units(t, kept, 2).Cmp(x) != 0 {
			t.Fatalf("the amount %v changed: %+v", x, tax)
		}
		// An inclusive amount gives the subtotal, an exclusive one the tax.
		rate := big.NewRat(int64(percent), 100)
		if inclusive {
			exact := new(big.Rat).Quo(new(big.Rat).SetInt(x), rate.Add(rate, big.NewRat(1, 1)))
			if want := nearest(exact, mode); units(t, tax.Subtotal, 2).Cmp(want) != 0 {
				t.Fatalf("subtotal of %+v, want %v", tax, want)
			}
		} else if want := nearest(rate.Mul(rate, new(big.Rat).SetInt(x)), mode); units(t, tax.Tax, 2).Cmp(want) != 0 {
			t.Fatalf("tax of %+v, want %v", tax, want)
		}
		if amount < 0 {
			reached("refund")
			return
		}
		off := money.Discount{Type: money.Percentage, Value: decimal.FromInt(int64(percent % 101))}
		got, err := money.ApplyDiscount(price, off, o)
		if err != nil {
			t.Fatal(err)
		}
		reached("discounted")
		if total(t, 2, got.Discount, got.Final).Cmp(x) != 0 || units(t, got.Final, 2).Sign() < 0 {
			t.Fatalf("discount %+v of %v", got, x)
		}
		exact := new(big.Rat).Mul(new(big.Rat).SetInt(x), big.NewRat(int64(percent%101), 100))
		if want := nearest(exact, mode); units(t, got.Discount, 2).Cmp(want) != 0 {
			t.Fatalf("discount %+v, want %v", got, want)
		}
	})
}

func FuzzAmortizeLoan(f *testing.F) {
	f.Add(uint32(100000), uint16(1200), uint16(12), uint8(2))
	f.Add(uint32(100), uint16(0), uint16(3), uint8(3))
	f.Add(uint32(2), uint16(0), uint16(3), uint8(3))
	f.Add(uint32(100), uint16(65535), uint16(36), uint8(4))
	f.Add(uint32(0), uint16(5), uint16(2), uint8(0))
	reached := fuzztest.RequireKinds(f, "free", "interest", "no principal", "paid early")
	f.Fuzz(func(t *testing.T, principal uint32, basisPoints, n uint16, m uint8) {
		mode := modes[int(m)%len(modes)]
		months := 1 + int(n)%120
		loan, err := money.AmortizeLoan(
			amountOf(t, big.NewInt(int64(principal)), 2),
			amountOf(t, big.NewInt(int64(basisPoints)), 4),
			months, money.Options{Currency: "USD", Rounding: &mode})
		if err != nil || len(loan.Schedule) != months {
			t.Fatalf("AmortizeLoan = %d rows, %v", len(loan.Schedule), err)
		}
		switch {
		case principal == 0:
			reached("no principal")
		case basisPoints == 0:
			reached("free")
		default:
			reached("interest")
		}
		// The payment is P*r*(1+r)^n / ((1+r)^n - 1) for the monthly rate r, or P/n for a
		// free loan. The original works at 60 digits, so next to a whole number it may
		// round the annuity one unit differently.
		rate := big.NewRat(int64(basisPoints), 120_000)
		payment := units(t, loan.MonthlyPayment, 2)
		exact := big.NewRat(int64(principal), int64(months))
		if basisPoints != 0 {
			one := big.NewRat(1, 1)
			base := new(big.Rat).Add(one, rate)
			power := big.NewInt(int64(months))
			growth := new(big.Rat).SetFrac(new(big.Int).Exp(base.Num(), power, nil), new(big.Int).Exp(base.Denom(), power, nil))
			exact.SetInt64(int64(principal)).Mul(exact, rate).Mul(exact, growth).Quo(exact, growth.Sub(growth, one))
			off := new(big.Rat).Sub(new(big.Rat).SetInt(payment), exact)
			if off.Abs(off).Cmp(one) > 0 {
				t.Fatalf("monthly payment %s, want about %s", loan.MonthlyPayment, exact.FloatString(4))
			}
		} else if want := nearest(exact, mode); payment.Cmp(want) != 0 {
			t.Fatalf("monthly payment %s, want %v", loan.MonthlyPayment, want)
		}
		if units(t, loan.Principal, 2).Cmp(big.NewInt(int64(principal))) != 0 {
			t.Fatalf("principal %s, want %d minor units", loan.Principal, principal)
		}
		balance := big.NewInt(int64(principal))
		paid, interest := new(big.Int), new(big.Int)
		for i, row := range loan.Schedule {
			part, cost := units(t, row.Principal, 2), units(t, row.Interest, 2)
			due := nearest(new(big.Rat).Mul(new(big.Rat).SetInt(balance), rate), mode)
			// The payment less the interest goes to the principal, at least nothing and at
			// most the balance; the last month takes all of it.
			owed := new(big.Int).Sub(payment, due)
			if i == months-1 || owed.Cmp(balance) > 0 {
				owed.Set(balance)
			} else if owed.Sign() < 0 {
				owed.SetInt64(0)
			}
			if cost.Cmp(due) != 0 || part.Cmp(owed) != 0 {
				t.Fatalf("row %d: %+v, want interest %v and principal %v", i, row, due, owed)
			}
			balance.Sub(balance, part)
			paid.Add(paid, units(t, row.Payment, 2))
			interest.Add(interest, cost)
			switch {
			case row.Period != i+1, part.Sign() < 0, cost.Sign() < 0, balance.Sign() < 0:
				t.Fatalf("row %d: %+v", i, row)
			case balance.Cmp(units(t, row.Balance, 2)) != 0:
				t.Fatalf("row %d: the balance is %v, not %s", i, balance, row.Balance)
			case new(big.Int).Add(part, cost).Cmp(units(t, row.Payment, 2)) != 0:
				t.Fatalf("row %d: the parts do not add up: %+v", i, row)
			}
			if i < months-1 && balance.Sign() == 0 && principal > 0 {
				reached("paid early")
			}
		}
		if balance.Sign() != 0 {
			t.Fatalf("%v is still owed", balance)
		}
		if paid.Cmp(units(t, loan.TotalPayment, 2)) != 0 || interest.Cmp(units(t, loan.TotalInterest, 2)) != 0 ||
			paid.Sub(paid, interest).Cmp(big.NewInt(int64(principal))) != 0 {
			t.Fatalf("totals: %+v", loan)
		}
	})
}
