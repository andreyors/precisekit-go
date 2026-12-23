// Package date does calendar arithmetic on YYYY-MM-DD strings and on time.Time values, and
// parses ISO 8601 dates and durations.
//
// Functions that work on a time.Time read the calendar in the Location of that value, as the
// original reads it in the zone of the host. Nothing here reads the clock: the current time
// is an argument.
package date
