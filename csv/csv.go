// Package csv writes and reads RFC 4180 rows as precisekit does: stricter than
// encoding/csv about quotes, with limits, and with spreadsheet formula protection.
package csv

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/internal/jsdata"
	"github.com/andreyors/precisekit-go/internal/uni"
)

const (
	defaultMaxBytes = 1 << 20
	defaultMaxRows  = 100_000
	bom             = "\ufeff"
	// A row is given the slots of the row before it. It is copied to its own size when more
	// than maxSpareCells of them (1 KiB) and more than half of them are unused: less is not
	// worth a copy, and append alone leaves no more than that.
	maxSpareCells = 64
)

// DefaultMaxCells is how many cells, rows times distinct header names, ParseRecords
// returns at most when ParseOptions.MaxCells is 0.
const DefaultMaxCells = 500_000

// Options configures writing. The zero value separates with "," and protects formulas.
type Options struct {
	// Delimiter is one character of the Basic Multilingual Plane; 0 means ",".
	Delimiter rune
	// Unprotected leaves text that a spreadsheet would run as a formula unchanged.
	Unprotected bool
}

func delimiterOf(d rune) (rune, error) {
	if d == 0 {
		return ',', nil
	}
	if d == '"' || d == '\r' || d == '\n' || !utf8.ValidRune(d) || d > 0xffff {
		return 0, fmt.Errorf("%w: delimiter must be a single character other than quote or newline, received %q", errs.ErrInvalidArgValue, d)
	}
	return d, nil
}

// toString is String(value) in JavaScript.
func toString(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return v
	case float64:
		return jsdata.Number(v)
	case float32:
		return jsdata.Number(float64(v))
	case *big.Int:
		return v.String()
	case int:
		return strconv.Itoa(v)
	case int64:
		return strconv.FormatInt(v, 10)
	case bool:
		return strconv.FormatBool(v)
	case []any:
		return join(v, map[listID]bool{})
	case map[string]any:
		return "[object Object]"
	}
	return fmt.Sprint(value)
}

// listID tells lists apart: two views with the same start and length are the same list.
type listID struct {
	first  *any
	length int
}

// join is Array.prototype.join, which writes a list it is already writing as "".
func join(list []any, open map[listID]bool) string {
	if len(list) == 0 {
		return ""
	}
	id := listID{&list[0], len(list)}
	if open[id] {
		return ""
	}
	open[id] = true
	defer delete(open, id)
	parts := make([]string, len(list))
	for i, item := range list {
		if inner, ok := item.([]any); ok {
			parts[i] = join(inner, open)
		} else {
			parts[i] = toString(item)
		}
	}
	return strings.Join(parts, ",")
}

// runsAsFormula reports whether a spreadsheet would evaluate text: after any spaces it
// starts with =, +, - or @, or the leading spaces hold a tab or a carriage return.
func runsAsFormula(text string) bool {
	for _, r := range text {
		switch {
		case strings.ContainsRune("=+-@\t\r", r):
			return true
		case !uni.IsSpace(r):
			return false
		}
	}
	return false
}

// cellText is the text of value as a cell holds it before quoting.
func cellText(value any, protect bool) string {
	var text string
	switch v := value.(type) {
	case nil:
		return ""
	case time.Time:
		return jsdata.ISO(v)
	case bool, int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64, *big.Int:
		return toString(v)
	default:
		text = toString(v)
	}
	if protect && runsAsFormula(text) {
		return "'" + text
	}
	return text
}

// needsQuotes reports whether text must be written as a quoted field.
func needsQuotes(text string, delimiter rune) bool {
	return strings.ContainsRune(text, delimiter) || strings.IndexByte(text, '"') >= 0 ||
		strings.IndexByte(text, '\n') >= 0 || strings.IndexByte(text, '\r') >= 0
}

// writeCell writes text as a cell.
func writeCell(out *strings.Builder, text string, delimiter rune) {
	if !needsQuotes(text, delimiter) {
		out.WriteString(text)
		return
	}
	out.WriteByte('"')
	for {
		i := strings.IndexByte(text, '"')
		if i < 0 {
			break
		}
		out.WriteString(text[:i+1])
		out.WriteByte('"')
		text = text[i+1:]
	}
	out.WriteString(text)
	out.WriteByte('"')
}

