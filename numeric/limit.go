package numeric

import (
	"fmt"
	"math/big"

	"github.com/andreyors/precisekit-go/decimal"
	"github.com/andreyors/precisekit-go/errs"
)

// checkMagnitude returns errs.ErrOverflow when |x| reaches 2^decimal.MaxBigBits.
func checkMagnitude(x *big.Int, name string) error {
	if x.BitLen() <= decimal.MaxBigBits {
		return nil
	}
	return fmt.Errorf("%w: %s is 2^%d or more in magnitude", errs.ErrOverflow, name, decimal.MaxBigBits)
}
