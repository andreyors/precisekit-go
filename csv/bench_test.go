package csv_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/csv"
)

var (
	plain  = "id,name,amount,currency,status\n" + strings.Repeat("1001,Somchai Jaidee,1500.00,THB,paid\r\n", 1000)
	quoted = "id,name,amount,note\n" + strings.Repeat(`1001,"Jaidee, Somchai",1500,"said ""ok"" twice"`+"\n", 1000)
)

func BenchmarkParse(b *testing.B) {
	for _, c := range []struct{ name, s string }{{"plain", plain}, {"quoted", quoted}} {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(c.s)))
			for b.Loop() {
				if _, err := csv.Parse(c.s, csv.ParseOptions{}); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// BenchmarkParseFields reads 1 MiB of equal unquoted fields, two to a row or one.
func BenchmarkParseFields(b *testing.B) {
	for _, size := range []int{8, 100, 129, 200, 1000, 100_000} {
		field := strings.Repeat("x", size)
		for _, c := range []struct{ name, row string }{{"two", field + "," + field + "\n"}, {"one", field + "\n"}} {
			input := strings.Repeat(c.row, (1<<20)/len(c.row))
			b.Run(c.name+"/"+strconv.Itoa(size), func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(int64(len(input)))
				for b.Loop() {
					if _, err := csv.Parse(input, csv.ParseOptions{MaxRows: 1 << 20}); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}

func BenchmarkParseRecords(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, err := csv.ParseRecords(plain, csv.ParseOptions{}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkFormatRow(b *testing.B) {
	row := []any{1001, "Somchai Jaidee", 1500.25, "THB", "=HYPERLINK(1)", `a "quoted", cell`, nil, true}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := csv.FormatRow(row, csv.Options{}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkEscapeCell(b *testing.B) {
	for _, c := range []struct {
		name  string
		value any
	}{{"plain", "Somchai Jaidee"}, {"quoted", `a "quoted", cell`}, {"formula", "=HYPERLINK(1)"}, {"number", 1500.25}} {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := csv.EscapeCell(c.value, csv.Options{}); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
