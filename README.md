# precisekit-go

A standard-library Go port of [precisekit](https://github.com/PhanHoangQuocTu/precisekit) 1.3.3
(commit `6867b6a`): exact decimals and money, locale formats and parsers, calendar and
time-zone arithmetic, safe handling of untrusted data, and async building blocks.

The goal is the same result for the same input as the original, its bugs included. The API is
ordinary Go: typed values, returned errors, `context` and iterators. There are no
dependencies, in the code or in the tests.

Read [docs/api](docs/api/README.md) before relying on it: it maps every upstream export to its
Go counterpart and lists the differences, the upstream bugs that were kept, the inputs that
are expensive to process, and what was not tested.

## Install

Go 1.27 or later. The module is not published yet, so point your module at a local checkout:

```sh
go mod edit -require=github.com/andreyors/precisekit-go@v0.0.0
go mod edit -replace=github.com/andreyors/precisekit-go=/path/to/precisekit-go
```

## Packages

| Package | What it does |
|---|---|
| `decimal`, `numeric` | Exact decimals, rounding, statistics, integer functions |
| `money` | Arithmetic, allocation, tax, discounts, interest and loans in one currency |
| `locale` | Format and parse numbers, currencies, bytes, durations and dates |
| `date`, `timezone` | Calendar dates, business days, ISO durations, zone conversion |
| `text`, `validate`, `normalize` | Case and cleaning, validators, normalising untrusted records |
| `security`, `redact`, `csv`, `secrets` | Safe URLs and paths, redaction, CSV, tokens and HMAC |
| `object`, `collection`, `query`, `jsonsafe` | JSON-like values, set functions, query strings, JSON |
| `retry`, `timing`, `limit`, `breaker`, `memo`, `parallel`, `poll`, `stream` | Async control |
| `errs` | One sentinel error per upstream error code; test with `errors.Is` |

## Examples

These are [example_test.go](example_test.go), so `go test` compiles and runs them.

Exact decimals, where `float64` would print `0.30000000000000004`:

```go
a, _ := decimal.Parse("0.1")
b, _ := decimal.Parse("0.2")
sum, err := a.Add(b) // 0.3
```

Money that adds up, and errors you can test for:

```go
total, _ := decimal.Parse("100")
usd := money.Options{Currency: "USD"}
parts, err := money.Split(total, 3, usd) // [33.34 33.33 33.33]

_, err = money.Split(total, 0, usd) // errors.Is(err, errs.ErrOutOfRange)
```

Locales:

```go
amount, err := locale.ParseNumber("1.234.567,5", "vi-VN")
text, err := locale.FormatCurrency(amount, "USD", "en-US", locale.Options{}) // $1,234,567.50
```

Untrusted redirect targets:

```go
target, err := security.SafeRedirectTarget("https://evil.example/", "/home", security.RedirectOptions{}) // /home
```

Retries:

```go
options := retry.Defaults() // two retries, 100 ms apart
value, err := retry.Do(ctx, options, func(ctx context.Context) (string, error) {
	return fetch(ctx)
})
```

Handle every error in real code; the snippets drop some to stay short.

## Locales and time zones

Only `en-US`, `vi-VN` and `th-TH` are supported, in any letter case. Every other locale is an
error. An empty `Locale` field in an options struct means `en-US`; functions that take the
locale as an argument reject `""`.

Time zones come from the operating system's database. A program for a host without one has to
`import _ "time/tzdata"` or be built with `-tags timetzdata`.

## Checks

```sh
scripts/check                              # gofmt, go vet, no other modules, race tests
scripts/verify-red-green 48a7278           # every test commit failed before its feature commit
go run ./internal/tools/mutate ./money     # mutation testing of one package
go test -run=NONE -fuzz='^FuzzSplit$' -fuzztime=60s ./money
```

Parity results recorded from the original are plain files in `*/testdata/parity`, so the tests
need neither Node nor the original. Recording them again needs both, with the original built:
`PRECISEKIT=/path/to/precisekit node scripts/record/<name>.mjs` (`data.mjs` also takes a package name).

## Licence

MIT; see [LICENSE](LICENSE). This is a port of precisekit, copyright (c) 2026 Phan Hoàng Quốc
Tú (PhanHoangQuocTu), also under the MIT licence.
