// Package fit keeps a result from holding storage that was sized for its input.
package fit

import "strings"

// String returns what out holds, copied when most of the storage behind it is spare.
func String(out *strings.Builder) string {
	s := out.String()
	if out.Cap()-len(s) > max(len(s), 64) {
		return strings.Clone(s)
	}
	return s
}
