package decimal_test

import (
	"fmt"

	"github.com/andreyors/precisekit-go/decimal"
)

func ExampleDecimal_Quo() {
	total, err := decimal.Parse("10.00")
	if err != nil {
		fmt.Println(err)
		return
	}
	share, err := total.Quo(decimal.FromInt(3), 3, decimal.HalfEven) // 3 significant digits
	fmt.Println(share, share.StringFixed(4), err)
	// Output: 3.33 3.3300 <nil>
}

func ExampleDecimal_Equal() {
	a, errA := decimal.Parse("25.90")
	b, errB := decimal.Parse("2.59e1")
	fmt.Println(a.Equal(b), a, errA, errB)
	// Output: true 25.9 <nil> <nil>
}
