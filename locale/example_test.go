package locale_test

import (
	"fmt"
	"time"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/locale"
)

func ExampleFormatNumber() {
	text, err := locale.FormatNumber(decimal.FromInt(1234567), "vi-VN", locale.Options{})
	fmt.Println(text, err)
	// Output: 1.234.567 <nil>
}

func ExampleParseDuration() {
	d, err := locale.ParseDuration("1h 30m")
	fmt.Println(d == 90*time.Minute, d, err)
	// Output: true 1h30m0s <nil>
}
