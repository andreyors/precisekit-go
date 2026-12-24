# API map: precisekit 1.3.3 to Go

Source: precisekit 1.3.3, commit `6867b6a`. This page has two parts: what needs a decision from
the owner of this port, and where every public upstream export went. The per-slice pages
([decimal](decimal.md), [money](money.md), [text](text.md), [locale](locale.md),
[dates](dates.md), [data](data.md), [async](async.md)) hold the details.

## Needs your approval

Each line is a choice to keep (the current state) or to change. The linked page has the full
wording.

### Unbounded cost

A short input can stall a service. Bound user input before calling these.

1. `money.AmortizeLoan`: a principal such as `7e299900` took 5.8 s and 144 MB of text for 120
   months; 1200 months had not finished after 60 s and held 2.48 GB. Upstream is as slow
   ([money](money.md)).
2. `money.Allocate`: about 2.5 KB of ratio text over a huge amount took 17.7 s and 409 MB
   ([money](money.md)).
3. `csv.ParseRecords` grows with rows times distinct header names, as upstream does. Lower
   `MaxBytes` or `MaxRows` for untrusted input ([data](data.md)).

Choice for all three: keep upstream's results, or add size limits as an approved difference.

### Upstream bugs ported as they are

Fix any of them, or keep parity.

- **Numbers** ([decimal](decimal.md)): `ToNumber("1e-400")` is 0 without an error;
  `RandomInt` over 2^53+1 integers never yields the upper bound; a truncated negative power
  can round the wrong way; a negative power can underflow to 0 without an error; a too-large
  fraction in `GCD`/`LCM` is a bad value, not an overflow; an odd exponent above 2^53 counts
  as even, so the sign is wrong.
- **Money** ([money](money.md)): currency codes are upper-cased by full Unicode rules (`"ßp"`
  is `SSP`); interest rates are refused on the yearly size even when the result would fit;
  below a rate of `1e-50` the loan payments differ from `MonthlyPayment`.
- **Text and validation** ([text](text.md)): `IsEmail` accepts labels ending in a hyphen;
  `IsURL` accepts tabs, line breaks and control characters, needs protocols with their colon
  and accepts broken `xn--` labels; `IsValidLuhn` accepts stray separators; `Record` reports
  an unsafe schema key without a path; `CountWords` counts `__` as a word.
- **Locale** ([locale](locale.md)): fractional-minute offsets before about 1920; `th-TH`
  `yyyy G` mixes the Gregorian year with the Buddhist era; `FormatDate` translates only names,
  and drops unquoted line breaks; numbers beyond a float64 print as `∞`; the parsers accept
  `007` and `-0`; `FormatRelativeTime` reads under a second as `0 seconds ago` or
  `in 0 seconds`.
- **Dates** ([dates](dates.md)): `ParseISO` can lose a millisecond and accepts odd input
  (`+99:00`, `24.5` hours, week 53, `2026-`); `EndOfDay` and local shifts take the first pass
  of a repeated hour; `Duration.Format` writes `1e+21`, which `ParseDuration` rejects;
  `timezone.EndOfDay` of the last day reports a wrong argument type.
- **Data and security** ([data](data.md)): `query.Parse` drops two leading `?` and mangles
  characters when an escape is broken; a redaction key matching `length` truncates a list;
  `SanitizeFilename` expands `$&` in the replacement; an allowed origin that does not parse
  ends the redirect check; `Unflatten` changes its input; `Diff` can miss a change behind a
  shared object.
- **Async** ([async](async.md)): timers run on whole milliseconds and one above about 24.8
  days fires after 1 ms; a backoff with base 0 reaches the maximum; `AsyncCache` counts
  lifetime from the start of the call; `Cache` and `AsyncCache` evict differently;
  `poll.Until` skips the last attempt at the deadline and reports exhausted attempts as out of
  range.

### Accepted differences

- **All packages**: thrown codes are `errs` sentinels and messages differ; inputs are typed,
  so upstream's type errors, non-integer counts, `NaN` and `Infinity` cannot be passed; a Go
  map is walked in sorted key order where upstream uses insertion order; nothing is read from
  the host (`now`, zone, locale are arguments).
- **Numbers**: one result type, so shortcuts that returned every digit now round to the
  precision; negative bigint powers are allowed; `Decimal` integers are not capped at
  2^996578; `RandomInt` is exact above 2^53; zero to a negative power is an error; exact
  powers have a work limit (`ErrOverflow` although the value may be in range); an overflow
  while rounding a power is `ErrOverflow`, not `ErrUnderflow`.
- **Money**: `Helper` has no per-call overrides; with several bad arguments the first error
  can differ; one locale, no fallback list, and an empty one means `en-US`.
- **Text**: `CountWords` returns an error for Thai, Lao, Khmer, Burmese, Chinese and
  Japanese; a panicking normalizer is not caught; invalid UTF-8 is handled, not defined by
  upstream.
- **Locale**: only `en-US`, `vi-VN`, `th-TH`; `FormatInTimeZone` takes only `dateStyle` and
  `timeStyle`; no `localeMatcher` or `numberingSystem`; names come from the recorded ICU and
  CLDR; `FormatDate` prints a number or an error where upstream prints `NaN`; `ParseBytes`
  refuses a number above about 600,000 characters; one ICU carry bug is **not** ported;
  `FormatDuration(ms, 0)` keeps every unit; an empty `DateOptions.TimeZone` means the Location
  of the time, where upstream rejects `""`.
