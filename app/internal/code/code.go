// Package code is the page Your code. It runs the same security checks as "oopsdex check" on a project
// that somebody chose, and keeps what they found for the page. It only reads, and needs no internet.
package code

import (
	"context"
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/ultradevx/oopsdex/app/internal/clean"
	"github.com/ultradevx/oopsdex/app/internal/notice"
	"github.com/ultradevx/oopsdex/app/internal/watch"
	"github.com/ultradevx/oopsdex/internal/check"
	"github.com/ultradevx/oopsdex/internal/guard"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/project"
)

// Options is what a Code needs.
type Options struct {
	Checks  []handbook.Check
	Signs   []handbook.Sign                                           // of malware, for the packages of a project
	Known   string                                                    // the file with what somebody knows
	Learn   func(name, sha256 string, findings []guard.Finding) error // somebody knows it from now on
	Clean   *clean.Cleaner
	Notify  func(...notice.Notice)
	Changed func()      // the pages show something old now
	Visible func() bool // somebody has the window open

	Remember func(guard.Record) // writes a line into the history

	Editors []string                                 // the names of the editors on this computer, see package editor
	Edit    func(n int, file string, line int) error // opens a file at a line, in editor n
}

// Code does one check after the other. Its methods can be called at the same time.
type Code struct {
	o Options

	mu      sync.Mutex
	asks    string // a folder: the page asks whether to look for malware, or to check the code
	folder  string // the last one that somebody wanted to check
	running *run
	latest  *run // the same, also after its end
	last    *result
	nextID  int
}

// run is a check while it works.
type run struct {
	stop     context.CancelFunc
	stopping bool
	done     chan struct{}
	progress check.Progress
}

// result is what is left of a check.
type result struct {
	folder   string
	name     string // for the page
	report   check.Report
	groups   []group
	packages packages
	err      error // nobody could read the folder
}

// group is one kind of problem with all its places. Their numbers are never used again, so an old page can't open the
// file of a newer check.
type group struct {
	id     int
	check  *handbook.Check
	places []check.Place
	first  int // the number of the first place. The others follow
}

// New makes a Code. It reads nothing before somebody wants it.
func New(o Options) *Code { return &Code{o: o, nextID: 1} }

// Asks looks whether somebody dropped a project. Then the page asks what to do with it, and Answer has the answer.
func (c *Code) Asks(folder string) bool {
	folder, err := guard.FolderOnThisComputer(folder)
	if err != nil || !project.Is(folder) {
		return false
	}
	c.mu.Lock()
	c.asks = folder
	c.mu.Unlock()
	c.o.Changed()
	return true
}

// Answer gives the folder of the question, and ends the question.
func (c *Code) Answer() (string, error) {
	defer c.o.Changed()
	c.mu.Lock()
	defer c.mu.Unlock()
	folder := c.asks
	c.asks = ""
	if folder == "" {
		return "", errGone
	}
	return folder, nil
}

var (
	errGone   = &watch.Problem{Says: "This isn't in the list any more."}
	errBefore = &watch.Problem{Says: "Oopsdex doesn't know which project you mean. Choose it again."}
)

// Check begins with a folder. It comes from the window of the system, and never from the page.
func (c *Code) Check(folder string) error {
	defer c.o.Changed()
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.running != nil {
		return &watch.Problem{Says: "Oopsdex is reading a project already. Wait until it is finished, or stop it."}
	}
	ctx, stop := context.WithCancel(context.Background())
	r := &run{stop: stop, done: make(chan struct{})}
	c.running, c.latest, c.folder, c.asks = r, r, folder, ""
	go c.work(ctx, r, folder)
	return nil
}

// Again checks the last project once more.
func (c *Code) Again() error {
	c.mu.Lock()
	folder := c.folder
	c.mu.Unlock()
	if folder == "" {
		return errBefore
	}
	return c.Check(folder)
}

// Stop ends the check. What it has found until then stays.
func (c *Code) Stop() {
	c.mu.Lock()
	if c.running != nil {
		c.running.stopping = true
		c.running.stop()
	}
	c.mu.Unlock()
	c.o.Changed()
}

