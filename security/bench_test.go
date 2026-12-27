package security_test

import (
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/security"
)

func bench(b *testing.B, f func()) {
	b.ReportAllocs()
	for b.Loop() {
		f()
	}
}

func BenchmarkSanitizeFilename(b *testing.B) {
	bench(b, func() {
		_, _ = security.SanitizeFilename("Quarterly report (final): v2/draft?.pdf", security.FilenameOptions{})
	})
}
func BenchmarkSanitizeFilenameLong(b *testing.B) {
	name := strings.Repeat("Ünïcode name  ", 100) + ".tar.gz"
	bench(b, func() { _, _ = security.SanitizeFilename(name, security.FilenameOptions{}) })
}
func BenchmarkSanitizeURLForLogging(b *testing.B) {
	bench(b, func() {
		security.SanitizeURLForLogging("https://u:p@api.example.com/v1/pay?amount=100&Token=abc123&ref=INV%2D42&password=x#f", security.LogOptions{})
	})
}
func BenchmarkIsSafeRelativePath(b *testing.B) {
	bench(b, func() { security.IsSafeRelativePath("uploads/2026/12/invoice-000123.pdf") })
}
func BenchmarkSafeRedirectTarget(b *testing.B) {
	o := security.RedirectOptions{AllowedOrigins: []string{"https://app.example.com", "https://pay.example.com"}}
	b.Run("accepted", func(b *testing.B) {
		bench(b, func() {
			_, _ = security.SafeRedirectTarget("https://pay.example.com/checkout/return?id=42", "/home", o)
		})
	})
	b.Run("fallback", func(b *testing.B) {
		bench(b, func() { _, _ = security.SafeRedirectTarget("https://evil.example.net/phish", "/home", o) })
	})
}
func BenchmarkIsSafeRedirectURL(b *testing.B) {
	o := security.RedirectOptions{AllowedOrigins: []string{"https://app.example.com", "https://pay.example.com"}}
	b.Run("path", func(b *testing.B) {
		bench(b, func() { security.IsSafeRedirectURL("/account/orders?page=2&sort=date%20desc", o) })
	})
	b.Run("absolute", func(b *testing.B) {
		bench(b, func() { security.IsSafeRedirectURL("https://pay.example.com/checkout/return?id=42", o) })
	})
}