- **Dates**: no `new Date(string)` fallback; about 28 zone abbreviations and names that ICU
  knows are refused; past the last date an error replaces `NaN`; `Duration.Sign` 0 means 1.
- **Data**: `query.Build` takes ordered fields; `null` and `undefined` are both `nil`;
  `object.Set` refuses named keys on lists and more than 65536 new elements; JSON deeper
  than 10000 levels is out of range; set functions compare maps and slices by reference and
  values Go cannot compare and separate empty slices equal
  nothing, not even themselves; `CountBy`, `KeyBy` and `GroupBy` use the key, not its string,
  all NaN keys are one entry reachable only by ranging, and **a key Go cannot hash panics**; `redact` patterns are RE2 and `length` is redacted
  first and cannot grow a list; `Clone` returns functions and pointers as they are; a CSV
  delimiter is one BMP rune; a zero option means the default.
- **Async**: `parallel` and `stream` wait for running calls after a failure; `Timeout` and
  `poll.Until` cancel the operation they give up on; a shared load outlives one caller's
  cancellation; `OnStateChange` is delivered one at a time, not nested; a panic in a stream
  source cannot be recovered; `runtime.Goexit` is `ErrNoResult`; backoff delays can differ by
  1 ns; a NaN cache key is rejected.

### Not ported, although Go has no drop-in replacement

`safeJsonStringify` and `serializeError` (the output differs from anything Go writes),
`generateUuidV7` with an explicit timestamp, `escapeRegExp` of `-`, the other fields of
`formatInTimeZone`, date-fns locale objects, and exact decimal `sumBy` over a selector (map,
then `numeric.Sum`).

### Gaps: what the gates do not show

- Parity covers recorded calls only, from Node 26.15.1 (ICU 78.3, CLDR 48.0, tz 2026e). Fuzz
  targets check properties of the Go code, not agreement with upstream.
- `money.Convert`, `Format` and `CompoundInterest` have no fuzz target.
- Fuzzing does not reach decimal values near the 1e±300000 limits, amounts above `2^320`, or
  exact timing ties.
- `date` was recorded in nine host zones only. Go reads the zone database of the operating
  system at run time; the zone name table comes from Go 1.27.5's tz 2026c.
- Zone names are sampled every 15 days, and a few `longGeneric` names around clock changes
  lack their suffix ([locale](locale.md)).
- Word segmentation and URL parsing have no full proof of agreement with ICU and Node.
- Some mutants survive every test. [survivors](survivors.md) lists all of them with the reason;
  33 are not proven equivalent (development tool, cancellation timing, tie-breaking widths,
  size-estimate bounds).

## Every upstream export

440 names: everything exported by the package root and its subpath entries.
**305** ported, **100** replaced (the standard library, or an argument or type that
takes its place), **35** skipped.

### Decimal and math ([details](decimal.md))

| Upstream | Status | Go, or why |
|---|---|---|
| `summary` | ported | `decimal.Decimal.Add` |
| `subtract` | ported | `decimal.Decimal.Sub` |
| `multiply` | ported | `numeric.Multiply` |
| `divide` | ported | `numeric.Divide`; `decimal.Decimal.Quo` for any rounding mode |
| `modulo` | ported | `decimal.Decimal.Rem` |
| `power` | ported | `numeric.Power`, `decimal.Decimal.Pow` |
| `abs` | ported | `decimal.Decimal.Abs` |
| `sign` | ported | `decimal.Decimal.Sign` |
| `compareNumbers` | ported | `decimal.Decimal.Cmp` |
| `round` | ported | `decimal.Decimal.Round` |
| `sqrt` | ported | `decimal.Decimal.Sqrt` |
| `isNumeric` | replaced | check the error of `decimal.Parse` |
| `toDecimalString` | ported | `decimal.Decimal.String` |
| `percentage` | ported | `numeric.Percentage` |
| `percentageChange` | ported | `numeric.PercentageChange` |
| `clamp` | ported | `numeric.Clamp` |
| `percentToRate` | ported | `numeric.PercentToRate` |
| `rateToPercent` | ported | `numeric.RateToPercent` |
| `basisPointsToRate` | ported | `numeric.BasisPointsToRate` |
| `rateToBasisPoints` | ported | `numeric.RateToBasisPoints` |
| `RoundingMode` | ported | `decimal.RoundingMode`, `decimal.ParseRoundingMode` |
| `DivideOptions` | replaced | the `precision` argument, `decimal.DefaultPrecision` |
| `NumericInput` | replaced | `decimal.Decimal` (`Parse`, `FromInt`, `FromBig`, `FromFloat`, `New`) |
| `sumValueInArray` | ported | `numeric.Sum` |
| `sumBig` | ported | `numeric.Sum` |
| `averageValueInArray` | ported | `numeric.Average` |
| `averageBig` | ported | `numeric.Average` |
| `median` | ported | `numeric.Median` |
| `medianBig` | ported | `numeric.Median` |
| `minBig` | replaced | `slices.MinFunc`, `slices.MaxFunc` with `decimal.Decimal.Cmp`; panic on empty |
| `maxBig` | replaced | `slices.MinFunc`, `slices.MaxFunc` with `decimal.Decimal.Cmp`; panic on empty |
| `randomInt` | ported | `numeric.RandomInt`, `numeric.RandomBig` |
| `factorial` | ported | `numeric.Factorial`, `numeric.FactorialBig` |
| `fibonacci` | ported | `numeric.Fibonacci`, `numeric.FibonacciBig` |
| `gcd` | ported | `numeric.GCD` (integers), `decimal.GCD` (fractions) |
| `lcm` | ported | `numeric.LCM` (integers), `decimal.LCM` (fractions) |
| `isPrime` | ported | `numeric.IsPrime`, `numeric.IsPrimeFloat` |

