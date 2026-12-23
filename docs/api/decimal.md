# API map: decimal and numeric

Upstream precisekit 1.3.3 (`6867b6a`). Errors are sentinels in `errs`, one per upstream
code; match them with `errors.Is`. Messages differ.

The original picks its result type from the argument types (`number`, `bigint` or string).
The Go functions take `decimal.Decimal` (or `*big.Int`) and return exact values. A caller
that wants a float64 calls `Decimal.Float64`, which reports overflow and underflow as the
original does.

## modules/math/arithmetic.ts

| Upstream | Go |
|---|---|
| `summary`, `subtract` | ported: `Decimal.Add`, `Decimal.Sub` |
| `multiply` | ported: `numeric.Multiply`; `Decimal.Mul` underflows silently |
| `divide` | ported: `numeric.Divide`; `Decimal.Quo` takes any rounding mode |
| `modulo` | ported: `Decimal.Rem` |
| `power` | ported: `numeric.Power`, `Decimal.Pow` |
| `abs`, `sign` | ported: `Decimal.Abs`, `Decimal.Sign` |
| `compareNumbers` | ported: `Decimal.Cmp` |
| `round` | ported: `Decimal.Round` |
| `sqrt` | ported: `Decimal.Sqrt` |
| `isNumeric` | replaced: `decimal.Parse` returns no error |
| `toDecimalString` | ported: `Decimal.String` |
| `percentage`, `percentageChange` | ported: `numeric.Percentage`, `numeric.PercentageChange` |
| `clamp` | ported: `numeric.Clamp` |
| `percentToRate`, `rateToPercent` | ported: `numeric.PercentToRate`, `numeric.RateToPercent` |
| `basisPointsToRate`, `rateToBasisPoints` | ported: `numeric.BasisPointsToRate`, `numeric.RateToBasisPoints` |
| `RoundingMode` | ported: `decimal.RoundingMode`, `decimal.ParseRoundingMode` |
| `DivideOptions` | replaced: the `precision` argument, `decimal.DefaultPrecision` |

## modules/math/aggregate.ts and random.ts

| Upstream | Go |
|---|---|
| `sumValueInArray`, `sumBig` | ported: `numeric.Sum` |
| `averageValueInArray`, `averageBig` | ported: `numeric.Average` |
| `median`, `medianBig` | ported: `numeric.Median` |
| `minBig`, `maxBig` | replaced: `slices.MinFunc`, `slices.MaxFunc` with `decimal.Decimal.Cmp`; both panic on an empty slice, where the original returns `undefined` |
| `randomInt` | ported: `numeric.RandomInt` (int64 bounds), `numeric.RandomBig` |

## modules/math/integer.ts

| Upstream | Go |
|---|---|
| `factorial` | ported: `numeric.Factorial`, `numeric.FactorialBig` |
| `fibonacci` | ported: `numeric.Fibonacci`, `numeric.FibonacciBig` |
| `gcd`, `lcm` | ported: `numeric.GCD`, `numeric.LCM` for integers; `decimal.GCD`, `decimal.LCM` for fractions |
| `isPrime` | ported: `numeric.IsPrime`, `numeric.IsPrimeFloat` |
| `MAX_FACTORIAL_BIG`, `MAX_FIBONACCI_BIG`, `MAX_PRIME_BITS` | ported: `numeric.MaxFactorialBig`, `numeric.MaxFibonacciBig`, `numeric.MaxPrimeBits` |

## Other exports of the math entry

| Upstream | Go |
|---|---|
| `NumericInput` | replaced: `decimal.Decimal`, built by `Parse`, `FromInt`, `FromBig`, `FromFloat`, `New` |
| `NumericTypeError`, `NumericRangeError`, `NumericErrorCode`, `PreciseKitErrorCode` | replaced: the `errs` sentinels |
| `hasErrorCode`, `getErrorCode` | replaced: `errors.Is` |
| `getErrorArgument` | skipped: the argument is named in the message, not held as data |

## modules/helper/conversion.ts

| Upstream | Go |
|---|---|
| `toNumber` | ported: `numeric.ToNumber`, for strings |
| `safeToNumber`, `safeToInteger`, `safeToBigInt`, `safeToDecimalString` | ported: `numeric.SafeToNumber`, `SafeToInteger`, `SafeToBigInt`, `SafeToDecimalString`, for strings |
| `toString`, `safeToString` | skipped: `fmt`, `strconv`, `encoding/json` |
| `toBoolean`, `safeToBoolean` | skipped: `strconv.ParseBool` or a comparison. `ParseBool` accepts other spellings (`t`, `F`, `TRUE`) |
| `toArray` | skipped: a slice literal |
| `safeToCalendarDate` | skipped here: it validates a date, so it belongs to the dates slice |

## utils

