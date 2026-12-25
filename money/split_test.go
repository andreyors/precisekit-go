package money_test

import (
	"slices"
	"testing"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/money"
)

func checkShares(t *testing.T, got []decimal.Decimal, err error, want ...string) {
	t.Helper()
	if err != nil || !slices.EqualFunc(got, decs(t, want...), decimal.Decimal.Equal) {
		t.Errorf("got %v, %v; want %v", got, err, want)
	}
}

// texts writes usd amounts, to compare the results that hold several.
func texts(amounts ...decimal.Decimal) [3]string {
	var out [3]string
	for i, a := range amounts {
		out[i] = a.StringFixed(2)
	}
	return out
}

func taxTexts(r money.TaxResult) [3]string { return texts(r.Subtotal, r.Tax, r.Total) }

func discountTexts(r money.DiscountResult) [3]string { return texts(r.Original, r.Discount, r.Final) }

func TestAllocate(t *testing.T) {
	t.Run("Given ratios When money is allocated Then the largest remainders get the spare units, ties in order", func(t *testing.T) {
		got, err := money.Allocate(dec(t, "10"), decs(t, "1", "1", "1"), usd)
		checkShares(t, got, err, "3.34", "3.33", "3.33")
		got, err = money.Allocate(dec(t, "-0.05"), decs(t, "3", "7"), usd)
		checkShares(t, got, err, "-0.02", "-0.03")
		got, err = money.Allocate(dec(t, "0.04"), decs(t, "0.1", "0.20", "0", "0.4"), usd)
		checkShares(t, got, err, "0.01", "0.01", "0.00", "0.02")
	})
	t.Run("Given ratios that split nothing When allocated Then they are out of range", func(t *testing.T) {
		for _, ratios := range [][]decimal.Decimal{nil, decs(t, "0", "0"), decs(t, "-1", "2")} {
			got, err := money.Allocate(dec(t, "1"), ratios, usd)
			if got != nil {
				t.Errorf("Allocate = %v", got)
			}
			check(t, 0, err, 0, errs.ErrOutOfRange)
		}
		_, err := money.Allocate(dec(t, "0.001"), decs(t, "1"), usd)
		check(t, 0, err, 0, errs.ErrOutOfRange)
	})
}

func TestSplit(t *testing.T) {
	t.Run("Given a number of parts When money is split Then the first shares take the spare units", func(t *testing.T) {
		got, err := money.Split(dec(t, "10"), 3, usd)
		checkShares(t, got, err, "3.34", "3.33", "3.33")
		got, err = money.Split(dec(t, "-0.02"), 3, usd)
		checkShares(t, got, err, "-0.01", "-0.01", "0.00")
		got, err = money.Split(dec(t, "1"), 1, usd)
		checkShares(t, got, err, "1.00")
		got, err = money.Split(dec(t, "1"), money.MaxParts, usd)
		if err != nil || len(got) != money.MaxParts || !got[99].Equal(dec(t, "0.01")) || !got[100].IsZero() {
			t.Errorf("Split into %d: %d shares, %v", money.MaxParts, len(got), err)
		}
	})
	t.Run("Given parts outside 1 to a million When split Then it is out of range", func(t *testing.T) {
		for _, parts := range []int{0, -1, money.MaxParts + 1} {
			_, err := money.Split(dec(t, "1"), parts, usd)
			check(t, 0, err, 0, errs.ErrOutOfRange)
		}
		_, err := money.Split(dec(t, "0.001"), 2, usd)
		check(t, 0, err, 0, errs.ErrOutOfRange)
	})
}

func TestCalculateTax(t *testing.T) {
	t.Run("Given a tax rate When added or extracted Then the three amounts add up", func(t *testing.T) {
		got, err := money.CalculateTax(dec(t, "100"), dec(t, "0.08"), money.Exclusive, usd)
		check(t, taxTexts(got), err, [3]string{"100.00", "8.00", "108.00"}, nil)
		got, err = money.CalculateTax(dec(t, "-100"), dec(t, "0.07"), money.Inclusive, usd)
		check(t, taxTexts(got), err, [3]string{"-93.46", "-6.54", "-100.00"}, nil)
	})
	t.Run("Given a negative rate or an unknown mode When calculated Then it is out of range", func(t *testing.T) {
		got, err := money.CalculateTax(dec(t, "1"), dec(t, "-0.1"), money.Exclusive, usd)
		check(t, taxTexts(got), err, [3]string{}, errs.ErrOutOfRange)
		got, err = money.CalculateTax(dec(t, "1"), dec(t, "0.1"), "", usd)
		check(t, taxTexts(got), err, [3]string{}, errs.ErrOutOfRange)
	})
}

func TestApplyDiscount(t *testing.T) {
	percent := func(v string) money.Discount { return money.Discount{Type: money.Percentage, Value: dec(t, v)} }
	fixed := func(v string) money.Discount { return money.Discount{Type: money.Fixed, Value: dec(t, v)} }
	t.Run("Given a discount When applied Then original less discount is final", func(t *testing.T) {
		got, err := money.ApplyDiscount(dec(t, "100"), percent("15"), usd)
		check(t, discountTexts(got), err, [3]string{"100.00", "15.00", "85.00"}, nil)
		got, err = money.ApplyDiscount(dec(t, "100"), fixed("100"), usd)
		check(t, discountTexts(got), err, [3]string{"100.00", "100.00", "0.00"}, nil)
		got, err = money.ApplyDiscount(dec(t, "0.01"), percent("50"), usd)
		check(t, discountTexts(got), err, [3]string{"0.01", "0.00", "0.01"}, nil)
	})
	t.Run("Given a discount that is invalid or too large When applied Then it is out of range", func(t *testing.T) {
		for _, c := range []struct {
			amount   string
			discount money.Discount
			o        money.Options
		}{
			{"-1", fixed("0"), usd},
			{"1", money.Discount{Value: dec(t, "1")}, usd},
			{"1", percent("-1"), usd},
			{"1", percent("100.01"), usd},
			{"1", fixed("1.01"), usd},
			{"100", fixed("100.001"), in(decimal.Down)},
			// Both round to 1.00 and 1.01: the discount grows past the amount only by rounding.
			{"1.004", fixed("1.004"), money.Options{Currency: "USD"}},
			{"0.005", percent("100"), usd},
		} {
			got, err := money.ApplyDiscount(dec(t, c.amount), c.discount, c.o)
			check(t, discountTexts(got), err, [3]string{}, errs.ErrOutOfRange)
		}
	})
}

