//go:build unix

// Command mutate runs mutation testing on one package directory:
//
//	go run ./internal/tools/mutate [-timeout 60s] [-workers n] ./numeric
//
// Each mutant changes a single site in a non-test file and is tested through
// "go test -overlay", so the real files are never modified. It exits 1 when a
// mutant survives and 2 when the run itself fails.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"io"
	"math/big"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"sync"
	"syscall"
	"time"
)

func main() {
	timeout := flag.Duration("timeout", time.Minute, "time limit for the tests of one mutant")
	workers := flag.Int("workers", defaultWorkers(runtime.NumCPU()), "mutants tested in parallel")
	flag.Parse()
	if flag.NArg() != 1 || *workers < 1 || *timeout <= 0 {
		fmt.Fprintln(os.Stderr, "usage: mutate [-timeout 60s] [-workers n] <package dir>")
		os.Exit(2)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	sum, err := run(ctx, flag.Arg(0), *timeout, *workers, os.Stdout)
	stop()
	switch {
	case err != nil:
		fmt.Fprintln(os.Stderr, "mutate:", err)
		os.Exit(2)
	case sum[survived] > 0:
		os.Exit(1)
	}
}

// defaultWorkers leaves half of the processors to the go commands that build each mutant.
func defaultWorkers(cpus int) int { return max(1, cpus/2) }

type outcome int

const (
	killed outcome = iota
	timedOut
	notCompiled
	survived
	outcomes
)

type summary [outcomes]int

// mutant replaces src[start:end] of one file with after.
type mutant struct {
	file       string // base name
	start, end int
	line, col  int
	before     string
	after      string
}

func (m mutant) apply(src []byte) []byte {
	return slices.Concat(src[:m.start], []byte(m.after), src[m.end:])
}

var swaps = map[token.Token]token.Token{
	token.LSS: token.LEQ, token.LEQ: token.LSS,
	token.GTR: token.GEQ, token.GEQ: token.GTR,
	token.EQL: token.NEQ, token.NEQ: token.EQL,
	token.ADD: token.SUB, token.SUB: token.ADD,
	token.MUL: token.QUO, token.QUO: token.MUL, token.REM: token.MUL,
	token.LAND: token.LOR, token.LOR: token.LAND,
	token.ADD_ASSIGN: token.SUB_ASSIGN, token.SUB_ASSIGN: token.ADD_ASSIGN,
	token.MUL_ASSIGN: token.QUO_ASSIGN, token.QUO_ASSIGN: token.MUL_ASSIGN,
	token.REM_ASSIGN: token.MUL_ASSIGN,
	token.INC:        token.DEC, token.DEC: token.INC,
}

var bigSwaps = map[string][]string{
	"Add": {"Sub"},
	"Sub": {"Add"},
	"Mul": {"Quo"},
	"Quo": {"Mul", "Rem"},
	"Rem": {"Quo"},
}

// mutants lists every mutation of one source file in source order.
func mutants(name string, src []byte) ([]mutant, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, name, src, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	usesBig := slices.ContainsFunc(file.Imports, func(spec *ast.ImportSpec) bool {
		path, err := strconv.Unquote(spec.Path.Value)
		return err == nil && path == "math/big"
	})

	var found []mutant
	add := func(from, to token.Pos, after string) {
		pos := fset.PositionFor(from, false)
		end := fset.PositionFor(to, false).Offset
		found = append(found, mutant{
			file: name, start: pos.Offset, end: end, line: pos.Line, col: pos.Column,
			before: string(src[pos.Offset:end]), after: after,
		})
	}
	swap := func(pos token.Pos, op token.Token) {
		if to, ok := swaps[op]; ok {
			add(pos, pos+token.Pos(len(op.String())), to.String())
		}
	}
	text := func(n ast.Node) string {
		return string(src[fset.PositionFor(n.Pos(), false).Offset:fset.PositionFor(n.End(), false).Offset])
	}

	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.ImportSpec:
			return false
		case *ast.BinaryExpr:
			swap(n.OpPos, n.Op)
		case *ast.AssignStmt:
			swap(n.TokPos, n.Tok)
		case *ast.IncDecStmt:
			swap(n.TokPos, n.Tok)
		case *ast.IfStmt:
			add(n.Cond.Pos(), n.Cond.End(), "!("+text(n.Cond)+")")
		case *ast.BasicLit:
			if n.Kind == token.INT {
				if v, ok := new(big.Int).SetString(n.Value, 0); ok {
					add(n.Pos(), n.End(), v.Add(v, big.NewInt(1)).String())
				}
			}
		case *ast.GenDecl:
			if n.Tok != token.CONST {
				break
			}
			// Declarations holding integer literals are mutated at the literal;
			// the rest, such as iota or another constant, are shifted by one.
			for _, spec := range n.Specs {
				for _, value := range spec.(*ast.ValueSpec).Values {
					if shiftable(value) {
						add(value.Pos(), value.End(), "("+text(value)+") + 1")
					}
				}
			}
		case *ast.SelectorExpr:
			if usesBig {
				for _, to := range bigSwaps[n.Sel.Name] {
					add(n.Sel.Pos(), n.Sel.End(), to)
				}
			}
		}
		return true
	})
	slices.SortStableFunc(found, func(a, b mutant) int { return a.start - b.start })
	return found, nil
}

