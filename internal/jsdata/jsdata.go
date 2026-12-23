// Package jsdata holds the JavaScript conversions the data packages must reproduce.
package jsdata

import "time"

// Number formats f as JavaScript's String(f) does.
func Number(float64) string { return "" }

// ISO formats t as Date.prototype.toISOString does.
func ISO(time.Time) string { return "" }

// Compare orders strings by UTF-16 code units, the order of JavaScript's sort.
func Compare(string, string) int { return 0 }

// DecodeUTF8 reads bytes as the Encoding Standard does.
func DecodeUTF8(string) string { return "" }
