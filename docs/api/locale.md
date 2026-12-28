# API map: locale

Source: precisekit 1.3.3, `modules/locale`, `modules/formatter/{number,currency,country-currencies,date,date-core,index}.ts`,
`utils/{intl,intl-cache,date-format}.ts`, and the date and zone formatting of `modules/date` and `modules/timezone`.
Go package `locale`.

The text is what `Intl` of Node 26.15.1 produces (ICU 78.3, CLDR 48.0), written by
`locale/gen` as one data file per distinct locale. Locales are every language, script, region and variant
tag that Node has data for (`Supported` lists them), in any letter case. Every other tag is
`errs.ErrInvalidArgValue`. Numbers go in and come out as `decimal.Decimal`; the locale is an
argument or an option field.

## Loading, network access and offline use

`en-US`, `de-DE` and `th-TH` are built into the binary; they never touch the disk or the
network. So are locales whose data is identical to one of theirs. The data of any other
locale is read on its first use:

1. from `precisekit-go/` in [`os.UserCacheDir`](https://pkg.go.dev/os#UserCacheDir), else
2. by an HTTPS `GET` from `raw.githubusercontent.com/andreyors/precisekit-go`, at a git tag
   fixed in this version of the module, after which it is cached.

The binary holds the SHA-256 of every data file. Other bytes are refused, a damaged cache entry
is downloaded again, and a cache that cannot be written is skipped. A download is limited in
size and takes at most 30 seconds. Callers that need the same file at once share one download,
and a failure is not remembered: the next call tries again.

The first use of a locale therefore can block and can fail. `Load(ctx, tags...)` does it ahead
of time, at start-up for example, with a context of your own; the formatting functions take
none. `Load` fetches up to 16 locales at a time. It reports the first tag, in argument order,
that fails; after a failure it starts no further tag and cancels the context of the fetches for
later ones, and it returns when all of them have ended. Some later tags may have been loaded all
the same. Data that cannot be obtained is `ErrDataUnavailable`, which wraps the cause:

```go
if err := locale.Load(ctx, "fr-FR", "ja-JP"); errors.Is(err, locale.ErrDataUnavailable) {
	// offline, a proxy in the way, ...
}
```

`SetSource` replaces the download, and the cache with it. A source gets the name of a file in
the [`localedata`](../../localedata) directory, which several locales may share; its bytes are
checked like downloaded ones, so take them from the tag of your version. A source must be safe
to call from several goroutines: one `Load` calls it concurrently, too. `SetSource(nil)`
restores the download. To stay off the network, copy the data files, `*.json.gz`, into a
`localedata` directory of your program and embed them. Leave the directory's `go.mod` behind:
`go:embed` refuses the files of another module.

```go
//go:embed localedata/*.json.gz
var files embed.FS

locale.SetSource(func(_ context.Context, name string) ([]byte, error) {
	return files.ReadFile("localedata/" + name)
})
```

A source that only returns an error keeps the package to the built-in locales.

Data once read stays in memory until the next `SetSource`: all 950 locales together take about
260 MiB. A server that takes tags from its users can grow to that, so check them against a list
of your own if that is too much.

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

## Numbers in other locales

Number, money, unit and size formats, the localized parsers and the plural rules work from the
data of each locale Node knows, including its digits, grouping, signs and bidi marks.
`locale/gen/numbers.mjs` reads the data from `Intl`; `scripts/record/numbers.mjs` records 100
calls for every language tag and differing region, and Go gives the same result for all of them.

Outside those samples random cross-checks found differences:

- ICU defects, not reproduced: `ccp` scientific notation holds U+FFFD, and a currency name with
  a compact or scientific number in `en-DE` or `en-BE` moves or repeats a digit (`Caribbean
  guilders4`).
- A few compact numbers, mostly at 1e12 and above or at a rounding edge, differ in a plural
  form, a space or a bidi mark (seen in `am`, `be`, `he`, `kok`, `pt-AO`, `syr`).
- Some units in `ff-Adlm` at 1e18 take another plural form.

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
- Only the exact tags of `Supported`: aliases such as `iw`, regions that `Intl` answers from a
  parent locale and `-u-` extensions are refused.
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
  of every language tag, 3 of 570,000 read another name than Intl.
- In all four styles of every locale and zone on 17 January and 17 July of 2026 and 2027, none of
  6,353,600 names differs. On the 17th of January, April, July and October of 1972 to 2036, 175
  of 55,787,952 differ: `America/Coyhaique` on 7 April 2024, where a name lasting less than the
  sampling shows loses its city or country suffix, and generic names of `Asia/Gaza`,
  `Asia/Hebron`, `Europe/Moscow`, `Europe/Samara` and `Europe/Simferopol` between 1990 and 1997
  in `ar`, `el` and `fi`, where a zone and the reference zone of a region change clocks apart and
  the suffix is lost or added.
- Every language tag, and every region that writes dates differently, has a few recorded dates,
  relative times and zone names (`locale/testdata/parity/dates.jsonl.gz`), taken between 1975 and 2037
  for zones, years 1 to 3500 for calendars and counts up to 100,000.
- Where Intl threw an error without a precisekit code, the test expects a sentinel chosen from
  the message: a `TypeError` is `ErrInvalidArgType`, a number out of range `ErrOutOfRange`, a
  value not in a list `ErrInvalidArgValue`. A call with several wrong arguments is only
  checked for the combinations recorded.
- The fuzz targets check properties (round trips, bounds, wrapped errors). They do not compare
  with Node, which only the recordings do.
