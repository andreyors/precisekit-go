//go:build unix

package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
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

// runAsCommand makes the test binary behave as the mutate command.
const runAsCommand = "MUTATE_RUN_AS_COMMAND"

func TestMain(m *testing.M) {
	if os.Getenv(runAsCommand) != "" {
		os.Unsetenv(runAsCommand)
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func command(t *testing.T, args ...string) (code int, out string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], args...)
	// A broken argument check would run on "", the working directory: keep it empty, or the
	// command mutates this package over and over.
	cmd.Dir = t.TempDir()
	cmd.Env = append(os.Environ(), runAsCommand+"=1")
	data, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		t.Fatal(err)
	}
	return cmd.ProcessState.ExitCode(), string(data)
}

func module(t *testing.T, src, test string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range map[string]string{"go.mod": "module fixture\n\ngo 1.27\n", "fixture.go": src, "fixture_test.go": test} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestCommand(t *testing.T) {
	const usage = "usage: mutate "
	const test = "package fixture\nimport \"testing\"\nfunc TestOne(t *testing.T) { if One() != 1 { t.Fatal() } }\n"
	clean := module(t, "package fixture\n\nfunc One() int { return 1 }\n", test)
	surviving := module(t, "package fixture\n\nfunc One() int { _ = 5; return 1 }\n", test)

	for name, args := range map[string][]string{
		"no directory":    nil,
		"two directories": {clean, clean},
		"no workers":      {"-workers=0", clean},
		"no time":         {"-timeout=0", clean},
		"negative time":   {"-timeout=-1s", clean},
	} {
		t.Run("given "+name+", when run, then it explains the usage and exits 2", func(t *testing.T) {
			if code, out := command(t, args...); code != 2 || !strings.HasPrefix(out, usage) {
				t.Errorf("exit %d, output %q", code, out)
			}
		})
	}
	t.Run("given one worker and a nanosecond, when run, then the arguments are accepted", func(t *testing.T) {
		if _, out := command(t, "-workers=1", "-timeout=1ns", clean); strings.Contains(out, usage) {
			t.Errorf("output %q", out)
		}
	})
	t.Run("given tests that kill every mutant, when run, then it exits 0", func(t *testing.T) {
		if code, out := command(t, clean); code != 0 {
			t.Errorf("exit %d, output %q", code, out)
		}
	})
	t.Run("given a surviving mutant, when run, then it exits 1", func(t *testing.T) {
		if code, out := command(t, surviving); code != 1 {
			t.Errorf("exit %d, output %q", code, out)
		}
	})
	t.Run("given a directory without a package, when run, then it reports the failure and exits 2", func(t *testing.T) {
		if code, out := command(t, t.TempDir()); code != 2 || !strings.HasPrefix(out, "mutate: ") {
			t.Errorf("exit %d, output %q", code, out)
		}
	})
	t.Run("given a request for help, when run, then half of the processors are the default", func(t *testing.T) {
		_, out := command(t, "-h")
		if want := "(default " + strconv.Itoa(defaultWorkers(runtime.NumCPU())) + ")"; !strings.Contains(out, want) {
			t.Errorf("help %q lacks %q", out, want)
		}
	})
}

func TestDefaultWorkers(t *testing.T) {
	for cpus, want := range map[int]int{1: 1, 2: 1, 4: 2, 10: 5} {
		if got := defaultWorkers(cpus); got != want {
			t.Errorf("defaultWorkers(%d) = %d, want %d", cpus, got, want)
		}
	}
}

func TestMutantSelection(t *testing.T) {
	list := func(t *testing.T, src string) []mutant {
		t.Helper()
		found, err := mutants("p.go", []byte(src))
		if err != nil {
			t.Fatal(err)
		}
		return found
	}
	t.Run("given nested operators, when listed, then the mutants are in source order", func(t *testing.T) {
		found := list(t, "package p\n\nfunc f(a int) bool { return a+a*a < a }\n")
		var cols []int
		for _, m := range found {
			cols = append(cols, m.col)
		}
		if len(cols) != 3 || !slices.IsSorted(cols) {
			t.Errorf("columns = %v", cols)
		}
	})
	t.Run("given an import other than math/big, when listed, then method names stay", func(t *testing.T) {
		if found := list(t, "package p\n\nimport \"time\"\n\nfunc f(t time.Time) { t.Add(0) }\n"); len(found) != 1 {
			t.Errorf("mutants = %d, want that of the literal only", len(found))
		}
	})
	t.Run("given boolean constants, when listed, then they are not shifted", func(t *testing.T) {
		if found := list(t, "package p\n\nconst yes, no = true, false\n"); len(found) != 0 {
			t.Errorf("mutants = %d", len(found))
		}
	})
}
