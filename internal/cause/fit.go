package cause

import (
	"slices"
	"strconv"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/logs"
	"github.com/ultradevx/oopsdex/internal/redact"
)

// How many letters each part of a report can have. An AI reads all of it, and it pays for each letter.
// What the other parts don't need is for the lines around the error.
const (
	maxText     = 5400
	minText     = 3500 // the same, if the handbook has a long text about the error
	maxCommands = 500
	maxNames    = 700
	maxOther    = 1000
	maxAfter    = 1000
	maxLetters  = 400 // of one line. A longer one ends with "…".
	perLine     = 10  // letters for its number
)

// safe hides the secrets in everything that comes out, and makes it short enough.
type safe struct{ hide *redact.Redactor }

func newSafe(checks []handbook.Check) safe {
	hide := redact.New(checks)
	hide.Keep = redact.Keep{IPs: true, Emails: true, Users: true} // like explain
	return safe{hide}
}

// learn finds the secrets in all lines first, because a later line, or the JSON around a text, can
// be the one that says that something is a password.
func (s safe) learn(parts ...[]Line) {
	for _, lines := range parts {
		for _, l := range lines {
			s.text(l.object)
			s.text(l.Text)
		}
	}
}

func (s safe) text(text string) string {
	return logs.Shorten([]byte(s.hide.Line(string(withoutStart([]byte(text))))), maxLetters)
}

// title is for the names of jobs and steps. The name of a step can be a very long command.
func (s safe) title(name string) string { return logs.Excerpt([]byte(s.text(name))) }

func (s safe) line(l Line) Line {
	if l.foreign > 1 {
		return Line{Number: l.Number, Text: "… " + strconv.Itoa(l.foreign) + " lines of libraries"}
	}
	return Line{Number: l.Number, Text: s.text(l.Text)}
}

// lines returns the first lines that have together at most so many letters. It takes them from left.
func (s safe) lines(lines []Line, most int, left *int) (out []Line) {
	for _, l := range lines {
		l = s.line(l)
		if most -= len(l.Text) + perLine; most < 0 {
			break
		}
		*left -= len(l.Text) + perLine
		out = append(out, l)
	}
	return out
}

func (s safe) names(names []string, most int, left *int) (out []string) {
	var lines []Line
	for _, n := range names {
		lines = append(lines, Line{Text: n})
	}
	for _, l := range s.lines(lines, most, left) {
		out = append(out, l.Text)
	}
	return out
}

// ends returns the first two lines and the last ones, because the end of a log counts what failed.
func (s safe) ends(lines []Line, most int, left *int) []Line {
	first := s.lines(lines[:min(len(lines), 2)], most/2, left)
	rest := slices.Clone(lines[len(first):])
	slices.Reverse(rest)
	rest = s.lines(rest, most/2, left)
	slices.Reverse(rest)
	return append(first, rest...)
}

// around returns the lines around the main one. The lines after it say more than the ones before it.
func (s safe) around(lines []Line, main int, left *int) []Line {
	out := []Line{s.line(lines[main])}
	*left -= len(out[0].Text)
	before := s.lines(reversed(lines[:main]), *left/3, left)
	slices.Reverse(before)
	return slices.Concat(before, out, s.lines(lines[main+1:], *left, left))
}

func reversed(lines []Line) []Line {
	lines = slices.Clone(lines)
	slices.Reverse(lines)
	return lines
}

// block returns the lines around an error, and which one is the error. The name of the failed test
// comes first.
func (e *found) block() (lines []Line, main int) {
	before := e.before
	if h := e.head; h != nil && h.Number < e.Number {
		before = later(before, h.Number)
		before = slices.Insert(slices.Clone(before), 0, *h)
	}
	return slices.Concat(before, []Line{e.Line}, e.after), len(before)
}

// later returns the lines after a line.
func later(lines []Line, number int) []Line {
	return slices.DeleteFunc(slices.Clone(lines), func(l Line) bool { return l.Number <= number })
}

// notIn returns the errors that aren't in the lines, in the order of the log.
func notIn(lines []Line, errors []*found) []*found {
	errors = slices.DeleteFunc(slices.Clone(errors), func(e *found) bool {
		return slices.ContainsFunc(lines, func(l Line) bool { return l.Number == e.Number })
	})
	slices.SortFunc(errors, func(a, b *found) int { return a.Number - b.Number })
	return errors
}

func linesOf(errors []*found) (lines []Line) {
	for _, e := range errors {
		lines = append(lines, e.Line)
	}
	return lines
}
