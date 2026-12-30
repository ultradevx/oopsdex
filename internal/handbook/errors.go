// Package handbook reads the files that developers write in handbook/: errors,
// security checks and services.
package handbook

import (
	"errors"
	"io/fs"
)

// NewEntryURL is where people can add what the handbook doesn't know yet.
const NewEntryURL = "https://github.com/ultradevx/oopsdex/issues/new/choose"

// Entry explains one error. It is one file in handbook/errors/, described in
// CONTRIBUTING.md.
type Entry struct {
	ID       string // path without handbook/errors/ and .md, e.g. "php/laravel/missing-app-key"
	Title    string
	Patterns Patterns
	Examples []string
	Links    []string
	Cause    string
	Fix      string
	Tests    []Test // what ran on a real app, see Current
}

var errorFormat = format{
	keys:     []string{"match", "example"},
	quoted:   []string{"match", "example"},
	sections: []string{"Cause", "Fix"},
}

// templateTitle is the title in _template.md, which contributors must replace.
const templateTitle = "Say in a few words what is wrong"

// LoadErrors reads every entry in handbook/errors/.
func LoadErrors(files fs.FS) ([]Entry, error) {
	tests, err := loadTests(files)
	if err != nil {
		return nil, err
	}
	return load(files, "handbook/errors", func(id, text string) (Entry, error) {
		e, err := Parse(id, text)
		e.Tests = Current(e.Fix, tests[id])
		if err == nil && e.Title == templateTitle {
			err = errors.New("the title is still the text from _template.md; say in a few words what is wrong")
		}
		return e, err
	})
}

// Parse reads one error entry.
func Parse(id, text string) (Entry, error) {
	d, err := errorFormat.parse(text)
	if err != nil {
		return Entry{}, err
	}
	patterns, err := newPatterns(d.header["match"], 6)
	if err != nil {
		return Entry{}, err
	}
	if len(d.header["example"]) == 0 {
		return Entry{}, errors.New("example is missing")
	}
	return Entry{
		ID:       id,
		Title:    d.header["title"][0],
		Patterns: patterns,
		Examples: d.header["example"],
		Links:    d.header["links"],
		Cause:    d.sections["Cause"],
		Fix:      d.sections["Fix"],
	}, nil
}

// Find returns where the entry's error starts in the line, or -1.
func (e *Entry) Find(line []byte) int { return e.Patterns.Find(line) }
