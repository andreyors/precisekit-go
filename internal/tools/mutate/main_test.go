package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestMutants(t *testing.T) {
	const src = `package p

import "math/big"

const (
	first = iota
	limit = 0x0f
	name  = "n"
)

func f(a, b int, x, y *big.Int) {
	if a < b && a != 0 {
		a += b % 2
		a++
	}
	x.Add(x, y).Quo(x, y)
	_ = x.Cmp(y) >= 0
}
`
	found, err := mutants("p.go", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, m := range found {
		got = append(got, m.before+" -> "+m.after)
		if string(m.apply([]byte(src))) == src {
			t.Errorf("mutant %q changes nothing", got[len(got)-1])
		}
	}
	want := []string{
		"iota -> (iota) + 1",
		"0x0f -> 16",
		"a < b && a != 0 -> !(a < b && a != 0)",
		"< -> <=",
		"&& -> ||",
		"!= -> ==",
		"0 -> 1",
		"+= -> -=",
		"% -> *",
		"2 -> 3",
		"++ -> --",
		"Add -> Sub",
		"Quo -> Mul",
		"Quo -> Rem",
		">= -> >",
		"0 -> 1",
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("mutants:\n got %q\nwant %q", got, want)
	}
}

func TestRunReportsSurvivors(t *testing.T) {
	const src = `package fixture

func Max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func Greet(s string) string { return "hi " + s }
`
	const test = `package fixture

import "testing"

func TestMax(t *testing.T) {
	if Max(2, 1) != 2 || Max(1, 2) != 2 {
		t.Fatal("wrong maximum")
	}
	if Greet("a") != "hi a" {
		t.Fatal("wrong greeting")
	}
}
`
	dir := t.TempDir()
	for name, content := range map[string]string{
		"go.mod":          "module fixture\n\ngo 1.27\n",
		"fixture.go":      src,
		"fixture_test.go": test,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	var out bytes.Buffer
	sum, err := run(t.Context(), dir, time.Minute, 2, &out)
	if err != nil {
		t.Fatal(err)
	}
	// ">=" is equivalent for a maximum; negating the condition is caught; "-" on
	// strings does not compile.
	want := summary{killed: 1, notCompiled: 1, survived: 1}
	if sum != want {
		t.Errorf("summary = %v, want %v\n%s", sum, want, out.String())
	}
	line := filepath.Join(dir, "fixture.go") + ":4:7 > -> >=\n"
	if !strings.HasPrefix(out.String(), line) {
		t.Errorf("output %q does not start with %q", out.String(), line)
	}
	after, err := os.ReadFile(filepath.Join(dir, "fixture.go"))
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != src {
		t.Error("the real source file was modified")
	}
}
