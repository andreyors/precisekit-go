package date

// Duration holds the components of an ISO 8601 duration.
type Duration struct {
	// Sign is 1 or -1. Zero means 1.
	Sign    int
	Years   float64
	Months  float64
	Weeks   float64
	Days    float64
	Hours   float64
	Minutes float64
	Seconds float64
}

// ParseDuration reads an ISO 8601 duration such as "-P1Y2M3DT4H5M6.5S".
func ParseDuration(s string) (Duration, error) { return Duration{}, nil }

// Format writes d as an ISO 8601 duration.
func (d Duration) Format() (string, error) { return "", nil }
