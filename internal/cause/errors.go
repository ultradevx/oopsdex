package cause

import (
	"regexp"
	"slices"
	"strings"
)

const (
	maxErrors   = 100 // different errors of one step and one level
	maxResults  = 20  // of one step: the first ones, and the last ones
	maxTests    = 500 // names of failed tests of one step
	linesBefore = 4   // are kept before an error
	linesGuess  = 10  // the same, if no line looks like an error
	linesRecent = 20  // are kept in case that no line looks like an error
	linesAfter  = 40
	bytesAfter  = 4000                 // of the lines after an error, but always the next few lines
	nearLines   = 5                    // so far away, a line can still say more about an error
	traceLines  = 60                   // so far away, a stack trace can still name a place for an error
	maxShown    = 4 * (maxLetters + 1) // bytes of a line around an error, so that a longer one is shown as cut
	maxTail     = 6                    // lines at the end of a step that can be the cause, if none looks like an error
)

// The levels of an error. In a step that failed, the first one of the highest level is the cause.
const (
	maybe  = 1 // it has a word like "failed"
	logged = 2 // an app wrote it to its log
	named  = 3 // it is in a failed test, but no pattern knows it
	clear  = 4 // a tool says what is wrong
	proven = 5 // the same, and a test or a task failed with it
)

var levels = map[Kind]int{Maybe: maybe, Likely: maybe, Logged: logged, Cause: clear, Deeper: clear}

// Line is one line of a log, without what other tools wrote in front of it.
type Line struct {
	Number  int
	Text    string
	at      int    // how many lines were before it, without stack traces
	object  string // the whole line, if the text was in JSON. Only there, a password has its name.
	kind    Kind
	foreign int // how many lines of libraries are in place of this one
}

// found is an error in a log. If it repeats, this is the first time.
type found struct {
	Line
	key       string // the text without what is different each time
	lane      *lane
	step      string
	level     int
	count     int
	skipped   int    // how many lines before it look like an error
	last      int    // the line of the last time
	lastAt    int    // the same, without stack traces
	goesOn    bool   // the program didn't stop because of it
	vague     bool   // it only says that something failed, not why
	timed     bool   // an app wrote it to its log with a time
	tolerated bool   // a script often goes on after it
	waits     bool   // it says that another program doesn't answer
	again     bool   // and it tried it again
	kind      Kind   // what the pattern says that found it
	form      int    // the number of that pattern, or of the one that found the name of the failed test
	head      *Line  // the name of the failed test, if the error is in one
	old       *found // the same error the first time, if the program went on after it
	before    []Line
	after     []Line
	bytes     int    // of the lines after it
	place     place  // in the line itself, or in its stack trace
	near      place  // in the lines before it
	parent    *found // the error directly before it, if it needs the same place
}

// step is a step of a job, or the whole log if it has no steps.
type step struct {
	log       *form // nil without steps
	job, name string
	cleans    bool   // it only cleans up, so it also runs after a step that failed
	failed    bool   // the log says so
	stopped   bool   // a test failed, or a line is only the result of an error
	code      int    // exit code, or -1
	settings  bool   // while in its head: after its commands
	script    []Line // its commands
	errors    []*found
	forgiven  []*found // that went away, because everything went well
	old       []Line   // the results before that
	results   []Line
	warning   Line     // the first one
	before    []Line   // the last lines before the first result
	tail      []Line   // the ones of them that can be a cause
	tests     []string // the names of those that failed
	manyTests int      // how many there are
	end       []Line   // the last lines until it failed, or nil if the log doesn't say that it did
}

// addTest remembers the name of a failed test.
func (s *step) addTest(name string) {
	name = strings.TrimSuffix(name, ":")
	same := func(n string) bool { return strings.ReplaceAll(n, " ", ".") == strings.ReplaceAll(name, " ", ".") }
	if name == "" || slices.ContainsFunc(s.tests, same) { // gotestsum writes "cart.TestTotal" and "cart TestTotal"
		return
	}
	s.manyTests++
	if len(s.tests) < maxTests {
		s.tests = append(s.tests, name)
	}
}