### Conversion ([details](decimal.md))

| Upstream | Status | Go, or why |
|---|---|---|
| `toNumber` | ported | `numeric.ToNumber` (strings) |
| `safeToNumber` | ported | `numeric.SafeToNumber` (strings) |
| `safeToInteger` | ported | `numeric.SafeToInteger` (strings) |
| `safeToBigInt` | ported | `numeric.SafeToBigInt` (strings) |
| `safeToDecimalString` | ported | `numeric.SafeToDecimalString` (strings) |
| `toString` | skipped | `fmt`, `strconv`, `encoding/json` |
| `safeToString` | skipped | `fmt`, `strconv`, `encoding/json` |
| `toBoolean` | skipped | `strconv.ParseBool` or a comparison; `ParseBool` accepts more spellings |
| `safeToBoolean` | skipped | `strconv.ParseBool` or a comparison; `ParseBool` accepts more spellings |
| `toArray` | skipped | a slice literal |
| `safeToCalendarDate` | replaced | `date.IsValidCalendarDate`, then use the string |

### Money ([details](money.md))

| Upstream | Status | Go, or why |
|---|---|---|
| `toMinorUnits` | ported | `money.ToMinorUnits` |
| `fromMinorUnits` | ported | `money.FromMinorUnits` |
| `addMoney` | ported | `money.Add` |
| `subtractMoney` | ported | `money.Subtract` |
| `sumMoney` | ported | `money.Sum` |
| `minMoney` | ported | `money.Min` |
| `maxMoney` | ported | `money.Max` |
| `compareMoney` | ported | `money.Compare` |
| `multiplyMoney` | ported | `money.Multiply` |
| `percentageOfMoney` | ported | `money.PercentageOf` |
| `absMoney` | ported | `money.Abs` |
| `negateMoney` | ported | `money.Negate` |
| `isZeroMoney` | ported | `money.IsZero` |
| `isPositiveMoney` | ported | `money.IsPositive` |
| `isNegativeMoney` | ported | `money.IsNegative` |
| `roundMoney` | ported | `money.Round` |
| `allocateMoney` | ported | `money.Allocate` |
| `splitMoney` | ported | `money.Split` |
| `prorateMoney` | ported | `money.Prorate` |
| `calculateTax` | ported | `money.CalculateTax` |
| `applyDiscount` | ported | `money.ApplyDiscount` |
| `convertMoney` | ported | `money.Convert` |
| `formatMoney` | ported | `money.Format` |
| `compoundInterest` | ported | `money.CompoundInterest` |
| `amortizeLoan` | ported | `money.AmortizeLoan` |
| `createMoneyHelper` | ported | `money.NewHelper` |
| `MoneyHelper` | ported | `money.Helper` |
| `MoneyOptions` | ported | `money.Options` |
| `RoundMoneyOptions` | ported | `money.Options` |
| `FormatMoneyOptions` | ported | `money.FormatOptions` |
| `ConvertMoneyOptions` | ported | `money.ConvertOptions` |
| `TaxResult` | ported | `money.TaxResult` |
| `DiscountOptions` | ported | `money.Discount` |
| `DiscountResult` | ported | `money.DiscountResult` |
| `CompoundInterestOptions` | ported | `money.CompoundOptions` |
| `CompoundInterestResult` | ported | `money.Interest` |
| `LoanScheduleEntry` | ported | `money.Installment` |
| `LoanAmortizationResult` | ported | `money.Loan` |
| `TaxOptions` | replaced | `money.Options` and a `money.TaxMode` argument |

### Text ([details](text.md))

| Upstream | Status | Go, or why |
|---|---|---|
| `camelCase` | ported | `text.CamelCase` |
| `pascalCase` | ported | `text.PascalCase` |
| `kebabCase` | ported | `text.KebabCase` |
| `snakeCase` | ported | `text.SnakeCase` |
| `titleCase` | ported | `text.TitleCase` |
| `title` | ported | `text.Title` |
| `capitalize` | ported | `text.Capitalize` |
| `strip` | ported | `text.Strip` |
| `lstrip` | ported | `text.LStrip` |
| `rstrip` | ported | `text.RStrip` |
| `normalizeWhitespace` | ported | `text.NormalizeWhitespace` |
| `removeDiacritics` | ported | `text.RemoveDiacritics` |
| `slugify` | ported | `text.Slugify` |
| `escapeHtml` | ported | `text.EscapeHTML` |
| `unescapeHtml` | ported | `text.UnescapeHTML` |
| `reverseText` | ported | `text.Reverse` |
| `firstChar` | ported | `text.FirstChar` |
| `lastChar` | ported | `text.LastChar` |
| `truncateText` | ported | `text.Truncate` |
| `shortenString` | ported | `text.Shorten` |
| `maskString` | ported | `text.Mask` |
| `countWords` | ported | `text.CountWords`; an error for dictionary scripts |
| `TruncateTextOptions` | replaced | arguments of `text.Truncate` |
| `ShortenStringOptions` | replaced | arguments of `text.Shorten` |
| `MaskStringOptions` | replaced | arguments of `text.Mask` |
| `escapeRegExp` | replaced | `regexp.QuoteMeta` (does not escape `-`) |

