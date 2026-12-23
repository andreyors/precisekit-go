package security

import ()

// IsSafeRelativePath reports whether path stays below the directory it is joined to:
// it is relative, uses "/", has no empty, "." or ".." segment, no drive letter and no
// invisible character.
func IsSafeRelativePath(path string) bool {
	var r0 bool
	return r0
}
