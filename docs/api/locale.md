# API map: locale

Source: precisekit 1.3.3, `modules/locale`, `modules/formatter/{number,currency,country-currencies,date,date-core,index}.ts`,
`utils/{intl,intl-cache,date-format}.ts`, and the date and zone formatting of `modules/date` and `modules/timezone`.
Go package `locale`.

The text is what `Intl` of Node 26.15.1 produces (ICU 78.3, CLDR 48.0), generated into
`locale/internal/data` by `locale/gen`. Locales are `en-US`, `vi-VN` and `th-TH`, in any letter
case. Every other tag is `errs.ErrInvalidArgValue`. Numbers go in and come out as
`decimal.Decimal`; the locale is an argument or an option field.

## Number formats

| Upstream | Go | Notes |
|---|---|---|
| `formatNumber` | `FormatNumber` | |
| `formatCompactNumber`, `CompactNumberOptions` | `FormatCompactNumber`, `Options` | |
| `formatPercent`, `PercentFormatOptions` | `FormatPercent`, `Options` | |
| `formatCurrency`, `CurrencyFormatOptions` | `FormatCurrency`, `Options` | contradictory options are refused, see below |
| `formatUnit`, `UnitFormatOptions` | `FormatUnit`, `Options` | |
| `formatBytes`, `BytesFormatOptions` | `FormatBytes`, `BytesOptions` | |
| `parseBytes`, `ParseBytesOptions` | `ParseBytes`, `ParseBytesBig` | the `bigint` option is the second function |
| `normalizeCurrency` | `NormalizeCurrency` | |

## Currencies

| Upstream | Go | Notes |
|---|---|---|
| `getCountryCurrencies`, `getCountryCurrencyCodes` | `CountryCurrencies` | |
| `getCurrencySymbol` | `CurrencySymbol` | |
| `getCurrencyName` | `CurrencyName` | |
| `isSupportedCurrency` | `IsSupportedCurrency` | |
| none | `CurrencyDigits` | new: the decimals `Intl` shows, used by `money` |

A money formatter needs `NormalizeCurrency`, `IsSupportedCurrency`, `CurrencyDigits` and
`FormatCurrency`.

## Parsers

| Upstream | Go | Notes |
|---|---|---|
| `parseLocalizedNumber`, `LocalizedNumberOptions` | `ParseNumber(text, locale)` | returns a `Decimal` |
| `parseLocalizedPercent`, `LocalizedPercentOptions` | `ParsePercent(text, locale)` | returns a `Decimal` |
| `parseLocalizedCurrency`, `LocalizedCurrencyOptions` | `ParseCurrency`, `CurrencyInput` | returns a `Decimal` |
| `NumericTypeError`, `NumericRangeError`, `NumericErrorCode`, `PreciseKitErrorCode`, `hasErrorCode`, `getErrorCode`, `getErrorArgument` (re-exports) | replaced: `errs` sentinels and `errors.Is` | |

## Durations, dates and zones

| Upstream | Go | Notes |
|---|---|---|
| `formatDuration`, `DurationOptions` | `FormatDuration(d, maxUnits)` | takes a `time.Duration`; 0 keeps every unit |
| `parseDuration` | `ParseDuration` | returns a `time.Duration` |
| `isValidDate` | `IsValidDate` | takes a `time.Time`: true inside the range JavaScript can hold |
| `formatDate`, `FormatDateOptions`, `TokenFormatOptions` | `FormatDate`, `DateOptions` | |
| `formatRelativeTime`, `RelativeTimeOptions` | `FormatRelativeTime(t, now, RelativeOptions)` | |
| `getTimeZoneName`, `TimeZoneNameStyle` | `TimeZoneName` | |
| `formatInTimeZone` | `FormatInTimeZone`, `InZoneOptions` | only `dateStyle` and `timeStyle`, see below |
| `FormatLocale` | a `string` | |
| `DateFnsLikeLocale` | skipped: a date-fns locale object is a JavaScript value | |
| `DateInput` | replaced: `time.Time` | |

## Internal helpers

| Upstream | Go |
|---|---|
| `intl.ts`: `IntlNumber`, `toIntlNumber`, `toCanonicalIntlNumber` | skipped: they prepare input for JavaScript's `Intl` |
| `intl.ts` and `intl-cache.ts`: `getNumberFormat`, `getDateTimeFormat`, `getDisplayNames` | skipped: they cache `Intl` objects; the tables here are static |
| `date-format.ts`: `epochDay`, `Fields`, `localFields`, `shiftedFields`, `formatTokens` | replaced: internal |
| `date-format.ts`: `parseISO` | ported in package `date`: `date.ParseISO` |

`formatter/index.ts` also re-exports the text, case and cleaning functions, which are in
[text](text.md).

## Fixed upstream bugs

- `FormatDate` writes offsets in whole minutes. For a zone on local mean time (before about
  1920) upstream prints a fraction of a minute: `+06:42.06666666666666` for Asia/Bangkok in 1900.
