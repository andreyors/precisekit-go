package whatwg_test

import (
	"testing"

	"github.com/andreyors/precisekit-go/internal/whatwg"
)

var urls = []struct{ name, s string }{
	{"simple", "https://example.com/path/to/page"},
	{"full", "HTTPS://user:pw@Sub.Example.COM:8443/a/./b/../c%20d/e f?q=1&token=abc def#frag ment"},
	{"ipv4", "http://192.168.0.1:80/x"},
	{"ipv6", "http://[2001:db8::1]:8080/x"},
	{"idn", "http://bücher.example/straße?x=é"},
}

func BenchmarkParse(b *testing.B) {
	for _, in := range urls {
		b.Run(in.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				whatwg.Parse(in.s)
			}
		})
	}
}

func BenchmarkHref(b *testing.B) {
	u, _ := whatwg.Parse(urls[1].s)
	b.ReportAllocs()
	for b.Loop() {
		_ = u.Href()
	}
}

func BenchmarkValidDomain(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		whatwg.ValidDomain("www.xn--bcher-kva.xn--mgbh0fb.example")
	}
}
