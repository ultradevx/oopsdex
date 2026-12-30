package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

func readData(t *testing.T, files map[string][]byte) openData {
	t.Helper()
	var data openData
	if err := json.Unmarshal(files["data/oopsdex.json"], &data); err != nil {
		t.Fatal(err)
	}
	return data
}

// TestOpenData checks the file for other tools against its own rules, and that nothing is missing.
func TestOpenData(t *testing.T) {
	s, err := load(os.DirFS(".."), testURL)
	if err != nil {
		t.Fatal(err)
	}
	files, err := s.openData() // not the whole website, which takes long
	if err != nil {
		t.Fatal(err)
	}
	file := files["data/oopsdex.json"]
	rules := newSchema(t)
	for _, problem := range rules.check(rules.root, anyJSON(t, file), "file") {
		t.Error(problem)
	}

	data := readData(t, files)
	if got, want := len(data.Entries), len(s.Errors)+len(s.Checks); got != want {
		t.Errorf("the file has %d entries, but the handbook has %d", got, want)
	}
	seen := map[string]bool{}
	for i, e := range data.Entries {
		if seen[e.ID] {
			t.Errorf("%s is there twice", e.ID)
		}
		seen[e.ID] = true
		if want := testURL + e.ID + "/"; e.Link != want {
			t.Errorf("%s links to %s, but its page is %s", e.ID, e.Link, want)
		}
		// Each test of the handbook must arrive once for each of its steps and versions.
		got, want := len(e.TestsWithoutStep), 0
		for _, step := range e.Steps {
			got += len(step.Tests)
		}
		for _, test := range slices.Concat(s.Errors, s.Checks)[i].Tests {
			runs := 1
			if test.Row != nil { // one of these versions is the one of the test itself
				runs = len(test.Row.Works) + len(test.Row.Fails)
			}
			want += max(1, len(test.Steps)) * runs
			if data.Date < test.Date {
				t.Errorf("%s has a test from %s, but the file is from %s", e.ID, test.Date, data.Date)
			}
		}
		if got != want {
			t.Errorf("%s has %d tests in the file, want %d", e.ID, got, want)
		}
	}
	if !strings.HasPrefix(data.LicenseText, data.License+" License\n") {
		t.Errorf("the file says %s, but LICENSE starts with %.20q", data.License, data.LicenseText)
	}

	if got, want := string(files["data/oopsdex.json.sha256"]), fmt.Sprintf("%x  oopsdex.json\n", sha256.Sum256(file)); got != want {
		t.Errorf("the checksum is %q, want %q", got, want)
	}
	again, err := load(os.DirFS(".."), testURL)
	if err != nil {
		t.Fatal(err)
	}
	second, err := again.openData()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(file, second["data/oopsdex.json"]) {
		t.Error("the same handbook gave another file")
	}
}

func TestDataTests(t *testing.T) {
	tests := []handbook.Test{
		{Steps: []int{1, 3}, Date: "2026-12-30", With: []string{"Node.js 26.15.0 with SQLite 3.53.1", "npm 11.0.0"}},
		{Date: "2026-12-29", With: []string{".NET SDK 11.0.101"}},
	}
	want := []dataTest{{"2026-12-30", "works", "Linux", []dataVersion{{"Node.js", "26.15.0"}, {"SQLite", "3.53.1"}, {"npm", "11.0.0"}}, []int{3}}}
	if got := dataTests(tests, 1); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("step 1: got %v, want %v", got, want)
	}
	if got := dataTests(tests, 2); got == nil || len(got) != 0 {
		t.Errorf("step 2 has no test, but got %v", got)
	}
	want = []dataTest{{"2026-12-29", "works", "Linux", []dataVersion{{".NET SDK", "11.0.101"}}, []int{}}}
	if got := dataTests(tests, 0); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("without a step: got %v, want %v", got, want)
	}

	// A version with which the step doesn't work must never look like one that works.
	tests = []handbook.Test{{Steps: []int{2}, Date: "2026-12-30", With: []string{"Node.js 22.24.0"},
		Row: &handbook.Row{Program: "Node.js", Works: []string{"20.11.0", "22.24.0"}, Fails: []string{"20.10.0"}}}}
	want = []dataTest{
		{"2026-12-30", "works", "Linux", []dataVersion{{"Node.js", "22.24.0"}}, []int{}},
		{"2026-12-30", "works", "Linux", []dataVersion{{"Node.js", "20.11.0"}}, []int{}},
		{"2026-12-30", "fails", "Linux", []dataVersion{{"Node.js", "20.10.0"}}, []int{}},
	}
	if got := dataTests(tests, 2); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("several versions: got %v, want %v", got, want)
	}
}

// TestDataDate checks that the date is the newer one of the last change and the last test.
func TestDataDate(t *testing.T) {
	s := &site{files: os.DirFS(".."), URL: testURL, Changed: "2026-12-20", Errors: []entry{{Path: "errors/php/a",
		Tests: []handbook.Test{{Date: "2026-12-10", With: []string{"PHP 8.5.0"}}}}}}
	for _, test := range []struct{ changed, want string }{{"2026-12-20", "2026-12-20"}, {"2026-12-01", "2026-12-10"}, {"", "2026-12-10"}} {
		s.Changed = test.changed
		files, err := s.openData()
		if err != nil {
			t.Fatal(err)
		}
		if got := readData(t, files).Date; got != test.want {
			t.Errorf("changed on %q: the date is %s, want %s", test.changed, got, test.want)
		}
	}
}