| Upstream | Go |
|---|---|
| `decimal.ts`: `Decimal`, `ExactDecimal` | ported: `decimal.Decimal` |
| `DecimalValue` | replaced: the constructors |
| `ROUND_*`, `Rounding` | ported: `decimal.Up`, `Down`, `Ceil`, `Floor`, `HalfUp`, `HalfDown`, `HalfEven`. The numbers differ from decimal.js |
| `add`, `sub`, `mul`, `div`, `mod`, `pow`, `sqrt` | ported: `Add`, `Sub`, `Mul`, `Quo`, `Rem`, `Pow`, `Sqrt` |
| `cmp`; `eq`, `gt`, `gte`, `lt`, `lte` | ported: `Cmp`; replaced: compare its result |
| `toDecimalPlaces`; `floor`, `ceil` | ported: `Round`; replaced: `Round(0, Floor)`, `Round(0, Ceil)` |
| `e`, `decimalPlaces`, `isZero`, `isNeg`, `isInteger`, `abs`, `negated` | ported: `Exponent`, `DecimalPlaces`, `IsZero`, `Signbit`, `IsInteger`, `Abs`, `Neg` |
| `toBigInt`, `toNumber`, `toFixed`, `toString` | ported: `BigInt`, `Float64`, `String` (`toFixed` and `toString` are one) |
| `isFinite`, `nonFinite` | skipped: a `Decimal` is always finite; overflow is an error |
| `from`, `trimmed`, `digits` | replaced: `New`; internal |
| `MAX_EXPONENT`, `MAX_DECIMALS` | ported: `decimal.MaxExponent` |
| `numeric.ts`: `MAX_PRECISION`, `DEFAULT_PRECISION` | ported: `decimal.MaxPrecision`, `decimal.DefaultPrecision` |
| `toDecimal`, `bigIntToDecimal`, `decimalToNumber`, `decimalToString`, `decimalToBigInt` | ported: `Parse`, `FromBig`, `Float64`, `String`, `BigInt` |
| `NumericKind`, `kindOf` | skipped: no result-type dispatch |
| `invalidNumber`, `overflowError`, `underflowError`, `divisionByZero`, `outOfRange`, `guardBigInt`, `checkBigInt` | replaced: `errs` and internal checks |
| `resolvePrecision`, `resolveDivideOptions`, `log10Abs`, `divideDecimals` | replaced: internal |
| `intl.ts`: `IntlNumber`, `toIntlNumber`, `toCanonicalIntlNumber`, `getNumberFormat` | skipped: they prepare input for JavaScript's `Intl`. The locale slice formats a `Decimal` |
| `validate.ts`: `describeValue`, `assertFiniteNumber`, `assertInteger`, `assertArray`, `assertFunction`, `assertObject` | skipped: Go's types |
| `random.ts`: `draw`, `assertRandom` | replaced: internal |

## Upstream bugs ported as they are

For you to decide.

1. `toNumber("1e-400")` returns 0 without an error; `safeToNumber` rejects the same text.
2. `randomInt` counts the range in float64, so a range of 2^53+1 integers is accepted and
   never yields the upper bound.
3. A power with a negative exponent that is truncated to working digits can round the wrong
   way when the result is very close to a tie: `Pow(base, -2, 41)` with `1/base²` about
   1e-999 above `2.00…05` returns 2. At precision 40 the same case rounds up.
4. A negative power whose positive power underflows gives 0 instead of an error.
5. `gcd` and `lcm` report a too-large fractional argument as a bad argument value, not as an
   overflow.
6. A power's exponent is read as a float64 before its parity is tested. An odd exponent above
   2^53 counts as even, so a negative base gives the wrong sign:
   `Power(-1.0000000000000001, 9007199254740993, 10)` returns a positive 2.46137448.

## Differences that need your approval

1. **No result kinds.** Two numbers whose integer quotient is exact are returned by the
   original's `divide`, `percentage` and `averageValueInArray` shortcuts with every digit,
   whatever the precision. Go rounds to the precision.
2. **Bigint powers.** The original refuses a negative exponent when both arguments are
   bigints. Go has no such kind and returns the rounded result.
3. **Bigint size.** The original limits bigint results to below 2^996578 (about 7.4e299999).
   `Decimal` arithmetic on integers is limited only by `MaxExponent`. The `*big.Int`
   functions keep the 2^996578 limit.
4. **`randomInt` above 2^53.** The original accepts such number bounds and adds in float64.
   `RandomInt` adds exactly.
5. **Zero to a negative power.** The original's internal `Decimal.pow` returns Infinity when
   a precision is given; `Decimal.Pow` returns `errs.ErrDivisionByZero`, as the public
   `power` does.
6. **Exact power size limit.** `Decimal.Pow` with precision 0 refuses a power that needs more
   than 2^22 coefficient bits or 1,200,000 decimal places, with `errs.ErrOverflow`, though
   the value may be in range: `Pow(1.7, 1048577, 0)` is about 2.7e241646 and the original's
   internal class builds it in seconds. A power below 1e-300000 is still a signed zero.
   Past the work limit the size is a float64 estimate, so one within a millionth of a decade
   of 1e-300000 or 1e300001 gets the work-limit error instead.
   `numeric.Power` asks for exact powers of integers only.
7. **Overflow while rounding a power.** When rounding carries a power past the magnitude
   limit (300001 nines and `.5`, exponent 1, precision 5), the original loses the infinity and
   reports `ERR_UNDERFLOW`. Go returns `errs.ErrOverflow`.

## Not covered

- Parity replays recorded calls only. Calls the Go API cannot express are not compared:
  other JavaScript types (for example numbers passed to the string conversions), fractional
  or non-number options, and the cases in differences 1, 2 and 5. Each parity test pins how
  many calls it compares.
- Kind dispatch is imitated by the test harness (`internal/numarg`), not by the library.
- Fuzzing ran each target for 60 seconds. It does not reach values near the 1e±300000
  limits or precisions near 10,000; scenario tests cover chosen points there.
