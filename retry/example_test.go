package retry_test

import (
	"context"
	"errors"
	"fmt"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/retry"
)

func ExampleDo() {
	options := retry.Defaults()
	options.Delay = retry.Fixed(0)
	calls := 0
	_, err := retry.Do(context.Background(), options, func(context.Context) (int, error) {
		calls++
		return 0, errs.ErrTimeout
	})
	fmt.Println(calls, errors.Is(err, errs.ErrTimeout))
	// Output: 3 true
}
