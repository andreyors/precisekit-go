# Changelog

## Unreleased

- `locale.Load` fetches up to 16 locales at a time instead of one by one: with 200 ms added to
  every data file, 20 locales take 0.4 s instead of 4 s. The error is still that of the first
  failing tag. A source set with `SetSource` is now called concurrently by a single `Load`; after
  a failure, some tags behind the failed one may have been fetched.
- Small results no longer keep large storage alive: short names and values that `query.Parse`
  reads from a long query, names that `security.SanitizeFilename` shortens or trims, and the
  `csv.Parse` row after a very wide one.
- Faster, with the same results: long input to `decimal.Parse` and `numeric.SafeToBigInt` (600,000
  digits now take a fifth of the time and under 1% of the memory), long `Decimal.String`,
  `validate.IsUUID` and `IsEmail`, `locale.CurrencySymbol`, `date.ParseISO`, and `text` functions on
  ASCII and Latin text.

## v0.2.0 (2026-12-26)

`locale` knows every locale that Node 26.15.1 has data for, not only `en-US`, `vi-VN` and
`th-TH`. Details and the remaining differences are in [docs/api/locale.md](docs/api/locale.md).

- `en-US`, `de-DE` and `th-TH` are built in. **Breaking:** every other locale, `vi-VN` included,
  is now downloaded from this repository on first use, checked against a SHA-256 that the binary
  holds, and cached. Offline programs call `locale.SetSource`.
- New: `locale.Load`, `locale.SetSource`, `locale.Source` and `locale.ErrDataUnavailable`.
  `locale.Supported` lists all locales.
- Numbers, currencies, units, plural rules, parsers, dates, relative times and zone names follow
  `Intl` for each locale, with its digits, grouping and calendar.
- Faster, with fewer allocations, across the library; loaded locale data takes less memory.
  - An open breaker returns one shared error value per reason. Its message and `errors.Is` are
    unchanged.
  - A debouncer with a call pending from outside a `testing/synctest` bubble does not move to the
    bubble's fake clock.

## v0.1.0 (2026-12-25)

First release: a Go port of [precisekit](https://github.com/PhanHoangQuocTu/precisekit) 1.3.3
(commit `6867b6a`). [docs/api](docs/api/README.md) maps each upstream export to Go and lists
the fixed upstream bugs, the differences and the size limits.
