package jsdata

import (
	"strconv"
	"strings"
	"testing"
	"time"
)

func BenchmarkJSData(b *testing.B) {
	at := time.Date(2024, 6, 15, 12, 34, 56, 789e6, time.UTC)
	small := map[string]int{"name": 1, "id": 2, "10": 3, "2": 4, "email": 5, "created": 6}
	large := map[string]int{}
	for i := range 500 {
		large["key"+strconv.Itoa(i*7919%500)] = i
		large[strconv.Itoa(i)] = i
	}
	long := strings.Repeat("abcdefgh é 😀 ", 100)
	bad := strings.Repeat("abcdefgh\xffxx", 100)
	for name, f := range map[string]func(){
		"Number":       func() { Number(1234567.891) },
		"NumberInt":    func() { Number(42) },
		"NumberExp":    func() { Number(1.5e-9) },
		"ISO":          func() { ISO(at) },
		"Compare":      func() { Compare(long, long+"x") },
		"DecodeValid":  func() { DecodeUTF8(long) },
		"DecodeBroken": func() { DecodeUTF8(bad) },
		"KeysSmall":    func() { Keys(small) },
		"KeysLarge":    func() { Keys(large) },
	} {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				f()
			}
		})
	}
}
