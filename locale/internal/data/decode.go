package data

import (
	"bytes"
	"errors"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// Decode reads the JSON of a data file, without its Tag. It does the work of encoding/json
// for this one schema, several times faster and keeping far fewer objects: equal strings are
// kept once, strings and Forms share blocks of memory. Unknown keys are ignored and null is
// the zero value. Nothing of text is retained.
func Decode(text []byte) (*Locale, error) {
	d := decoder{text: text, interned: make(map[string]string, 4096)}
	l := &Locale{}
	d.object(func(key []byte) {
		switch string(key) {
		case "Numbers":
			d.numbers(&l.Numbers)
		case "Dates":
			d.dates(&l.Dates)
		case "Zones":
			d.zones(&l.Zones)
		default:
			d.skip(0)
		}
	})
	d.space()
	if d.err == nil && d.at < len(d.text) {
		d.fail()
	}
	if d.err != nil {
		return nil, d.err
	}
	return l, nil
}

// Sizes of the blocks that strings and Forms share.
const (
	stringBlock = 8 << 10
	formBlock   = 256
)

// decoder reads text from at. The first failure is kept in err and moves at to the end,
// which ends every loop.
type decoder struct {
	text     []byte
	at       int
	err      error
	interned map[string]string
	block    strings.Builder // strings are cut from it; it never grows beyond its capacity
	forms    []Form          // Forms are cut from it
	scratch  []Form
	escaped  []byte
}

func (d *decoder) fail() {
	if d.err == nil {
		d.err = errors.New("malformed locale data at byte " + strconv.Itoa(d.at))
	}
	d.at = len(d.text)
}

func (d *decoder) space() {
	for d.at < len(d.text) {
		switch d.text[d.at] {
		case ' ', '\t', '\n', '\r':
			d.at++
		default:
			return
		}
	}
}

// next reports whether c comes next, and reads it if so.
func (d *decoder) next(c byte) bool {
	d.space()
	if d.at < len(d.text) && d.text[d.at] == c {
		d.at++
		return true
	}
	return false
}

func (d *decoder) expect(c byte) {
	if !d.next(c) {
		d.fail()
	}
}

// null reports whether the value is null, and reads it if so.
func (d *decoder) null() bool {
	d.space()
	if d.at+4 <= len(d.text) && string(d.text[d.at:d.at+4]) == "null" {
		d.at += 4
		return true
	}
	return false
}

// object reads an object, value reading the value of each key.
func (d *decoder) object(value func(key []byte)) {
	if d.null() {
		return
	}
	d.expect('{')
	if d.next('}') {
		return
	}
	for d.err == nil {
		key := d.quoted()
		d.expect(':')
		value(key)
		if !d.next(',') {
			d.expect('}')
			return
		}
	}
}

// array reads an array, value reading the element of each index. It reports whether there
// was one rather than null.
func (d *decoder) array(value func(i int)) bool {
	if d.null() {
		return false
	}
	d.expect('[')
	if d.next(']') {
		return true
	}
	for i := 0; d.err == nil; i++ {
		value(i)
		if !d.next(',') {
			d.expect(']')
			break
		}
	}
	return true
}

// fixed reads an array into one of a fixed length, ignoring what is beyond it.
func fixed[T any](d *decoder, into []T, element func(*T)) {
	d.array(func(i int) {
		if i < len(into) {
			element(&into[i])
		} else {
			d.skip(0)
		}
	})
}

// list reads an array of any length, nil for null, holding no more than its elements.
func list[T any](d *decoder, element func(*T)) []T {
	out := []T{}
	if !d.array(func(int) {
		var zero T
		out = append(out, zero)
		element(&out[len(out)-1])
	}) {
		return nil
	}
	return slices.Clip(slices.Clone(out))
}

// skip reads over a value of any kind.
func (d *decoder) skip(depth int) {
	d.space()
	switch {
	case depth > 16 || d.at >= len(d.text):
		d.fail()
	case d.text[d.at] == '{':
		d.object(func([]byte) { d.skip(depth + 1) })
	case d.text[d.at] == '[':
		d.array(func(int) { d.skip(depth + 1) })
	case d.text[d.at] == '"':
		d.quoted()
	case !d.null():
		start := d.at
		for d.at < len(d.text) && strings.IndexByte("+-.0123456789Eaeflrstu", d.text[d.at]) >= 0 {
			d.at++
		}
		if d.at == start {
			d.fail()
		}
	}
}

// quoted reads a string and returns its bytes, which are valid until the next one.
func (d *decoder) quoted() []byte {
	d.expect('"')
	rest := d.text[d.at:]
	end := bytes.IndexByte(rest, '"')
	if end < 0 {
		d.fail()
		return nil
	}
	if escape := bytes.IndexByte(rest[:end], '\\'); escape >= 0 {
		start := d.at
		d.at += escape
		return d.unescape(start)
	}
	d.at += end + 1
	return rest[:end]
}

// unescape reads the rest of a string that starts at start and has an escape at d.at.
func (d *decoder) unescape(start int) []byte {
	d.escaped = append(d.escaped[:0], d.text[start:d.at]...)
	for d.at < len(d.text) {
		c := d.text[d.at]
		d.at++
		if c == '"' {
			return d.escaped
		}
		if c != '\\' {
			d.escaped = append(d.escaped, c)
			continue
		}
		if d.at >= len(d.text) {
			break
		}
		c = d.text[d.at]
		d.at++
		switch c {
		case '"', '\\', '/':
		case 'b':
			c = '\b'
		case 'f':
			c = '\f'
		case 'n':
			c = '\n'
		case 'r':
			c = '\r'
		case 't':
			c = '\t'
		case 'u':
			r := d.hex()
			if utf16.IsSurrogate(r) {
				pair := utf8.RuneError
				if d.at+1 < len(d.text) && d.text[d.at] == '\\' && d.text[d.at+1] == 'u' {
					back := d.at
					d.at += 2
					if pair = utf16.DecodeRune(r, d.hex()); pair == utf8.RuneError {
						d.at = back
					}
				}
				r = pair
			}
			d.escaped = utf8.AppendRune(d.escaped, r)
			continue
		default:
			d.fail()
			return nil
		}
		d.escaped = append(d.escaped, c)
	}
	d.fail()
	return nil
}

// hex reads the four digits of a \u escape.
func (d *decoder) hex() rune {
	if d.at+4 > len(d.text) {
		d.fail()
		return 0
	}
	n, err := strconv.ParseUint(string(d.text[d.at:d.at+4]), 16, 16)
	if err != nil {
		d.fail()
		return 0
	}
	d.at += 4
	return rune(n)
}

// keep returns b as a string, the same one for equal bytes.
func (d *decoder) keep(b []byte) string {
	if len(b) == 0 {
		return ""
	}
	if s, ok := d.interned[string(b)]; ok {
		return s
	}
	if d.block.Cap()-d.block.Len() < len(b) {
		d.block = strings.Builder{}
		d.block.Grow(max(stringBlock, len(b)))
	}
	start := d.block.Len()
	d.block.Write(b)
	s := d.block.String()[start:]
	d.interned[s] = s
	return s
}

func (d *decoder) str(into *string) {
	if !d.null() {
		*into = d.keep(d.quoted())
	}
}

func (d *decoder) int(into *int) {
	if d.null() {
		return
	}
	start := d.at
	if d.at < len(d.text) && d.text[d.at] == '-' {
		d.at++
	}
	n := 0
	digits := d.at
	for d.at < len(d.text) && d.text[d.at] >= '0' && d.text[d.at] <= '9' && d.at-digits < 18 {
		n = n*10 + int(d.text[d.at]-'0')
		d.at++
	}
	if d.at == digits {
		d.fail()
		return
	}
	if d.text[start] == '-' {
		n = -n
	}
	*into = n
}

func (d *decoder) strs(into []string) { fixed(d, into, d.str) }

// formSet reads an object of strings, nil for null.
func (d *decoder) formSet(into *Forms) {
	if d.null() {
		return
	}
	d.scratch = d.scratch[:0]
	d.object(func(key []byte) {
		f := Form{Key: d.keep(key)}
		d.str(&f.Value)
		d.scratch = append(d.scratch, f)
	})
	n := len(d.scratch)
	if n == 0 {
		*into = Forms{}
		return
	}
	if cap(d.forms)-len(d.forms) < n {
		d.forms = make([]Form, 0, max(formBlock, n))
	}
	start := len(d.forms)
	d.forms = append(d.forms, d.scratch...)
	*into = d.forms[start:len(d.forms):len(d.forms)]
}

// table reads an object into a Table sorted by key.
func table[V any](d *decoder, into *Table[V], value func(*V)) {
	if d.null() {
		return
	}
	out := Table[V]{}
	d.object(func(key []byte) {
		out = append(out, Entry[V]{Key: d.keep(key)})
		value(&out[len(out)-1].Value)
	})
	byKey := func(a, b Entry[V]) int { return strings.Compare(a.Key, b.Key) }
	if !slices.IsSortedFunc(out, byKey) {
		slices.SortFunc(out, byKey)
	}
	*into = slices.Clip(slices.Clone(out))
}

func (d *decoder) signed(into *Signed) { d.strs(into[:]) }

func (d *decoder) signedPair(into *[2]Signed) { fixed(d, into[:], d.signed) }

func (d *decoder) symbols(into *Symbols) {
	d.object(func(key []byte) {
		switch string(key) {
		case "Decimal":
			d.str(&into.Decimal)
		case "Group":
			d.str(&into.Group)
		case "Primary":
			d.int(&into.Primary)
		case "Secondary":
			d.int(&into.Secondary)
		case "Minimum":
			d.int(&into.Minimum)
		default:
			d.skip(0)
		}
	})
}

func (d *decoder) symbolsPointer(into **Symbols) {
	if d.null() {
		return
	}
	*into = &Symbols{}
	d.symbols(*into)
}

func (d *decoder) compacts(into *[]Compact) {
	*into = list(d, func(c *Compact) {
		d.object(func(key []byte) {
			switch string(key) {
			case "Exponent":
				d.int(&c.Exponent)
			case "Forms":
				d.formSet(&c.Forms)
			default:
				d.skip(0)
			}
		})
	})
}

func (d *decoder) override(into *Override) {
	d.object(func(key []byte) {
		switch string(key) {
		case "Pattern":
			d.signed(&into.Pattern)
		case "Symbols":
			d.symbolsPointer(&into.Symbols)
		default:
			d.skip(0)
		}
	})
}

func (d *decoder) currency(into *Currency) {
	d.object(func(key []byte) {
		switch string(key) {
		case "Symbol":
			d.str(&into.Symbol)
		case "Narrow":
			d.str(&into.Narrow)
		case "Name":
			d.str(&into.Name)
		case "Plural":
			d.formSet(&into.Plural)
		case "Lead":
			d.str(&into.Lead)
		case "Trail":
			d.str(&into.Trail)
		case "Separators":
			d.symbolsPointer(&into.Separators)
		default:
			d.skip(0)
		}
	})
}

func (d *decoder) numbers(n *NumberData) {
	d.object(func(key []byte) {
		switch string(key) {
		case "Zero":
			d.str(&n.Zero)
		case "Plural":
			d.str(&n.Plural)
		case "Decimal":
			d.symbols(&n.Decimal)
		case "Percent":
			d.symbolsPointer(&n.Percent)
		case "Money":
			d.symbolsPointer(&n.Money)
		case "Accounting":
			d.symbolsPointer(&n.Accounting)
		case "Name":
			d.symbolsPointer(&n.Name)
		case "Negative":
			d.str(&n.Negative)
		case "Plus":
			d.str(&n.Plus)
		case "Exponent":
			d.str(&n.Exponent)
		case "NegativeExponent":
			d.str(&n.NegativeExponent)
		case "PercentPattern":
			d.signed(&n.PercentPattern)
		case "Currency":
			d.signedPair(&n.Currency)
		case "Alpha":
			d.signedPair(&n.Alpha)
		case "CurrencyName":
			d.formSet(&n.CurrencyName)
		case "Overrides":
			table(d, &n.Overrides, d.override)
		case "Compact":
			fixed(d, n.Compact[:], d.compacts)
		case "CurrencyCompact":
			d.compacts(&n.CurrencyCompact)
		case "AlphaCompact":
			d.compacts(&n.AlphaCompact)
		case "Units":
			fixed(d, n.Units[:], func(t *Table[Forms]) { table(d, t, d.formSet) })
		case "Per":
			fixed(d, n.Per[:], func(t *Table[[2]string]) {
				table(d, t, func(around *[2]string) { d.strs(around[:]) })
			})
		case "Compounds":
			fixed(d, n.Compounds[:], func(t *Table[Forms]) { table(d, t, d.formSet) })
		case "Currencies":
			table(d, &n.Currencies, d.currency)
		case "CompactPercent":
			n.CompactPercent = list(d, d.formSet)
		default:
			d.skip(0)
		}
	})
}

func (d *decoder) dates(x *DateData) {
	d.object(func(key []byte) {
		switch string(key) {
		case "Eras":
			fixed(d, x.Eras[:], func(a *[3]string) { d.strs(a[:]) })
		case "Months":
			fixed(d, x.Months[:], func(a *[3][12]string) {
				fixed(d, a[:], func(b *[12]string) { d.strs(b[:]) })
			})
		case "Weekdays":
			fixed(d, x.Weekdays[:], func(a *[7]string) { d.strs(a[:]) })
		case "TinyWeekdays":
			d.strs(x.TinyWeekdays[:])
		case "DayPeriods":
			d.strs(x.DayPeriods[:])
		case "LowerDayPeriods":
			d.strs(x.LowerDayPeriods[:])
		case "Weeks":
			fixed(d, x.Weeks[:], d.int)
		case "Calendar":
			d.str(&x.Calendar)
		case "Digits":
			d.str(&x.Digits)
		case "Minus":
			d.str(&x.Minus)
		case "Patterns":
			fixed(d, x.Patterns[:], func(a *[5]string) { d.strs(a[:]) })
		case "StyleWeekdays":
			x.StyleWeekdays = list(d, func(a *[7]string) { d.strs(a[:]) })
		case "StyleMonths":
			x.StyleMonths = list(d, func(a *[12]string) { d.strs(a[:]) })
		case "StyleEras":
			x.StyleEras = list(d, func(a *[2]string) { d.strs(a[:]) })
		case "StylePeriods":
			x.StylePeriods = list(d, func(a *[24]string) { d.strs(a[:]) })
		case "Relative":
			fixed(d, x.Relative[:], func(a *[2][6]string) {
				fixed(d, a[:], func(b *[6]string) { d.strs(b[:]) })
			})
		case "RelativePhrases":
			fixed(d, x.RelativePhrases[:], d.formSet)
		default:
			d.skip(0)
		}
	})
}

func (d *decoder) zones(z *ZoneData) {
	d.object(func(key []byte) {
		switch string(key) {
		case "OffsetDigits":
			d.str(&z.OffsetDigits)
		case "OffsetPatterns":
			fixed(d, z.OffsetPatterns[:], func(a *[2][3]string) {
				fixed(d, a[:], func(b *[3]string) { d.strs(b[:]) })
			})
		case "Names":
			d.zoneNames(z)
		default:
			d.skip(0)
		}
	})
}

// zoneNames reads the rows of names, keeping each distinct name once.
func (d *decoder) zoneNames(z *ZoneData) {
	rows := make([][4]uint16, 0, zoneIndexes)
	texts := append(make([]string, 0, zoneTexts), "")
	places := make(map[string]uint16, zoneTexts)
	d.array(func(int) {
		var row [4]uint16
		fixed(d, row[:], func(place *uint16) {
			if d.null() {
				return
			}
			name := d.quoted()
			if len(name) == 0 {
				return
			}
			at, ok := places[string(name)]
			if !ok {
				if len(texts) > math.MaxUint16 {
					d.fail()
					return
				}
				at = uint16(len(texts))
				kept := d.keep(name)
				places[kept] = at
				texts = append(texts, kept)
			}
			*place = at
		})
		rows = append(rows, row)
	})
	z.Rows, z.Texts = slices.Clip(rows), slices.Clip(slices.Clone(texts))
}

// About the number of rows of names a file has, and of distinct names in them.
const (
	zoneIndexes = 3800
	zoneTexts   = 1024
)