// add remembers an error, or counts it if it was there before.
func (c *collector) add(l *lane, line Line, level int, deeper, timed bool) *found {
	s := c.step
	skipped := c.errors
	if level > maybe && level != named {
		c.errors++
		if c.first == 0 {
			c.first = line.Number
		}
	}
	if l.mode == Skip {
		return nil
	}
	// "Caused by" after an exception, and a stack trace after an error in the log of an app,
	// say more about the same error.
	if old := l.newest; old != nil && old.lane == l && (deeper && l.gap <= nearLines || old.level == logged && old.timed && level >= clear && l.gap == 0 && !timed) {
		skipped, level = old.skipped, max(level, old.level)
		s.takeBack(old)
	}
	l.chain = nil

	key := withoutNumbers(line.Text)
	var e *found
	if i := slices.IndexFunc(s.errors, func(e *found) bool { return e.key == key }); i >= 0 {
		e = s.errors[i]
	}
	switch {
	case e == nil || e.goesOn:
		e = &found{Line: line, key: key, lane: l, step: l.step, level: level, skipped: skipped, before: slices.Clone(last(l.recent, linesBefore)), head: l.head, old: e}
		if old := e.old; old != nil {
			e.count = old.count
			if old.old != nil {
				e.old = old.old
			}
			s.errors = slices.DeleteFunc(s.errors, func(o *found) bool { return o == old })
		}
		e.timed = timed
		e.vague = level >= clear && c.know.isVague(line.Text)
		e.tolerated = level != named && c.know.isTolerated(line.Text)
		e.waits = level > maybe && c.know.isUnreachable(line.Text)
		e.place = c.know.place([]byte(line.Text))
		if m := onlyLine.FindStringSubmatch(line.Text); m != nil && l.file != "" {
			e.place = c.know.place([]byte(l.file + ":" + m[1]))
		}
		e.near = l.placeBefore(c.know)
		if l.newest != nil && l.gap == 0 {
			e.parent = l.newest
			if grand := e.parent.parent; grand != nil {
				grand.parent = nil // so that a long log doesn't keep all of them
			}
		}
		if s.count(level) < maxErrors {
			s.errors = append(s.errors, e)
			l.open = append(l.open, e)
		}
	case level > e.level:
		e.level = level
	}
	e.count++
	e.last, e.lastAt = line.Number, line.at
	if level > maybe || l.newest == nil || l.gap > traceLines {
		l.newest, l.gap = e, 0
		if l.name != "" { // Docker names the line of the Dockerfile outside of the lanes
			all := c.lane("")
			all.newest, all.gap = e, 0
		}
	}
	return e
}

// takeBack forgets an error, because the next line says more about it.
func (s *step) takeBack(e *found) {
	e.count--
	if e.count == 0 {
		s.errors = slices.DeleteFunc(s.errors, func(o *found) bool { return o == e })
	}
}

// number finds words like 12, 0x1f and 7d9c5b, which are often different when an error repeats.
var number = regexp.MustCompile(`[\w-]*\d[\w-]*`)

func withoutNumbers(text string) string {
	return number.ReplaceAllString(strings.TrimSpace(text), "0")
}

func (s *step) count(level int) (n int) {
	for _, e := range s.errors {
		if e.level == level {
			n++
		}
	}
	return n
}

// forgive forgets the errors of a lane, because everything went well after all.
func (s *step) forgive(l *lane) {
	s.forgiven, s.old = nil, s.results
	s.errors = slices.DeleteFunc(s.errors, func(e *found) bool {
		if e.lane == l {
			s.forgiven = append(s.forgiven, e)
		}
		return e.lane == l
	})
	s.results = nil
}

// remember takes back the errors that were forgiven last, if the step failed in the end and no other
// error is there. Jest for example says that all tests passed when a file with tests didn't start.
func (s *step) remember() bool {
	hasErrors := slices.ContainsFunc(s.errors, func(e *found) bool { return e.level >= logged })
	if hasErrors || len(s.forgiven) == 0 || len(s.results) == 0 {
		return false
	}
	s.errors = append(s.forgiven, s.errors...)
	s.results = append(s.old, s.results...)
	return true
}

