package money

import (
	"github.com/andreyors/precisekit-go/decimal"
	"math/big"
)

func ToMinorUnits(amount decimal.Decimal, o Options) (*big.Int, error) {
	var r0 *big.Int
	var r1 error
	return r0, r1
}

func FromMinorUnits(units *big.Int, o Options) (string, error) {
	var r0 string
	var r1 error
	return r0, r1
}

func Add(a, b decimal.Decimal, o Options) (string, error) {
	var r0 string
	var r1 error
	return r0, r1
}

func Subtract(a, b decimal.Decimal, o Options) (string, error) {
	var r0 string
	var r1 error
	return r0, r1
}

func Sum(amounts []decimal.Decimal, o Options) (string, error) {
	var r0 string
	var r1 error
	return r0, r1
}

func Min(amounts []decimal.Decimal, o Options) (string, error) {
	var r0 string
	var r1 error
	return r0, r1
}

func Max(amounts []decimal.Decimal, o Options) (string, error) {
	var r0 string
	var r1 error
	return r0, r1
}

func Compare(a, b decimal.Decimal, o Options) (int, error) {
	var r0 int
	var r1 error
	return r0, r1
}

func Abs(amount decimal.Decimal, o Options) (string, error) {
	var r0 string
	var r1 error
	return r0, r1
}

func Negate(amount decimal.Decimal, o Options) (string, error) {
	var r0 string
	var r1 error
	return r0, r1
}

func Round(amount decimal.Decimal, o Options) (string, error) {
	var r0 string
	var r1 error
	return r0, r1
}

func IsZero(amount decimal.Decimal, o Options) (bool, error) {
	var r0 bool
	var r1 error
	return r0, r1
}

func IsPositive(amount decimal.Decimal, o Options) (bool, error) {
	var r0 bool
	var r1 error
	return r0, r1
}

func IsNegative(amount decimal.Decimal, o Options) (bool, error) {
	var r0 bool
	var r1 error
	return r0, r1
}

func Multiply(amount, factor decimal.Decimal, o Options) (string, error) {
	var r0 string
	var r1 error
	return r0, r1
}

func PercentageOf(amount, percent decimal.Decimal, o Options) (string, error) {
	var r0 string
	var r1 error
	return r0, r1
}

func Prorate(amount, used, total decimal.Decimal, o Options) (string, error) {
	var r0 string
	var r1 error
	return r0, r1
}

type ConvertOptions struct {
	From, To string

	Rounding *decimal.RoundingMode

	FromFractionDigits, ToFractionDigits *int
}

func Convert(amount, rate decimal.Decimal, o ConvertOptions) (string, error) {
	var r0 string
	var r1 error
	return r0, r1
}
