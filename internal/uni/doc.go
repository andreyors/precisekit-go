// Package uni is the Unicode 17 support the standard library lacks: canonical
// normalisation, grapheme and word segmentation, full case mapping and the
// ECMAScript notion of white space. Strings may hold invalid UTF-8; such bytes
// are passed through unchanged.
//
// The tables in tables.go are generated from the Unicode Character Database, under the
// Unicode licence kept in testdata/LICENSE-unicode.txt.
package uni

// To regenerate tables.go, download these files into two flat directories and run
// go generate.
//
// /tmp/ucd, from https://www.unicode.org/Public/17.0.0/ucd/:
// UnicodeData.txt, DerivedNormalizationProps.txt, DerivedCoreProperties.txt,
// LineBreak.txt, SpecialCasing.txt, auxiliary/GraphemeBreakProperty.txt,
// auxiliary/WordBreakProperty.txt and emoji/emoji-data.txt.
//
// /tmp/ucd18, from https://www.unicode.org/Public/18.0.0/:
// ucd/UnicodeData.txt, ucd/extracted/DerivedBidiClass.txt,
// ucd/extracted/DerivedJoiningType.txt and idna/IdnaMappingTable.txt.

//go:generate go run ./gen -ucd /tmp/ucd -idna /tmp/ucd18 -o tables.go
