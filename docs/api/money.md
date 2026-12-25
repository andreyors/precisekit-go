# API map: money

Upstream precisekit 1.3.3 (`6867b6a`), `modules/money`. Errors are sentinels in `errs`, one
per upstream code; match them with `errors.Is`. Messages differ.

Amounts are `decimal.Decimal` in and out, so a result feeds the next call; the caller parses
only external text, with `decimal.Parse`. `FromMinorUnits`, the arithmetic functions and the
fields of `TaxResult`, `DiscountResult`, `Interest`, `Loan` and `Installment` return
`decimal.Decimal`; `Split` and `Allocate` return `[]decimal.Decimal`; `Format` returns text.

The original returns fixed-scale strings. A `Decimal` holds the value, not the trailing
zeros: `String` prints `25.9`. `StringFixed` with the currency's decimals prints the original's
text, `25.90`. The decimals are `Helper.FractionDigits`, `locale.CurrencyDigits` for a
supported currency, or your own `Options.FractionDigits`.

Tax takes a ratio and discounts take percent: the `ratio` of `CalculateTax` is `0.08` for
8 percent, while `PercentageOf` and a percentage `Discount` take `8`.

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

## Upstream behaviour kept

- `compoundInterest` and `amortizeLoan` refuse a rate by its yearly size times the number of
  periods, before dividing it into a periodic rate. A result that would fit is reported as
  `ERR_OVERFLOW`: principal 1, rate `1e31`, 100 compounds a year, 100 years gives about
  `1e290000`, inside the limit.

## Fixed upstream bugs

- A currency code takes ASCII letters only. The original upper-cases by the full Unicode
  rules, so it accepts `"ßp"` as `SSP` and `"uſd"` as `USD`; here such a code is unsupported.
- `amortizeLoan` lost the rate's digits at a small rate: below `1e-50` it took the monthly
  payment of a free loan, and from there up it subtracted two close powers, so 50,000,000
  USD at `1e-50` repaid in one month gave a payment of `50000000.20`.
- `amortizeLoan` rounded a payment on or next to a whole or half minor unit by the error of
  its 60 digits: 6 USD at 1 percent repaid in one month, exactly `6.005`, gave `6.01`
  half-even. `AmortizeLoan` rounds such a payment from the exact fraction, or takes more
  digits until the error cannot change the result. A payment longer than 60 digits keeps
  the error of 60.
- `formatMoney` printed `∞` for an amount beyond a float64. `Format` writes it in full.

## Size limits

The original is bounded only by what a decimal holds. Here a larger input is
`errs.ErrOutOfRange`.

| Limit | Value | Applies to |
|---|---|---|
| `money.MaxAmountDigits` | 1000 digits of minor units (998 before the point in USD) | the principal of `AmortizeLoan`, the amount of `Allocate`, each amount of `Sum`, `Min` and `Max` |
| `money.MaxAmounts` | 10,000 | the amounts of `Sum`, `Min` and `Max` |
| `money.MaxRateDigits` | 1000 significant digits | the rate of `AmortizeLoan`; its size is still an `errs.ErrOverflow` as above |
| `money.MaxRatios` | 10,000 | the ratios of `Allocate` |
| `money.MaxRatioDigits` | 1000 digits from the leading digit of the largest ratio to the lowest digit of any | the ratios of `Allocate`; zeros do not count |

The slowest accepted inputs measured: 0.27 s and 36 MB for `AmortizeLoan` (1200 months),
0.71 s and 87 MB for `Allocate` (10,000 ratios), 0.39 s and 97 MB for `Sum`, `Min` and `Max`
(10,000 amounts).

## Differences from upstream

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
- `Split` and `AmortizeLoan` take an `int`; `CompoundsPerYear` and `FractionDigits` are
  `*int`. Non-integers cannot be passed.
- `FromMinorUnits(nil, …)` is `errs.ErrInvalidArgType`.

## Parity

Amounts are compared as the original's exact text, written with `StringFixed`.

`scripts/record/money.mjs` records the original into `money/testdata/parity/money.jsonl`:
22160 calls in 48 groups are compared and 115 are skipped: 58 because Go's types cannot
express them (non-integer `parts`, `months` or `compoundsPerYear`, minor units that are not
integer text, options of the wrong type, the locales `""` and unknown ones) and 57 for the
differences and fixes above (21 currency codes, 23 loan payments, 9 size limits, 4 amounts
written as `∞` upstream).

## Not covered

- Per-call overrides of the helper, and `createMoneyHelper` without an options object.
- Fuzzing uses `JPY`, `USD` and `BHD` (0, 2 and 3 decimals), amounts below `2^320`, at most
  120 months and 2000 parts. `Convert`, `Format` and `CompoundInterest` have no fuzz target;
  they rest on the recorded calls.
