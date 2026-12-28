# Contributing

Run `scripts/check` (gofmt, `go vet`, no other modules, race tests) before you send a change.
The module has no dependencies, in the code or in the tests.

## Commits

A behaviour change takes two commits: a `test:` commit with a test that fails on the code as
it is, then a `fix:` or `feat:` commit that makes it pass. `scripts/verify-red-green main`
checks this for the commits of a branch. `test(property):`, `test(mutation):` and
`test(guard):` commits add tests to finished code and are skipped.

## CI

Besides `scripts/check`, CI runs the tests on 386, macOS and Windows, runs every benchmark
once and, on a pull request, `scripts/verify-red-green` against its base. Every week it fuzzes
all targets; `FUZZTIME=1m scripts/fuzz ./money` does the same for one package. A failing input
is uploaded as an artifact of the run: add it to `testdata/fuzz` with the fix.

## Allocation limits

Hot paths have a benchmark in `bench_test.go` and a limit in `alloc_test.go`, checked by
`TestAllocs...` tests through [internal/alloctest](internal/alloctest/alloctest.go). When a
change lowers what a call allocates, lower its limit with it; raising one needs a reason in the
commit.

## Parity recordings

Results of the original are recorded in `*/testdata/parity` by `scripts/record/<name>.mjs`.
Recording needs Node and a built clone of precisekit 1.3.3 (`6867b6a`):

```sh
PRECISEKIT=/path/to/precisekit node scripts/record/<name>.mjs
```

`data.mjs` also takes a package name. An intended difference from upstream gets a narrow,
named and counted exclusion in the parity test, and a line in the package's page under
[docs/api](docs/api/README.md).

## Locale data

`locale/gen` writes the data from the `Intl` of Node 26.15.1 (with full ICU):

```sh
cd locale/gen && node pack.mjs
```

It writes the built-in locales to `locale/internal/store/builtin` and, as Go values that need no
decoding, to `locale/internal/store/builtin.go` (`go run ./static` rewrites that file alone; a test
fails when the two differ). Every other locale goes to
`localedata` (a module of its own, so that the data is not part of the module that users
download) and the index of file names and SHA-256 sums to `locale/internal/store/index.go`.
Locales with identical data share a file. `node pack.mjs <dir> <tag>...` writes single files
for tests, and `node tags.mjs` lists the tags.

A released binary downloads `localedata` at the git tag `dataTag` of
`locale/internal/store/source.go`. **Push that tag, on the commit that holds the data, before
you release the module**: without it every download fails. A pushed tag never moves. When the
data changes, give `dataTag` a new name; CI fails when the data differs from that of a pushed
`dataTag`. Before you tag a release, run `scripts/check-data-tag --release`; CI repeats it on
the `v*` tag.

## Mutation testing

`go run ./internal/tools/mutate ./money` tests one package. The tool runs on Unix only.
Survivors that no test can catch are listed in
[survivors.md](internal/tools/mutate/survivors.md).
