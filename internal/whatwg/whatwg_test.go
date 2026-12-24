package whatwg

import (
	"bufio"
	"encoding/json"
	"math"
	"os"
	"strings"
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
		if rows != 9016 || failed > 0 {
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

// codec is one label and its Punycode, recorded with Node's punycode module.
type codec struct {
	Label   *string `json:"label"`
	Encoded string  `json:"encoded"`
}

func readCodecs(t *testing.T) []codec {
	t.Helper()
	f, err := os.Open("testdata/punycode.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	lines := bufio.NewScanner(f)
	lines.Buffer(nil, 1<<20)
	var rows []codec
	for lines.Scan() {
		var row codec
		if err := json.Unmarshal(lines.Bytes(), &row); err != nil {
			t.Fatal(err)
		}
		rows = append(rows, row)
	}
	return rows
}

func TestPunycode(t *testing.T) {
	t.Run("given labels recorded from Node, when encoded and decoded, then both directions agree", func(t *testing.T) {
		rows := readCodecs(t)
		if len(rows) != 1200 {
			t.Fatalf("%d rows", len(rows))
		}
		for i, row := range rows {
			if row.Label == nil {
				if got, ok := punyDecode(row.Encoded); ok {
					t.Errorf("punyDecode(%q) = %q, want an error", row.Encoded, got)
				}
				continue
			}
			if got, _ := punyEncode(*row.Label); i < len(rows)/2 && got != row.Encoded {
				t.Errorf("punyEncode(%q) = %q, want %q", *row.Label, got, row.Encoded)
			}
			if got, ok := punyDecode(row.Encoded); !ok || got != *row.Label {
				t.Errorf("punyDecode(%q) = %q, %v, want %q", row.Encoded, got, ok, *row.Label)
			}
		}
	})
	t.Run("given the examples of RFC 3492, when encoded, then the section 7 labels result", func(t *testing.T) {
		vectors := map[string]string{
			"ليهمابتكلموشعربي؟":      "egbpdaj6bu4bxfgehfvwxn",
			"他们为什么不说中文":              "ihqwcrb4cv8a8dqg056pqjye",
			"他們爲什麽不說中文":              "ihqwctvzc91f659drss3x8bo0yb",
			"Pročprostěnemluvíčesky": "Proprostnemluvesky-uyb24dma41a",
			"למההםפשוטלאמדבריםעברית": "4dbcagdahymbxekheh6e0a7fei0b",
			"यहलोगहिन्दीक्योंनहींबोलसकतेहैं":           "i1baa7eci9glrd9b2ae1bj0hfcgg6iyaf8o0a1dig0cd",
			"なぜみんな日本語を話してくれないのか":                       "n8jok5ay5dzabd5bym9f0cm5685rrjetr6pdxa",
			"세계의모든사람들이한국어를이해한다면얼마나좋을까":                 "989aomsvi5e83db1d2a355cv1e0vak1dwrv93d5xbh15a0dt30a5jpsd879ccm6fea98c",
			"почемужеонинеговорятпорусски":             "b1abfaaepdrnnbgefbadotcwatmq2g4l",
			"PorquénopuedensimplementehablarenEspañol": "PorqunopuedensimplementehablarenEspaol-fmd56a",
			"TạisaohọkhôngthểchỉnóitiếngViệt":          "TisaohkhngthchnitingVit-kjcr8268qyxafd2f1b9g",
			"3年B組金八先生":                  "3B-ww4c5e180e575a65lsy2b",
			"安室奈美恵-with-SUPER-MONKEYS":  "-with-SUPER-MONKEYS-pc58ag80a8qai00g7n9n",
			"Hello-Another-Way-それぞれの場所": "Hello-Another-Way--fc4qua05auwb3674vfr0b",
			"ひとつ屋根の下2":                  "2-u9tlzr9756bt3uc0v",
			"MajiでKoiする5秒前":             "MajiKoi5-783gue6qz075azm5e",
			"パフィーdeルンバ":                 "de-jg4avhby1noc0d",
			"そのスピードで":                   "d9juau41awczczp",
			"\u0080":                    "a",
			"-> $1.00 <-":               "-> $1.00 <--",
		}
		for label, want := range vectors {
			if got, _ := punyEncode(label); got != want {
				t.Errorf("punyEncode(%q) = %q, want %q", label, got, want)
			}
			if got, ok := punyDecode(want); !ok || got != label {
				t.Errorf("punyDecode(%q) = %q, %v, want %q", want, got, ok, label)
			}
		}
	})
	t.Run("given a delta of exactly 2^31-1, when decoded, then it is not an overflow", func(t *testing.T) {
		// The quotient and remainder of 2^31-1 by 3001 give the code point and the position
		// whose delta is exactly the largest one that RFC 3492 allows.
		const basic, delta = 3000, math.MaxInt32
		q, r := delta/(basic+1), delta%(basic+1)
		label := strings.Repeat("a", r) + string(rune(128+q)) + strings.Repeat("a", basic-r)
		encoded, _ := punyEncode(label)
		if got, ok := punyDecode(encoded); !ok || got != label {
			t.Errorf("punyDecode failed: %v", ok)
		}
	})
	// integer writes delta as RFC 3492 does, which punyEncode refuses to do past 2^31-1.
	// An int64, because 2^31 does not fit the int of a 32-bit build.
	integer := func(delta int64, bias int) string {
		var out []byte
		for k := base; ; k += base {
			threshold := int64(max(tMin, min(tMax, k-bias)))
			if delta < threshold {
				return string(append(out, digit(int(delta))))
			}
			out = append(out, digit(int(threshold+(delta-threshold)%(base-threshold))))
			delta = (delta - threshold) / (base - threshold)
		}
	}
	plain := strings.Repeat("a", 3000)
	overflows := []struct{ scenario, encoded string }{
		{"a delta of 2^31", plain + "-" + integer(math.MaxInt32+1, initialBias)},
		// The first delta leaves the position at 3001, so the second one reaches 2^31.
		{"a second delta that takes the position to 2^31", plain + "-" + integer(3000, initialBias) +
			integer(math.MaxInt32+1-3001, adapt(3000, 3001, true))},
	}
	for _, c := range overflows {
		t.Run("given "+c.scenario+", when decoded, then it is an overflow", func(t *testing.T) {
			if _, ok := punyDecode(c.encoded); ok {
				t.Error("punyDecode accepted it")
			}
		})
	}
	t.Run("given a second delta past 2^31-1, when encoded, then it is an overflow", func(t *testing.T) {
		// (0x2A6D6-0xEA) * 12374 is just above 2^31-1 less the 12373 already counted.
		if _, ok := punyEncode("\U0002a6d6\u00e9" + strings.Repeat("a", 12372)); ok {
			t.Error("punyEncode accepted it")
		}
	})
}

func TestIPv6Compression(t *testing.T) {
	t.Run("given one zero piece and a later run, when serialised, then only the run is shortened", func(t *testing.T) {
		u, ok := Parse("http://[1:0:2:0:0:3:4:5]/")
		if !ok || u.Host != "[1:0:2::3:4:5]" {
			t.Errorf("Parse = %+v, %v", u, ok)
		}
		u, ok = Parse("http://[1:0:2:3:4:5:6:7]/")
		if !ok || u.Host != "[1:0:2:3:4:5:6:7]" {
			t.Errorf("Parse = %+v, %v; a single zero piece stays", u, ok)
		}
		u, ok = Parse("http://[1:0:0:2:3:4:5:6]/")
		if !ok || u.Host != "[1::2:3:4:5:6]" {
			t.Errorf("Parse = %+v, %v; a run of two is shortened", u, ok)
		}
	})
}