func escape(value any, delimiter rune, protect bool) string {
	text := cellText(value, protect)
	if !needsQuotes(text, delimiter) {
		return text
	}
	var out strings.Builder
	out.Grow(len(text) + 2 + strings.Count(text, `"`))
	writeCell(&out, text, delimiter)
	return out.String()
}

// EscapeCell writes one value as a cell. nil is empty, numbers and booleans stay
// literal, and a time.Time is written in ISO 8601 with milliseconds.
func EscapeCell(value any, o Options) (string, error) {
	delimiter, err := delimiterOf(o.Delimiter)
	if err != nil {
		return "", err
	}
	return escape(value, delimiter, !o.Unprotected), nil
}

// FormatRow writes values as one row without a line ending.
func FormatRow(values []any, o Options) (string, error) {
	delimiter, err := delimiterOf(o.Delimiter)
	if err != nil {
		return "", err
	}
	var out strings.Builder
	// A guess at a short cell and its delimiter.
	out.Grow(12 * len(values))
	for i, v := range values {
		if i > 0 {
			out.WriteRune(delimiter)
		}
		writeCell(&out, cellText(v, !o.Unprotected), delimiter)
	}
	return out.String(), nil
}

// ParseOptions configures Parse. The zero value separates with ",", strips a byte order
// mark, keeps empty lines and accepts 1 MiB and 100000 rows.
type ParseOptions struct {
	Delimiter      rune
	KeepBOM        bool
	SkipEmptyLines bool
	MaxBytes       int
	MaxRows        int
	// MaxCells limits ParseRecords, where every row has a cell for every distinct name of
	// the header: rows times names may not exceed it. 0 means DefaultMaxCells.
	MaxCells int
}

func limit(name string, value, fallback int) (int, error) {
	if value == 0 {
		return fallback, nil
	}
	if value < 0 {
		return 0, fmt.Errorf("%w: %s must be positive, received %d", errs.ErrOutOfRange, name, value)
	}
	return value, nil
}

// Parse splits input into rows of fields. A quote may appear only in a quoted field. An
// unquoted field shares memory with input, as in package strings; strings.Clone keeps one
// without the rest.
func Parse(input string, o ParseOptions) ([][]string, error) {
	delimiter, err := delimiterOf(o.Delimiter)
	if err != nil {
		return nil, err
	}
	maxBytes, err := limit("MaxBytes", o.MaxBytes, defaultMaxBytes)
	if err != nil {
		return nil, err
	}
	maxRows, err := limit("MaxRows", o.MaxRows, defaultMaxRows)
	if err != nil {
		return nil, err
	}
	if len(input) > maxBytes {
		return nil, fmt.Errorf("%w: input exceeds MaxBytes (%d > %d)", errs.ErrOutOfRange, len(input), maxBytes)
	}
	text := input
	if !o.KeepBOM {
		text = strings.TrimPrefix(text, bom)
	}

	rows := [][]string{}
	var row []string
	width := 0
	quoted := false
	commit := func() error {
		empty := !quoted && len(row) == 1 && row[0] == ""
		if !o.SkipEmptyLines || !empty {
			if len(rows) >= maxRows {
				return fmt.Errorf("%w: input exceeds MaxRows (%d)", errs.ErrOutOfRange, maxRows)
			}
			rows = append(rows, row)
		}
		// The next row is likely to be as wide as this one.
		width = len(row)
		row, quoted = nil, false
		return nil
	}
	add := func(field string) {
		if row == nil && width > 0 {
			row = make([]string, 0, width)
		}
		row = append(row, field)
	}

	// expectField is set after a delimiter: at the end of input it stands for one more cell.
	expectField := false
	for i := 0; i < len(text); {
		if text[i] == '"' {
			quoted = true
			field, n, err := quotedField(text[i:])
			if err != nil {
				return nil, err
			}
			add(field)
			i += n
		} else {
			n := fieldLen(text[i:], delimiter)
			add(text[i : i+n])
			i += n
		}
		expectField = false
		if i >= len(text) {
			if err := commit(); err != nil {
				return nil, err
			}
			break
		}
		r, size := utf8.DecodeRuneInString(text[i:])
		switch {
		case r == delimiter:
			expectField = true
		case r == '\n' || r == '\r':
			if strings.HasPrefix(text[i:], "\r\n") {
				size = 2
			}
			if err := commit(); err != nil {
				return nil, err
			}
		default:
			return nil, fmt.Errorf("%w: unexpected %q at byte %d", errs.ErrInvalidFormat, r, i)
		}
		i += size
	}
	if expectField {
		add("")
		if err := commit(); err != nil {
			return nil, err
		}
	}
	return clipRows(rows), nil
}

