package security

import ()

const invalidURL = "[INVALID_URL]"

// LogOptions configures SanitizeURLForLogging.
type LogOptions struct {
	// SensitiveQueryKeys replaces the default list when it is not nil: token, password,
	// secret, api_key, access_token and authorization.
	SensitiveQueryKeys []string
	CaseSensitive      bool
	// Replacement is written for a sensitive value; nil means "[REDACTED]".
	Replacement      *string
	PreserveFragment bool
}

// SanitizeURLForLogging returns an http or https URL without user name, password and
// fragment and with sensitive query values replaced, or "[INVALID_URL]".
func SanitizeURLForLogging(value string, o LogOptions) string {
	var r0 string
	return r0
}
