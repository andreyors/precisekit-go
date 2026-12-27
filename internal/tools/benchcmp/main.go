// Command benchcmp compares the benchmarks of a base and a head revision.
//
//	benchcmp [-fail r] [-warn r] [-report list] base.txt head.txt
//	benchcmp prune dir build.log
//
// The first form reads the output of repeated `-test.bench -test.benchmem`
// runs, compares the medians and writes a Markdown report. It exits with 1 when
// a benchmark is slower or allocates more than allowed.
//
// The second form removes from the test files in dir the declarations that the
// compiler errors in build.log point at, so that head's benchmarks can be built
// on base. It prints the names of what it removed and exits with 1 when the
// errors leave nothing to remove.
//
// run.sh runs the whole comparison.
package main

import (
	"bufio"
	"cmp"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run returns the exit code: 0 passed, 1 failed, 2 wrong use or unreadable input.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "prune" {
		if len(args) != 3 {
			fmt.Fprintln(stderr, "usage: benchcmp prune dir build.log")
			return 2
		}
		removed, err := prune(args[1], args[2])
		if err != nil {
			fmt.Fprintln(stderr, "benchcmp:", err)
			return 1
		}
		for _, name := range removed {
			fmt.Fprintln(stdout, name)
		}
		return 0
	}

	flags := flag.NewFlagSet("benchcmp", flag.ContinueOnError)
	flags.SetOutput(stderr)
	var limits thresholds
	flags.Float64Var(&limits.fail, "fail", 1.30, "fail when head's median ns/op is above this multiple of base's")
	flags.Float64Var(&limits.warn, "warn", 1.15, "warn when head's median ns/op is above this multiple of base's")
	report := flags.String("report", "stream,parallel,timing", "comma separated package names that never fail or warn")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if flags.NArg() != 2 {
		fmt.Fprintln(stderr, "usage: benchcmp [flags] base.txt head.txt")
		return 2
	}
	limits.report = strings.Split(*report, ",")
	base, err := read(flags.Arg(0))
	if err != nil {
		fmt.Fprintln(stderr, "benchcmp:", err)
		return 2
	}
	head, err := read(flags.Arg(1))
	if err != nil {
		fmt.Fprintln(stderr, "benchcmp:", err)
		return 2
	}
	return compare(stdout, base, head, limits)
}

type benchmark struct{ pkg, name string }

type runs struct{ ns, allocs []float64 }

// read collects every result line of the file under the package named before it.
func read(file string) (map[benchmark]*runs, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	results := map[benchmark]*runs{}
	pkg := ""
	lines := bufio.NewScanner(f)
	lines.Buffer(nil, 1<<20)
	for lines.Scan() {
		fields := strings.Fields(lines.Text())
		if len(fields) == 2 && fields[0] == "pkg:" {
			pkg = fields[1]
			continue
		}
		if len(fields) < 4 || !strings.HasPrefix(fields[0], "Benchmark") {
			continue
		}
		key := benchmark{pkg, fields[0]}
		// The fields after the name and the count are value and unit pairs.
		for i := 2; i+1 < len(fields); i += 2 {
			value, err := strconv.ParseFloat(fields[i], 64)
			if err != nil {
				break
			}
			unit := fields[i+1]
			if unit != "ns/op" && unit != "allocs/op" {
				continue
			}
			r := results[key]
			if r == nil {
				r = &runs{}
				results[key] = r
			}
			if unit == "ns/op" {
				r.ns = append(r.ns, value)
			} else {
				r.allocs = append(r.allocs, value)
			}
		}
	}
	return results, lines.Err()
}

func median(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sorted := slices.Sorted(slices.Values(values))
	middle := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return sorted[middle]
	}
	return (sorted[middle-1] + sorted[middle]) / 2
}