### Validation ([details](text.md))

| Upstream | Status | Go, or why |
|---|---|---|
| `isEmail` | ported | `validate.IsEmail` |
| `isUrl` | ported | `validate.IsURL` |
| `isUuid` | ported | `validate.IsUUID` |
| `isValidLuhn` | ported | `validate.IsValidLuhn` |
| `IsUrlOptions` | replaced | the `protocols` arguments of `validate.IsURL` |
| `isNil` | skipped | compare with `nil` |
| `isDefined` | skipped | compare with `nil` |
| `isString` | skipped | static types and type assertions |
| `isNumber` | skipped | static types and type assertions |
| `isBoolean` | skipped | static types and type assertions |
| `isFunction` | skipped | static types and type assertions |
| `isPromiseLike` | skipped | Go has no promises |

### Normalisation ([details](text.md))

| Upstream | Status | Go, or why |
|---|---|---|
| `normalizeRecord` | ported | `normalize.Record` |
| `normalizeArray` | ported | `normalize.Array` |
| `createRecordNormalizer` | ported | `normalize.RecordFunc` |
| `createArrayNormalizer` | ported | `normalize.ArrayFunc` |
| `FieldNormalizer` | ported | `normalize.Func` |
| `Normalizer` | ported | `normalize.Func` |
| `FieldDescriptor` | ported | `normalize.Field` |
| `NormalizationSchema` | ported | `normalize.Schema` |
| `NormalizeOptions` | ported | `normalize.Options` |
| `NormalizeArrayOptions` | ported | `normalize.ArrayOptions` |
| `NormalizeError` | ported | `normalize.Issue` |
| `NormalizeResult` | ported | a value and `*normalize.Error` |
| `NormalizeArrayResult` | ported | a slice and `*normalize.Error` (`Entries`) |
| `ComposableNormalizer` | skipped | compile-time TypeScript types |
| `InferNormalized` | skipped | compile-time TypeScript types |

### Locale formats, currencies and parsers ([details](locale.md))

| Upstream | Status | Go, or why |
|---|---|---|
| `formatNumber` | ported | `locale.FormatNumber` |
| `formatCompactNumber` | ported | `locale.FormatCompactNumber` |
| `formatPercent` | ported | `locale.FormatPercent` |
| `formatCurrency` | ported | `locale.FormatCurrency` |
| `formatUnit` | ported | `locale.FormatUnit` |
| `formatBytes` | ported | `locale.FormatBytes` |
| `getCurrencySymbol` | ported | `locale.CurrencySymbol` |
| `getCurrencyName` | ported | `locale.CurrencyName` |
| `parseLocalizedNumber` | ported | `locale.ParseNumber` |
| `parseLocalizedPercent` | ported | `locale.ParsePercent` |
| `parseLocalizedCurrency` | ported | `locale.ParseCurrency` |
| `formatDuration` | ported | `locale.FormatDuration` |
| `parseDuration` | ported | `locale.ParseDuration` |
| `formatDate` | ported | `locale.FormatDate` |
| `formatRelativeTime` | ported | `locale.FormatRelativeTime` |
| `formatInTimeZone` | ported | `locale.FormatInTimeZone` |
| `getTimeZoneName` | ported | `locale.TimeZoneName` |
| `isValidDate` | ported | `locale.IsValidDate` |
| `parseBytes` | ported | `locale.ParseBytes`, `locale.ParseBytesBig` |
| `getCountryCurrencies` | ported | `locale.CountryCurrencies` |
| `CompactNumberOptions` | ported | `locale.Options` |
| `CurrencyFormatOptions` | ported | `locale.Options` |
| `PercentFormatOptions` | ported | `locale.Options` |
| `UnitFormatOptions` | ported | `locale.Options` |
| `BytesFormatOptions` | ported | `locale.BytesOptions` |
| `ParseBytesOptions` | replaced | choose `ParseBytes` or `ParseBytesBig` |
| `LocalizedNumberOptions` | replaced | the `locale` argument of the parser |
| `LocalizedPercentOptions` | replaced | the `locale` argument of the parser |
| `LocalizedCurrencyOptions` | ported | `locale.CurrencyInput` |
| `DurationOptions` | replaced | the `maxUnits` argument of `locale.FormatDuration` |
| `FormatDateOptions` | ported | `locale.DateOptions` |
| `RelativeTimeOptions` | ported | `locale.RelativeOptions` |
| `FormatLocale` | replaced | `string` |
| `TimeZoneNameStyle` | replaced | `string` |
| `DateInput` | replaced | `time.Time` |
| `DateFnsLikeLocale` | skipped | a date-fns locale object is a JavaScript value |

