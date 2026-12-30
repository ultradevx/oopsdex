package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

// The file data/oopsdex.json has everything that the handbook knows, for the tools of other
// people. docs/data.md explains it, and static/data/oopsdex.schema.json has its rules.

// dataFormat only changes if a program that reads the file would break. A new key doesn't
// change it. If it does change, the old file must stay for a while, under its old name.
const dataFormat = 1

const repository = "https://github.com/ultradevx/oopsdex"

type openData struct {
	Schema      string       `json:"$schema"`
	Format      int          `json:"format"`
	Date        string       `json:"date"` // of the newest change or test, so the same handbook gives the same file
	Source      string       `json:"source"`
	License     string       `json:"license"`
	LicenseText string       `json:"licenseText"` // it must be in every copy, so it is in the file
	Entries     []dataRecord `json:"entries"`
}

type dataRecord struct {
	ID     string   `json:"id"` // like "errors/php/laravel/missing-app-key"
	Kind   string   `json:"kind"`
	Title  string   `json:"title"`
	Topics []string `json:"topics"` // like PHP and Laravel
	Link   string   `json:"link"`
	Source string   `json:"source"` // the file in the handbook

	Patterns []string `json:"patterns"`
	Examples []string `json:"examples"`

	// Only for security checks.
	Files  []string `json:"files,omitempty"`
	Except []string `json:"except,omitempty"`
	YAML   []string `json:"yaml,omitempty"`
	When   []string `json:"when,omitempty"`
	Safe   []string `json:"safe,omitempty"`

	Why   string     `json:"why"`
	Fix   string     `json:"fix"`
	Steps []dataStep `json:"steps"`

	TestsWithoutStep []dataTest `json:"testsWithoutStep"` // nobody wrote down which steps these did
	Evidence         string     `json:"evidence,omitempty"`
	Links            []string   `json:"links"`
}

type dataStep struct {
	Number int        `json:"number"`
	Text   string     `json:"text"`
	Tests  []dataTest `json:"tests"` // empty if the step isn't tested yet
}

type dataTest struct {
	Date     string        `json:"date"`
	Result   string        `json:"result"`
	System   string        `json:"system"`
	Versions []dataVersion `json:"versions"`
	Together []int         `json:"together"` // the other steps that ran in the same test
}

type dataVersion struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// openData returns data/oopsdex.json and the file with its checksum.
func (s *site) openData() (map[string][]byte, error) {
	license, err := fs.ReadFile(s.files, "LICENSE")
	if err != nil {
		return nil, err
	}
	data := openData{Schema: s.URL + "data/oopsdex.schema.json", Format: dataFormat, Date: s.Changed, Source: repository,
		License: "MIT", LicenseText: strings.ReplaceAll(string(license), "\r\n", "\n")}
	for _, e := range s.Errors {
		data.Entries = append(data.Entries, s.record(e))
	}
	for i, e := range s.Checks {
		r, c := s.record(e), s.checks[i]
		r.Files, r.Except, r.YAML, r.When, r.Safe = c.Files, texts(c.Except), texts(c.YAML), texts(c.When), c.Safe
		data.Entries = append(data.Entries, r)
	}
	for _, e := range data.Entries {
		for _, t := range e.TestsWithoutStep {
			data.Date = max(data.Date, t.Date)
		}
		for _, step := range e.Steps {
			for _, t := range step.Tests {
				data.Date = max(data.Date, t.Date)
			}
		}
	}
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", " ")
	if err := enc.Encode(data); err != nil {
		return nil, err
	}
	return map[string][]byte{
		"data/oopsdex.json":        out.Bytes(),
		"data/oopsdex.json.sha256": fmt.Appendf(nil, "%x  oopsdex.json\n", sha256.Sum256(out.Bytes())),
	}, nil
}

func (s *site) record(e entry) dataRecord {
	r := dataRecord{ID: e.Path, Kind: "error", Title: e.Title, Topics: e.Labels(), Link: s.URL + e.Path + "/",
		Source: repository + "/blob/main/handbook/" + e.Path + ".md", Patterns: e.matchText, Examples: e.search.Found,
		Why: e.search.Why, Fix: e.search.Fix, Steps: []dataStep{}, TestsWithoutStep: dataTests(e.Tests, 0),
		Links: append([]string{}, e.Links...)}
	if e.IsCheck() {
		r.Kind = "security"
	}
	if len(e.Tests) > 0 {
		r.Evidence = repository + "/blob/main/labs/evidence/" + strings.TrimPrefix(e.Path, "errors/") + ".md"
	}
	for _, step := range handbook.Steps(e.search.Fix) {
		r.Steps = append(r.Steps, dataStep{step.Number, step.Text, dataTests(e.Tests, step.Number)})
	}
	return r
}

// dataTests are the tests of one step. With 0, they are those that don't say which steps they did.
func dataTests(tests []handbook.Test, number int) []dataTest {
	out := []dataTest{}
	for _, t := range tests {
		mine, others := number == 0 && len(t.Steps) == 0, []int{}
		for _, n := range t.Steps {
			if n == number {
				mine = true
			} else {
				others = append(others, n)
			}
		}
		if !mine {
			continue
		}
		// The labs only run on Linux, and only save a fix that worked with the versions here.
		test := dataTest{Date: t.Date, Result: "works", System: "Linux", Versions: []dataVersion{}, Together: others}
		for _, with := range t.With {
			// Like "Node.js 22.24.0", or "Python 3.15.3 with SQLite 3.53.1".
			for _, one := range strings.Split(with, " with ") {
				i := strings.LastIndex(one, " ")
				test.Versions = append(test.Versions, dataVersion{one[:max(i, 0)], one[i+1:]})
			}
		}
		out = append(out, test)
		if t.Row == nil {
			continue
		}
		// The same steps with other versions of one program. The first one is in the test above already.
		for _, r := range []struct {
			result   string
			versions []string
		}{{"works", t.Row.Works}, {"fails", t.Row.Fails}} {
			for _, version := range r.versions {
				with := dataVersion{t.Row.Program, version}
				if !slices.Contains(test.Versions, with) {
					out = append(out, dataTest{t.Date, r.result, test.System, []dataVersion{with}, others})
				}
			}
		}
	}
	return out
}

func texts[T fmt.Stringer](list []T) []string {
	var out []string
	for _, v := range list {
		out = append(out, v.String())
	}
	return out
}

// lastChange is the day of the newest commit that changed an entry or a test.
func lastChange() (string, error) {
	if err := allCommits(); err != nil {
		return "", err
	}
	seconds, err := git("log", "-1", "--format=%ct", "--", "handbook/errors", "handbook/security", handbook.TestsFile)
	if err != nil {
		return "", err
	}
	n, err := strconv.ParseInt(seconds, 10, 64)
	return time.Unix(n, 0).UTC().Format(time.DateOnly), err
}

// writeData writes only the file and its checksum into a folder, for a release.
func writeData(address, dir string) error {
	s, err := load(os.DirFS("."), address)
	if err != nil {
		return err
	}
	if s.Changed, err = lastChange(); err != nil {
		return err
	}
	files, err := s.openData()
	if err != nil {
		return err
	}
	for name, data := range files {
		err = errors.Join(err, os.WriteFile(filepath.Join(dir, filepath.Base(name)), data, 0o644))
	}
	return err
}