func TestProrate(t *testing.T) {
	t.Run("Given part of a period When prorated Then the share rounds half-even", func(t *testing.T) {
		got, err := money.Prorate(dec(t, "30"), dec(t, "10"), dec(t, "30"), usd)
		checkAmount(t, got, err, "10.00", nil)
		got, err = money.Prorate(dec(t, "0.05"), dec(t, "0.5"), dec(t, "1"), usd)
		checkAmount(t, got, err, "0.02", nil)
		got, err = money.Prorate(dec(t, "30"), dec(t, "0"), dec(t, "30"), usd)
		checkAmount(t, got, err, "0.00", nil)
	})
	t.Run("Given negative use or an empty period When prorated Then it is out of range", func(t *testing.T) {
		for _, c := range [][2]string{{"-1", "30"}, {"1", "0"}, {"1", "-30"}} {
			got, err := money.Prorate(dec(t, "30"), dec(t, c[0]), dec(t, c[1]), usd)
			checkAmount(t, got, err, "", errs.ErrOutOfRange)
		}
		got, err := money.Prorate(dec(t, "0.001"), dec(t, "1"), dec(t, "2"), usd)
		checkAmount(t, got, err, "", errs.ErrOutOfRange)
	})
}

func TestConvert(t *testing.T) {
	toDong := money.ConvertOptions{From: "USD", To: "VND"}
	t.Run("Given a rate When converted Then the result has the target's scale", func(t *testing.T) {
		got, err := money.Convert(dec(t, "100"), dec(t, "25450"), toDong)
		checkAmount(t, got, err, "2545000", nil)
		got, err = money.Convert(dec(t, "3"), dec(t, "0.5"), money.ConvertOptions{From: "VND", To: "GEM", ToFractionDigits: new(3)})
		checkAmount(t, got, err, "1.500", nil)
		got, err = money.Convert(dec(t, "1.5"), dec(t, "3"), money.ConvertOptions{From: "GEM", To: "VND", FromFractionDigits: new(1)})
		checkAmount(t, got, err, "4", nil)
	})
	t.Run("Given a bad rate, currency or amount When converted Then it says why", func(t *testing.T) {
		for _, c := range []struct {
			amount, rate string
			o            money.ConvertOptions
		}{
			{"1", "0", toDong}, {"1", "-1", toDong}, {"0.001", "1", toDong},
			{"1", "1", money.ConvertOptions{From: "???", To: "VND"}},
			{"1", "1", money.ConvertOptions{From: "USD", To: "???"}},
		} {
			got, err := money.Convert(dec(t, c.amount), dec(t, c.rate), c.o)
			checkAmount(t, got, err, "", errs.ErrOutOfRange)
		}
	})
}

func TestRound(t *testing.T) {
	t.Run("Given a rounding mode When rounded Then the amount has the currency's scale", func(t *testing.T) {
		got, err := money.Round(dec(t, "1.005"), in(decimal.HalfEven))
		checkAmount(t, got, err, "1.00", nil)
	})
	t.Run("Given no rounding mode When rounded Then it is out of range", func(t *testing.T) {
		got, err := money.Round(dec(t, "1"), usd)
		checkAmount(t, got, err, "", errs.ErrOutOfRange)
	})
}

func TestFormat(t *testing.T) {
	t.Run("Given a locale When formatted Then it is the locale's currency text", func(t *testing.T) {
		for _, c := range []struct {
			o    money.FormatOptions
			want string
		}{
			{money.FormatOptions{Options: usd}, "-$1,234.50"},
			{money.FormatOptions{Options: usd, Locale: "en-US", CurrencySign: "accounting"}, "($1,234.50)"},
			{money.FormatOptions{Options: usd, Locale: "vi-VN", CurrencyDisplay: "code"}, "-1.234,50\u00a0USD"},
			{money.FormatOptions{Options: usd, UseGrouping: "false"}, "-$1234.50"},
			{money.FormatOptions{Options: money.Options{Currency: "gem", FractionDigits: new(3)}}, "-GEM\u00a01,234.500"},
		} {
			got, err := money.Format(dec(t, "-1234.5"), c.o)
			check(t, got, err, c.want, nil)
		}
	})
	t.Run("Given another locale or an inexact amount When formatted Then it is an error", func(t *testing.T) {
		got, err := money.Format(dec(t, "1"), money.FormatOptions{Options: usd, Locale: "xx-XX"})
		check(t, got, err, "", errs.ErrInvalidArgValue)
		got, err = money.Format(dec(t, "1.005"), money.FormatOptions{Options: usd})
		check(t, got, err, "", errs.ErrOutOfRange)
		got, err = money.Format(dec(t, "1"), money.FormatOptions{})
		check(t, got, err, "", errs.ErrOutOfRange)
	})
}
