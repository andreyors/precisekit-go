// Package money does exact arithmetic on amounts of one currency, in its minor units: sums,
// largest-remainder allocation, tax, discounts, proration, conversion, compound interest and
// loan schedules.
//
// Amounts come in and go out as decimal.Decimal, so that a result feeds the next call. A
// result has no more decimals than the currency; print it with StringFixed and that number,
// from Helper.FractionDigits or locale.CurrencyDigits, or use Format. An amount with more
// decimals is errs.ErrOutOfRange unless Options.Rounding says how to round it. Values that
// the functions compute themselves round half-even by default.
//
// Tax is a ratio, 0.08 for 8 percent, while PercentageOf and percentage discounts take
// percent, 8.
package money
