package security_test

import (
	"strings"
	"testing"

	"github.com/andreyors/precisekit-go/internal/alloctest"
	"github.com/andreyors/precisekit-go/security"
)

func TestAllocsSecurity(t *testing.T) {
	long := strings.Repeat("Ünïcode name  ", 100) + ".tar.gz"
	o := security.RedirectOptions{AllowedOrigins: []string{"https://app.example.com", "https://pay.example.com"}}
	alloctest.Check(t,
		alloctest.Case{Name: "SanitizeFilename", Allocs: 1, Bytes: 48, Run: func() {
			_, _ = security.SanitizeFilename("Quarterly report (final): v2/draft?.pdf", security.FilenameOptions{})
		}},
		alloctest.Case{Name: "SanitizeFilename/long", Allocs: 2, Bytes: 2112, Run: func() { _, _ = security.SanitizeFilename(long, security.FilenameOptions{}) }},
		alloctest.Case{Name: "SanitizeURLForLogging", Allocs: 7, Bytes: 440, Run: func() {
			security.SanitizeURLForLogging("https://u:p@api.example.com/v1/pay?amount=100&Token=abc123&ref=INV%2D42&password=x#f", security.LogOptions{})
		}},
		alloctest.Case{Name: "IsSafeRelativePath", Run: func() { security.IsSafeRelativePath("uploads/2026/12/invoice-000123.pdf") }},
		alloctest.Case{Name: "IsSafeRedirectURL/path", Run: func() { security.IsSafeRedirectURL("/account/orders?page=2&sort=date%20desc", o) }},
		alloctest.Case{Name: "IsSafeRedirectURL/absolute", Allocs: 4, Bytes: 496, Run: func() { security.IsSafeRedirectURL("https://pay.example.com/checkout/return?id=42", o) }},
		alloctest.Case{Name: "SafeRedirectTarget/accepted", Allocs: 4, Bytes: 496, Run: func() {
			_, _ = security.SafeRedirectTarget("https://pay.example.com/checkout/return?id=42", "/home", o)
		}},
		alloctest.Case{Name: "SafeRedirectTarget/fallback", Allocs: 4, Bytes: 488, Run: func() { _, _ = security.SafeRedirectTarget("https://evil.example.net/phish", "/home", o) }},
	)
}