// clipRows copies every row that has too many unused slots. It is not part of Parse, where
// changing rows would cost an allocation on every call.
func clipRows(rows [][]string) [][]string {
	for i, row := range rows {
		if spare := cap(row) - len(row); spare > maxSpareCells && spare > len(row) {
			rows[i] = make([]string, len(row))
			copy(rows[i], row)
		}
	}
	return rows
}

// The first shortField bytes of an unquoted field are read one by one, which is the fastest
// for the usual field. Each search after them covers at most maxFieldChunk bytes.
const (
	shortField    = 128
	maxFieldChunk = 4096
)

// fieldLen is the length of the unquoted field that starts s: up to the delimiter, a line
// ending or a quote.
func fieldLen(s string, delimiter rune) int {
	if delimiter < utf8.RuneSelf {
		// No byte of a longer character is below RuneSelf.
		d := byte(delimiter)
		head := s[:min(len(s), shortField)]
		for i := range len(head) {
			if c := head[i]; c == d || c == '\n' || c == '\r' || c == '"' {
				return i
			}
		}
		// A longer field is searched in chunks that double, so that a byte which comes late
		// or never is not looked for far past the end of the field.
		for at, size := len(head), shortField; at < len(s); size = min(2*size, maxFieldChunk) {
			chunk := s[at:min(len(s), at+size)]
			n := len(chunk)
			for _, c := range [...]byte{d, '\n', '\r', '"'} {
				if i := strings.IndexByte(chunk[:n], c); i >= 0 {
					n = i
				}
			}
			if n < len(chunk) {
				return at + n
			}
			at += n
		}
		return len(s)
	}
	n := strings.IndexFunc(s, func(r rune) bool { return r == delimiter || r == '\n' || r == '\r' || r == '"' })
	if n < 0 {
		return len(s)
	}
	return n
}

// quotedField reads the field that starts with the quote at s[0] and returns how many
// bytes it took. The field is a copy, so that a cell of its own does not keep s.
func quotedField(s string) (string, int, error) {
	var field strings.Builder
	for i := 1; ; {
		n := strings.IndexByte(s[i:], '"')
		if n < 0 {
			return "", 0, fmt.Errorf("%w: unterminated quoted CSV field %s", errs.ErrInvalidFormat, strconv.Quote(s[:min(len(s), 20)]))
		}
		part := s[i : i+n]
		i += n + 1
		if i >= len(s) || s[i] != '"' {
			if field.Len() == 0 {
				return strings.Clone(part), i, nil
			}
			field.WriteString(part)
			return field.String(), i, nil
		}
		// The doubled quote gives one, taken with the part before it.
		field.WriteString(s[i-n-1 : i])
		i++
	}
}

// ParseRecords reads the first row as names and returns every other row as a map. Missing
// cells are empty, extra cells are dropped, and a repeated name keeps its last cell.
func ParseRecords(input string, o ParseOptions) ([]map[string]string, error) {
	maxCells, err := limit("MaxCells", o.MaxCells, DefaultMaxCells)
	if err != nil {
		return nil, err
	}
	rows, err := Parse(input, o)
	if err != nil {
		return nil, err
	}
	records := []map[string]string{}
	if len(rows) == 0 {
		return records, nil
	}
	// The last column of a name decides its cell, so rows cost the distinct names only.
	columns := map[string]int{}
	for i, name := range rows[0] {
		columns[name] = i
	}
	// Every row has at least one field, so there is at least one name.
	if len(rows)-1 > maxCells/len(columns) {
		return nil, fmt.Errorf("%w: %d rows of %d names exceed MaxCells (%d)", errs.ErrOutOfRange, len(rows)-1, len(columns), maxCells)
	}
	type column struct {
		name string
		at   int
	}
	named := make([]column, 0, len(columns))
	for name, i := range columns {
		named = append(named, column{name, i})
	}
	records = make([]map[string]string, 0, len(rows)-1)
	for _, row := range rows[1:] {
		record := make(map[string]string, len(named))
		for _, c := range named {
			value := ""
			if c.at < len(row) {
				value = row[c.at]
			}
			record[c.name] = value
		}
		records = append(records, record)
	}
	return records, nil
}
