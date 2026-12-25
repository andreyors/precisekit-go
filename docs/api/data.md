# API map: data, security, object, query, collection

Upstream is precisekit 1.3.3. A JavaScript plain object is a `map[string]any`, an array is
a `[]any`, and both `null` and `undefined` are `nil`. Thrown error codes become sentinels
in `errs`, tested with `errors.Is`.

## Security (`security`, `redact`, `csv`)

| Upstream | Go |
|---|---|
| `isSafeRedirectUrl` | `security.IsSafeRedirectURL` |
| `getSafeRedirectTarget` | `security.SafeRedirectTarget` |
| `SafeRedirectOptions` | `security.RedirectOptions` (`allowRelative: false` is `DisallowRelative`) |
| `sanitizeUrlForLogging`, `UrlLoggingOptions` | `security.SanitizeURLForLogging`, `LogOptions` |
| `sanitizeFilename`, `SanitizeFilenameOptions` | `security.SanitizeFilename`, `FilenameOptions` |
| `isSafeRelativePath` | `security.IsSafeRelativePath` |
| `redactSensitiveFields`, `RedactionOptions` | `redact.Fields`, `redact.Options` |
| `Redacted<T>` | skipped: a TypeScript type; `Fields` returns `any` |
| `constantTimeEqual` | replaced: `crypto/subtle.ConstantTimeCompare`, `crypto/hmac.Equal` |
| `escapeCsvCell`, `formatCsvRow`, `CsvOptions` | `csv.EscapeCell`, `csv.FormatRow`, `csv.Options` |
| `parseCsv`, `ParseCsvOptions` | `csv.Parse`; with `headers: true`, `csv.ParseRecords`; `csv.ParseOptions` |

## Crypto (`secrets`)

| Upstream | Go |
|---|---|
| `verifyHmacSha256`, `VerifyHmacOptions` | `secrets.VerifyHMACSHA256`, `HMACOptions` |
| `generateToken`, `GenerateTokenOptions` | `secrets.Token` |
| `BinaryEncoding` | `secrets.Encoding` |
| `sha256`, `DigestOptions` | replaced: `crypto/sha256.Sum256` with `encoding/hex` or `base64` |
| `hmacSha256` | replaced: `crypto/hmac.New(sha256.New, key)` |
| `encodeBase64Url`, `decodeBase64Url` | replaced: `base64.RawURLEncoding` (use `.Strict()` to decode; not compared with upstream) |
| `generateUuidV7`, `UuidV7Options` | replaced: `uuid.NewV7()`. **It takes no explicit timestamp** |
| `constantTimeEqual` (re-export) | see Security |

## Object (`object`)

| Upstream | Go |
|---|---|
| `deepClone` | `object.Clone` |
| `mergeObjects` | replaced: `maps.Clone` then `maps.Copy` |
| `deepMerge` | `object.DeepMerge` |
| `deepEqual` | `object.Equal` |
| `isPlainObject` | replaced: the type assertion `v.(map[string]any)` |
| `isEmpty` | `object.IsEmpty` |
| `pick`, `omit`, `pickBy`, `mapValues` | `object.Pick`, `Omit`, `PickBy`, `MapValues` |
| `omitBy` | replaced: `maps.DeleteFunc` on a `maps.Clone` |
| `getByPath`, `hasByPath`, `setByPath`, `deleteByPath` | `object.Get`, `Has`, `Set`, `Delete`; `ParsePath` splits a path string |
| `flattenObject`, `FlattenObjectOptions` | `object.Flatten`, `FlattenOptions` |
| `unflattenObject`, `UnflattenObjectOptions` | `object.Unflatten`, `UnflattenOptions` |
| `diffObjects`, `ObjectDiffEntry`, `DiffObjectsOptions` | `object.Diff`, `Change`, `Kind`, `DiffOptions` |

## Query, JSON, results

| Upstream | Go |
|---|---|
| `buildQueryString`, `QueryValue` | `query.Build`, `query.Field` |
| `parseQueryString`, `ParsedQuery` | `query.Parse`, `map[string][]string` (one value is a slice of one) |
| `safeJsonParse`, `SafeJsonParseOptions`, `SafeJsonResult` | `jsonsafe.Parse`, `jsonsafe.Options`, `(any, error)` |
| `safeJsonStringify`, `SafeJsonStringifyOptions` | **not ported**: `json.Marshal` / `MarshalIndent` and a `len` check. The bytes differ (Go escapes `<>&` and sorts keys) |
| `serializeError`, `SerializeErrorOptions`, `SerializedError` | **not ported**: it walks a JavaScript `Error`'s own properties, stack and `cause`, which Go errors do not have. `err.Error()` and `errors.Unwrap` cover message and cause; `log/slog` writes them |
| `trySync`, `tryAsync`, `TryResult` | skipped: Go returns errors |
| `hasErrorCode`, `getErrorCode` | replaced: `errors.Is` with `errs` |
| `getErrorArgument`, `PreciseKitErrorCode` | skipped: errors name the argument in their text only; the codes are the `errs` sentinels |

## Arrays (`collection`)

