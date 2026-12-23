package security

import (
	"slices"
	"strings"

	"github.com/andreyors/precisekit-go/internal/form"
	"github.com/andreyors/precisekit-go/internal/uni"
	"github.com/andreyors/precisekit-go/internal/whatwg"
)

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
	u, ok := whatwg.Parse(value)
	if !ok || u.Scheme != "http" && u.Scheme != "https" {
		return invalidURL
	}
	u.Username, u.Password = "", ""
	if !o.PreserveFragment {
		u.Fragment = nil
	}
	if u.Query == nil {
		return u.Href()
	}
	sensitive := o.SensitiveQueryKeys
	if sensitive == nil {
		sensitive = []string{"token", "password", "secret", "api_key", "access_token", "authorization"}
	}
	replacement := "[REDACTED]"
	if o.Replacement != nil {
		replacement = *o.Replacement
	}
	fold := func(key string) string {
		if o.CaseSensitive {
			return key
		}
		return uni.ToLower(key)
	}
	var query strings.Builder
	for _, pair := range form.Parse("?" + *u.Query) {
		if slices.ContainsFunc(sensitive, func(key string) bool { return fold(key) == fold(pair.Name) }) {
			pair.Value = replacement
		}
		form.Append(&query, pair.Name, pair.Value)
	}
	u.Query = nil
	if query.Len() > 0 {
		text := query.String()
		u.Query = &text
	}
	return u.Href()
}
