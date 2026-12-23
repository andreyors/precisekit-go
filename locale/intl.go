package locale

import (
	"time"
)

// RelativeOptions configures FormatRelativeTime.
type RelativeOptions struct {
	Locale  string // default en-US
	Numeric string // "auto" (default) gives "yesterday"; "always" gives "1 day ago"
}

// FormatRelativeTime writes how far t is from now, such as "3 hours ago" or "tomorrow", in
// whole units of the largest one that fits.
func FormatRelativeTime(t, now time.Time, options RelativeOptions) (string, error) {
	var z0 string
	var z1 error
	return z0, z1
}

// TimeZoneName returns the name of a zone at t, such as "GMT+7" or "Indochina Time". style is
// "short" (the default when empty), "long", "shortOffset", "longOffset", "shortGeneric" or
// "longGeneric".
func TimeZoneName(t time.Time, zone, locale, style string) (string, error) {
	var z0 string
	var z1 error
	return z0, z1
}

// InZoneOptions are the styles of FormatInTimeZone: "full", "long", "medium", "short" or
// empty to leave the part out. Both empty means medium for both.
type InZoneOptions struct {
	DateStyle, TimeStyle string
}

// FormatInTimeZone formats the instant t as clocks in the zone show it, in the locale's date
// and time styles. th-TH shows the Buddhist year.
func FormatInTimeZone(t time.Time, zone, locale string, options InZoneOptions) (string, error) {
	var z0 string
	var z1 error
	return z0, z1
}
