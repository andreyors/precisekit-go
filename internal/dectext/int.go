package dectext

import (
	"math/big"
	"math/bits"
	"strings"
)

// leafDigits is the longest run big.Int.SetString reads directly.
const leafDigits = 2000

// Int returns the number written by the digits of head followed by those of tail, which
// hold nothing but decimal digits. SetString alone takes quadratic time and keeps growing
// its result, so a long run is read in halves, which costs as much as multiplying them.
func Int(head, tail string) *big.Int {
	// Leading zeros would size the result for digits it does not have.
	if head = strings.TrimLeft(head, "0"); head == "" {
		tail = strings.TrimLeft(tail, "0")
	}
	n := len(head) + len(tail)
	if n == 0 {
		return new(big.Int)
	}
	// fives[k] is 5^(leafDigits<<k), one for every length below n that a run is split at.
	var fives []*big.Int
	for low := leafDigits; low < n; low *= 2 {
		if fives == nil {
			fives = append(fives, new(big.Int).Exp(big.NewInt(5), big.NewInt(leafDigits), nil))
		} else {
			last := fives[len(fives)-1]
			fives = append(fives, new(big.Int).Mul(last, last))
		}
	}
	return read(head, tail, fives)
}

func read(head, tail string, fives []*big.Int) *big.Int {
	n := len(head) + len(tail)
	// Room for 3.322 bits a digit, and a word to spare for the steps that build the value.
	words := uint64(n)*3322/1000/bits.UintSize + 2
	z := new(big.Int).SetBits(make([]big.Word, 0, words))
	if n <= leafDigits {
		z.SetString(head+tail, 10) // only digits
		return z
	}
	k := len(fives) - 1
	for leafDigits<<k >= n {
		k--
	}
	low := leafDigits << k
	cut := n - low // the digits of the high part
	var high, rest *big.Int
	if cut <= len(head) {
		high, rest = read(head[:cut], "", fives), read(head[cut:], tail, fives)
	} else {
		cut -= len(head)
		high, rest = read(head, tail[:cut], fives), read(tail[cut:], "", fives)
	}
	// high * 10^low is high * 5^low shifted, which multiplies a shorter number.
	z.Mul(high, fives[k])
	z.Lsh(z, uint(low))
	return z.Add(z, rest)
}
