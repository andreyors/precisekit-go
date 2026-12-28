# precisekit-go

A standard-library Go port of [precisekit](https://github.com/PhanHoangQuocTu/precisekit) 1.3.3
(commit `6867b6a`): exact decimals and money, locale formats and parsers, calendar and
time-zone arithmetic, safe handling of untrusted data, and async building blocks.

The same input gives the same results as upstream, except the listed fixed bugs, differences
and size limits. The API is ordinary Go: typed values, returned errors, `context` and
iterators. There are no dependencies, in the code or in the tests.

Read [docs/api](docs/api/README.md) before relying on it: it maps every upstream export to its
Go counterpart and lists the fixed upstream bugs, the differences, the size limits and what
was not tested.

## Install

```sh
go get github.com/andreyors/precisekit-go@latest
```

Go 1.27 or later is required, for its Unicode 17 tables. Parity tests are run with Go 1.27.5
as the reference toolchain.

## Stability

The module is at v0: the API can change in breaking ways before v1. That includes limit
constants such as `object.MaxWork`. [CHANGELOG.md](CHANGELOG.md) records the changes.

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

The snippets follow [example_test.go](example_test.go), which `go test` compiles and runs;
they leave out some error handling to stay short. `date`, `decimal`, `limit`, `locale`,
`money`, `retry`, `stream` and `timezone` have further examples in their own
`example_test.go`.

Exact decimals, where `float64` would print `0.30000000000000004`:

```go
a, errA := decimal.Parse("0.1")
b, errB := decimal.Parse("0.2")
sum, err := a.Add(b) // 0.3
```

Money that adds up, and errors you can test for:

```go
price, errPrice := decimal.Parse("19.99")
ratio, errRatio := decimal.Parse("0.08") // tax is a ratio, a discount is in percent

usd, err := money.NewHelper(money.FormatOptions{Options: money.Options{Currency: "USD"}})
line, errLine := usd.Multiply(price, decimal.FromInt(3))
subtotal, errSum := usd.Sum([]decimal.Decimal{line, price})
discount, errDiscount := usd.ApplyDiscount(subtotal, money.Discount{Type: money.Percentage, Value: decimal.FromInt(10)})
tax, errTax := usd.CalculateTax(discount.Final, ratio, money.Exclusive)
total, errTotal := usd.Format(tax.Total)
fmt.Println(tax.Tax.StringFixed(usd.FractionDigits()), total) // 5.76 $77.72

shares, err := usd.Split(tax.Total, 3) // [25.91 25.91 25.9]

_, err = usd.Split(tax.Total, 0) // errors.Is(err, errs.ErrOutOfRange)
```

Locales (`vi-VN` is not built in: its data is downloaded on first use, see
[Locales and time zones](#locales-and-time-zones)):

```go
amount, err := locale.ParseNumber("1.234.567,5", "vi-VN")
text, err := locale.FormatCurrency(amount, "USD", "en-US", locale.Options{}) // $1,234,567.50

_, err = locale.ParseNumber("1,5", "xx-XX") // errors.Is(err, errs.ErrInvalidArgValue)
```

Untrusted redirect targets:

```go
target, err := security.SafeRedirectTarget("https://evil.example/", "/home", security.RedirectOptions{}) // /home
```

Retries:

```go
options := retry.Defaults() // two retries, 100 ms apart
options.Delay = retry.Fixed(0)
calls := 0
value, err := retry.Do(context.Background(), options, func(context.Context) (string, error) {
	if calls++; calls < 3 {
		return "", errors.New("not yet")
	}
	return "done", nil
}) // done
```

## Locales and time zones

Every locale that Node has data for is supported, in any letter case; any other tag is an
error. `en-US`, `de-DE` and `th-TH` are built in. **The data of another locale is downloaded from
this repository on first use** and cached; [docs/api/locale.md](docs/api/locale.md#loading-network-access-and-offline-use)
says how to load it ahead, mirror it or stay offline.

A download has one origin and is not retried, so do not leave it to the first request: call
`locale.Load` at start-up for the locales you use, or give `locale.SetSource` your own copy of
the data.

An empty `Locale` field in an options struct means `en-US`; functions that take the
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

The generated Unicode and CLDR data is under the Unicode License V3; see [NOTICE](NOTICE).

See [CONTRIBUTING.md](CONTRIBUTING.md) to change the code and [SECURITY.md](SECURITY.md) to
report a vulnerability.
