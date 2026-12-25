package date

import (
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"testing"
)

func TestStartup(t *testing.T) {
	t.Run("given a program that imports date, when it starts, then no pattern is compiled", func(t *testing.T) {
		child := exec.Command(os.Args[0], "-test.run=^$")
		child.Env = append(os.Environ(), "GODEBUG=inittrace=1")
		trace, err := child.CombinedOutput()
		if err != nil {
			t.Fatal(err, string(trace))
		}
		m := regexp.MustCompile(`init \S+/date @.* (\d+) allocs`).FindSubmatch(trace)
		if m == nil {
			t.Fatalf("no init trace of the package:\n%s", trace)
		}
		// A lazy pattern costs a few allocations, compiling the patterns costs hundreds.
		if allocs, _ := strconv.Atoi(string(m[1])); allocs > 60 {
			t.Errorf("starting date allocates %d times", allocs)
		}
	})
}