// moreAllocs reports whether head allocates more than base. The count of a
// concurrent benchmark moves between runs, by one or, when it is large, by a
// ten thousandth of it: that is not an increase as long as the runs of the two
// sides still overlap.
func moreAllocs(base, head []float64) bool {
	if len(base) == 0 || len(head) == 0 {
		return false
	}
	more := median(head) - median(base)
	return more > 0 && (more > max(1, median(base)/1e4) || slices.Min(head) > slices.Max(base))
}

type thresholds struct {
	fail, warn float64
	report     []string
}

type row struct {
	benchmark
	base, head, ratio     float64
	baseAllocs, newAllocs float64
	verdict               string
}

const (
	failed     = "FAIL"
	warned     = "warn"
	reportOnly = "report only"
)

func compare(w io.Writer, base, head map[benchmark]*runs, limits thresholds) int {
	order := func(a, b benchmark) int {
		return cmp.Or(strings.Compare(a.pkg, b.pkg), strings.Compare(a.name, b.name))
	}
	var rows []row
	var skipped []string
	var noise []float64
	failures, warnings := 0, 0
	for _, key := range slices.SortedFunc(maps.Keys(head), order) {
		h, b := head[key], base[key]
		if b == nil {
			skipped = append(skipped, fmt.Sprintf("only in head: %s %s", path.Base(key.pkg), key.name))
			continue
		}
		r := row{
			benchmark: key, base: median(b.ns), head: median(h.ns),
			baseAllocs: median(b.allocs), newAllocs: median(h.allocs),
		}
		if r.base > 0 {
			r.ratio = r.head / r.base
		}
		switch {
		case slices.Contains(limits.report, path.Base(key.pkg)):
			r.verdict = reportOnly
		case r.ratio > limits.fail || moreAllocs(b.allocs, h.allocs):
			r.verdict = failed
			failures++
		case r.ratio > limits.warn:
			r.verdict = warned
			warnings++
		}
		if r.verdict != reportOnly && r.ratio > 0 {
			noise = append(noise, max(r.ratio, 1/r.ratio))
		}
		rows = append(rows, r)
	}
	for _, key := range slices.SortedFunc(maps.Keys(base), order) {
		if head[key] == nil {
			skipped = append(skipped, fmt.Sprintf("only in base: %s %s", path.Base(key.pkg), key.name))
		}
	}

	fmt.Fprintf(w, "## Benchmarks: %d compared, %d failed, %d warnings\n\n", len(rows), failures, warnings)
	fmt.Fprintf(w, "Medians of head over base. Fails above %.2fx or on more allocs/op, warns above %.2fx.\n\n",
		limits.fail, limits.warn)
	if len(noise) > 0 {
		slices.Sort(noise)
		at := func(q float64) float64 { return noise[int(q*float64(len(noise)-1)+0.5)] }
		fmt.Fprintf(w, "Distance from 1 in either direction, which is the noise when base and head are the same code: "+
			"noise: median %.3fx, p95 %.3fx, max %.3fx\n\n", at(0.5), at(0.95), noise[len(noise)-1])
	}
	flagged := slices.DeleteFunc(slices.Clone(rows), func(r row) bool { return r.verdict != failed && r.verdict != warned })
	if len(flagged) > 0 {
		table(w, flagged)
	}
	if len(skipped) > 0 {
		fmt.Fprintf(w, "### Not compared\n\n")
		for _, s := range skipped {
			fmt.Fprintf(w, "- %s\n", s)
		}
		fmt.Fprintln(w)
	}
	if len(rows) == 0 {
		fmt.Fprintln(w, "Nothing was compared.")
		return 1
	}
	fmt.Fprintf(w, "<details><summary>All results</summary>\n\n")
	table(w, rows)
	fmt.Fprintln(w, "</details>")
	if failures > 0 {
		return 1
	}
	return 0
}

