package money_test

import (
	"fmt"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/money"
)

func ExampleAllocate() {
	ratios := []decimal.Decimal{decimal.FromInt(1), decimal.FromInt(2)}
	shares, err := money.Allocate(decimal.FromInt(100), ratios, money.Options{Currency: "USD"})
	fmt.Println(shares, err)
	// Output: [33.33 66.67] <nil>
}
