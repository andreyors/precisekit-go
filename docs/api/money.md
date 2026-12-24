# API map: money

Upstream precisekit 1.3.3 (`6867b6a`), `modules/money`. Errors are sentinels in `errs`, one
per upstream code; match them with `errors.Is`. Messages differ.

Amounts are `decimal.Decimal`; the caller parses text with `decimal.Parse`. Results are
fixed-scale strings, as in the original.

## Package `money`

| Upstream | Result | Go, or why |
|---|---|---|
| `toMinorUnits` | ported | `money.ToMinorUnits`, returns `*big.Int` |
| `fromMinorUnits` | ported | `money.FromMinorUnits`; integer text is read with `big.Int.SetString` |
| `addMoney`, `subtractMoney` | ported | `money.Add`, `money.Subtract` |
| `sumMoney`, `minMoney`, `maxMoney` | ported | `money.Sum`, `money.Min`, `money.Max` |
| `compareMoney` | ported | `money.Compare` |
| `multiplyMoney`, `percentageOfMoney` | ported | `money.Multiply`, `money.PercentageOf` |
| `absMoney`, `negateMoney` | ported | `money.Abs`, `money.Negate` |
| `isZeroMoney`, `isPositiveMoney`, `isNegativeMoney` | ported | `money.IsZero`, `money.IsPositive`, `money.IsNegative` |
| `roundMoney` | ported | `money.Round`; `Options.Rounding` is required |
| `allocateMoney`, `splitMoney` | ported | `money.Allocate`, `money.Split` (`money.MaxParts`) |
| `prorateMoney` | ported | `money.Prorate` |
| `calculateTax` | ported | `money.CalculateTax`; the mode is an argument |
| `applyDiscount` | ported | `money.ApplyDiscount` |
| `convertMoney` | ported | `money.Convert` |
| `formatMoney` | ported | `money.Format` |
| `compoundInterest` | ported | `money.CompoundInterest` |
| `amortizeLoan` | ported | `money.AmortizeLoan` (`money.MaxMonths`) |
| `createMoneyHelper` | ported | `money.NewHelper`; see the differences below |
| `MoneyHelper` | ported | `money.Helper`; `currency` and `fractionDigits` are methods |
| `MoneyOptions`, `RoundMoneyOptions` | ported | `money.Options` |
| `FormatMoneyOptions` | ported | `money.FormatOptions` |
| `ConvertMoneyOptions` | ported | `money.ConvertOptions` |
| `TaxOptions` | replaced | `money.Options` and a `money.TaxMode` argument |
| `TaxResult` | ported | `money.TaxResult` |
| `DiscountOptions`, `DiscountResult` | ported | `money.Discount` (`money.DiscountType`), `money.DiscountResult` |
| `CompoundInterestOptions`, `CompoundInterestResult` | ported | `money.CompoundOptions`, `money.Interest` |
| `LoanScheduleEntry`, `LoanAmortizationResult` | ported | `money.Installment`, `money.Loan` |
| `percentToRate`, `rateToPercent`, `basisPointsToRate`, `rateToBasisPoints` (re-exports) | replaced | the functions of the same name in `numeric` |
| `NumericTypeError`, `NumericRangeError`, `hasErrorCode`, `getErrorCode`, `getErrorArgument` | replaced | `errs` sentinels with `errors.Is` |
| `NumericErrorCode`, `PreciseKitErrorCode` | replaced | `errs` sentinels |

## Upstream behaviour ported as is (for you to decide)

- A currency code is upper-cased by the full Unicode rules, so `"ßp"` is accepted as `SSP`
  and `"uſd"` as `USD`.
- `compoundInterest` and `amortizeLoan` refuse a rate by its yearly size times the number of
  periods, before dividing it into a periodic rate. A result that would fit is reported as
  `ERR_OVERFLOW`: principal 1, rate `1e31`, 100 compounds a year, 100 years gives about
  `1e290000`, inside the limit.
- Below a rate of `1e-50`, `amortizeLoan` sets the monthly payment as if the loan were free
  and adds the interest on top, so the payments differ from `MonthlyPayment` when the
  rounding mode rounds interest up to a minor unit.

- **Unbounded cost, inherited.** Neither function limits its input beyond what a decimal
  holds, so a short request can stall a service. Measured on one machine:
  - `AmortizeLoan("7e299900", "0.05", 120, USD)`: 5.8 s and 143,653,249 bytes of schedule
    text (original 9.6 s). With 1200 months it had not finished after 60 s and held 2.48 GB
    (original also over 60 s).
  - `Allocate` of a 299,000-digit USD amount over `1e-300000` and 300 times `1e299999`
    (about 2.5 KB of ratio text): 17.7 s and 409 MB (original 21.6 s); time grows with the
    number of ratios.

  Callers that pass user input should bound the principal, amount and rate, and for
  `Allocate` also the number of ratios and the spread of their exponents. **Your choice:**
  keep results as upstream (current), or add a size limit as an approved difference.

## Accepted differences (need your approval)

- A `Helper` takes no per-call overrides. Change the result of `Helper.Defaults` and call
  the package function; this also covers `round(amount, mode)` and the `toFractionDigits`
  override of `convert`.
- Amounts are parsed by the caller, so when both the options and an amount are bad, the
  error seen first can differ from the original's.
- `Format` takes one locale, one of `en-US`, `vi-VN`, `th-TH`; any other is an error and
  there is no locale list. An empty `Locale` means `en-US`, while the original throws for
  `""`.
- An empty `CurrencyDisplay`, `CurrencySign` or `UseGrouping` means the default.
  `useGrouping: true` is `"always"`, `false` is `"false"`.
- `Split` takes an `int` and `AmortizeLoan` an `int`; `CompoundsPerYear` and
  `FractionDigits` are `*int`. Non-integers cannot be passed.
- `FromMinorUnits(nil, …)` is `errs.ErrInvalidArgType`.

## Parity

`scripts/record/money.mjs` records the original into `money/testdata/parity/money.jsonl`:
22217 calls in 48 groups are compared, 58 are skipped because Go's types cannot express
them (non-integer `parts`, `months` or `compoundsPerYear`, minor units that are not integer
text, options of the wrong type, the locales `""` and unknown ones).

## Not covered

- Per-call overrides of the helper, and `createMoneyHelper` without an options object.
- Fuzzing uses `JPY`, `USD` and `BHD` (0, 2 and 3 decimals), amounts below `2^320`, at most
  120 months and 2000 parts. `Convert`, `Format` and `CompoundInterest` have no fuzz target;
  they rest on the recorded calls.
