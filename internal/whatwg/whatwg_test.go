package whatwg

import (
	"bufio"
	"encoding/json"
	"os"
	"testing"
)

// parts are the components the way the JavaScript URL object names them.
type parts struct {
	Input    string `json:"input"`
	Href     string `json:"href"`
	Origin   string `json:"origin"`
	Protocol string `json:"protocol"`
	Username string `json:"username"`
	Password string `json:"password"`
	Hostname string `json:"hostname"`
	Port     string `json:"port"`
	Pathname string `json:"pathname"`
	Search   string `json:"search"`
	Hash     string `json:"hash"`
}

func read(input string) parts {
	u, ok := Parse(input)
	if !ok {
		return parts{Input: input}
	}
	got := parts{Input: input, Href: u.Href(), Origin: u.Origin(), Protocol: u.Scheme + ":",
		Username: u.Username, Password: u.Password, Hostname: u.Host, Port: u.Port, Pathname: u.Path}
	if u.Query != nil && *u.Query != "" {
		got.Search = "?" + *u.Query
	}
	if u.Fragment != nil && *u.Fragment != "" {
		got.Hash = "#" + *u.Fragment
	}
	return got
}

func TestParse(t *testing.T) {
	t.Run("given the inputs recorded from Node, when parsed, then every component agrees", func(t *testing.T) {
		f, err := os.Open("testdata/node.jsonl")
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		lines := bufio.NewScanner(f)
		lines.Buffer(nil, 1<<20)
		rows, failed := 0, 0
		for lines.Scan() {
			var want parts
			if err := json.Unmarshal(lines.Bytes(), &want); err != nil {
				t.Fatal(err)
			}
			rows++
			if got := read(want.Input); got != want {
				if failed++; failed <= 15 {
					t.Errorf("Parse(%+q)\n got %+q\nwant %+q", want.Input, got, want)
				}
			}
		}
		if rows != 2500 || failed > 0 {
			t.Errorf("%d rows, %d failures", rows, failed)
		}
	})
	t.Run("given a parsed URL, when a component is changed, then Href shows it", func(t *testing.T) {
		u, ok := Parse("https://a:b@example.com/p?q=1#f")
		if !ok {
			t.Fatal("not parsed")
		}
		query := "x=2"
		u.Username, u.Password, u.Query, u.Fragment = "", "", &query, nil
		if got, want := u.Href(), "https://example.com/p?x=2"; got != want {
			t.Errorf("Href = %q, want %q", got, want)
		}
	})
}
