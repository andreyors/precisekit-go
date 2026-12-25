package locale

import (
	"slices"
	"strings"
)

// operands are those of the plural rules of CLDR: i the integer digits, v the count of
// visible fraction digits, f those digits, t them without trailing zeros and e the exponent
// of an abbreviated number. Only the last 18 digits are read, as Intl does.
type operands struct {
	i, f, t int64
	v, e    int
}

func last18(digits string) int64 {
	var n int64
	cut := max(len(digits)-18, 0)
	for _, d := range digits[cut:] {
		n = n*10 + int64(d-'0')
	}
	// A number whose last 18 digits are all zero is still not zero.
	if n == 0 && strings.Trim(digits[:cut], "0") != "" {
		return 1e18
	}
	return n
}

// newOperands reads the number r × 10^exponent.
func newOperands(r rounded, exponent int) operands {
	whole, fraction := r.whole, r.fraction
	switch {
	case exponent > 0:
		if pad := exponent - len(fraction); pad > 0 {
			fraction += strings.Repeat("0", pad)
		}
		whole, fraction = whole+fraction[:exponent], fraction[exponent:]
	case exponent < 0:
		if pad := -exponent - len(whole); pad > 0 {
			whole = strings.Repeat("0", pad) + whole
		}
		at := len(whole) + exponent
		whole, fraction = whole[:at], whole[at:]+fraction
	}
	return operands{
		i: last18(whole), f: last18(fraction), t: last18(strings.TrimRight(fraction, "0")),
		v: len(fraction), e: exponent,
	}
}

func within(x, low, high int64) bool { return x >= low && x <= high }

// isN and nMod are the conditions on the value n, which hold for integers only.
func (o operands) isN(low, high int64) bool { return o.t == 0 && within(o.i, low, high) }

func (o operands) nMod(mod int64) int64 {
	if o.t != 0 {
		return -1
	}
	return o.i % mod
}

// million is the "many" of the Romance languages.
func (o operands) million() bool {
	return o.e == 0 && o.i != 0 && o.i%1_000_000 == 0 && o.v == 0 || o.e < 0 || o.e > 5
}

func slavic(x int64) (one, few bool) {
	return x%10 == 1 && x%100 != 11, within(x%10, 2, 4) && !within(x%100, 12, 14)
}

// firstOf returns the first category that holds, "other" when none does.
func firstOf(zero, one, two, few, many bool) string {
	switch {
	case zero:
		return "zero"
	case one:
		return "one"
	case two:
		return "two"
	case few:
		return "few"
	case many:
		return "many"
	}
	return "other"
}

func oneMany(one, many bool) string { return firstOf(false, one, false, false, many) }

func only(one bool) string { return firstOf(false, one, false, false, false) }

