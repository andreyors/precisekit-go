// Package coef lets package money read a decimal.Decimal without making a big.Int and without
// adding to the public API.
package coef

// Int64 is a func(decimal.Decimal) (coefficient int64, exponent int, ok bool), which package
// decimal sets when it is initialised. ok is false when the magnitude of the coefficient
// needs more than 63 bits; a zero is 0, whatever its sign.
var Int64 any
