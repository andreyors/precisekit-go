// Package decsum hands numeric.Sum the sum that package decimal makes, which reuses powers
// of ten, without adding to the public API.
package decsum

// Sum is a func([]decimal.Decimal) (decimal.Decimal, error), set when decimal is initialized.
// It is untyped because decimal imports this package.
var Sum any
