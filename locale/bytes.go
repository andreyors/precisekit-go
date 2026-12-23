package locale

import (
	"github.com/andreyors/precisekit-go/decimal"
	"math/big"
)

// BytesOptions configures FormatBytes. The zero value means SI units, two decimals, en-US.
type BytesOptions struct {
	Base     int  // 1000 (SI, default) or 1024 (IEC)
	Decimals *int // 0 to 20, default 2; trailing zeros are left out
	Locale   string
}

// FormatBytes writes a number of bytes as a size from B up to QB or YiB, scaled exactly.
func FormatBytes(value decimal.Decimal, options BytesOptions) (string, error) {
	var z0 string
	var z1 error
	return z0, z1
}

// ParseBytes is the inverse of FormatBytes: "1.5 GB", "512 KiB" or "1024" to whole bytes,
// rounded half-up. base is what "KB" means, 1000 (also 0) or 1024. A size above 2^53-1
// gives errs.ErrOverflow; use ParseBytesBig for those.
func ParseBytes(text string, base int) (int64, error) {
	var z0 int64
	var z1 error
	return z0, z1
}

// ParseBytesBig is ParseBytes for any size up to "QB" or "YiB".
func ParseBytesBig(text string, base int) (*big.Int, error) {
	var z0 *big.Int
	var z1 error
	return z0, z1
}
