package decimal

// Encodings. All text is read by Parse, so its limits and errors apply, and written as by
// String. A failed read leaves the value unchanged.

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"

	"github.com/andreyors/precisekit-go/errs"
)

// set replaces d with what Parse reads from s.
func (d *Decimal) set(s string) error {
	parsed, err := Parse(s)
	if err != nil {
		return err
	}
	*d = parsed
	return nil
}

// MarshalText implements [encoding.TextMarshaler].
func (d Decimal) MarshalText() ([]byte, error) { return []byte(d.String()), nil }

// UnmarshalText implements [encoding.TextUnmarshaler].
func (d *Decimal) UnmarshalText(text []byte) error { return d.set(string(text)) }

// MarshalJSON writes d as a string, so that no reader rounds it to a float64.
func (d Decimal) MarshalJSON() ([]byte, error) {
	s := d.String() // only digits, '-' and '.': nothing to escape
	out := make([]byte, 0, len(s)+2)
	return append(append(append(out, '"'), s...), '"'), nil
}

// UnmarshalJSON reads a string or a number. null leaves d unchanged.
func (d *Decimal) UnmarshalJSON(data []byte) error {
	switch {
	case string(data) == "null":
		return nil
	case len(data) > 0 && data[0] == '"':
		var s string
		if err := json.Unmarshal(data, &s); err != nil {
			return fmt.Errorf("%w: %w", errs.ErrInvalidFormat, err)
		}
		return d.set(s)
	}
	return d.set(string(data))
}

// Scan implements [database/sql.Scanner] for string, []byte, int64 and float64. NULL and
// other types are errs.ErrInvalidArgType; use sql.Null[Decimal] for a nullable column.
func (d *Decimal) Scan(src any) error {
	switch v := src.(type) {
	case string:
		return d.set(v)
	case []byte:
		return d.set(string(v))
	case int64:
		*d = FromInt(v)
		return nil
	case float64:
		parsed, err := FromFloat(v)
		if err != nil {
			return err
		}
		*d = parsed
		return nil
	case nil:
		return fmt.Errorf("%w: NULL is not a Decimal", errs.ErrInvalidArgType)
	}
	return fmt.Errorf("%w: cannot scan %T into a Decimal", errs.ErrInvalidArgType, src)
}

// Value implements [database/sql/driver.Valuer] with a string.
func (d Decimal) Value() (driver.Value, error) { return d.String(), nil }