- `FormatDate` writes Gregorian fields, so it names eras and months in the Gregorian calendar
  also where the locale prefers another (`th`, `fa`, ...): `yyyy G` in `th-TH` gives `2026 ค.ศ.`,
  where upstream prints `2026 พ.ศ.`.
- `FormatDate` keeps line breaks of the pattern that are not inside quotes.
- `FormatCurrency` returns `errs.ErrInvalidArgValue` for a `Style` other than `"currency"`, a
  `Currency` other than the argument (letter case aside) or any `Unit`; upstream's types leave
  these out. An empty value, or one that repeats the arguments, is accepted.
- Numbers beyond a float64 are written in full; upstream prints `∞`, and `∞ QB` for bytes.

## Upstream behaviour kept

1. `formatDate` outside `en` and `en-US` translates month, weekday, era and AM/PM names only. Ordinals
   are bare numbers; quarters, `b`, `B` and the `P`/`p` patterns stay English.
2. The localized parsers accept leading zeros (`007`, `0,007`) and `-0`.
3. `formatRelativeTime` with `numeric: "always"` reads a time less than one second in the past
   as `0 seconds ago` and the same distance ahead as `in 0 seconds`.

## Differences from upstream

- `formatInTimeZone` takes only `dateStyle` and `timeStyle`. The other fields of
  `Intl.DateTimeFormatOptions` (`year`, `month: "2-digit"`, `hour12`, `timeZoneName`,
  `calendar`, ...) are not ported.
- `Options` has no `localeMatcher` or `numberingSystem`. `useGrouping: true` and `false` are the
  strings `"always"` and `"false"`.
- Only the three exact tags: regional variants and `-u-` extensions that `Intl` reads are
  refused.
- Inputs are `decimal.Decimal`: `NaN` and the infinities, which `formatNumber` prints, cannot be
  passed. Booleans, `null` and objects are refused by the compiler.
- Inputs are `time.Time`. No defaults from the host: `now` and the zone name are arguments, and
  an empty `DateOptions.TimeZone` means the Location of the time (upstream rejects `""`).
- `FormatDuration` takes `maxUnits` 0 as "every unit"; upstream rejects 0.
- Durations are `time.Duration`, not a number of milliseconds. As upstream, `FormatDuration`
  drops fractions of a millisecond and `ParseDuration` rounds the sum half-up to a whole one
  (`"0.4ms"` is 0, `"0.5ms"` is 1ms). Text beyond a `time.Duration` (about 292 years) is
  `errs.ErrOutOfRange`; upstream reads up to 2^53-1 milliseconds.
- The names and symbols are those of the recorded ICU and CLDR, not of the host.
- Near the ends of the JavaScript date range (±8.64e15 ms) upstream `formatDate` prints `NaN`
  fields, such as the week of `-8640000000000000` or every field of `8640000000000000` in
  Asia/Bangkok. `FormatDate` prints the number, or returns `errs.ErrOutOfRange`.
- An ICU carry bug is not ported: `formatNumber` of `9999999999999999` with
  `roundingIncrement: 5` and no fraction digits prints `:0,000,000,000,000,000` upstream and
  `10,000,000,000,000,000` here.

## Size limits

- `ParseBytes` and `ParseBytesBig` refuse a number longer than a `Decimal` reads (above about
  600,000 characters) with `errs.ErrOverflow`, even when it is only leading zeros. Upstream
  reads it.
- `ParseDuration` takes time linear in the length of the text. The rounding is upstream's; the
  cost is not.

## What parity and fuzzing did not cover

- 837 recorded calls are not compared: calls the Go API cannot express (the input types above,
  `maxUnits: 0`, durations beyond a `time.Duration`) and calls that show a difference or a
  fixed bug above.
- Recordings sample the option space; they do not hold every combination of options, currency,
  unit and locale.
- Zone names come from Node's tz 2026e data, sampled every 15 days from 1840 to 2128; a later
  year reads as the year of 2101 to 2128 with the same calendar. Offsets come from Go's database.
- The bounds of zone names are those that a few probe locales show. In a run over random instants
  of every language tag, 72 of 570,000 read another name than Intl: a name that lasted less than
  15 days, or a generic name around a clock change that a zone and the reference zone of the
  region make days apart, where the city or country suffix is lost or added.
- Every language tag, and every region that writes dates differently, has a few recorded dates,
  relative times and zone names (`testdata/parity/dates.jsonl.gz`), taken between 1975 and 2037
  for zones, years 1 to 3500 for calendars and counts up to 100,000. Only the locales whose data
  is in the checkout are compared.
- Where Intl threw an error without a precisekit code, the test expects a sentinel chosen from
  the message: a `TypeError` is `ErrInvalidArgType`, a number out of range `ErrOutOfRange`, a
  value not in a list `ErrInvalidArgValue`. A call with several wrong arguments is only
  checked for the combinations recorded.
- The fuzz targets check properties (round trips, bounds, wrapped errors). They do not compare
  with Node, which only the recordings do.
