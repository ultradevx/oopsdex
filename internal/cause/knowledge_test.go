package cause

import (
	"encoding/json"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func load(t testing.TB) *Knowledge {
	t.Helper()
	know, err := Load(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	return know
}

// TestKnowledge tries each pattern of handbook/logs.json with its example.
func TestKnowledge(t *testing.T) {
	data, err := os.ReadFile("../../" + File)
	if err != nil {
		t.Fatal(err)
	}
	know, f, err := parse(data)
	if err != nil {
		t.Fatal(err)
	}
	finds := func(s sample) []string {
		m := regexp.MustCompile(s.Match).FindStringSubmatch(s.Example)
		if m == nil {
			t.Errorf("%s doesn't find its example: %s", s.Match, s.Example)
		}
		return m
	}

	for _, log := range f.Logs {
		for _, p := range log.Front {
			if m := finds(p.sample); m != nil && (!strings.HasPrefix(p.Example, m[0]) || max(p.Lane, p.Job, p.Step, p.Keep) >= len(m)) {
				t.Errorf("%s must fit the beginning of a line, and have a group for each number", p.Match)
			}
		}
		for _, p := range log.Steps {
			if m := finds(p.sample); len(m) != 2 {
				t.Errorf("%s needs one group with the name of the step", p.Match)
			}
		}
		for _, s := range append(log.Ends, log.Failed...) {
			finds(s)
		}
	}
	var numbers []int
	for _, group := range f.Lines {
		if group.About == "" {
			t.Errorf("the lines that are %q need an \"about\"", group.Is)
		}
		for _, s := range group.Like {
			if finds(s.sample) == nil {
				continue
			}
			kind, _, again := know.kind([]byte(s.Example), &numbers)
			if kind != group.Is && !(group.Is == Again && again) {
				t.Errorf("%q is %q, not %q. Another pattern before it fits too", s.Example, kind, group.Is)
			}
		}
	}
	for _, s := range f.Places {
		if finds(s); know.place([]byte(s.Example)) == (place{}) {
			t.Errorf("%q has no place", s.Example)
		}
	}
	for _, s := range slices.Concat(f.Unreachable, f.Roots, f.Vague, f.Tolerated, f.Own) {
		finds(s)
	}
}

// Programs in JavaScript must be able to use the file too, so a pattern must mean the same there.
var onlyGo = regexp.MustCompile(`\(\?[^:]|\\[AzpPQEC]|\[\[:|\\x\{`)

func TestPatternsAreForJavaScriptToo(t *testing.T) {
	data, err := os.ReadFile("../../" + File)
	if err != nil {
		t.Fatal(err)
	}
	var all any
	if err := json.Unmarshal(data, &all); err != nil {
		t.Fatal(err)
	}
	var look func(v any)
	look = func(v any) {
		switch v := v.(type) {
		case []any:
			for _, item := range v {
				look(item)
			}
		case map[string]any:
			for name, item := range v {
				if text, ok := item.(string); ok && (name == "match" || name == "until" || name == "script") && onlyGo.MatchString(text) {
					t.Errorf("%s: JavaScript doesn't know %s", text, onlyGo.FindString(text))
				}
				look(item)
			}
		}
	}
	look(all)
}

func TestLoadSaysWhatIsWrong(t *testing.T) {
	for text, want := range map[string]string{
		`{`:                          "unexpected",
		`{"lines": [{"is": "odd"}]}`: `"odd" isn't a kind`,
		`{"lines": [{"is": "cause", "like": [{"mach":""}]}]}`: `"mach"`,
		`{"places": [{"match": "("}]}`:                        `"(" isn't a valid regular expression`,
	} {
		_, err := Load(fstest.MapFS{File: {Data: []byte(text)}})
		if err == nil || !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), File) {
			t.Errorf("%s: %v, want %s", text, err, want)
		}
	}
	if _, err := Load(fstest.MapFS{}); err == nil {
		t.Error("no error without the file")
	}
}