// shiftable reports whether a constant value may be an integer that no literal
// mutation reaches.
func shiftable(value ast.Expr) bool {
	ok := true
	ast.Inspect(value, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.BasicLit:
			ok = false
		case *ast.Ident:
			if n.Name == "true" || n.Name == "false" {
				ok = false
			}
		}
		return ok
	})
	return ok
}

// run tests every mutant of the package in dir and writes the survivors and the
// summary to out.
func run(ctx context.Context, dir string, timeout time.Duration, workers int, out io.Writer) (summary, error) {
	var sum summary
	// The overlay matches on the path the go command sees, so symlinks must be
	// resolved or a mutant would be silently ignored.
	abs, err := filepath.Abs(dir)
	if err == nil {
		abs, err = filepath.EvalSymlinks(abs)
	}
	if err != nil {
		return sum, err
	}
	pkg, err := build.ImportDir(abs, 0)
	if err != nil {
		return sum, err
	}

	var all []mutant
	sources := make(map[string][]byte, len(pkg.GoFiles))
	for _, name := range pkg.GoFiles {
		src, err := os.ReadFile(filepath.Join(abs, name))
		if err != nil {
			return sum, err
		}
		found, err := mutants(name, src)
		if err != nil {
			return sum, err
		}
		sources[name] = src
		all = append(all, found...)
	}

	// A package that fails unchanged would report every mutant as killed.
	if output, err := goTest(ctx, abs, "-vet=off", "-count=1"); err != nil {
		return sum, fmt.Errorf("tests fail without any mutation: %w\n%s", err, output)
	}

	tmp, err := os.MkdirTemp("", "mutate-")
	if err != nil {
		return sum, err
	}
	defer os.RemoveAll(tmp)

	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	results := make([]outcome, len(all))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for worker := range workers {
		wg.Go(func() {
			file := filepath.Join(tmp, fmt.Sprintf("mutant%d.go", worker))
			overlay := filepath.Join(tmp, fmt.Sprintf("overlay%d.json", worker))
			for i := range jobs {
				if ctx.Err() != nil {
					continue
				}
				m := all[i]
				result, err := try(ctx, abs, file, overlay, m, sources[m.file], timeout)
				if err != nil {
					cancel(err)
				}
				results[i] = result
			}
		})
	}
	for i := range all {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	if err := context.Cause(ctx); err != nil {
		return sum, err
	}

	for i, m := range all {
		sum[results[i]]++
		if results[i] == survived {
			fmt.Fprintf(out, "%s:%d:%d %s -> %s\n", filepath.Join(dir, m.file), m.line, m.col, m.before, m.after)
		}
	}
	fmt.Fprintf(out, "total %d, killed %d, timeout %d, not compiled %d, survived %d\n",
		len(all), sum[killed], sum[timedOut], sum[notCompiled], sum[survived])
	return sum, nil
}

// try compiles and tests one mutant, using file and overlay as scratch space.
func try(ctx context.Context, dir, file, overlay string, m mutant, src []byte, timeout time.Duration) (outcome, error) {
	replace, err := json.Marshal(map[string]map[string]string{
		"Replace": {filepath.Join(dir, m.file): file},
	})
	if err != nil {
		return 0, err
	}
	if err := errors.Join(os.WriteFile(file, m.apply(src), 0o600), os.WriteFile(overlay, replace, 0o600)); err != nil {
		return 0, err
	}

	var exit *exec.ExitError
	if _, err := goTest(ctx, dir, "-overlay="+overlay, "-vet=off", "-c", "-o", os.DevNull); errors.As(err, &exit) {
		return notCompiled, ctx.Err()
	} else if err != nil {
		return 0, err
	}

	limited, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	_, err = goTest(limited, dir, "-overlay="+overlay, "-vet=off", "-count=1", "-timeout=0")
	switch {
	case ctx.Err() != nil:
		return 0, ctx.Err()
	case err == nil:
		return survived, nil
	case limited.Err() != nil:
		return timedOut, nil
	case errors.As(err, &exit):
		return killed, nil
	}
	return 0, err
}

// goTest runs "go test" in dir. Cancelling ctx kills the whole process group,
// so a hung test binary does not outlive the go command.
func goTest(ctx context.Context, dir string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "go", append(append([]string{"test"}, args...), ".")...)
	cmd.Dir = dir
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = time.Second
	return cmd.CombinedOutput()
}
