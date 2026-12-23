package timezone

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The recordings hold what the original answered with its time zone database. The operating
// system may carry another release, so the tests read the one that comes with Go.
func TestMain(m *testing.M) {
	if os.Getenv("ZONEINFO") == "" {
		root, err := exec.Command("go", "env", "GOROOT").Output()
		if err != nil {
			panic(err)
		}
		os.Setenv("ZONEINFO", filepath.Join(strings.TrimSpace(string(root)), "lib", "time", "zoneinfo.zip"))
	}
	os.Exit(m.Run())
}