// pass forgets the errors since the last block of tests. A test that passed wanted them.
func (s *step) pass(l *lane, number int) {
	s.errors = slices.DeleteFunc(s.errors, func(e *found) bool {
		return e.lane == l && e.Number > l.block && e.level < proven
	})
	s.results = slices.DeleteFunc(s.results, func(r Line) bool { return r.Number > l.block })
	l.block = number
}

// fail makes the errors since the last block of tests more important. A test failed with them.
func (s *step) fail(l *lane, number int) {
	for _, e := range s.errors {
		if e.lane == l && e.Number > l.block && e.level == clear {
			e.level = proven
		}
	}
	s.stopped = true
	l.block, l.mode = number, Test
}

// goOn is for a line that says that the next command begins, or that something is tried again.
// Then the errors before it didn't stop the program. A retry is only about the ones close to it.
func (s *step) goOn(l *lane, number int, again bool) {
	for _, e := range s.errors {
		if e.lane == l && (!again || number-e.last <= nearLines) {
			e.goesOn, e.again = true, again
		}
	}
}

// forgiveRetries forgets the errors that went away when the program tried again. An error that is
// still there at the end of the log didn't go away.
func (s *step) forgiveRetries(lines int) {
	s.errors = slices.DeleteFunc(s.errors, func(e *found) bool {
		return e.again && !s.stopped && lines-e.last > 2*nearLines
	})
}

// result remembers a line that only says that something failed. It returns false if the line
// says that everything went well, like "exited with code 0".
func (c *collector) result(l *lane, line Line) bool {
	code := c.know.exitCode([]byte(line.Text), c.numbers)
	if code == 0 {
		return false
	}
	s := c.step
	if s.cleans {
		s = c.main
	}
	s.end = c.ending.lines
	if code > 0 {
		s.code = code
	}
	for _, re := range c.know.failed {
		s.failed = s.failed || re.MatchString(line.Text)
	}
	l.failed = true
	for name, l := range c.lanes {
		l.failed = l.failed || name != "" && strings.Contains(line.Text, name)
	}
	if s.before == nil {
		s.tail, s.before = slices.Clone(l.tail), slices.Clone(last(l.recent, linesRecent))
	}
	s.addResult(line)
	s.stopped = true
	return true
}

func (s *step) addResult(line Line) {
	if len(s.results) == maxResults {
		s.results = slices.Delete(s.results, maxResults/2, maxResults/2+1)
	}
	line.kind = Result
	s.results = append(s.results, line)
}

// keep adds a line to what is shown after the errors before it.
func (l *lane) keep(line Line, kind Kind, isForeign bool) {
	line.Text, line.kind = line.Text[:min(len(line.Text), maxShown)], kind
	if isForeign {
		line.foreign = 1
	}
	l.open = slices.DeleteFunc(l.open, func(e *found) bool { return e.Number != line.Number && !e.keep(line) })
	if len(l.recent) == 2*linesRecent { // only now and then, because it takes time
		l.recent = append(l.recent[:0], last(l.recent, linesRecent)...)
	}
	l.recent = append(l.recent, line)
}

func last(lines []Line, n int) []Line { return lines[max(0, len(lines)-n):] }

// keep adds a line after an error. It returns false if no more lines are wanted: another failed test
// begins, or there are enough. Lines of a stack trace that are only in libraries count as one.
func (e *found) keep(line Line) bool {
	if last := len(e.after) - 1; last >= 0 && line.foreign > 0 && e.after[last].foreign > 0 {
		e.after[last].foreign++
		return true
	}
	if begins[line.kind] {
		return false
	}
	e.bytes += len(line.Text)
	if len(e.after) >= nearLines && e.bytes > bytesAfter {
		return false
	}
	e.after = append(e.after, line)
	return len(e.after) < linesAfter
}

// begins are the lines where another failed test begins, or where the last one ends. The lines that are
// only a result of the error are kept in the step.
var begins = map[Kind]bool{Result: true, Test: true, Next: true, Failed: true, Passed: true, Ended: true, GoesOn: true}
