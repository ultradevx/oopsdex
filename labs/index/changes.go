package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

var (
	oldPart  = "The old version"
	newPart  = regexp.MustCompile(`^The new version in (.+)$`)
	fixPart  = regexp.MustCompile(`^(Steps? [0-9, and]+ of the fix) in (.+)$`)
	lastText = regexp.MustCompile("(?s)````text\n(.*?)\n?````")
)

// indexChanges writes handbook/updates.json: what each silent change did on real apps.
func indexChanges(files fs.FS) ([]byte, error) {
	changes, err := handbook.LoadChanges(files)
	if err != nil {
		return nil, err
	}
	all := map[string]handbook.Proof{}
	for _, c := range changes {
		page, err := fs.ReadFile(files, pages+"/"+c.ID+".md")
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		p, err := readChange(string(page))
		if err != nil {
			return nil, fmt.Errorf("%s/%s.md: %w", pages, c.ID, err)
		}
		got, want := slices.Sorted(slices.Values(p.HitApps())), slices.Sorted(slices.Values(c.Hits))
		if !slices.Equal(got, want) {
			return nil, fmt.Errorf("handbook/%s.md says that the change happens in %s, but in the test it was %s",
				c.ID, strings.Join(want, ", "), strings.Join(got, ", "))
		}
		all[c.ID] = p
	}
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", " ")
	err = enc.Encode(all)
	return out.Bytes(), err
}

// readChange finds the measurements in a page that labs/run.sh wrote. See labs/change.sh.
func readChange(page string) (handbook.Proof, error) {
	page = strings.ReplaceAll(page, "\r\n", "\n") // Git on Windows
	top := tested.FindStringSubmatch(page)
	if top == nil {
		return handbook.Proof{}, errors.New(`the line "Tested on … with …" is missing. Let labs/run.sh --save write this page`)
	}
	p := handbook.Proof{Date: top[1]}
	old, fixed := 0, 0
	for _, part := range strings.Split(page, "\n## ")[1:] {
		heading, body, _ := strings.Cut(part, "\n")
		_, heading, _ = strings.Cut(heading, ". ")
		var r handbook.Run
		if m := fixPart.FindStringSubmatch(heading); m != nil {
			steps, err := stepNumbers(stepPart.FindStringSubmatch(m[1]))
			if err != nil {
				return p, err
			}
			r.App, r.Steps, r.Mark = m[2], steps, handbook.Mark(quoted(body))
			fixed++
		} else if m := newPart.FindStringSubmatch(heading); m != nil {
			r.App = m[1]
		} else if heading == oldPart {
			old++
		} else {
			continue
		}
		with, shown := ranWith.FindStringSubmatch(body), lastText.FindStringSubmatch(body)
		if with == nil || shown == nil {
			return p, fmt.Errorf(`the part %q needs a line "Ran with …" and what the test printed`, heading)
		}
		r.With, r.Shows = strings.Split(with[1], ", "), shown[1]
		p.Runs = append(p.Runs, r)
	}
	if old != 1 || len(p.HitApps()) == 0 || fixed == 0 {
		return p, errors.New("it needs the old version, the new one with another result, and the fix")
	}
	for _, r := range p.Runs {
		if len(r.Steps) > 0 && r.Shows != p.Old().Shows {
			return p, fmt.Errorf("the fix doesn't bring back the old result in %s", r.App)
		}
	}
	return p, nil
}

// listChanges is the part about silent changes in the README of the evidence.
func listChanges(files fs.FS) ([]byte, error) {
	changes, err := handbook.LoadChanges(files)
	if err != nil || len(changes) == 0 {
		return nil, err
	}
	var out bytes.Buffer
	out.WriteString("\n## Changes without an error\n\nEach one ran with the old version, the new version, and the new version with the fix.\n\n" +
		"| | Entry | What changes |\n| --- | --- | --- |\n")
	for _, c := range changes {
		mark := "Not tested yet"
		if _, err := fs.Stat(files, pages+"/"+c.ID+".md"); err == nil {
			mark = "✓ [Test](" + c.ID + ".md)"
		}
		fmt.Fprintf(&out, "| %s | %s | %s |\n", mark, c.ID, c.Title)
	}
	return out.Bytes(), nil
}
