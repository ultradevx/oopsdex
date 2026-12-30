// Index reads the pages in labs/evidence/ and writes three files: labs/evidence/README.md for
// people, and handbook/tested.json and handbook/updates.json for Oopsdex. labs/run.sh --save
// starts it. You can also run it from the main folder: go run ./labs/index
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

const pages = "labs/evidence"

func main() {
	files := os.DirFS(".")
	readme, tests, err := index(files)
	changes, problem := indexChanges(files)
	if err = errors.Join(err, problem); err == nil {
		err = errors.Join(os.WriteFile(pages+"/README.md", readme, 0o644), os.WriteFile(handbook.TestsFile, tests, 0o644),
			os.WriteFile(handbook.ProofsFile, changes, 0o644))
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

// proof is an entry or a check of the handbook, with what its page says.
type proof struct {
	id, title, fix string
	tests          []handbook.Test // that still count
}

func index(files fs.FS) (readme, tests []byte, err error) {
	errs, err := handbook.LoadErrors(files)
	if err != nil {
		return nil, nil, err
	}
	checks, err := handbook.LoadChecks(files)
	if err != nil {
		return nil, nil, err
	}
	var first, second []proof
	for _, e := range errs {
		first = append(first, proof{id: e.ID, title: e.Title, fix: e.Fix})
	}
	for _, c := range checks {
		second = append(second, proof{id: c.ID, title: c.Title, fix: c.Fix})
	}
	all := map[string][]handbook.Test{}
	for _, list := range [][]proof{first, second} {
		for i := range list {
			page, err := fs.ReadFile(files, pages+"/"+list[i].id+".md")
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			if err != nil {
				return nil, nil, err
			}
			tests, err := read(string(page))
			if err != nil {
				return nil, nil, fmt.Errorf("%s/%s.md: %w", pages, list[i].id, err)
			}
			all[list[i].id] = tests
			list[i].tests = handbook.Current(list[i].fix, tests)
		}
	}

	var out bytes.Buffer
	enc := json.NewEncoder(&out) // it sorts the keys, so the file only changes where a test did
	enc.SetEscapeHTML(false)
	enc.SetIndent("", " ")
	if err := enc.Encode(all); err != nil {
		return nil, nil, err
	}
	changes, err := listChanges(files)
	return append(write(first, second), changes...), out.Bytes(), err
}

var (
	tested   = regexp.MustCompile(`(?m)^Tested on ([0-9-]{10}) with (.+)\.$`)
	stepPart = regexp.MustCompile(`^Steps? ([0-9]+(?:(?:, | and | )[0-9]+)*) of the fix$`) // older pages have "1 2 and 3"
	digits   = regexp.MustCompile(`[0-9]+`)
	ranWith  = regexp.MustCompile(`(?m)^Ran with (.+)\.$`)
	rowTable = regexp.MustCompile(`(?m)^\| (.+) \| Before \| After \|\n\| --- .*\n((?:\|.*\n?)+)`)
	rowLine  = regexp.MustCompile(`(?m)^\| ([0-9.]+) \| .+ \| (works|doesn't work) \|$`)
)

// read finds the tests in a page that labs/run.sh wrote.
func read(page string) (out []handbook.Test, err error) {
	page = strings.ReplaceAll(page, "\r\n", "\n") // Git on Windows
	top := tested.FindStringSubmatch(page)
	if top == nil {
		return nil, errors.New(`the line "Tested on … with …" is missing. Let labs/run.sh --save write this page`)
	}
	for _, part := range strings.Split(page, "\n## ")[1:] {
		heading, body, _ := strings.Cut(part, "\n")
		_, heading, _ = strings.Cut(heading, ". ")
		m := stepPart.FindStringSubmatch(heading)
		if m == nil && heading != "The fix" {
			continue
		}
		with := ranWith.FindStringSubmatch(body)
		if with == nil {
			return nil, fmt.Errorf(`the part %q needs a line "Ran with …"`, heading)
		}
		t := handbook.Test{Date: top[1], With: strings.Split(with[1], ", ")}
		if t.Steps, err = stepNumbers(m); err != nil {
			return nil, err
		}
		if fix := quoted(body); fix != "" {
			t.Mark = handbook.Mark(fix)
		}
		t.Row = row(body)
		out = append(out, t)
	}
	if len(out) == 0 { // a page from before the steps had their own parts
		out = append(out, handbook.Test{Date: top[1], With: strings.Split(top[2], ", ")})
	}
	return out, nil
}

// stepNumbers are the numbers in what stepPart found.
func stepNumbers(m []string) ([]int, error) {
	if m == nil {
		return nil, nil
	}
	var out []int
	for _, number := range digits.FindAllString(m[1], -1) {
		n, err := strconv.Atoi(number)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, nil
}

// row finds the table of versions that labs/rows.sh wrote. Most parts don't have one.
func row(body string) *handbook.Row {
	table := rowTable.FindStringSubmatch(body)
	if table == nil {
		return nil
	}
	out := &handbook.Row{Program: table[1]}
	for _, m := range rowLine.FindAllStringSubmatch(table[2], -1) {
		if m[2] == "works" {
			out.Works = append(out.Works, m[1])
		} else {
			out.Fails = append(out.Fails, m[1])
		}
	}
	return out
}

// quoted returns the steps of the handbook, or the whole fix, as they were when they ran. The page
// quotes them with "> " in front.
func quoted(body string) string {
	var out []string
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(line, "````") {
			break // the commands of the case
		}
		if text, ok := strings.CutPrefix(line, ">"); ok {
			out = append(out, strings.TrimPrefix(text, " "))
		}
	}
	return strings.Join(out, "\n")
}

func write(errs, checks []proof) []byte {
	var out bytes.Buffer
	done, steps, ran := 0, 0, 0
	for _, p := range slices.Concat(errs, checks) {
		if len(p.tests) > 0 {
			done++
		}
		steps += handbook.StepCount(p.fix)
		ran += len(handbook.StepsRan(p.tests))
	}
	fmt.Fprintf(&out, `# What is tested

%d of %d entries have a test on a real app. Of their %d steps in total, %d ran in a test. Each
page shows the commands, the real output and the versions. The other steps come from
experience or the official docs. `+"`go run ./labs/index`"+` writes this file.
`, done, len(errs)+len(checks), steps, ran)
	for _, part := range []struct {
		title string
		list  []proof
	}{{"Errors", errs}, {"Security checks", checks}} {
		fmt.Fprintf(&out, "\n## %s\n\n| | Steps that ran | Entry | Problem |\n| --- | --- | --- | --- |\n", part.title)
		slices.SortFunc(part.list, func(a, b proof) int { return strings.Compare(a.id, b.id) })
		for _, p := range part.list {
			if len(p.tests) == 0 {
				fmt.Fprintf(&out, "| Not tested yet | | %s | %s |\n", p.id, p.title)
				continue
			}
			fmt.Fprintf(&out, "| ✓ [Test](%s.md) | %s | %s | %s |\n", p.id, shown(p), p.id, p.title)
		}
	}
	return out.Bytes()
}

// shown is like "1 and 3 of 4".
func shown(p proof) string {
	ran := handbook.StepsRan(p.tests)
	if len(ran) == 0 {
		return ""
	}
	return fmt.Sprintf("%s of %d", handbook.Numbers(ran), handbook.StepCount(p.fix))
}
