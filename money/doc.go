// Package money does exact arithmetic on amounts of one currency, in its minor units: sums,
// largest-remainder allocation, tax, discounts, proration, conversion, compound interest and
// loan schedules.
//
// Amounts come in as decimal.Decimal and go out as text with exactly the currency's decimals.
// An amount with more decimals than that is errs.ErrOutOfRange unless Options.Rounding says
// how to round it. Values that the functions compute themselves round half-even by default.
package money
