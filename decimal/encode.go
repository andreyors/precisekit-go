package decimal

import "database/sql/driver"

// MarshalText is not implemented yet.
func (d Decimal) MarshalText() ([]byte, error) { return nil, nil }

// UnmarshalText is not implemented yet.
func (d *Decimal) UnmarshalText(text []byte) error { return nil }

// MarshalJSON is not implemented yet.
func (d Decimal) MarshalJSON() ([]byte, error) { return []byte(`""`), nil }

// UnmarshalJSON is not implemented yet.
func (d *Decimal) UnmarshalJSON(data []byte) error { return nil }

// Scan is not implemented yet.
func (d *Decimal) Scan(src any) error { return nil }

// Value is not implemented yet.
func (d Decimal) Value() (driver.Value, error) { return nil, nil }
