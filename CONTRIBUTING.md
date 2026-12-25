# Contributing

Run `scripts/check` (gofmt, `go vet`, no other modules, race tests) before you send a change.
The module has no dependencies, in the code or in the tests.

## Commits

A behaviour change takes two commits: a `test:` commit with a test that fails on the code as
it is, then a `fix:` or `feat:` commit that makes it pass. `scripts/verify-red-green main`
checks this for the commits of a branch. `test(property):` and `test(mutation):` commits add
tests to finished code and are skipped.

## Parity recordings

Results of the original are recorded in `*/testdata/parity` by `scripts/record/<name>.mjs`.
Recording needs Node and a built clone of precisekit 1.3.3 (`6867b6a`):

```sh
PRECISEKIT=/path/to/precisekit node scripts/record/<name>.mjs
```

`data.mjs` also takes a package name. An intended difference from upstream gets a narrow,
named and counted exclusion in the parity test, and a line in the package's page under
[docs/api](docs/api/README.md).

## Mutation testing

`go run ./internal/tools/mutate ./money` tests one package. The tool runs on Unix only.
Survivors that no test can catch are listed in
[survivors.md](internal/tools/mutate/survivors.md).
