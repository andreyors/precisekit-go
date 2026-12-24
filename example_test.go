package precisekit_test

import (
	"context"
	"errors"
	"fmt"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/locale"
	"github.com/andreyors/precisekit-go/money"
	"github.com/andreyors/precisekit-go/retry"
	"github.com/andreyors/precisekit-go/security"
)

func Example_decimal() {
	a, errA := decimal.Parse("0.1")
	b, errB := decimal.Parse("0.2")
	if err := errors.Join(errA, errB); err != nil {
		fmt.Println(err)
		return
	}
	sum, err := a.Add(b)
	fmt.Println(sum, err)
	// Output: 0.3 <nil>
}

func Example_money() {
	total, err := decimal.Parse("100")
	if err != nil {
		fmt.Println(err)
		return
	}
	usd := money.Options{Currency: "USD"}
	parts, err := money.Split(total, 3, usd)
	fmt.Println(parts, err)

	_, err = money.Split(total, 0, usd)
	fmt.Println(errors.Is(err, errs.ErrOutOfRange))
	// Output:
	// [33.34 33.33 33.33] <nil>
	// true
}

func Example_locale() {
	amount, err := locale.ParseNumber("1.234.567,5", "vi-VN")
	if err != nil {
		fmt.Println(err)
		return
	}
	text, err := locale.FormatCurrency(amount, "USD", "en-US", locale.Options{})
	fmt.Println(text, err)

	_, err = locale.ParseNumber("1,5", "de-DE")
	fmt.Println(errors.Is(err, errs.ErrInvalidArgValue))
	// Output:
	// $1,234,567.50 <nil>
	// true
}

func Example_security() {
	target, err := security.SafeRedirectTarget("https://evil.example/", "/home", security.RedirectOptions{})
	fmt.Println(target, err)
	// Output: /home <nil>
}

func Example_retry() {
	options := retry.Defaults()
	options.Delay = retry.Fixed(0)
	calls := 0
	value, err := retry.Do(context.Background(), options, func(context.Context) (string, error) {
		if calls++; calls < 3 {
			return "", errors.New("not yet")
		}
		return "done", nil
	})
	fmt.Println(value, err)
	// Output: done <nil>
}
