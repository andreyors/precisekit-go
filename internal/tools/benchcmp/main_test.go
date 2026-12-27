package main

import (
	"bytes"
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// sample is one benchmark with its ns/op and allocs/op in every run.
type sample struct {
	pkg, name string
	ns        []float64
	allocs    []int
}

// output writes what the runs of the test binaries print for the samples.
func output(t *testing.T, samples ...sample) string {
	t.Helper()
	var text strings.Builder
	for _, s := range samples {
		for i, ns := range s.ns {
			fmt.Fprintf(&text, "goos: linux\npkg: example.org/m/%s\n%s-4 \t 100\t %g ns/op\t 5.00 MB/s\t 16 B/op\t %d allocs/op\nPASS\n",
				s.pkg, s.name, ns, s.allocs[i%len(s.allocs)])
		}
	}
	path := filepath.Join(t.TempDir(), "out.txt")
	if err := os.WriteFile(path, []byte(text.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func one(ns float64, allocs ...int) sample {
	return sample{"decimal", "BenchmarkParse/long", []float64{ns, ns, ns}, allocs}
}

func TestCompare(t *testing.T) {
	stream := func(ns float64, allocs int) sample {
		return sample{"stream", "BenchmarkStream", []float64{ns}, []int{allocs}}
	}
	for _, c := range []struct {
		name       string
		flags      []string
		base, head sample
		code       int
		want       string
	}{
		{"same", nil, one(100, 2), one(100, 2), 0, "1 compared, 0 failed, 0 warnings"},
		{"at the warning threshold", nil, one(100, 2), one(115, 2), 0, "0 failed, 0 warnings"},
		{"slower, warning", nil, one(100, 2), one(120, 2), 0, "0 failed, 1 warnings"},
		{"at the failure threshold", nil, one(100, 2), one(130, 2), 0, "0 failed, 1 warnings"},
		{"too slow", nil, one(100, 2), one(131, 2), 1, "1 failed"},
		{"faster", nil, one(100, 2), one(50, 2), 0, "0 failed, 0 warnings"},
		{"thresholds are flags", []string{"-fail", "3", "-warn", "2"}, one(100, 2), one(250, 2), 0, "0 failed, 1 warnings"},
		{
			"median, not mean", nil, one(100, 2),
			sample{"decimal", "BenchmarkParse/long", []float64{100, 101, 9000}, []int{2}}, 0, "0 failed, 0 warnings",
		},
		{"one more allocation", nil, one(100, 2), one(100, 3), 1, "allocs/op 2 -> 3"},
		{"first allocation", nil, one(100, 0), one(100, 1), 1, "allocs/op 0 -> 1"},
		{"allocations jitter by one", nil, one(100, 20, 21, 20), one(100, 21, 21, 20), 0, "0 failed"},
		{"allocations up by two", nil, one(100, 20, 22, 20), one(100, 22), 1, "allocs/op 20 -> 22"},
		{"large counts jitter by more", nil, one(100, 72000, 72006, 72000), one(100, 72004, 72004, 72000), 0, "0 failed"},
		{"large count up", nil, one(100, 72000, 72010, 72000), one(100, 72010), 1, "allocs/op 72000 -> 72010"},
		{"fewer allocations", nil, one(100, 3), one(100, 2), 0, "0 failed"},
		{"report only", nil, stream(100, 1), stream(900, 9), 0, "report only"},
		{"report list is a flag", []string{"-report", ""}, stream(100, 1), stream(900, 1), 1, "1 failed"},
	} {
		t.Run(c.name, func(t *testing.T) {
			var out, errs bytes.Buffer
			code := run(append(c.flags, output(t, c.base), output(t, c.head)), &out, &errs)
			if code != c.code || !strings.Contains(out.String(), c.want) {
				t.Errorf("exit %d, want %d with %q in:\n%s%s", code, c.code, c.want, &out, &errs)
			}
		})
	}
}

func TestCompareReportsWhatIsNotCompared(t *testing.T) {
	old := sample{"text", "BenchmarkGone", []float64{1}, []int{0}}
	added := sample{"text", "BenchmarkAdded", []float64{1}, []int{0}}
	var out, errs bytes.Buffer
	code := run([]string{output(t, one(1, 0), old), output(t, one(1, 0), added)}, &out, &errs)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, &errs)
	}
	for _, want := range []string{"only in head: text BenchmarkAdded-4", "only in base: text BenchmarkGone-4"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("no %q in:\n%s", want, &out)
		}
	}
}

func TestCompareNoise(t *testing.T) {
	a := sample{"text", "BenchmarkA", []float64{100}, []int{0}}
	b := sample{"text", "BenchmarkB", []float64{100}, []int{0}}
	slow, fast := a, b
	slow.ns, fast.ns = []float64{110}, []float64{80}
	var out, errs bytes.Buffer
	run([]string{output(t, a, b), output(t, slow, fast)}, &out, &errs)
	// The distance from 1 counts in both directions: 100/80 is 1.25.
	if want := "noise: median 1.250x, p95 1.250x, max 1.250x"; !strings.Contains(out.String(), want) {
		t.Errorf("no %q in:\n%s", want, &out)
	}
}

func TestCompareNothingFails(t *testing.T) {
	var out, errs bytes.Buffer
	if code := run([]string{output(t), output(t)}, &out, &errs); code != 1 {
		t.Errorf("exit %d for two empty runs, want 1", code)
	}
	if code := run([]string{"/does/not/exist", output(t)}, &out, &errs); code != 2 {
		t.Errorf("exit %d for a missing file, want 2", code)
	}
}

func TestPrune(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "bench_test.go")
	source := `package p

import (
	"strings"
	"testing"
)

func BenchmarkKept(b *testing.B) {}

// BenchmarkNew needs an API that base lacks.
func BenchmarkNew(b *testing.B) {
	_ = strings.Repeat(Missing, 2)
}

var table = []int{Gone}
`
	log := filepath.Join(dir, "log")
	for path, text := range map[string]string{
		file: source,
		log: "# example.org/m/p\np/bench_test.go:12:21: undefined: Missing\n" +
			"p/bench_test.go:15:19: undefined: Gone\n",
	} {
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var out, errs bytes.Buffer
	if code := run([]string{"prune", dir, log}, &out, &errs); code != 0 {
		t.Fatalf("exit %d: %s", code, &errs)
	}
	if got, want := out.String(), "BenchmarkNew\ntable\n"; got != want {
		t.Errorf("removed %q, want %q", got, want)
	}
	pruned, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), file, pruned, 0); err != nil {
		t.Fatalf("pruned file does not parse: %v\n%s", err, pruned)
	}
	text := string(pruned)
	if !strings.Contains(text, "BenchmarkKept") || strings.Contains(text, "Missing") || strings.Contains(text, "Gone") {
		t.Errorf("pruned file:\n%s", text)
	}

	// The next build reports the import that nothing uses any more.
	if err := os.WriteFile(log, []byte("p/bench_test.go:4:2: \"strings\" imported and not used\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code := run([]string{"prune", dir, log}, &out, &errs); code != 0 {
		t.Fatalf("exit %d for an unused import: %s", code, &errs)
	}
	pruned, err = os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(pruned), `_ "strings"`) {
		t.Errorf("unused import is not blanked:\n%s", pruned)
	}

	// An error outside the test files cannot be pruned away.
	if err := os.WriteFile(log, []byte("p/lib.go:3:1: syntax error\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code := run([]string{"prune", dir, log}, &out, &errs); code != 1 {
		t.Errorf("exit %d when nothing can be removed, want 1", code)
	}
}
