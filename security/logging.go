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
	var stack [8]string
	folded := stack[:0]
	for _, key := range sensitive {
		folded = append(folded, fold(key))
	}
	var query strings.Builder
	query.Grow(len(*u.Query))
	for name, value := range form.All(*u.Query) {
		if slices.Contains(folded, fold(name)) {
			value = replacement
		}
		form.Append(&query, name, value)
	}
	if query.Len() > 0 {
		*u.Query = query.String()
	} else {
		u.Query = nil
	}
	return u.Href()
}
