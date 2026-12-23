package date

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/andreyors/precisekit-go/errs"
)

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

// ParseDuration reads an ISO 8601 duration such as "-P1Y2M3DT4H5M6.5S". Only the last
// component may have a fraction, written with "." or ",".
func ParseDuration(s string) (Duration, error) {
	bad := func() (Duration, error) {
		return Duration{}, fmt.Errorf("date: invalid ISO 8601 duration %.40q: %w", s, errs.ErrInvalidFormat)
	}
	d := Duration{Sign: 1}
	rest := s
	if rest != "" && (rest[0] == '+' || rest[0] == '-') {
		if rest[0] == '-' {
			d.Sign = -1
		}
		rest = rest[1:]
	}
	rest, ok := strings.CutPrefix(rest, "P")
	if !ok {
		return bad()
	}
	units, targets := "YMWD", []*float64{&d.Years, &d.Months, &d.Weeks, &d.Days}
	inTime, fraction, components := false, false, 0
	for rest != "" {
		if rest[0] == 'T' {
			if inTime || fraction || len(rest) == 1 {
				return bad()
			}
			inTime, rest = true, rest[1:]
			units, targets = "HMS", []*float64{&d.Hours, &d.Minutes, &d.Seconds}
			continue
		}
		if fraction {
			return bad()
		}
		n, before, after, dot := 0, 0, 0, false
	scan:
		for ; n < len(rest); n++ {
			switch c := rest[n]; {
			case c >= '0' && c <= '9' && dot:
				after++
			case c >= '0' && c <= '9':
				before++
			case (c == '.' || c == ',') && !dot:
				dot = true
			default:
				break scan
			}
		}
		if before == 0 || dot && after == 0 || n == len(rest) {
			return bad()
		}
		value, err := strconv.ParseFloat(strings.Replace(rest[:n], ",", ".", 1), 64)
		if err != nil {
			return Duration{}, fmt.Errorf("date: component of ISO 8601 duration %.40q is out of range: %w", s, errs.ErrOutOfRange)
		}
		// Units must appear in order, so each one consumes those before it.
		i := strings.IndexByte(units, rest[n])
		if i < 0 {
			return bad()
		}
		*targets[i] = value
		units, targets = units[i+1:], targets[i+1:]
		rest = rest[n+1:]
		fraction = dot
		components++
	}
	if components == 0 {
		return bad()
	}
	return d, nil
}

// Format writes d as an ISO 8601 duration, leaving out zero components. Only the last
// component that is written may have a fraction.
func (d Duration) Format() (string, error) {
	if d.Sign != 0 && d.Sign != 1 && d.Sign != -1 {
		return "", fmt.Errorf("date: duration sign %d is not 1 or -1: %w", d.Sign, errs.ErrInvalidArgValue)
	}
	values := [...]float64{d.Years, d.Months, d.Weeks, d.Days, d.Hours, d.Minutes, d.Seconds}
	last := -1
	for i, v := range values {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return "", fmt.Errorf("date: duration component %v is not finite: %w", v, errs.ErrInvalidArgType)
		}
		if v < 0 {
			return "", fmt.Errorf("date: duration component %v is negative: %w", v, errs.ErrOutOfRange)
		}
		if v != 0 {
			last = i
		}
	}
	if last < 0 {
		return "PT0S", nil
	}
	out := []byte("P")
	if d.Sign == -1 {
		out = []byte("-P")
	}
	const firstTime = 4 // index of Hours
	inTime := false
	for i, v := range values {
		if v == 0 {
			continue
		}
		if i < last && v != math.Trunc(v) {
			return "", fmt.Errorf("date: only the last duration component may be fractional, got %v: %w", v, errs.ErrInvalidArgValue)
		}
		if i >= firstTime && !inTime {
			out, inTime = append(out, 'T'), true
		}
		out = append(appendNumber(out, v), "YMWDHMS"[i])
	}
	return string(out), nil
}

// appendNumber writes a positive finite number as JavaScript does.
func appendNumber(b []byte, v float64) []byte {
	if v >= 1e-6 && v < 1e21 {
		return strconv.AppendFloat(b, v, 'f', -1, 64)
	}
	mantissa, exponent, _ := strings.Cut(strconv.FormatFloat(v, 'e', -1, 64), "e")
	n, _ := strconv.Atoi(exponent)
	b = append(append(b, mantissa...), 'e')
	if n > 0 {
		b = append(b, '+')
	}
	return strconv.AppendInt(b, int64(n), 10)
}