// TestDataPage checks that the example in docs/data.md still looks like the entries of the file.
func TestDataPage(t *testing.T) {
	page, err := os.ReadFile(filepath.Join("..", "docs", "data.md"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile("(?s)```json\r?\n(.*?)\n```").FindSubmatch(page)
	if m == nil {
		t.Fatal("docs/data.md has no example")
	}
	rules := newSchema(t)
	for _, problem := range rules.check(rules.at("#/$defs/entry"), anyJSON(t, m[1]), "docs/data.md") {
		t.Error(problem)
	}
}

// TestSchema checks that the small reader of the schema below finds mistakes.
func TestSchema(t *testing.T) {
	rules := newSchema(t)
	good := `{"date": "2026-12-30", "result": "works", "system": "Linux", "versions": [{"name": "Go", "version": "1.27"}], "together": [2]}`
	for _, change := range [][2]string{
		{"", ""},
		{`"2026-12-30"`, `"30 Dec 2026"`},
		{`"works"`, `"maybe"`},
		{`"Linux"`, `""`},
		{`"Linux"`, `5`},
		{`"1.27"`, `"new"`},
		{`[{"name": "Go", "version": "1.27"}]`, `[]`},
		{`[2]`, `[0]`},
		{`[2]`, `[1.5]`},
		{`"together"`, `"alone"`},
		{`"system"`, `"extra": 1, "system"`},
	} {
		text := strings.Replace(good, change[0], change[1], 1)
		problems := rules.check(rules.at("#/$defs/test"), anyJSON(t, []byte(text)), "test")
		if (len(problems) > 0) != (change[0] != "") {
			t.Errorf("%s gave the problems %q", text, problems)
		}
	}
}

func anyJSON(t *testing.T, data []byte) any {
	t.Helper()
	var value any
	if err := json.Unmarshal(data, &value); err != nil {
		t.Fatal(err)
	}
	return value
}

// schema checks JSON with the few words of JSON Schema that our file uses. It is stricter in one
// point: a key that the schema doesn't know is a problem, so nobody forgets to describe a new one.
type schema struct {
	t    *testing.T
	root map[string]any
}

func newSchema(t *testing.T) schema {
	t.Helper()
	data, err := staticFiles.ReadFile("static/data/oopsdex.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	return schema{t, anyJSON(t, data).(map[string]any)}
}

// at finds a part of the schema, like "#/$defs/entry".
func (s schema) at(ref string) map[string]any {
	part := s.root
	for _, key := range strings.Split(ref, "/")[1:] {
		next, ok := part[key].(map[string]any)
		if !ok {
			s.t.Fatalf("the schema has no %s", ref)
		}
		part = next
	}
	return part
}

func (s schema) check(rule map[string]any, value any, place string) (problems []string) {
	bad := func(format string, args ...any) {
		problems = append(problems, place+": "+fmt.Sprintf(format, args...))
	}
	object, _ := value.(map[string]any)
	list, _ := value.([]any)
	text, isText := value.(string)
	number, isNumber := value.(float64)
	for word, want := range rule {
		switch word {
		case "$schema", "$id", "$defs", "title", "description":
		case "$ref":
			problems = append(problems, s.check(s.at(want.(string)), value, place)...)
		case "type":
			ok := map[string]bool{"object": object != nil, "array": list != nil, "string": isText,
				"integer": isNumber && number == math.Trunc(number)}[want.(string)]
			if !ok {
				bad("%v isn't of the type %s", value, want)
			}
		case "const":
			if value != want {
				bad("%v isn't %v", value, want)
			}
		case "enum":
			if !slices.Contains(want.([]any), value) {
				bad("%v isn't one of %v", value, want)
			}
		case "pattern":
			if isText && !regexp.MustCompile(want.(string)).MatchString(text) {
				bad("%q doesn't fit %s", text, want)
			}
		case "minLength":
			if isText && float64(utf8.RuneCountInString(text)) < want.(float64) {
				bad("the text is too short")
			}
		case "minimum":
			if isNumber && number < want.(float64) {
				bad("%v is too small", number)
			}
		case "minItems":
			if list != nil && float64(len(list)) < want.(float64) {
				bad("the list is too short")
			}
		case "items":
			for i, item := range list {
				problems = append(problems, s.check(want.(map[string]any), item, fmt.Sprintf("%s[%d]", place, i))...)
			}
		case "required":
			for _, key := range want.([]any) {
				if _, ok := object[key.(string)]; !ok && object != nil {
					bad("%s is missing", key)
				}
			}
		case "properties":
			for key, item := range object {
				rule, ok := want.(map[string]any)[key].(map[string]any)
				if !ok {
					bad("the schema doesn't know %q", key)
					continue
				}
				problems = append(problems, s.check(rule, item, place+"."+key)...)
			}
		default:
			s.t.Fatalf("this test can't check %q yet, a word in the schema", word)
		}
	}
	return problems
}