// pluralRules are the cardinal rules of CLDR, one per behaviour, under the names that
// gen/plurals.mjs matches against Intl.PluralRules and assigns to the locales.
var pluralRules = map[string]func(operands) string{
	"other": func(operands) string { return "other" },
	"one":   func(o operands) string { return only(o.i == 1 && o.v == 0) },
	"n1":    func(o operands) string { return only(o.isN(1, 1)) },
	"i0n1":  func(o operands) string { return only(o.i == 0 || o.isN(1, 1)) },
	"i01":   func(o operands) string { return only(o.i <= 1) },
	"pt":    func(o operands) string { return oneMany(o.i <= 1 && o.e >= 0, o.million()) },
	"fr":    func(o operands) string { return oneMany(o.i <= 1 && o.e >= 0, o.million()) },
	"it":    func(o operands) string { return oneMany(o.i == 1 && o.v == 0, o.million()) },
	"es":    func(o operands) string { return oneMany(o.isN(1, 1), o.million()) },
	"n01":   func(o operands) string { return only(o.isN(0, 1)) },
	"da":    func(o operands) string { return only(o.isN(1, 1) || o.t != 0 && o.i <= 1) },
	"is": func(o operands) string {
		return only(o.t == 0 && o.i%10 == 1 && o.i%100 != 11 || o.t%10 == 1 && o.t%100 != 11)
	},
	"mk": func(o operands) string {
		return only(o.v == 0 && o.i%10 == 1 && o.i%100 != 11 || o.f%10 == 1 && o.f%100 != 11)
	},
	"fil": func(o operands) string {
		other := func(x int64) bool { return x%10 != 4 && x%10 != 6 && x%10 != 9 }
		return only(o.v == 0 && (within(o.i, 1, 3) || other(o.i)) || o.v != 0 && other(o.f))
	},
	"si":  func(o operands) string { return only(o.isN(0, 1) || o.i == 0 && o.f == 1) },
	"tzm": func(o operands) string { return only(o.isN(0, 1) || o.isN(11, 99)) },
	"lv": func(o operands) string {
		zero := o.nMod(10) == 0 || within(o.nMod(100), 11, 19) || o.v == 2 && within(o.f%100, 11, 19)
		one := o.nMod(10) == 1 && o.nMod(100) != 11 || o.v == 2 && o.f%10 == 1 && o.f%100 != 11 || o.v != 2 && o.f%10 == 1
		return firstOf(zero, one, false, false, false)
	},
	"lag": func(o operands) string { return firstOf(o.isN(0, 0), o.i <= 1, false, false, false) },
	"blo": func(o operands) string { return firstOf(o.isN(0, 0), o.isN(1, 1), false, false, false) },
	"he": func(o operands) string {
		return firstOf(false, o.i == 1 && o.v == 0 || o.i == 0 && o.v != 0, o.i == 2 && o.v == 0, false, false)
	},
	"se": func(o operands) string { return firstOf(false, o.isN(1, 1), o.isN(2, 2), false, false) },
	"shi": func(o operands) string {
		return firstOf(false, o.i == 0 || o.isN(1, 1), false, o.isN(2, 10), false)
	},
	"ro": func(o operands) string {
		few := o.v != 0 || o.isN(0, 0) || !o.isN(1, 1) && within(o.nMod(100), 1, 19)
		return firstOf(false, o.i == 1 && o.v == 0, false, few, false)
	},
	"sr": func(o operands) string {
		iOne, iFew := slavic(o.i)
		fOne, fFew := slavic(o.f)
		return firstOf(false, o.v == 0 && iOne || fOne, false, o.v == 0 && iFew || fFew, false)
	},
	"gd": func(o operands) string {
		return firstOf(false, o.isN(1, 1) || o.isN(11, 11), o.isN(2, 2) || o.isN(12, 12), o.isN(3, 10) || o.isN(13, 19), false)
	},
	"sl": func(o operands) string {
		h := o.i % 100
		return firstOf(false, o.v == 0 && h == 1, o.v == 0 && h == 2, o.v == 0 && within(h, 3, 4) || o.v != 0, false)
	},
	"dsb": func(o operands) string {
		i, f := o.i%100, o.f%100
		return firstOf(false, o.v == 0 && i == 1 || f == 1, o.v == 0 && i == 2 || f == 2, o.v == 0 && within(i, 3, 4) || within(f, 3, 4), false)
	},
	"cs": func(o operands) string {
		return firstOf(false, o.i == 1 && o.v == 0, false, within(o.i, 2, 4) && o.v == 0, o.v != 0)
	},
	"pl": func(o operands) string {
		_, few := slavic(o.i)
		one := o.i == 1 && o.v == 0
		return firstOf(false, one, false, o.v == 0 && few, o.v == 0 && !few)
	},
	"be": func(o operands) string {
		ten, hundred := o.nMod(10), o.nMod(100)
		return firstOf(false, ten == 1 && hundred != 11, false, within(ten, 2, 4) && !within(hundred, 12, 14),
			ten == 0 || within(ten, 5, 9) || within(hundred, 11, 14))
	},
	"lt": func(o operands) string {
		ten, teen := o.nMod(10), within(o.nMod(100), 11, 19)
		return firstOf(false, ten == 1 && !teen, false, within(ten, 2, 9) && !teen, o.f != 0)
	},
	"ru": func(o operands) string {
		one, few := slavic(o.i)
		return firstOf(false, o.v == 0 && one, false, o.v == 0 && few, o.v == 0)
	},
	"br": func(o operands) string {
		ten, hundred := o.nMod(10), o.nMod(100)
		return firstOf(false,
			ten == 1 && !slices.Contains([]int64{11, 71, 91}, hundred),
			ten == 2 && !slices.Contains([]int64{12, 72, 92}, hundred),
			(within(ten, 3, 4) || ten == 9) && !within(hundred, 10, 19) && !within(hundred, 70, 79) && !within(hundred, 90, 99),
			o.i != 0 && o.nMod(1_000_000) == 0)
	},
	"mt": func(o operands) string {
		return firstOf(false, o.isN(1, 1), o.isN(2, 2), o.isN(0, 0) || within(o.nMod(100), 3, 10), within(o.nMod(100), 11, 19))
	},
	"ga": func(o operands) string {
		return firstOf(false, o.isN(1, 1), o.isN(2, 2), o.isN(3, 6), o.isN(7, 10))
	},
	"gv": func(o operands) string {
		return firstOf(false, o.v == 0 && o.i%10 == 1, o.v == 0 && o.i%10 == 2, o.v == 0 && o.i%20 == 0, o.v != 0)
	},
	"kw": func(o operands) string {
		hundred, big := o.nMod(100), o.nMod(100_000)
		in := func(rest int64) bool { return hundred >= 0 && hundred%20 == rest }
		two := in(2) || o.nMod(1000) == 0 && (within(big, 1000, 20000) || big == 40000 || big == 60000 || big == 80000) ||
			o.i != 0 && o.nMod(1_000_000) == 100_000
		return firstOf(o.isN(0, 0), o.isN(1, 1), two, in(3), !o.isN(1, 1) && in(1))
	},
	"ar": func(o operands) string {
		return firstOf(o.isN(0, 0), o.isN(1, 1), o.isN(2, 2), within(o.nMod(100), 3, 10), within(o.nMod(100), 11, 99))
	},
	"cy": func(o operands) string {
		return firstOf(o.isN(0, 0), o.isN(1, 1), o.isN(2, 2), o.isN(3, 3), o.isN(6, 6))
	},
}
