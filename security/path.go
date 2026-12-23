package security

import (
	"strings"
)

// IsSafeRelativePath reports whether path stays below the directory it is joined to:
// it is relative, uses "/", has no empty, "." or ".." segment, no drive letter and no
// invisible character.
func IsSafeRelativePath(path string) bool {
	if path == "" || strings.ContainsFunc(path, invisible) || strings.Contains(path, `\`) {
		return false
	}
	if len(path) > 1 && path[1] == ':' && (path[0]|0x20 >= 'a' && path[0]|0x20 <= 'z') {
		return false
	}
	for segment := range strings.SplitSeq(path, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return false
		}
	}
	return true
}
