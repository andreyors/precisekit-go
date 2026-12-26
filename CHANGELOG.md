# Changelog

## v0.2.0 (unreleased)

`locale` knows every locale that Node 26.15.1 has data for, not only `en-US`, `vi-VN` and
`th-TH`. Details and the remaining differences are in [docs/api/locale.md](docs/api/locale.md).

- `en-US`, `de-DE` and `th-TH` are built in. **Breaking:** every other locale, `vi-VN` included,
  is now downloaded from this repository on first use, checked against a SHA-256 that the binary
  holds, and cached. Offline programs call `locale.SetSource`.
- New: `locale.Load`, `locale.SetSource`, `locale.Source` and `locale.ErrDataUnavailable`.
  `locale.Supported` lists all locales.
- Numbers, currencies, units, plural rules, parsers, dates, relative times and zone names follow
  `Intl` for each locale, with its digits, grouping and calendar.

## v0.1.0 (2026-12-25)

First release: a Go port of [precisekit](https://github.com/PhanHoangQuocTu/precisekit) 1.3.3
(commit `6867b6a`). [docs/api](docs/api/README.md) maps each upstream export to Go and lists
the fixed upstream bugs, the differences and the size limits.
