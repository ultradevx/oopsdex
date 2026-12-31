// Package cause finds the first real error in a log: the one that made the rest fail.
package cause

import (
	"cmp"
	"io"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/explain"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/logs"
)

// Report is what a log says about its first real error. It has no secrets. All lines together aren't
// longer than what an AI wants to read. People see less of it.
type Report struct {
	Kind  string // like "github-actions", or "plain"
	Name  string // the same for people, or "" for a plain log
	Lines int

	Job      string
	Step     string // the one that failed, or in a log of several programs, the one with the error
	Program  bool   // the step is the name of a program
	Commands []Line // of the step
	ExitCode int    // or -1
	Sure     bool   // false if another line can be the cause too
	Error    *Error // nil if nothing in the log failed

	Tests      []string // the first names of failed tests
	MoreTests  int      // how many others there are
	Others     []Other  // other errors in the same step
	MoreOthers int
	After      []Line // lines that are only a result of the error
	Before     int    // how many lines before it look like an error, but stopped nothing
	First      int    // the first of those lines, or 0
	End        []Line // the last lines until it failed, without the ones above
}

// Error is the first real error.
type Error struct {
	Line
	Count    int    // how often it is in the log
	File     string // the place in the own code, or ""
	FileLine int
	Around   []Line          // with the error itself, and first the name of the failed test
	Known    *handbook.Entry // nil if the handbook doesn't know it
	NoReason bool            // the log doesn't say why it failed. The line is only the result.
}

const (
	shownBefore = 2 // lines before the error that people see
	shownAfter  = 6
)

// Close returns the lines next to the error, for people. An AI gets all of Around.
func (e *Error) Close() []Line {
	main := slices.IndexFunc(e.Around, func(l Line) bool { return l.Number == e.Number })
	return e.Around[max(0, main-shownBefore):min(len(e.Around), main+1+shownAfter)]
}

// Other is another error.
type Other struct {
	Line
	Count int
}

// Log finds the first real error in a log of any size.
func Log(r io.Reader, know *Knowledge, entries []handbook.Entry, checks []handbook.Check) (Report, error) {
	know.reading.Lock()
	defer know.reading.Unlock()
	c := newCollector(know)
	if err := logs.EachLine(r, c.line); err != nil {
		return Report{}, err
	}
	a := c.answer()
	report := Report{Kind: "plain", Lines: c.lines, ExitCode: -1, Before: c.errors, First: c.first}
	if c.log != nil {
		report.Kind, report.Name = c.log.ID, c.log.Name
	}
	if a.error != nil {
		if a.others == nil {
			a.keepOthers()
		}
		if a.step.end == nil {
			a.step.end = c.ending.lines
		}
		report.fill(a, c.job, entries, newSafe(checks))
	}
	return report, nil
}

// fill adds what the log says about the error.
func (r *Report) fill(a answer, job string, entries []handbook.Entry, safe safe) {
	e, s := a.error, a.step
	around, main := e.block()
	after := later(s.results, e.Number)
	others := notIn(around, a.others)
	safe.learn(s.script, around, after, s.end)
	for _, o := range others {
		safe.learn([]Line{o.Line})
	}

	r.Sure, r.ExitCode = a.sure && !e.vague, s.code
	r.Before = e.skipped
	if r.Before == 0 {
		r.First = 0
	}
	step, program := stepName(a)
	r.Job, r.Step, r.Program = safe.title(cmp.Or(s.job, job)), safe.title(step), program

	left := maxText
	known := known(e, entries)
	if known != nil {
		left = max(left-len(known.Cause)-len(known.Fix), minText)
	}
	r.Commands = safe.lines(s.script, maxCommands, &left)
	r.Tests = safe.names(s.tests, maxNames, &left)
	r.MoreTests = s.manyTests - len(r.Tests)
	for i, l := range safe.lines(linesOf(others), maxOther, &left) {
		r.Others = append(r.Others, Other{l, others[i].count})
	}
	r.MoreOthers = a.more + len(others) - len(r.Others)
	r.After = safe.ends(after, maxAfter, &left)

	r.Error = &Error{Count: e.count, Known: known, NoReason: e.kind == Result}
	r.Error.Line = safe.line(e.Line)
	r.Error.Around = safe.around(around, main, &left)
	r.End = safe.last(notShown(s.end, r.Error.Around, r.After, r.Commands), left)
	at := e.place
	if at == (place{}) {
		at = e.near
	}
	r.Error.File, r.Error.FileLine = safe.text(at.File), at.Line
}

// stepName returns the name of the step that failed. In a log of several programs, it is the name
// of the program. Docker only gives its steps numbers, which say nothing.
func stepName(a answer) (name string, program bool) {
	if a.step.name != "" {
		return a.step.name, false
	}
	if l := a.error.lane; a.error.step == "" && l != nil && strings.Trim(l.name, "0123456789") != "" {
		return l.name, true
	}
	return a.error.step, false
}

// known returns the entry of the handbook for an error, or nil. Often the line with the name of
// the error is next to the one that says what is wrong, so it looks there too, but not in lines
// that are an error of their own.
func known(e *found, entries []handbook.Entry) *handbook.Entry {
	near := slices.Concat(e.after[:min(len(e.after), nearLines+1)], last(e.before, nearBefore))
	near = slices.DeleteFunc(near, func(l Line) bool { return levels[l.kind] > 0 })
	for _, lines := range [][]Line{{e.Line}, near} {
		var texts []string
		for _, l := range lines {
			texts = append(texts, cmp.Or(l.object, l.Text))
		}
		if entry := explain.First(texts, entries); entry != nil {
			return entry
		}
	}
	return nil
}
