# API map: text, validate, normalize

Upstream: `modules/formatter/{case,cleaning,text}.ts`, `modules/validator`,
`modules/normalization`, `entries/text.ts`, `entries/normalization.ts`.

## Package `text`

| Upstream | Result | Go, or why |
|---|---|---|
| `camelCase` | ported | `text.CamelCase` |
| `pascalCase` | ported | `text.PascalCase` |
| `kebabCase` | ported | `text.KebabCase` |
| `snakeCase` | ported | `text.SnakeCase` |
| `titleCase` | ported | `text.TitleCase` |
| `title` | ported | `text.Title` |
| `capitalize` | ported | `text.Capitalize`, without the locale argument: `en-US`, `vi-VN` and `th-TH` upper-case like the default |
| `strip`, `lstrip`, `rstrip` (white space) | ported | `text.Strip`, `text.LStrip`, `text.RStrip` |
| `strip`, `lstrip`, `rstrip` with `chars` | replaced | `strings.Trim`, `strings.TrimLeft`, `strings.TrimRight` |
| `normalizeWhitespace` | ported | `text.NormalizeWhitespace` |
| `removeDiacritics` | ported | `text.RemoveDiacritics` |
| `slugify` | ported | `text.Slugify` |
| `escapeHtml` | ported | `text.EscapeHTML` |
| `unescapeHtml` | ported | `text.UnescapeHTML` |
| `reverseText` | ported | `text.Reverse` |
| `firstChar`, `lastChar` | ported | `text.FirstChar`, `text.LastChar` |
| `truncateText`, `TruncateTextOptions` | ported | `text.Truncate(s, maxLength, ellipsis, preserveWords)` |
| `shortenString`, `ShortenStringOptions` | ported | `text.Shorten(s, startLength, endLength, separator)` |
| `maskString`, `MaskStringOptions` | ported | `text.Mask(s, visibleStart, visibleEnd, mask)` |
| `countWords` | ported in part | `text.CountWords`; an error for dictionary scripts |
| `escapeRegExp` | replaced | `regexp.QuoteMeta`. It does not escape `-`, so do not put its result inside a character class |

The upstream option defaults are arguments in Go: `"..."` and `false` for `Truncate`; `4`, `4`,
`"..."` for `Shorten`; `0`, `4`, `"*"` for `Mask`.

## Package `validate`

| Upstream | Result | Go, or why |
|---|---|---|
| `isEmail` | ported | `validate.IsEmail` |
| `isUrl`, `IsUrlOptions` | ported | `validate.IsURL(s, protocols...)` |
| `isUuid` | ported | `validate.IsUUID`, `validate.IsUUIDVersion` |
| `isValidLuhn` | ported | `validate.IsValidLuhn` |
| `isNil`, `isDefined` | skipped | comparison with `nil` |
| `isString`, `isNumber`, `isBoolean`, `isFunction` | skipped | static types and type assertions; for finite floats `math.IsNaN` and `math.IsInf` |
| `isPromiseLike` | skipped | Go has no promises |

## Package `normalize`

| Upstream | Result | Go, or why |
|---|---|---|
| `normalizeRecord` | ported | `normalize.Record` |
| `normalizeArray` | ported | `normalize.Array` |
| `createRecordNormalizer` | ported | `normalize.RecordFunc` |
| `createArrayNormalizer` | ported | `normalize.ArrayFunc` |
| `FieldNormalizer`, `Normalizer` | ported | `normalize.Func` |
| `FieldDescriptor` | ported | `normalize.Field` |
| `NormalizationSchema` | ported | `normalize.Schema` |
| `NormalizeOptions` | ported | `normalize.Options` |
| `NormalizeArrayOptions` | ported | `normalize.ArrayOptions` |
| `NormalizeError` | ported | `normalize.Issue`, without the message, which only repeats the code |
| `NormalizeResult`, `NormalizeArrayResult` | ported | a value and a `*normalize.Error`; `Error.Entries` holds the good entries |
| `ComposableNormalizer`, `InferNormalized` | skipped | compile-time TypeScript types |
| `toString`, `toNumber`, `toBoolean`, `toArray`, `safeTo*` (re-exported by `entries/normalization.ts`) | skipped here | they come from `modules/helper/conversion`, which belongs to the numeric slice |

## Internal packages

`internal/uni` holds normalisation, grapheme and word segmentation, case mapping, white space
and the properties URL parsing needs, with tables generated from Unicode 17 by
`internal/uni/gen`. `internal/whatwg` parses URLs as Node's `new URL` does.

## Upstream behaviour ported as is

For you to decide; each is what the original does.

1. `IsEmail` accepts a last label such as `c1` or two emoji.
2. `IsURL` matches protocols in lower case only, so `"HTTP:"` never matches.
3. `Record` reports an unsafe schema key with an empty path, so the caller cannot tell which
   field it was.
4. `CountWords` follows ICU, where two joined underscores `__` count as a word and one does not.

## Fixed, differs from upstream

1. `IsEmail` refuses a domain label that starts or ends with a hyphen (`a@b.-co`, `a@b-.co`,
   `a@b.co-`).
2. `IsURL` refuses a control character (C0, U+007F, C1) or a line or paragraph separator
   anywhere in the input, instead of letting URL parsing remove or encode it. Percent-encoded
   ones such as `%09` are still accepted.
3. In an `http:`, `https:`, `ws:`, `wss:`, `ftp:` or `file:` URL, a host with an `xn--` label
   must pass UTS #46 as a whole. `IsURL` refuses a broken label such as `http://xn--a`, and
   also a host whose other labels break the Bidi rule beside a right-to-left one, such as
   `http://1.xn--wgbh1c`, as its Unicode spelling already is. The host of another scheme is
   opaque and is not read.
4. `IsValidLuhn` takes one space or one hyphen between two digits and no other separator:
   leading, trailing and doubled ones (`- 0 0 -`, `0  0`, `0 -0`) are refused.
5. `IsURL` takes a protocol with or without its colon, `"https"` or `"https:"`. Upstream
   matches nothing without the colon. Parity leaves out the six recorded addresses where
   that shows.

## Accepted differences (need your approval)

1. `CountWords` returns an error for Thai, Lao, Khmer, Burmese, Chinese and Japanese text,
   which Node splits with a dictionary.
2. `Record` reports issues for schema keys and then for unknown input keys, both sorted. The
   original uses insertion order, which a Go map does not have.
3. Input that is not valid UTF-8 has no equal in JavaScript. Functions keep or skip the bad
   bytes and never panic.
4. Checks of argument types (`ERR_INVALID_ARG_TYPE`), accessors, proxies, prototypes and sparse
   arrays have no equal in Go and are not ported. A list with a hole cannot be expressed, so
   there is no `MISSING_ENTRY` code.
5. A `normalize.Func` that panics is not caught: the panic reaches the caller of `Record` or
   `Array`. The original catches what a normalizer throws and reports it as an issue.
6. `IsURL` refuses a host with an `xn--` label that is longer than `validate.MaxPunycodeHost`
   (65536 bytes), because checking the label takes quadratic time. A DNS name has at most 253.

## Not covered

- Parity compares recorded inputs from Node 26.15.1 (Unicode 17); other inputs rest on the
  Unicode conformance files and fuzzing.
- Fuzzing checks properties of the Go code only, not agreement with the original.
- Word segmentation and URL parsing have no full proof of agreement with ICU and Node.
