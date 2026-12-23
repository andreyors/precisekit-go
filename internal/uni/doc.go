// Package uni is the Unicode 17 support the standard library lacks: canonical
// normalisation, grapheme and word segmentation, full case mapping and the
// ECMAScript notion of white space. Strings may hold invalid UTF-8; such bytes
// are passed through unchanged.
//
// The tables in tables.go are generated from the Unicode Character Database, under the
// Unicode licence kept in testdata/LICENSE-unicode.txt.
package uni

//go:generate go run ./gen -ucd /tmp/ucd -o tables.go
