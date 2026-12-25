package money_test

import (
	"testing"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/money"
)

func TestCurrencyCodeLetters(t *testing.T) {
	// Full Unicode upper-casing would turn these into SSP, USD and STN.
	for _, code := range []string{"ßp", "uſd", "ﬆn"} {
		t.Run("Given the code "+code+" When used Then it is not the currency it upper-cases to", func(t *testing.T) {
			got, err := money.Add(dec(t, "1"), dec(t, "2"), money.Options{Currency: code})
			checkAmount(t, got, err, "", errs.ErrOutOfRange)
			got, err = money.Convert(dec(t, "1"), dec(t, "2"), money.ConvertOptions{From: "USD", To: code})
			checkAmount(t, got, err, "", errs.ErrOutOfRange)
			_, err = money.NewHelper(money.FormatOptions{Options: money.Options{Currency: code}})
			check(t, 0, err, 0, errs.ErrOutOfRange)
		})
	}
	t.Run("Given a non-ASCII code with fraction digits When used Then it is not a custom code", func(t *testing.T) {
		got, err := money.Add(dec(t, "1"), dec(t, "2"), money.Options{Currency: "ßp", FractionDigits: new(2)})
		checkAmount(t, got, err, "", errs.ErrInvalidArgValue)
	})
}
