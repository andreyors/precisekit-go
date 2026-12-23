// Package query builds and reads query strings as precisekit does, with the form
// encoding of URLSearchParams. It differs from net/url: "*" is left as it is, "~" is
// encoded, a bad percent escape is kept as text and no pair is rejected for its syntax.
package query

import (
	"strings"
)

// Field is one name and its value. Fields are written in the order given.
type Field struct {
	Key string
	// Value is nil (omitted), a string, a bool, a number, a *big.Int, or a slice of
	// those, which repeats the key.
	Value any
}

func unsafeKey(key string) error {
	var r0 error
	return r0
}

// scalar is String(value) in JavaScript for the types a query value may have.
func scalar(value any) (string, error) {
	var r0 string
	var r1 error
	return r0, r1
}

const formSafe = "*-._0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

func encode(out *strings.Builder, s string) {
}

// Build writes fields as a query string without a leading "?".
func Build(fields ...Field) (string, error) {
	var r0 string
	var r1 error
	return r0, r1
}

func decode(s string) string {
	var r0 string
	return r0
}

// Parse reads a query string. One leading "?" is dropped, and then, as upstream does,
// one more.
func Parse(s string) (map[string][]string, error) {
	var r0 map[string][]string
	var r1 error
	return r0, r1
}
