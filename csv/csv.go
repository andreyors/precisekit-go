// Package csv writes and reads RFC 4180 rows as precisekit does: stricter than
// encoding/csv about quotes, with limits, and with spreadsheet formula protection.
package csv

import ()

const (
	defaultMaxBytes = 1 << 20
	defaultMaxRows  = 100_000
	bom             = "\ufeff"
)

// Options configures writing. The zero value separates with "," and protects formulas.
type Options struct {
	// Delimiter is one character of the Basic Multilingual Plane; 0 means ",".
	Delimiter rune
	// Unprotected leaves text that a spreadsheet would run as a formula unchanged.
	Unprotected bool
}

func delimiterOf(d rune) (rune, error) {
	var r0 rune
	var r1 error
	return r0, r1
}

// toString is String(value) in JavaScript.
func toString(value any) string {
	var r0 string
	return r0
}

// runsAsFormula reports whether a spreadsheet would evaluate text: after any spaces it
// starts with =, +, - or @, or the leading spaces hold a tab or a carriage return.
func runsAsFormula(text string) bool {
	var r0 bool
	return r0
}

func escape(value any, delimiter rune, protect bool) string {
	var r0 string
	return r0
}

// EscapeCell writes one value as a cell. nil is empty, numbers and booleans stay
// literal, and a time.Time is written in ISO 8601 with milliseconds.
func EscapeCell(value any, o Options) (string, error) {
	var r0 string
	var r1 error
	return r0, r1
}

// FormatRow writes values as one row without a line ending.
func FormatRow(values []any, o Options) (string, error) {
	var r0 string
	var r1 error
	return r0, r1
}

// ParseOptions configures Parse. The zero value separates with ",", strips a byte order
// mark, keeps empty lines and accepts 1 MiB and 100000 rows.
type ParseOptions struct {
	Delimiter      rune
	KeepBOM        bool
	SkipEmptyLines bool
	MaxBytes       int
	MaxRows        int
}

func limit(name string, value, fallback int) (int, error) {
	var r0 int
	var r1 error
	return r0, r1
}

// Parse splits input into rows of fields. A quote may appear only in a quoted field.
func Parse(input string, o ParseOptions) ([][]string, error) {
	var r0 [][]string
	var r1 error
	return r0, r1
}

// quotedField reads the field that starts with the quote at s[0] and returns how many
// bytes it took.
func quotedField(s string) (string, int, error) {
	var r0 string
	var r1 int
	var r2 error
	return r0, r1, r2
}

// ParseRecords reads the first row as names and returns every other row as a map. Missing
// cells are empty, extra cells are dropped, and a repeated name keeps its last cell.
func ParseRecords(input string, o ParseOptions) ([]map[string]string, error) {
	var r0 []map[string]string
	var r1 error
	return r0, r1
}
