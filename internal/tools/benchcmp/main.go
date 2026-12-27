// Command benchcmp compares the benchmarks of a base and a head revision.
package main

import (
	"io"
	"os"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run([]string, io.Writer, io.Writer) int {
	return 0
}
