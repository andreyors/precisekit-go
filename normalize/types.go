package normalize

// Codes of an Issue.
const (
	CodeInvalidRecord   = "INVALID_RECORD"
	CodeInvalidArray    = "INVALID_ARRAY"
	CodeInvalidField    = "INVALID_FIELD"
	CodeInvalidEntry    = "INVALID_ENTRY"
	CodeInvalidSchema   = "INVALID_SCHEMA"
	CodeUnsafeSchemaKey = "UNSAFE_SCHEMA_KEY"
	CodeMissingField    = "MISSING_FIELD"
	CodeUnknownField    = "UNKNOWN_FIELD"
)

// Func normalizes one value. An error means that the value does not fit; for a field of a
// record a nil result means that too. A Func that returns an *Error places its issues under
// the path of the value.
type Func func(value any) (any, error)

// Field describes one field of a Schema.
type Field struct {
	Normalize Func
	// Default is normalized in place of an absent field when HasDefault is set.
	Default    any
	HasDefault bool
	// Optional leaves an absent field out of the result instead of reporting it.
	Optional bool
	// Nullable passes a nil value through without calling Normalize.
	Nullable bool
}

// Schema names the fields of a record.
type Schema map[string]Field

// Options change how a record is read.
type Options struct {
	// RejectUnknown reports input keys that the schema does not name; by default they are dropped.
	RejectUnknown bool
}

// ArrayOptions change how a list is read.
type ArrayOptions struct {
	// FailFast stops at the first entry that does not fit.
	FailFast bool
}

// Issue is one place where the input does not fit. Path holds string keys and int indexes.
type Issue struct {
	Path []any
	Code string
}

// Entry is a list entry that did fit although the list as a whole did not.
type Entry struct {
	Index int
	Data  any
}

// Error reports why a record or a list was rejected.
type Error struct {
	Issues []Issue
	// Entries holds the good entries of a rejected list.
	Entries []Entry
}
