package numeric

import (
	"fmt"
	"math/big"
	"sync"

	"github.com/andreyors/precisekit-go/errs"
)

// maxExponent bounds every argument and result: magnitudes stay below 10^maxExponent.
const maxExponent = 300_000

var magnitudeLimit = sync.OnceValue(func() *big.Int {
	return new(big.Int).Exp(big.NewInt(10), big.NewInt(maxExponent), nil)
})

// checkMagnitude returns errs.ErrOverflow when |x| reaches 10^maxExponent.
func checkMagnitude(x *big.Int, name string) error {
	// 10^300000 has 996,579 bits, so anything shorter is below it without building it.
	if x.BitLen() < magnitudeLimitBits || x.CmpAbs(magnitudeLimit()) < 0 {
		return nil
	}
	return fmt.Errorf("%w: %s is 10^%d or more in magnitude", errs.ErrOverflow, name, maxExponent)
}

const magnitudeLimitBits = 996_579
