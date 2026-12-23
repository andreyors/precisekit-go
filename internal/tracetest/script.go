package tracetest

// Script turns fuzz bytes into the choices of a random run. When the bytes are used up,
// every choice is zero.
type Script []byte

// Int returns a number from 0 to n-1, for n up to 256.
func (s *Script) Int(n int) int {
	if len(*s) == 0 {
		return 0
	}
	b := (*s)[0]
	*s = (*s)[1:]
	return int(b) % n
}

// More reports whether bytes are left.
func (s *Script) More() bool { return len(*s) > 0 }
