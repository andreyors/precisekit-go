package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// The generator stops with log.Fatal, so each rejected input runs in its own process.
func TestRejectsOutOfRangeInput(t *testing.T) {
	cases := map[string]func(){
		"code point one past the last": func() { hex("110000") },
		"combining class one past a byte": func() {
			dir := t.TempDir()
			line := []byte("0041;A;Lu;256;L;;;;;N;;;;;\n")
			if err := os.WriteFile(filepath.Join(dir, "UnicodeData.txt"), line, 0o600); err != nil {
				os.Exit(0) // reported by the parent as accepted
			}
			combiningClasses(dir)
		},
	}
	if name := os.Getenv("GEN_REJECT"); name != "" {
		cases[name]()
		os.Exit(0)
	}
	for name := range cases {
		t.Run(name, func(t *testing.T) {
			// Given input past the limit, when the generator reads it, then it exits with 1.
			cmd := exec.Command(os.Args[0], "-test.run=^TestRejectsOutOfRangeInput$")
			cmd.Env = append(os.Environ(), "GEN_REJECT="+name)
			out, err := cmd.CombinedOutput()
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 1 {
				t.Errorf("got error %v, want exit status 1; output: %s", err, out)
			}
		})
	}
}

func TestAcceptsLimits(t *testing.T) {
	// Given the last code point and the largest class, when read, then both are kept.
	dir := t.TempDir()
	line := []byte("10FFFF;X;Lu;255;L;;;;;N;;;;;\n")
	if err := os.WriteFile(filepath.Join(dir, "UnicodeData.txt"), line, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := combiningClasses(dir)[0x10FFFF]; got != 255 {
		t.Errorf("got class %d, want 255", got)
	}
}