### Dates ([details](dates.md))

| Upstream | Status | Go, or why |
|---|---|---|
| `parseISO` | ported | `date.ParseISO` |
| `addDays` | ported | `date.AddDays` |
| `subDays` | ported | `date.SubDays` |
| `addWeeks` | ported | `date.AddWeeks` |
| `subWeeks` | ported | `date.SubWeeks` |
| `addMonths` | ported | `date.AddMonths` |
| `subMonths` | ported | `date.SubMonths` |
| `addYears` | ported | `date.AddYears` |
| `subYears` | ported | `date.SubYears` |
| `startOfDay` | ported | `date.StartOfDay` |
| `endOfDay` | ported | `date.EndOfDay` |
| `startOfWeek` | ported | `date.StartOfWeek` |
| `endOfWeek` | ported | `date.EndOfWeek` |
| `startOfISOWeek` | ported | `date.StartOfISOWeek` |
| `endOfISOWeek` | ported | `date.EndOfISOWeek` |
| `startOfMonth` | ported | `date.StartOfMonth` |
| `endOfMonth` | ported | `date.EndOfMonth` |
| `startOfYear` | ported | `date.StartOfYear` |
| `endOfYear` | ported | `date.EndOfYear` |
| `differenceInCalendarDays` | ported | `date.DifferenceInCalendarDays` |
| `differenceInDays` | ported | `date.DifferenceInDays` |
| `differenceInCalendarMonths` | ported | `date.DifferenceInCalendarMonths` |
| `differenceInMonths` | ported | `date.DifferenceInMonths` |
| `differenceInYears` | ported | `date.DifferenceInYears` |
| `isSameDay` | ported | `date.IsSameDay` |
| `isSameMonth` | ported | `date.IsSameMonth` |
| `isSameYear` | ported | `date.IsSameYear` |
| `isToday` | ported | `date.IsToday` |
| `isYesterday` | ported | `date.IsYesterday` |
| `isTomorrow` | ported | `date.IsTomorrow` |
| `getDaysInMonth` | ported | `date.DaysInMonth` |
| `isLeapYear` | ported | `date.IsLeapYear` |
| `isValidCalendarDate` | ported | `date.IsValidCalendarDate` |
| `compareCalendarDates` | ported | `date.CompareCalendarDates` |
| `addCalendarDays` | ported | `date.AddCalendarDays` |
| `subCalendarDays` | ported | `date.SubCalendarDays` |
| `addCalendarMonths` | ported | `date.AddCalendarMonths` |
| `subCalendarMonths` | ported | `date.SubCalendarMonths` |
| `addCalendarYears` | ported | `date.AddCalendarYears` |
| `subCalendarYears` | ported | `date.SubCalendarYears` |
| `differenceInCalendarDateDays` | ported | `date.DifferenceInCalendarDateDays` |
| `DateInterval` | ported | `date.Interval` |
| `isBefore` | replaced | `time.Time.Before`, `.After`, `.Equal` |
| `isAfter` | replaced | `time.Time.Before`, `.After`, `.Equal` |
| `isEqualDate` | replaced | `time.Time.Before`, `.After`, `.Equal` |
| `getDayOfYear` | replaced | `time.Time.YearDay` |
| `isWithinInterval` | ported | `date.Interval.Contains` |
| `clampDate` | ported | `date.Interval.Clamp` |
| `areIntervalsOverlapping` | ported | `date.Interval.Overlaps` |
| `IntervalOverlapOptions` | replaced | the `inclusive` argument of `date.Interval.Overlaps` |
| `eachDayOfInterval` | ported | `date.Interval.Days`, `date.MaxDays` |
| `EachDayOptions` | replaced | the `step` argument of `date.Interval.Days` |
| `WeekOptions` | replaced | a `time.Weekday` argument |
| `DateNowOptions` | replaced | a `now time.Time` argument |
| `CalendarDateInput` | replaced | `string` |
| `CalendarDateResult` | replaced | `string` |
| `BusinessCalendarOptions` | ported | `date.Calendar` |
| `isBusinessDay` | ported | `date.Calendar.IsBusinessDay` |
| `addBusinessDays` | ported | `date.Calendar.AddBusinessDays` |
| `differenceInBusinessDays` | ported | `date.Calendar.DifferenceInBusinessDays` |
| `nextBusinessDay` | ported | `date.Calendar.NextBusinessDay` |
| `previousBusinessDay` | ported | `date.Calendar.PreviousBusinessDay` |
| `listBusinessDays` | ported | `date.Calendar.ListBusinessDays` |
| `parseIsoDuration` | ported | `date.ParseDuration` |
| `formatIsoDuration` | ported | `date.Duration.Format` |
| `IsoDurationParts` | ported | `date.Duration` |

### Time zones ([details](dates.md))

