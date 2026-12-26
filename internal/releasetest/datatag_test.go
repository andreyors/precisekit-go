package releasetest_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

const script = "scripts/check-data-tag"

// run runs a command in dir without the caller's git configuration or CI ref.
func run(dir string, env []string, name string, args ...string) ([]byte, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GITHUB_REF=", "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_SYSTEM="+os.DevNull,
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
	cmd.Env = append(cmd.Env, env...)
	return cmd.CombinedOutput()
}

func write(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o755); err != nil {
		t.Fatal(err)
	}
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	if out, err := run(dir, nil, "git", args...); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// repository returns a clone, with the script, of a remote that has no tags.
func repository(t *testing.T) string {
	t.Helper()
	remote, clone := t.TempDir(), t.TempDir()
	git(t, remote, "init", "--quiet", "--bare")
	git(t, clone, "init", "--quiet")
	git(t, clone, "remote", "add", "origin", remote)
	// Without the script the cases below fail on their own assertions.
	if data, err := os.ReadFile(filepath.Join("..", "..", script)); err == nil {
		write(t, filepath.Join(clone, script), data)
	}
	write(t, filepath.Join(clone, "locale/internal/store/source.go"), []byte("const dataTag = \"data-v1\"\n"))
	write(t, filepath.Join(clone, "localedata/a.json.gz"), []byte("one"))
	git(t, clone, "add", "-A")
	git(t, clone, "commit", "--quiet", "-m", "data")
	return clone
}

func TestDataTag(t *testing.T) {
	for _, tool := range []string{"bash", "git"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(err)
		}
	}
	const (
		unpushed = iota
		matching
		differing
		unreachable
	)
	for _, c := range []struct {
		scenario string
		remote   int
		env      []string
		args     []string
		passes   bool
	}{
		{"given no data tag, when a branch is checked, then it passes", unpushed, []string{"GITHUB_REF=refs/heads/main"}, nil, true},
		{"given no data tag, when a module tag is checked, then it fails", unpushed, []string{"GITHUB_REF=refs/tags/v1.0.0"}, nil, false},
		{"given no data tag, when checked before a release, then it fails", unpushed, nil, []string{"--release"}, false},
		{"given the data tag, when checked before a release, then it passes", matching, nil, []string{"--release"}, true},
		{"given other data at the tag, when checked, then it fails", differing, nil, nil, false},
		{"given an unreachable remote, when checked, then it fails", unreachable, nil, nil, false},
		{"given an unknown argument, when checked, then it fails", matching, nil, []string{"--relase"}, false},
	} {
		t.Run(c.scenario, func(t *testing.T) {
			clone := repository(t)
			switch c.remote {
			case matching, differing:
				git(t, clone, "tag", "data-v1")
				git(t, clone, "push", "--quiet", "origin", "data-v1")
			case unreachable:
				git(t, clone, "remote", "set-url", "origin", filepath.Join(t.TempDir(), "gone"))
			}
			if c.remote == differing {
				write(t, filepath.Join(clone, "localedata/a.json.gz"), []byte("two"))
				git(t, clone, "commit", "--quiet", "-am", "other data")
			}
			out, err := run(clone, c.env, "bash", append([]string{script}, c.args...)...)
			// A script that could not be run proves nothing about what it rejects.
			if _, missing := os.Stat(filepath.Join(clone, script)); missing != nil {
				t.Fatalf("%s: %v", script, missing)
			}
			if passed := err == nil; passed != c.passes {
				t.Errorf("passed = %v, want %v\n%s", passed, c.passes, out)
			}
		})
	}
}
