// Package dectext reads decimal text of any length.
package dectext

import "strconv"

// Split checks the syntax of a number and returns its parts.
func Split(s string) (neg bool, whole, fraction string, exponent int, ok bool) {
	// An exponent this far out stays out of range whatever the digits before it cancel, and
	// sums of it and their counts fit a 32-bit int. The digits are summed in 64 bits.
	limit := int64(len(s)) + 1_000_000
	if s != "" && (s[0] == '+' || s[0] == '-') {
		neg, s = s[0] == '-', s[1:]
	}
	whole, s = leadingDigits(s)
	if s != "" && s[0] == '.' {
		fraction, s = leadingDigits(s[1:])
	}
	if whole == "" && fraction == "" {
		return
	}
	if s != "" && (s[0] == 'e' || s[0] == 'E') {
		s = s[1:]
		down := false
		if s != "" && (s[0] == '+' || s[0] == '-') {
			down, s = s[0] == '-', s[1:]
		}
		var digits string
		if digits, s = leadingDigits(s); digits == "" {
			return
		}
		var e int64
		for _, c := range []byte(digits) {
			e = min(e*10+int64(c-'0'), limit)
		}
		exponent = int(e)
		if down {
			exponent = -exponent
		}
	}
	return neg, whole, fraction, exponent, s == ""
}

func leadingDigits(s string) (digits, rest string) {
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	return s[:i], s[i:]
}

// Float returns the float64 nearest to digits × 10^exp, where digits is a non-empty run of
// decimal digits without leading or trailing zeros. A value beyond the float64 range is an
// error; one below it is 0.
func Float(digits string, exp int) (float64, error) {
	// strconv misreads an exponent above 10000, and the magnitude of more than 800 digits
	// next to a tie, so shorten long coefficients first. No two float64 values need more than
	// 799 digits to tell apart; a final 1 keeps the rest.
	const keep = 799
	if len(digits) > keep {
		exp += len(digits) - keep - 1
		digits = digits[:keep] + "1"
	}
	// Outside these bounds ParseFloat could only report the same.
	exp = max(-2000, min(2000, exp))
	var buf [32]byte
	text := strconv.AppendInt(append(append(buf[:0], digits...), 'e'), int64(exp), 10)
	return strconv.ParseFloat(string(text), 64)
}
