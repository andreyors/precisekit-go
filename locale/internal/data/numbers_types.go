package data

// NumberMark and CurrencyMark stand in patterns for the number and the currency. They are
// private-use characters because "#" and "¤" are themselves texts of some units and symbols.
const (
	NumberMark   = "\ue000"
	CurrencyMark = "\ue001"
)

// NumberData holds the number, currency, unit and plural data of a locale. gen/numbers.mjs
// writes it and leaves out whatever a default gives back.
//
// Patterns write the number as NumberMark and the currency as CurrencyMark. A pattern without
// NumberMark, such as the Arabic one for two days, shows no number.
type NumberData struct {
	Zero   string `json:",omitempty"` // the digit zero, when not "0"
	Plural string // the name of the plural rule

	// The separators of each style; nil means those of Decimal. Money is for the symbol and
	// code displays, Name for the name display.
	Decimal                          Symbols
	Percent, Money, Accounting, Name *Symbols `json:",omitempty"`

	Negative string `json:",omitempty"` // default "-" and the number
	Plus     string `json:",omitempty"` // default "+" and the number

	// Exponent and NegativeExponent are what stands between the mantissa and the digits of the
	// exponent, by default "E" and "E-".
	Exponent         string `json:",omitempty"`
	NegativeExponent string `json:",omitempty"`

	PercentPattern Signed
	// Currency holds the standard and accounting patterns for a symbol that needs no space.
	Currency [2]Signed
	// Alpha holds them for a symbol whose side next to the number is a letter, where a
	// no-break space between the two is not what they need.
	Alpha [2]Signed `json:",omitzero"`
	// CurrencyName is the pattern of the name display.
	CurrencyName Forms
	// Overrides are the currencies whose pattern or separators differ, by "code display sign".
	Overrides Table[Override] `json:",omitempty"`

	Compact [2][]Compact // short and long for magnitudes 3 and up; no long means as short
	// CurrencyCompact is the compact form of money shown with a symbol or a code, AlphaCompact
	// the one for a symbol of letters where it differs.
	CurrencyCompact []Compact
	AlphaCompact    []Compact `json:",omitempty"`

	Units [3]Table[Forms]     // short, narrow and long
	Per   [3]Table[[2]string] // what "per <unit>" puts before and after
	// Compounds are the compound units that Per gets wrong.
	Compounds [3]Table[Forms]

	Currencies Table[Currency]

	// CompactPercent holds the short and narrow unit "percent" of abbreviated numbers where
	// either differs from that of other numbers.
	CompactPercent []Forms `json:",omitempty"`
}

// Symbols are the separators and the grouping of a style. A zero field is its default: ".",
// ",", groups of 3, the next groups like the first, and grouping from one digit beyond them.
type Symbols struct {
	Decimal   string `json:",omitempty"`
	Group     string `json:",omitempty"`
	Primary   int    `json:",omitempty"`
	Secondary int    `json:",omitempty"`
	Minimum   int    `json:",omitempty"` // digits needed before the first separator
}

// Signed is a positive, negative and plus pattern. An empty sign is Negative or Plus around
// the positive one.
type Signed [3]string

// Forms are patterns by plural category, "=1" being exactly one. A key with a leading "-" or
// "+" is the whole pattern of that sign; without one the sign goes on the number. A category
// that is absent reads as "other". A locale has thousands of them with a few entries each, so
// they are slices: one allocation holds many, and the collector has no maps to walk.
type Forms []Form

// Form is one pattern of Forms.
type Form struct{ Key, Value string }

// Get returns the pattern of a key.
func (f Forms) Get(key string) (string, bool) {
	for i := range f {
		if f[i].Key == key {
			return f[i].Value, true
		}
	}
	return "", false
}

// Of is Get without the report of a missing key, which gives "".
func (f Forms) Of(key string) string {
	value, _ := f.Get(key)
	return value
}

// Table is a map that is only read: its entries sorted by key.
type Table[V any] []Entry[V]

// Entry is one key of a Table.
type Entry[V any] struct {
	Key   string
	Value V
}

// Get returns the value of a key.
func (t Table[V]) Get(key string) (V, bool) {
	low, high := 0, len(t)
	for low < high {
		middle := int(uint(low+high) >> 1)
		if t[middle].Key < key {
			low = middle + 1
		} else {
			high = middle
		}
	}
	if low < len(t) && t[low].Key == key {
		return t[low].Value, true
	}
	var none V
	return none, false
}

// Of is Get without the report of a missing key, which gives the zero value.
func (t Table[V]) Of(key string) V {
	value, _ := t.Get(key)
	return value
}

// Compact is the power of ten to divide by and the patterns of the result. No forms means
// the number is written in full.
type Compact struct {
	Exponent int   `json:",omitempty"`
	Forms    Forms `json:",omitempty"`
}

// Override replaces the patterns, and if set the separators, for one currency.
type Override struct {
	Pattern Signed
	Symbols *Symbols `json:",omitempty"`
}

// Currency is the text of one currency. An empty Symbol or Name is the code, an empty Narrow
// the symbol.
type Currency struct {
	Symbol string `json:",omitempty"`
	Narrow string `json:",omitempty"`
	Name   string `json:",omitempty"`
	Plural Forms  `json:",omitempty"` // the name after a number; absent means Name or the code
	// Lead is what the name display writes before the number besides the name after it, and
	// Separators those it uses for this currency. Compact amounts have neither.
	Lead string `json:",omitempty"`
	// Trail is written in front of the name after a number, except after a compact one.
	Trail      string   `json:",omitempty"`
	Separators *Symbols `json:",omitempty"`
}

// Units are the units Intl sanctions, the same in every locale.
const Units = "acre bit byte celsius centimeter day degree fahrenheit fluid-ounce foot gallon gigabit gigabyte gram hectare hour inch kilobit kilobyte kilogram kilometer liter megabit megabyte meter microsecond mile mile-scandinavian milliliter millimeter millisecond minute month nanosecond ounce percent petabyte pound second stone terabit terabyte week yard year"
