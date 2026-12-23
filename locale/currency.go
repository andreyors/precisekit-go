package locale

import ()

// NormalizeCurrency returns code upper-cased. Any three ASCII letters are accepted, so
// custom and unassigned codes such as "XYZ" pass.
func NormalizeCurrency(code string) (string, error) {
	var z0 string
	var z1 error
	return z0, z1
}

// IsSupportedCurrency reports whether code, in upper case, is an active legal-tender code.
func IsSupportedCurrency(code string) bool {
	var z0 bool
	return z0
}

// CountryCurrencies returns the legal-tender codes of a two-letter region, or none.
func CountryCurrencies(region string) ([]string, error) {
	var z0 []string
	var z1 error
	return z0, z1
}

// CurrencyDigits returns the number of decimals a currency is shown with.
func CurrencyDigits(code string) (int, error) {
	var z0 int
	var z1 error
	return z0, z1
}

// CurrencySymbol returns the symbol of a currency in a locale. display is "symbol" (the
// default when empty) or "narrowSymbol". Symbols can be ambiguous.
func CurrencySymbol(code, locale, display string) (string, error) {
	var z0 string
	var z1 error
	return z0, z1
}

// CurrencyName returns the display name of a currency, such as "US Dollar", or the code when
// there is no name for it.
func CurrencyName(code, locale string) (string, error) {
	var z0 string
	var z1 error
	return z0, z1
}