func table(w io.Writer, rows []row) {
	fmt.Fprintln(w, "| package | benchmark | base ns/op | head ns/op | ratio | allocs/op | verdict |")
	fmt.Fprintln(w, "|---|---|---:|---:|---:|---|---|")
	for _, r := range rows {
		allocs := strconv.FormatFloat(r.baseAllocs, 'f', -1, 64)
		if r.newAllocs != r.baseAllocs {
			allocs += " -> " + strconv.FormatFloat(r.newAllocs, 'f', -1, 64)
		}
		fmt.Fprintf(w, "| %s | %s | %.4g | %.4g | %.3fx | allocs/op %s | %s |\n",
			path.Base(r.pkg), r.name, r.base, r.head, r.ratio, allocs, r.verdict)
	}
	fmt.Fprintln(w)
}

var (
	compileError = regexp.MustCompile(`(?m)^(\S+_test\.go):(\d+):\d+: (.*)$`)
	unusedImport = regexp.MustCompile(`^"[^"]+" imported (as \S+ )?and not used`)
)

// prune removes the top-level declarations of the test files in dir that the
// compiler errors in the log point at, and blanks the imports that are no
// longer used. It returns the names of the removed declarations.
func prune(dir, log string) ([]string, error) {
	output, err := os.ReadFile(log)
	if err != nil {
		return nil, err
	}
	type problem struct {
		line   int
		unused bool
	}
	problems := map[string][]problem{}
	for _, m := range compileError.FindAllStringSubmatch(string(output), -1) {
		line, err := strconv.Atoi(m[2])
		if err != nil {
			return nil, err
		}
		file := filepath.Base(m[1])
		problems[file] = append(problems[file], problem{line, unusedImport.MatchString(m[3])})
	}

	var removed []string
	changed := false
	for _, file := range slices.Sorted(maps.Keys(problems)) {
		name := filepath.Join(dir, file)
		source, err := os.ReadFile(name)
		if err != nil {
			return nil, err
		}
		files := token.NewFileSet()
		tree, err := parser.ParseFile(files, name, source, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		line := func(p token.Pos) int { return files.Position(p).Line }
		offset := func(p token.Pos) int { return files.Position(p).Offset }

		type edit struct {
			from, to int
			text     string
		}
		var edits []edit
		for _, p := range problems[file] {
			if p.unused {
				for _, spec := range tree.Imports {
					if line(spec.Pos()) == p.line {
						edits = append(edits, edit{offset(spec.Pos()), offset(spec.Path.Pos()), "_ "})
					}
				}
				continue
			}
			for _, decl := range tree.Decls {
				if p.line < line(decl.Pos()) || p.line > line(decl.End()) {
					continue
				}
				var doc *ast.CommentGroup
				switch d := decl.(type) {
				case *ast.FuncDecl:
					doc = d.Doc
				case *ast.GenDecl:
					if d.Tok == token.IMPORT {
						continue
					}
					doc = d.Doc
				}
				from := decl.Pos()
				if doc != nil {
					from = doc.Pos()
				}
				e := edit{from: offset(from), to: offset(decl.End())}
				if !slices.Contains(edits, e) {
					edits = append(edits, e)
					removed = append(removed, declName(decl))
				}
			}
		}
		if len(edits) == 0 {
			continue
		}
		// From the end, so that the offsets before an edit stay valid.
		slices.SortFunc(edits, func(a, b edit) int { return b.from - a.from })
		for _, e := range edits {
			source = slices.Concat(source[:e.from], []byte(e.text), source[e.to:])
		}
		if err := os.WriteFile(name, source, 0o600); err != nil {
			return nil, err
		}
		changed = true
	}
	if !changed {
		return nil, fmt.Errorf("no test declaration to remove for the errors in %s", log)
	}
	return removed, nil
}

func declName(decl ast.Decl) string {
	switch d := decl.(type) {
	case *ast.FuncDecl:
		return d.Name.Name
	case *ast.GenDecl:
		for _, spec := range d.Specs {
			switch s := spec.(type) {
			case *ast.TypeSpec:
				return s.Name.Name
			case *ast.ValueSpec:
				return s.Names[0].Name
			}
		}
	}
	return "declaration"
}
