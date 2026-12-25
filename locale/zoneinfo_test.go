package locale

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// Linux distributions carry differing releases and builds of the time zone database, so the
// tests read the one that comes with Go there. Elsewhere they read the system's, which on
// macOS shares histories as the recordings do and so compares every call.
func TestMain(m *testing.M) {
	if runtime.GOOS == "linux" && os.Getenv("ZONEINFO") == "" {
		root, err := exec.Command("go", "env", "GOROOT").Output()
		if err != nil {
			panic(err)
		}
		os.Setenv("ZONEINFO", filepath.Join(strings.TrimSpace(string(root)), "lib", "time", "zoneinfo.zip"))
	}
	os.Exit(m.Run())
}
