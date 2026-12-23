package validate

// IsEmail reports whether s looks like local@domain.tld.
func IsEmail(s string) bool { return false }

// IsURL reports whether s is an absolute URL with an allowed protocol.
func IsURL(s string, protocols ...string) bool { return false }

// IsUUID reports whether s is a UUID of version 1 to 8.
func IsUUID(s string) bool { return false }

// IsUUIDVersion reports whether s is a UUID of the given version.
func IsUUIDVersion(s string, version int) bool { return false }

// IsValidLuhn reports whether s is a number with a valid Luhn check digit.
func IsValidLuhn(s string) bool { return false }