func (c *Code) work(ctx context.Context, r *run, folder string) {
	defer close(r.done)
	defer r.stop()
	name := c.name(folder)
	real, err := guard.FolderOnThisComputer(folder)
	var report check.Report
	if err == nil {
		folder = real
		report, err = check.ProjectWatched(ctx, folder, c.o.Checks, func(p check.Progress) {
			c.mu.Lock()
			defer c.mu.Unlock()
			if p.Done >= r.progress.Done {
				r.progress = p
			}
		})
	}
	var packages packages
	if err == nil && !report.Stopped {
		packages = c.scripts(ctx, folder)
		report.Stopped = ctx.Err() != nil
	}
	c.mu.Lock()
	c.running, c.last = nil, &result{folder: folder, name: name, report: report, groups: c.group(report), packages: packages, err: err}
	for i := range c.last.packages.strange {
		c.last.packages.strange[i].id = c.nextID
		c.nextID++
	}
	record, ok := c.last.record()
	c.mu.Unlock()
	if ok && c.o.Remember != nil {
		c.o.Remember(record)
	}
	c.o.Changed()
	if !c.o.Visible() && !report.Stopped {
		c.o.Notify(notice.Notice{Title: "The check of your code is finished", Text: "Open Oopsdex to see the result."})
	}
}

// record is the line for the history. It has only numbers and the folder that somebody chose: no problem, no code and no
// other name. ok is false if nobody could read the folder.
func (r *result) record() (out guard.Record, ok bool) {
	if r.err != nil {
		return out, false
	}
	open := r.report.Rest + len(r.report.Unread) + len(r.report.Unclear) + len(r.packages.unread)
	for _, left := range r.report.Left {
		if reasons[left.Why].open {
			open += left.Count
		}
	}
	out = guard.Record{What: guard.WhatCode, Time: time.Now().Round(0), Place: r.folder, File: filepath.Base(r.folder), Result: guard.NothingFound, Stopped: r.report.Stopped,
		Total: r.report.Files + r.report.Others, Open: open, Findings: len(r.groups) + len(r.packages.strange)}
	switch {
	case out.Findings > 0:
		out.Result = guard.Look
	case r.report.Files == 0 && open > 0:
		out.Result = guard.NotScanned
	case r.report.Files == 0:
		out.Result = guard.NothingToScan
	}
	return out, true
}

// group gives each problem its number. Passwords and keys come first, because somebody could use them right now. The
// caller holds mu.
func (c *Code) group(r check.Report) []group {
	found := slices.Clone(r.Findings)
	rank := func(f check.Finding) int {
		if f.Check.IsSecret() {
			return 0
		}
		return 1
	}
	slices.SortStableFunc(found, func(a, b check.Finding) int { return rank(a) - rank(b) })
	var groups []group
	for _, f := range found {
		groups = append(groups, group{id: c.nextID, check: f.Check, places: f.Places, first: c.nextID + 1})
		c.nextID += 1 + len(f.Places)
	}
	return groups
}

// File gives the file of a place, to show its folder.
func (c *Code) File(id int) (string, error) {
	file, _, err := c.place(id)
	return file, err
}

// Edit opens the file of a place at its line, in editor n of Options.Editors.
func (c *Code) Edit(id, n int) error {
	if n < 0 || n >= len(c.o.Editors) || c.o.Edit == nil {
		return errGone
	}
	file, line, err := c.place(id)
	if err != nil {
		return err
	}
	if err := c.o.Edit(n, file, line); err != nil {
		return watch.ProblemOf("Oopsdex couldn't open "+c.o.Editors[n]+".", err)
	}
	return nil
}

// place gives the file and the line of a place, if the file is still there.
func (c *Code) place(id int) (file string, line int, err error) {
	c.mu.Lock()
	if c.last != nil {
		for _, g := range c.last.groups {
			if n := id - g.first; n >= 0 && n < len(g.places) {
				file, line = filepath.Join(c.last.folder, filepath.FromSlash(g.places[n].File)), g.places[n].Line
			}
		}
	}
	c.mu.Unlock()
	switch {
	case file == "":
		return "", 0, errGone
	case !guard.OnThisComputer(file):
		return "", 0, &watch.Problem{Says: "This file isn't there any more."}
	}
	return file, line, nil
}

// Link gives the address of a page about a problem. n counts from 0.
func (c *Code) Link(id, n int) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	g, err := c.find(id)
	if err != nil || n < 0 || n >= len(g.check.Links) {
		return "", errGone
	}
	return g.check.Links[n], nil
}

// find gives a problem by its number. The caller holds mu.
func (c *Code) find(id int) (*group, error) {
	if c.last != nil {
		for i := range c.last.groups {
			if c.last.groups[i].id == id {
				return &c.last.groups[i], nil
			}
		}
	}
	return nil, errGone
}

// why says in a sentence why nobody could read a folder.
func why(err error) string {
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return "This folder isn't there any more."
	case errors.Is(err, fs.ErrPermission):
		return "Your computer doesn't let Oopsdex read this folder."
	}
	return clean.Sentence(err.Error())
}
