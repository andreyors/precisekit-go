package numeric

import "math/big"

// GCD returns the greatest common divisor of a and b, ignoring their signs. GCD(0, 0) is 0.
func GCD(a, b *big.Int) (*big.Int, error) {
	if err := checkPair(a, b); err != nil {
		return nil, err
	}
	return new(big.Int).GCD(nil, nil, a, b), nil
}

// LCM returns the least common multiple of a and b, or 0 when either is 0.
func LCM(a, b *big.Int) (*big.Int, error) {
	if err := checkPair(a, b); err != nil {
		return nil, err
	}
	if a.Sign() == 0 || b.Sign() == 0 {
		return new(big.Int), nil
	}
	multiple := new(big.Int).GCD(nil, nil, a, b)
	multiple.Mul(multiple.Quo(a, multiple), b)
	if err := checkMagnitude(multiple.Abs(multiple), "result"); err != nil {
		return nil, err
	}
	return multiple, nil
}

func checkPair(a, b *big.Int) error {
	if err := checkMagnitude(a, "a"); err != nil {
		return err
	}
	return checkMagnitude(b, "b")
}