| Upstream | Go |
|---|---|
| `unique` | `collection.Unique`, `UniqueBy` |
| `difference`, `intersection`, `union` | `collection.Difference`, `Intersection`, `Union` |
| `partition`, `findIndexes`, `countBy`, `keyBy`, `groupBy`, `zip` | same names, capitalised; `zip` returns `[]Pair` |
| `flattenDeep` | `collection.FlattenDeep` |
| `range` | `collection.Range` |
| `compact`, `compactNullish`, `filterBy` | replaced: `slices.DeleteFunc` on a `slices.Clone` |
| `chunk`, `flatten` | replaced: `slices.Chunk`, `slices.Concat` |
| `shuffle`, `sample` | replaced: `math/rand/v2` `Shuffle`, `IntN` (not the same random stream) |
| `sort`, `sortBy` | replaced: `slices.SortStableFunc` with `cmp` |
| `enumerate`, `take`, `drop`, `first`, `last` | replaced: `range` and slicing |
| `findMin`, `findMax`, `minBy`, `maxBy` | replaced: `slices.MinFunc`, `MaxFunc` (they panic on an empty slice) |
| `sumBy`, `sumValueInArray`, `averageValueInArray` | **not ported here**: exact decimal sums belong to the math slice |
| `quickSort`, `mergeSort`, `insertionSort`, `selectionSort`, `bubbleSort`, `heapSort`, `countingSort`, `radixSort`, `merge` | replaced: `slices.Sort`, `slices.SortStableFunc` |
| `heapify` | replaced: `container/heap.Init` |
| `binarySearch`, `linearSearch` | replaced: `slices.BinarySearch`, `slices.Index` |

## Fixed, differs from upstream

1. `query.Parse` drops one leading `?`; upstream drops two (5 recorded calls excluded).
2. A broken escape or bytes that are not UTF-8 leave the literal characters of a query
   name or value whole; upstream (Node) cuts each to the low byte of its UTF-16 units.
   The 344 recorded calls with such text are replayed with their input cut that way.
3. A redaction key that matches `length` does not touch a list; upstream truncates it or
   fails (39 recorded calls excluded).
4. `SanitizeFilename` writes the replacement as given; upstream expands `$&`, `$$`,
   `` $` `` and `$'` (66 recorded calls excluded).
5. An allowed origin that does not parse is skipped; upstream ends the redirect check
   there. The 126 recorded calls with such a list are replayed with the list ended there.
6. `object.Unflatten` copies a map of the input before writing into it; upstream changes
   the input.
7. `object.Diff` reports a change in a pair of maps under every path that reaches it;
   upstream reports the first path only.
8. The predicate of `collection.Partition` takes the item only, as that of `FindIndexes`
   does; upstream also passes the index.

## Differences that need your approval

- A Go map has no insertion order. Keys are walked as if they were added in sorted order.
  This fixes callback order, `Diff` order and which of two problems is reported.
- `query.Build` takes ordered `Field` values, not a map.
- `null` and `undefined` are both `nil`.
- `object.Set` refuses a named key on a list, and a path that would create more than 65536
  empty list elements in one call.
- `jsonsafe.Parse` reports text nested deeper than 10000 levels as out of range, the limit
  of `encoding/json`, whether or not it is otherwise valid.
- The `collection` set functions compare maps and slices by reference. Separate empty
  slices with no capacity, and other values Go cannot compare (functions, structs holding
  slices), equal nothing, not even themselves.
- `CountBy`, `KeyBy` and `GroupBy` use the key itself, not `String(key)`. All NaN keys are
  one entry, which only ranging over the map can reach. A key Go cannot hash panics.
- `object.Clone` returns functions, channels, pointers and structs as they are; upstream
  throws for functions and symbols.
- `redact.Options.Patterns` are Go `regexp` (RE2): no lookahead or backreferences, and
  `\s` and case folding are narrower than in JavaScript.
- `uuid.NewV7`, `safeJsonStringify`, `serializeError` and the decimal sums: see above.
- `csv.ParseRecords` returns at most `MaxCells` cells, rows times distinct header names
  (default `csv.DefaultMaxCells`, 500,000); upstream has no such limit.
- `object.Diff` and `object.Flatten` stop at `object.MaxWork` (16,777,216 units: keys and
  elements looked at, weighted by what they allocate, and bytes of path text) with
  `errs.ErrOutOfRange`; some hundred thousand values or 150,000 differences fit. Upstream
  has no such limit.
  Typed Go containers and structs cost more per element than `[]any` and `map[string]any`;
  a `[]byte` inside a struct is walked byte by byte.
- `object.Equal` and `object.Diff` follow a value at most `object.MaxNesting` (20,000)
  levels deep; deeper values are unequal to `Equal` and `errs.ErrOutOfRange` to `Diff`.
- `object.Unflatten` copies a map of the input once for free; copying the same map again
  under other keys is limited to `object.MaxCopied` (65,536) entries in all.
- A CSV delimiter is one rune of the Basic Multilingual Plane.
- A zero option (`0`, `""`) means the default, so upstream's errors for an explicit zero
  or an empty delimiter cannot happen.

## Not covered

- Parity is the recorded calls only (32,766 compared, 110 excluded by the fixes above).
  237 recorded calls cannot be expressed by the Go types: non-object arguments, non-integer
  limits, a named write on a list, a non-string input or a non-list given to `flattenDeep`.
- Redirect and logging parity relies on `internal/whatwg`; hosts beyond the recorded
  hostile inputs and fuzzed pieces were not compared with Node.
- Fuzzing checks properties of the Go code; it does not call the original.
- Redaction patterns were compared only for the recorded patterns.
- Very large inputs and memory use were not measured, apart from the cases above.
