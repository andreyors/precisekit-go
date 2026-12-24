package date

import (
	"testing"
	"time"
)

func TestParseISOKeepsMilliseconds(t *testing.T) {
	for s, want := range map[string]string{
		"1970-01-01T00:00:08.024+00:00": "1970-01-01T00:00:08.024Z",
		"1970-01-01T00:00:08.024":       "1970-01-01T00:00:08.024Z",
		"1970-01-01T00:00:16,048999Z":   "1970-01-01T00:00:16.048Z",
		"1969-12-31T23:59:59.9995Z":     "1970-01-01T00:00:00Z",
	} {
		got, err := ParseISO(s, time.UTC)
		if err != nil {
			t.Errorf("ParseISO(%q): %v", s, err)
			continue
		}
		expect(t, got, want)
	}
}
