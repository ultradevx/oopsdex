package cli

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestExtensionCopies compares what the program prints with the copies in the tests of the VS
// Code extension. The extension reads this output, so a field with another name breaks it. Only
// the names and kinds of the fields count. The texts and numbers may differ.
func TestExtensionCopies(t *testing.T) {
	const project = "examples/project"
	log, err := os.ReadFile("../../" + project + "/storage/logs/laravel.log")
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		copy  string
		stdin string // the extension gives the text of an error like this
		args  []string
	}{
		{copy: "check.json", args: []string{"check", "--json", project}},
		{copy: "check-autofix.json", args: []string{"check", "--json", "examples/security/python"}}, // the project has nothing to fix by itself
		{copy: "doctor.json", args: []string{"doctor", "--json", "--offline", project}},
		{copy: "explain.json", args: []string{"explain", "--json"}, stdin: string(log) + "\nCSRF token mismatch.\n"},
		{copy: "explain-two.json", args: []string{"explain", "--json"}, stdin: string(log) + "\nCSRF token mismatch.\n"},
		{copy: "show.json", args: []string{"show", "--json", "security/python/eval"}},
		{copy: "show-error.json", args: []string{"show", "--json", "php/laravel/csrf-token-mismatch"}},
	} {
		args := slices.Clone(tt.args)
		if last := len(args) - 1; strings.HasPrefix(args[last], "examples/") {
			args[last] = "../../" + args[last]
		}
		_, out, errOut := oopsdex(tt.stdin, args...)
		now, err := fieldsOf([]byte(out))
		if err != nil {
			t.Errorf("%q: %v\n%s%s", tt.args, err, out, errOut)
			continue
		}
		saved, err := os.ReadFile(filepath.Join("../../editors/vscode/test/fixtures", tt.copy))
		if err != nil {
			t.Fatal(err)
		}
		old, err := fieldsOf(saved)
		if err != nil {
			t.Fatalf("%s: %v", tt.copy, err)
		}
		if different := compareFields(old, now); len(different) > 0 {
			command := strings.Join(tt.args, " ")
			if tt.stdin != "" {
				command += " < " + project + "/storage/logs/laravel.log"
			}
			t.Errorf(`%[1]s in editors/vscode/test/fixtures is old:
  %[2]s

Check that editors/vscode/oopsdex.js still reads the right fields. Versions of the extension that
people already have need the old ones too, so better add a field than rename one.
Then save a new copy, or correct the old one by hand. This prints it:
  go run . %[3]s
At the end, run the tests of the extension. Some of them look for a text of the old copy:
  node --test editors/vscode/test/unit.test.js`, tt.copy, strings.Join(different, "\n  "), command)
		}
	}
}

// fieldsOf returns the kind of each field in JSON, like "[].line": "number". All items of a
// list count together, because some fields are only there when they are needed.
func fieldsOf(data []byte) (map[string]string, error) {
	var value any
	if err := json.Unmarshal(data, &value); err != nil {
		return nil, err
	}
	fields := map[string]string{}
	var add func(name string, value any)
	add = func(name string, value any) {
		kind := fmt.Sprintf("%T", value)
		switch v := value.(type) {
		case map[string]any:
			kind = "object"
			for field, inside := range v {
				add(strings.TrimPrefix(name+"."+field, "."), inside)
			}
		case []any:
			kind = "list"
			if strings.HasSuffix(name, "tests") {
				break // it depends on what the labs ran, not on the program. TestLabelsJSON looks at its fields
			}
			for _, item := range v {
				add(name+"[]", item)
			}
		case float64:
			kind = "number"
		case nil:
			kind = "null"
		}
		if before, ok := fields[name]; ok && before != kind {
			kind = before + " or " + kind
		}
		fields[name] = kind
	}
	add("", value)
	return fields, nil
}

func compareFields(old, now map[string]string) []string {
	var different []string
	for _, name := range slices.Sorted(maps.Keys(now)) {
		if kind, ok := old[name]; !ok {
			different = append(different, fmt.Sprintf("%s (%s) is new", name, now[name]))
		} else if kind != now[name] {
			different = append(different, fmt.Sprintf("%s was a %s and is a %s now", name, kind, now[name]))
		}
	}
	for _, name := range slices.Sorted(maps.Keys(old)) {
		if _, ok := now[name]; !ok {
			different = append(different, fmt.Sprintf("%s (%s) is gone", name, old[name]))
		}
	}
	return different
}

func TestFieldsOf(t *testing.T) {
	fields := func(text string) map[string]string {
		t.Helper()
		got, err := fieldsOf([]byte(text))
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	old := fields(`[{"file": "a", "line": 1, "links": ["x"]}, {"file": "b", "line": 2, "fix": {"new": "c"}}]`)
	if got := compareFields(old, fields(`[{"file": "z", "line": 9, "links": ["y", "z"], "fix": {"new": ""}}]`)); len(got) != 0 {
		t.Errorf("only the texts and numbers differ, but got %q", got)
	}
	got := compareFields(old, fields(`[{"file": "a", "line": "1", "links": ["x"], "fix": {"now": "c"}}]`))
	if want := []string{"[].fix.now (string) is new", "[].line was a number and is a string now", "[].fix.new (string) is gone"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
