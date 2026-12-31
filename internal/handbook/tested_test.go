package handbook

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// TestWithLabels tries the examples in labels.json. The VS Code extension writes the labels in
// JavaScript, and its tests read the same file, so that both always say the same.
func TestWithLabels(t *testing.T) {
	data, err := os.ReadFile("testdata/labels.json")
	if err != nil {
		t.Fatal(err)
	}
	var examples []struct {
		Name, Fix, Labeled string
		Tests              []Test
	}
	if err := json.Unmarshal(data, &examples); err != nil {
		t.Fatal(err)
	}
	for _, e := range examples {
		if got := WithLabels(e.Fix, e.Tests); got != e.Labeled {
			t.Errorf("%s:\n%s\n\nwant:\n%s", e.Name, got, e.Labeled)
		}
	}
}

// TestCurrent changes a fix after its test. A label must never stay below a step that says
// something else now.
func TestCurrent(t *testing.T) {
	const fix = "1. Update webpack to version 5:\n   `npm install webpack@5`\n2. Or call us.\n3. Run:\n   ```sh\n   npm ci\n   npm run build\n   ```\n\nGood luck."
	ran := func(steps ...int) Test { return Test{Steps: steps, Mark: markNow(fix, steps)} }
	for _, tt := range []struct {
		name     string
		test     Test
		old, new string
		counts   bool
	}{
		{"nothing changed", ran(1), "", "", true},
		{"a corrected word", ran(1), "Update webpack", "Upgrade webpack", true},
		{"other line breaks", ran(1), "to version 5:\n   ", "to\n   version 5: ", true},
		{"another command", ran(1), "webpack@5", "webpack@6", false},
		{"another version in the text", ran(1), "version 5", "version 6", false},
		{"another line in a block", ran(3), "npm ci", "npm install", false},
		{"another word in a step without code", ran(2), "call", "email", false},
		{"another step", ran(1), "call us", "email us", true},
		{"one of two steps that ran together", ran(1, 3), "npm ci", "npm install", false},
		{"both steps are the same", ran(1, 3), "call us", "email us", true},
		{"the step has another number now", ran(3), "3. Run", "4. Run", false},
		{"two steps have its number now", ran(3), "2. Or", "3. Or", false},
		{"a whole fix with another command", ran(), "npm ci", "npm install", false},
		{"a whole fix with a corrected word", ran(), "Good", "Much", true},
		{"a test from before the pages quoted the fix", Test{}, "npm ci", "npm install", true},
		{"a step without a mark", Test{Steps: []int{9}}, "", "", false},
	} {
		now := strings.Replace(fix, tt.old, tt.new, 1)
		if tt.old != "" && now == fix {
			t.Fatalf("%s: the fix has no %q", tt.name, tt.old)
		}
		if got := len(Current(now, []Test{tt.test})) == 1; got != tt.counts {
			t.Errorf("%s: the test counts: %v, want %v", tt.name, got, tt.counts)
		}
	}
}

func TestNumbers(t *testing.T) {
	for want, list := range map[string][]int{"": nil, "2": {2}, "1 and 3": {1, 3}, "1, 2 and 10": {1, 2, 10}} {
		if got := Numbers(list); got != want {
			t.Errorf("Numbers(%v) = %q, want %q", list, got, want)
		}
	}
	if got := StepsRan([]Test{{Steps: []int{3, 1}}, {}, {Steps: []int{3}}}); !slices.Equal(got, []int{1, 3}) {
		t.Errorf("StepsRan = %v, want each step once", got)
	}
}

// TestHandbookSteps puts a label below each step of the whole handbook.
func TestHandbookSteps(t *testing.T) {
	fixes := map[string]string{}
	for _, e := range loadAll(t) {
		fixes[e.ID] = e.Fix
	}
	checks, err := LoadChecks(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range checks {
		fixes[c.ID] = c.Fix
	}
	for id, fix := range fixes {
		lines := strings.Split(fix, "\n")
		var all []Test
		end := 0 // of the step before
		for i, s := range steps(lines) {
			if s.number != i+1 || i > 0 && strings.TrimSpace(strings.Join(lines[end:s.first], "")) != "" {
				t.Errorf("%s: write the steps of the fix as one list with the numbers 1, 2, 3 and so on, because each step has its own test: %s", id, lines[s.first])
			}
			end = s.end
			all = append(all, Test{Steps: []int{s.number}, With: []string{"Go"}})
		}
		for _, line := range lines {
			if text := strings.TrimSpace(line); strings.HasPrefix(text, Ran) || strings.HasPrefix(text, NotRan) {
				t.Errorf("%s: a line can't start with this sign, because the labels of the tests do: %s", id, line)
			}
		}
		labels, inBlock := 0, false
		for _, line := range strings.Split(WithLabels(fix, all), "\n") {
			switch text := strings.TrimSpace(line); {
			case strings.HasPrefix(text, "```"):
				inBlock = !inBlock
			case strings.HasPrefix(text, Ran):
				labels++
				if inBlock {
					t.Errorf("%s: a label is in the middle of a block of code", id)
				}
			}
		}
		if labels != len(all) {
			t.Errorf("%s has %d steps, but %d labels", id, len(all), labels)
		}
	}
}

// TestLoadTests reads tested.json together with the handbook.
func TestLoadTests(t *testing.T) {
	const entry = "---\ntitle: No key\nmatch: 'no key found'\nexample: 'no key found'\n---\n## Cause\nNo key.\n## Fix\n1. `make key`\n2. Ask.\n"
	files := fstest.MapFS{"handbook/errors/go/key.md": {Data: []byte(entry)}}
	tests := func() []Test {
		t.Helper()
		entries, err := LoadErrors(files)
		if err != nil {
			t.Fatal(err)
		}
		return entries[0].Tests
	}
	if got := tests(); got == nil || len(got) != 0 {
		t.Errorf("without the file, there is %#v and no empty list", got)
	}
	mark := Mark("1. `make key`")
	files[TestsFile] = &fstest.MapFile{Data: []byte(`{"go/key": [{"steps": [1], "date": "2026-12-30", "with": ["Go 1.27.5"], "mark": "` + mark + `"},
		{"steps": [2], "date": "2026-12-30", "with": ["Go 1.27.5"], "mark": "old"}]}`)}
	if got := tests(); len(got) != 1 || !slices.Equal(got[0].Steps, []int{1}) || got[0].Mark != "" {
		t.Errorf("got %+v, want only the test of step 1, without its mark", got)
	}
	files[TestsFile] = &fstest.MapFile{Data: []byte("{")}
	if _, err := LoadErrors(files); err == nil || !strings.Contains(err.Error(), TestsFile) {
		t.Errorf("a broken file gives the error %v", err)
	}
}