| Upstream | Status | Go, or why |
|---|---|---|
| `utcToZonedParts` | ported | `timezone.UTCToZonedParts` |
| `zonedTimeToUtc` | ported | `timezone.ZonedTimeToUTC` |
| `isTimeZone` | ported | `timezone.IsTimeZone` |
| `getTimeZoneOffset` | ported | `timezone.Offset` |
| `startOfDayInTimeZone` | ported | `timezone.StartOfDay` |
| `endOfDayInTimeZone` | ported | `timezone.EndOfDay` |
| `toCalendarDateInTimeZone` | ported | `timezone.CalendarDate` |
| `ZonedDateTimeParts` | ported | `timezone.Parts` |
| `ZonedWallTimeParts` | ported | `timezone.Wall` |
| `TimeZoneDisambiguation` | ported | `timezone.Disambiguation` |
| `ZonedWallTimeInput` | ported | `timezone.Wall`, `timezone.ParseWall` |
| `ZonedTimeToUtcOptions` | replaced | a `timezone.Disambiguation` argument |
| `TimeZoneOffsetUnit` | replaced | `timezone.Offset` returns a `time.Duration`: divide for a unit, negate for `native` |
| `TimeZoneOffsetDirection` | replaced | `timezone.Offset` returns a `time.Duration`: divide for a unit, negate for `native` |
| `TimeZoneOffsetOptions` | replaced | `timezone.Offset` returns a `time.Duration`: divide for a unit, negate for `native` |

### Security, redaction and CSV ([details](data.md))

| Upstream | Status | Go, or why |
|---|---|---|
| `isSafeRedirectUrl` | ported | `security.IsSafeRedirectURL` |
| `getSafeRedirectTarget` | ported | `security.SafeRedirectTarget` |
| `SafeRedirectOptions` | ported | `security.RedirectOptions` |
| `sanitizeUrlForLogging` | ported | `security.SanitizeURLForLogging` |
| `UrlLoggingOptions` | ported | `security.LogOptions` |
| `sanitizeFilename` | ported | `security.SanitizeFilename` |
| `SanitizeFilenameOptions` | ported | `security.FilenameOptions` |
| `isSafeRelativePath` | ported | `security.IsSafeRelativePath` |
| `redactSensitiveFields` | ported | `redact.Fields` |
| `RedactionOptions` | ported | `redact.Options` |
| `Redacted` | skipped | TypeScript type; `redact.Fields` returns `any` |
| `escapeCsvCell` | ported | `csv.EscapeCell` |
| `formatCsvRow` | ported | `csv.FormatRow` |
| `CsvOptions` | ported | `csv.Options` |
| `ParseCsvOptions` | ported | `csv.ParseOptions` |
| `parseCsv` | ported | `csv.Parse`, `csv.ParseRecords` |

### Crypto ([details](data.md))

| Upstream | Status | Go, or why |
|---|---|---|
| `verifyHmacSha256` | ported | `secrets.VerifyHMACSHA256` |
| `VerifyHmacOptions` | ported | `secrets.HMACOptions` |
| `generateToken` | ported | `secrets.Token` |
| `GenerateTokenOptions` | replaced | arguments of `secrets.Token` |
| `BinaryEncoding` | ported | `secrets.Encoding` |
| `sha256` | replaced | `crypto/sha256.Sum256` with `encoding/hex` or `base64` |
| `DigestOptions` | replaced | `crypto/sha256.Sum256` with `encoding/hex` or `base64` |
| `hmacSha256` | replaced | `crypto/hmac.New(sha256.New, key)` |
| `encodeBase64Url` | replaced | `base64.RawURLEncoding` (`.Strict()` to decode) |
| `decodeBase64Url` | replaced | `base64.RawURLEncoding` (`.Strict()` to decode) |
| `generateUuidV7` | replaced | `uuid.NewV7()`; **takes no explicit timestamp** |
| `UuidV7Options` | replaced | `uuid.NewV7()`; **takes no explicit timestamp** |
| `constantTimeEqual` | replaced | `crypto/subtle.ConstantTimeCompare`, `crypto/hmac.Equal` |

### Object ([details](data.md))

| Upstream | Status | Go, or why |
|---|---|---|
| `deepClone` | ported | `object.Clone` |
| `deepMerge` | ported | `object.DeepMerge` |
| `deepEqual` | ported | `object.Equal` |
| `isEmpty` | ported | `object.IsEmpty` |
| `pick` | ported | `object.Pick` |
| `pickBy` | ported | `object.PickBy` |
| `omit` | ported | `object.Omit` |
| `mapValues` | ported | `object.MapValues` |
| `getByPath` | ported | `object.Get` |
| `hasByPath` | ported | `object.Has` |
| `setByPath` | ported | `object.Set` |
| `deleteByPath` | ported | `object.Delete` |
| `flattenObject` | ported | `object.Flatten` |
| `FlattenObjectOptions` | ported | `object.FlattenOptions` |
| `unflattenObject` | ported | `object.Unflatten` |
| `UnflattenObjectOptions` | ported | `object.UnflattenOptions` |
| `diffObjects` | ported | `object.Diff` |
| `ObjectDiffEntry` | ported | `object.Change` |
| `DiffObjectsOptions` | ported | `object.DiffOptions` |
| `mergeObjects` | replaced | `maps.Clone` then `maps.Copy` |
| `isPlainObject` | replaced | the type assertion `v.(map[string]any)` |
| `omitBy` | replaced | `maps.DeleteFunc` on a `maps.Clone` |

### Query and JSON ([details](data.md))

