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

## Upstream bugs ported as they are

1. `parseQueryString` drops two leading `?`, not one.
2. When a query string has a broken escape or bytes that are not UTF-8, every literal
   character is cut to the low byte of its UTF-16 units (Node's `URLSearchParams`).
3. A redaction key that matches `length` truncates a list to `Number(replacement)`, or
   fails.
4. `sanitizeFilename` expands `$&`, `$$`, `` $` `` and `$'` in the replacement.
5. An allowed origin that does not parse stops the redirect check: later origins are not
   looked at.
6. `unflattenObject` writes into a map that the input holds, so it changes the input.
7. `diffObjects` compares each pair of objects once, so a pair reached by two paths is
   reported under the first path only: a change behind a shared object can be missing from
   the second.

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
- `redact.Fields` redacts a list's `length` before its elements, which changes the order in
  which `Mask` is called.
- `object.Clone` returns functions, channels, pointers and structs as they are; upstream
  throws for functions and symbols.
- `redact.Options.Patterns` are Go `regexp` (RE2): no lookahead or backreferences, and
  `\s` and case folding are narrower than in JavaScript.
- `uuid.NewV7`, `safeJsonStringify`, `serializeError` and the decimal sums: see above.
- A CSV delimiter is one rune of the Basic Multilingual Plane.
- A zero option (`0`, `""`) means the default, so upstream's errors for an explicit zero
  or an empty delimiter cannot happen.
- A redacted `length` larger than the list is refused; upstream grows the list.

## Not covered

- Parity is the recorded calls only (32,876 compared). 237 recorded calls cannot be
  expressed by the Go types: non-object arguments, non-integer limits, a named write on a
  list, a non-string input or a non-list given to `flattenDeep`.
- Redirect and logging parity relies on `internal/whatwg`; hosts beyond the recorded
  hostile inputs and fuzzed pieces were not compared with Node.
- Fuzzing checks properties of the Go code; it does not call the original.
- Redaction patterns were compared only for the recorded patterns.
- Very large inputs and memory use were not measured, apart from the cases above.
  `csv.ParseRecords` still grows with rows times distinct header names, as upstream does;
  lower `MaxBytes` or `MaxRows` for untrusted input.
