package main

import (
	"io/fs"
	"os"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

// onDisk reads a text file of the repository. Git on Windows changes its line ends.
func onDisk(t *testing.T, name string) string {
	t.Helper()
	data, err := fs.ReadFile(os.DirFS("../.."), name)
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n")
}

// TestFiles checks that nobody wrote a label by hand.
func TestFiles(t *testing.T) {
	_, tests, err := index(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	if onDisk(t, handbook.TestsFile) != string(tests) {
		t.Errorf("%s doesn't fit the pages in %s. Write it again: go run ./labs/index", handbook.TestsFile, pages)
	}

	changes, err := indexChanges(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	if onDisk(t, handbook.ProofsFile) != string(changes) {
		t.Errorf("%s doesn't fit the pages in %s. Write it again: go run ./labs/index", handbook.ProofsFile, pages)
	}

	// Each new entry of the handbook also changes the list for people. Somebody who adds one
	// needs no Go, so the list may be a little old. But it must never say more than the pages.
	readme := onDisk(t, pages+"/README.md")
	for _, row := range regexp.MustCompile(`(?m)^\| ✓ \[Test\]\((.+)\.md\) \|(.*?)(?: of [0-9]+)? \|`).FindAllStringSubmatch(readme, -1) {
		if strings.HasPrefix(row[1], "updates/") {
			continue // these rows have no steps
		}
		tests, err := read(onDisk(t, pages+"/"+row[1]+".md"))
		if err != nil {
			t.Fatal(err)
		}
		for _, number := range regexp.MustCompile(`[0-9]+`).FindAllString(row[2], -1) {
			if n, _ := strconv.Atoi(number); !slices.Contains(handbook.StepsRan(tests), n) {
				t.Errorf("%s/README.md says that step %d of %s ran, but its page doesn't. Write the list again: go run ./labs/index", pages, n, row[1])
			}
		}
	}
	err = fs.WalkDir(os.DirFS("../../"+pages), ".", func(name string, d fs.DirEntry, err error) error {
		if id, ok := strings.CutSuffix(name, ".md"); ok && id != "README" && !strings.Contains(readme, " | "+id+" | ") {
			t.Errorf("%s/README.md doesn't have %s. Write the list again: go run ./labs/index", pages, id)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestCases checks the names of the functions in every case, like fix_2: it must be a step that
// the fix in the handbook has.
func TestCases(t *testing.T) {
	files := os.DirFS("../..")
	errs, err := handbook.LoadErrors(files)
	if err != nil {
		t.Fatal(err)
	}
	checks, err := handbook.LoadChecks(files)
	if err != nil {
		t.Fatal(err)
	}
	changes, err := handbook.LoadChanges(files)
	if err != nil {
		t.Fatal(err)
	}
	fixes := map[string]string{}
	for _, c := range changes {
		fixes[c.ID] = c.Fix
	}
	for _, e := range errs {
		fixes[e.ID] = e.Fix
	}
	for _, c := range checks {
		fixes[c.ID] = c.Fix
	}
	cases, err := fs.Glob(files, "labs/*/cases/*.sh")
	if err != nil || len(cases) == 0 {
		t.Fatalf("found no cases: %v", err)
	}
	entry := regexp.MustCompile(`(?m)^entry=(.+)$`)
	repair := regexp.MustCompile(`(?m)^(fix|safe)((?:_[0-9]+)*)\(\) \{$`)
	row := regexp.MustCompile(`(?m)^row.*`)
	goodRow := regexp.MustCompile(`^row((?:_[0-9]+)+)="Node\.js(?: (?:newest|[0-9]+(?:\.[0-9]+\.[0-9]+)?))+"$`)
	for _, name := range cases {
		text := onDisk(t, name)
		for _, line := range row.FindAllString(text, -1) {
			if m := goodRow.FindStringSubmatch(line); m == nil || !strings.Contains(text, "\nfix"+m[1]+"() {\n") {
				t.Errorf("%s: a row looks like row_2=\"Node.js 20.11.0 24 newest\", and needs a function like fix_2 for the same steps, not %s", name, line)
			}
		}
		m := entry.FindStringSubmatch(text)
		if m == nil || fixes[m[1]] == "" {
			t.Errorf("%s: the line entry=… must name an entry of the handbook", name)
			continue
		}
		steps := handbook.StepCount(fixes[m[1]])
		repairs := repair.FindAllStringSubmatch(text, -1)
		if len(repairs) == 0 {
			t.Errorf("%s needs a function like fix_1, with the number of the step in the handbook", name)
		}
		for _, r := range repairs {
			for _, number := range strings.Split(r[2], "_")[1:] {
				if n, err := strconv.Atoi(number); err != nil || n < 1 || n > steps {
					t.Errorf("%s has the function %s%s, but the fix of %s has no step %s, only %d", name, r[1], r[2], m[1], number, steps)
				}
			}
		}
	}
}

// TestSteps reads the headings that labs/run.sh writes, and the ones it wrote before.
func TestSteps(t *testing.T) {
	for heading, want := range map[string][]int{
		"Step 2 of the fix":               {2},
		"Steps 1 and 3 of the fix":        {1, 3},
		"Steps 1, 2 and 3 of the fix":     {1, 2, 3},
		"Steps 1 2 and 3 of the fix":      {1, 2, 3},
		"Steps 2, 3, 4 and 10 of the fix": {2, 3, 4, 10},
		"The fix":                         nil,
	} {
		tests, err := read("Tested on 2026-12-30 with Go 1.27.5.\n\n## 4. " + heading + "\n\n> 1. `one`\n\nRan with Go 1.27.5.\n")
		if err != nil || len(tests) != 1 || !slices.Equal(tests[0].Steps, want) {
			t.Errorf("%q gives %+v and the error %v, want the steps %v", heading, tests, err, want)
		}
	}
}

// TestRow reads the table that labs/rows.sh writes.
func TestRow(t *testing.T) {
	const start = "Tested on 2026-12-30 with Node.js 22.24.0.\n\n## 4. Step 1 of the fix\n\n> 1. `one`\n\nRan with Node.js 22.24.0.\n"
	tests, err := read(start + "\nThe same with other versions:\n\n| Node.js | Before | After |\n| --- | --- | --- |\n| 20.11.0 | the error | works |\n" +
		"| 21.1.0 | another error | doesn't work |\n| 22.24.0 | the error | works |\n\nWith Node.js 21.1.0 it fails:\n````text\n| 1.2.3 | no | works |\n````\n")
	if err != nil || len(tests) != 1 || tests[0].Row == nil {
		t.Fatalf("got %+v and the error %v, want one test with a row", tests, err)
	}
	if r := tests[0].Row; r.Program != "Node.js" || !slices.Equal(r.Works, []string{"20.11.0", "22.24.0"}) || !slices.Equal(r.Fails, []string{"21.1.0"}) {
		t.Errorf("got %+v", r)
	}
	if tests, err := read(start); err != nil || tests[0].Row != nil {
		t.Errorf("without a table, got %+v and the error %v", tests, err)
	}
}

func TestIndex(t *testing.T) {
	entry := func(title, fix string) *fstest.MapFile {
		return &fstest.MapFile{Data: []byte("---\ntitle: " + title + "\nmatch: '" + title + "'\nexample: '" + title + "'\n---\n## Cause\nBad.\n## Fix\n" + fix)}
	}
	page := func(parts string) *fstest.MapFile {
		text := "# A title\n\nTested on 2026-12-30 with Go 1.27.5, jq 1.8.1.\nWritten by a script.\n\n## 1. Cause the error\n````sh\nrm x\n````\n" + parts
		return &fstest.MapFile{Data: []byte(strings.ReplaceAll(text, "\n", "\r\n"))} // like on Windows
	}
	const steps = "1. `one`\n2. `two`\n\n   More.\n3. `three`\n"
	files := fstest.MapFS{
		"handbook/errors/go/steps.md":   entry("with steps", steps),
		"handbook/errors/go/changed.md": entry("a changed step", steps),
		"handbook/errors/go/whole.md":   entry("without steps", "Run `one`.\n"),
		"handbook/errors/go/old.md":     entry("an old page", steps),
		"handbook/errors/go/none.md":    entry("no page", steps),
		"handbook/security/x.txt":       {},
		pages + "/go/steps.md": page("\n## 4. Step 2 of the fix\n\n> 2. `two`\n>\n>    More.\n\n````sh\ntwo\n````\n\nRan with Go 1.27.5.\n" +
			"\n## 5. Steps 1 and 3 of the fix\n\n> 1. `one`\n\n> 3. `three`\n\n````sh\none\n> not a quote\n````\n\nRan with Go 1.27.4, jq 1.8.1.\n"),
		pages + "/go/changed.md": page("\n## 4. Step 1 of the fix\n\n> 1. `uno`\n\n````sh\nuno\n````\n\nRan with Go 1.27.5.\n"),
		pages + "/go/whole.md":   page("\n## 4. The fix\n\n> Run `one`.\n\n````sh\none\n````\n\nRan with Go 1.27.5.\n"),
		pages + "/go/old.md":     page("\n## 4. The fix from the handbook\n````sh\none\n````\n"),
	}
	readme, tests, err := index(files)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"\n3 of 5 entries have a test on a real app. Of their 12 steps in total, 3 ran in a test.",
		"| ✓ [Test](go/steps.md) | 1, 2 and 3 of 3 | go/steps | with steps |\n",
		"| Not tested yet | | go/changed | a changed step |\n",
		"| ✓ [Test](go/whole.md) |  | go/whole | without steps |\n",
		"| ✓ [Test](go/old.md) |  | go/old | an old page |\n",
		"| Not tested yet | | go/none | no page |\n",
	} {
		if !strings.Contains(string(readme), want) {
			t.Errorf("the README has no %q:\n%s", want, readme)
		}
	}
	files[handbook.TestsFile] = &fstest.MapFile{Data: tests}
	errs, err := handbook.LoadErrors(files)
	if err != nil {
		t.Fatal(err)
	}
	labels := map[string]string{}
	for _, e := range errs {
		labels[path.Base(e.ID)] = handbook.WithLabels(e.Fix, e.Tests)
	}
	for id, want := range map[string]string{
		"steps":   "1. `one`  \n   ✓ Fixed it together with step 3 on Linux on 30 Dec 2026, with Go 1.27.4, jq 1.8.1\n2. `two`\n\n   More.  \n   ✓ Fixed it on Linux on 30 Dec 2026, with Go 1.27.5\n",
		"changed": "3. `three`\n\n○ Not tested on a real app yet",
		"whole":   "Run `one`.\n\n✓ A part of this fix ran on Linux on 30 Dec 2026, with Go 1.27.5",
		"old":     "3. `three`\n\n✓ A part of this fix ran on Linux on 30 Dec 2026, with Go 1.27.5, jq 1.8.1",
	} {
		if !strings.Contains(labels[id], want) {
			t.Errorf("%s has the labels\n%s\nwant\n%s", id, labels[id], want)
		}
	}

	files[pages+"/go/steps.md"] = page("\n## 4. Step 2 of the fix\n\n> 2. `two`\n")
	if _, _, err := index(files); err == nil || !strings.Contains(err.Error(), `go/steps.md: the part "Step 2 of the fix" needs a line "Ran with …"`) {
		t.Errorf("a page without its versions gives the error %v", err)
	}
	files[pages+"/go/steps.md"] = &fstest.MapFile{Data: []byte("# Nothing\n")}
	if _, _, err := index(files); err == nil || !strings.Contains(err.Error(), "labs/run.sh --save") {
		t.Errorf("a page that somebody wrote by hand gives the error %v", err)
	}
}