| Upstream | Status | Go, or why |
|---|---|---|
| `buildQueryString` | ported | `query.Build` |
| `QueryValue` | ported | `query.Field` |
| `parseQueryString` | ported | `query.Parse` |
| `ParsedQuery` | replaced | `map[string][]string` |
| `safeJsonParse` | ported | `jsonsafe.Parse` |
| `SafeJsonParseOptions` | ported | `jsonsafe.Options` |
| `SafeJsonResult` | replaced | `(any, error)` |
| `safeJsonStringify` | skipped | `json.Marshal` / `MarshalIndent` and a `len` check; **the bytes differ** |
| `SafeJsonStringifyOptions` | skipped | `json.Marshal` / `MarshalIndent` and a `len` check; **the bytes differ** |

### Errors and results ([details](data.md))

| Upstream | Status | Go, or why |
|---|---|---|
| `serializeError` | skipped | `err.Error()`, `errors.Unwrap`, `log/slog`; **no equivalent output** |
| `SerializeErrorOptions` | skipped | `err.Error()`, `errors.Unwrap`, `log/slog`; **no equivalent output** |
| `SerializedError` | skipped | `err.Error()`, `errors.Unwrap`, `log/slog`; **no equivalent output** |
| `trySync` | skipped | Go returns errors |
| `tryAsync` | skipped | Go returns errors |
| `TryResult` | skipped | Go returns errors |
| `hasErrorCode` | replaced | `errors.Is` with the sentinels of `errs` |
| `getErrorCode` | replaced | `errors.Is` with the sentinels of `errs` |
| `NumericTypeError` | replaced | `errors.Is` with the sentinels of `errs` |
| `NumericRangeError` | replaced | `errors.Is` with the sentinels of `errs` |
| `CodedError` | replaced | `errors.Is` with the sentinels of `errs` |
| `NumericErrorCode` | replaced | the sentinels of `errs` (`errs.ByCode` maps a code to one) |
| `PreciseKitErrorCode` | replaced | the sentinels of `errs` (`errs.ByCode` maps a code to one) |
| `getErrorArgument` | skipped | errors name the argument in their text only |

### Arrays and algorithms ([details](data.md))

| Upstream | Status | Go, or why |
|---|---|---|
| `unique` | ported | `collection.Unique` |
| `difference` | ported | `collection.Difference` |
| `intersection` | ported | `collection.Intersection` |
| `union` | ported | `collection.Union` |
| `partition` | ported | `collection.Partition` |
| `findIndexes` | ported | `collection.FindIndexes` |
| `countBy` | ported | `collection.CountBy` |
| `keyBy` | ported | `collection.KeyBy` |
| `groupBy` | ported | `collection.GroupBy` |
| `zip` | ported | `collection.Zip` |
| `flattenDeep` | ported | `collection.FlattenDeep` |
| `range` | ported | `collection.Range` |
| `compact` | replaced | `slices.DeleteFunc` on a `slices.Clone` |
| `compactNullish` | replaced | `slices.DeleteFunc` on a `slices.Clone` |
| `filterBy` | replaced | `slices.DeleteFunc` on a `slices.Clone` |
| `chunk` | replaced | `slices.Chunk` |
| `flatten` | replaced | `slices.Concat` |
| `shuffle` | replaced | `math/rand/v2` `Shuffle`, `IntN` (another random stream) |
| `sample` | replaced | `math/rand/v2` `Shuffle`, `IntN` (another random stream) |
| `sort` | replaced | `slices.SortStableFunc` with `cmp` |
| `sortBy` | replaced | `slices.SortStableFunc` with `cmp` |
| `enumerate` | replaced | `range` and slicing |
| `take` | replaced | `range` and slicing |
| `drop` | replaced | `range` and slicing |
| `first` | replaced | `range` and slicing |
| `last` | replaced | `range` and slicing |
| `findMin` | replaced | `slices.Min`, `slices.Max`, `MinFunc`, `MaxFunc`; panic on empty |
| `findMax` | replaced | `slices.Min`, `slices.Max`, `MinFunc`, `MaxFunc`; panic on empty |
| `minBy` | replaced | `slices.Min`, `slices.Max`, `MinFunc`, `MaxFunc`; panic on empty |
| `maxBy` | replaced | `slices.Min`, `slices.Max`, `MinFunc`, `MaxFunc`; panic on empty |
| `sumBy` | replaced | map with a loop, then `numeric.Sum` |
| `quickSort` | replaced | `slices.Sort`, `slices.SortStableFunc` |
| `mergeSort` | replaced | `slices.Sort`, `slices.SortStableFunc` |
| `insertionSort` | replaced | `slices.Sort`, `slices.SortStableFunc` |
| `selectionSort` | replaced | `slices.Sort`, `slices.SortStableFunc` |
| `bubbleSort` | replaced | `slices.Sort`, `slices.SortStableFunc` |
| `heapSort` | replaced | `slices.Sort`, `slices.SortStableFunc` |
| `countingSort` | replaced | `slices.Sort`, `slices.SortStableFunc` |
| `radixSort` | replaced | `slices.Sort`, `slices.SortStableFunc` |
| `binarySearch` | replaced | `slices.BinarySearch` |
| `linearSearch` | replaced | `slices.Index` |
| `Comparator` | replaced | a `func(a, b T) int`, as `slices.SortFunc` takes |
| `KeySelector` | replaced | a `func(T) K` |

### Async ([details](async.md))

| Upstream | Status | Go, or why |
|---|---|---|
| `wait` | ported | `timing.Wait` |
| `withTimeout` | ported | `timing.Timeout` |
| `WithTimeoutOptions` | replaced | arguments of `timing.Timeout`; `message` skipped: wrap `errs.ErrTimeout` |
| `debounce` | ported | `timing.NewDebouncer` |
| `DebounceOptions` | ported | `timing.DebounceOptions`, `timing.DefaultDebounceOptions` |
| `Debounced` | ported | `timing.Debouncer` |
| `throttle` | ported | `timing.NewThrottler` |
| `ThrottleOptions` | ported | `timing.ThrottleOptions`, `timing.DefaultThrottleOptions` |
| `Throttled` | ported | `timing.Throttler` |
| `withRetry` | ported | `retry.Do` |
| `WithRetryParameters` | ported | `retry.Options`, `retry.Defaults`, `retry.Fixed`, `retry.Delay` |
| `WithRetryOptions` | ported | `retry.Options`, `retry.Defaults`, `retry.Fixed`, `retry.Delay` |
| `createBackoffDelay` | ported | `retry.NewBackoff` |
| `BackoffDelayOptions` | ported | `retry.Backoff`, `retry.DefaultBackoff`, `retry.Jitter` |
| `memoize` | ported | `memo.NewCache`; the caller passes the key |
| `MemoizeOptions` | replaced | arguments of `memo.NewCache`; `resolver` skipped |
| `Memoized` | ported | `memo.Cache` |
| `once` | replaced | `sync.OnceValue` |
| `getAbortError` | replaced | `context.Cause` |
| `isAbortError` | replaced | `errors.Is(err, context.Canceled)` |
| `ErrorType` | skipped | Go has `error` |
| `AbortErrorType` | skipped | Go has `error` |
| `WithRetryErrorType` | skipped | Go has `error` |
| `mapConcurrent` | ported | `parallel.Map` |
| `mapSettledConcurrent` | ported | `parallel.MapSettled` |
| `batchAsync` | ported | `parallel.Batch` |
| `ConcurrentOptions` | replaced | the `concurrency` argument |
| `BatchAsyncOptions` | replaced | the `concurrency` argument |
| `createConcurrencyLimiter` | ported | `limit.NewConcurrency` |
| `ConcurrencyLimiter` | ported | `limit.Concurrency` |
| `createRateLimiter` | ported | `limit.NewRate` |
| `RateLimiterOptions` | ported | `limit.RateOptions` |
| `RateLimiter` | ported | `limit.Rate` |
| `createTokenBucket` | ported | `limit.NewBucket` |
| `TokenBucketOptions` | ported | `limit.BucketOptions` |
| `TokenBucket` | ported | `limit.Bucket` |
| `ConcurrencyLimitOptions` | replaced | the argument of `limit.NewConcurrency` |
| `RateLimitCallOptions` | replaced | the `context.Context` of `limit.Rate.Do` |
| `TokenBucketCallOptions` | replaced | the arguments of `limit.Bucket.Do` |
| `dedupeAsync` | ported | `memo.Group`; the caller passes the key |
| `DedupeAsyncOptions` | skipped | `key`: the caller passes it |
| `DedupedAsync` | ported | `memo.Group` |
| `memoizeAsync` | ported | `memo.NewAsyncCache` |
| `MemoizeAsyncOptions` | replaced | arguments of `memo.NewAsyncCache`, `memo.Unbounded`, `memo.Forever` |
| `MemoizedAsync` | ported | `memo.AsyncCache` |
| `pollUntil` | ported | `poll.Until` |
| `PollUntilOptions` | ported | `poll.Options`, `poll.Defaults` |
| `PollContext` | replaced | arguments of the polled operation |
| `createCircuitBreaker` | ported | `breaker.New` |
| `CircuitBreakerOptions` | ported | `breaker.Options` |
| `CircuitBreakerSnapshot` | ported | `breaker.Snapshot` |
| `CircuitBreakerState` | ported | `breaker.State` |
| `CircuitBreaker` | ported | `breaker.Breaker` |
| `CircuitBreakerCallOptions` | replaced | the arguments of `breaker.Breaker.Do` |
| `withFallback` | ported | `retry.Fallback` |
| `WithFallbackOptions` | ported | `retry.FallbackOptions` |
| `mapAsyncIterable` | ported | `stream.Map`, `stream.MapUnordered` |
| `MapAsyncIterableOptions` | replaced | arguments of `stream.Map` |
| `batchAsyncIterable` | ported | `stream.Batch` |
| `BatchAsyncIterableOptions` | replaced | arguments of `stream.Batch` |

### Runtime detection ([details](async.md))

| Upstream | Status | Go, or why |
|---|---|---|
| `isBrowser` | skipped | tells JavaScript hosts apart |
| `hasDOM` | skipped | tells JavaScript hosts apart |
| `isWebWorker` | skipped | tells JavaScript hosts apart |
| `isNode` | skipped | tells JavaScript hosts apart |
| `isClient` | skipped | tells JavaScript hosts apart |
| `isServer` | skipped | tells JavaScript hosts apart |
