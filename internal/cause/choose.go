package cause

import (
	"regexp"
	"slices"
	"strings"
)

// answer is the error that made a step fail.
type answer struct {
	step   *step
	error  *found   // nil if there is none
	others []*found // errors of the same step that aren't only a result of this one
	more   int      // how many others there are too
	sure   bool
	after  int // how many steps of the same job came after it
}

// begin ends the step before, and begins a new one. The first one, without a kind of log, is
// for all lines before the first step, or for the whole log if it has no steps.
func (c *collector) begin(log *form, job, name string) {
	next := &step{log: log, job: job, name: name, code: -1}
	for _, e := range c.know.ends {
		next.cleans = next.cleans || e.log == log && e.pattern.MatchString(name)
	}
	if c.step != nil && c.step.cleans && c.step.failed && c.cleaning == nil {
		a := c.step.answer()
		a.keepOthers()
		c.cleaning = &a
	}
	if !next.cleans {
		c.end(job)
		c.main = next
	}
	c.step = next
	c.lanes = map[string]*lane{}
}

// end keeps the answer of the last step if it failed. What looked like an error in the other
// steps stopped nothing. This waits until the next step that doesn't only clean up, because
// GitLab says that a job failed after it cleaned up.
func (c *collector) end(nextJob string) {
	if n := len(c.failed); n > 0 && c.failed[n-1].step.job == nextJob {
		c.failed[n-1].after++
	}
	if c.main != nil && c.main.failed && len(c.failed) < maxFailed {
		a := c.main.answer()
		a.keepOthers()
		c.failed = append(c.failed, a)
	}
}

// answer chooses the step that failed, and its error.
func (c *collector) answer() answer {
	c.end("")
	switch {
	case len(c.failed) > 0:
		a := c.failed[0]
		for _, later := range c.failed[1:] {
			if later.step.job == a.step.job {
				a = later // the one before was allowed to fail, or this one wouldn't have started
				a.after++
			}
		}
		a.sure = a.sure && a.after == 0
		return a
	case c.main.log == nil && c.step.log == nil:
		return c.whole()
	case c.cleaning != nil:
		return *c.cleaning
	case !c.step.cleans: // the end of the log is missing
		if a := c.main.answer(); a.error != nil && a.error.level >= clear {
			a.sure = false
			return a
		}
	}
	return answer{step: c.main}
}

// whole returns the answer for a log without steps.
func (c *collector) whole() answer {
	s := c.main
	s.forgiveRetries(c.lines)
	runs := c.timed*2 > c.texts
	switch {
	case runs && !s.stopped:
		a := s.worst(c.texts)
		if e := s.lastWords(c.ticked); e != nil {
			return answer{step: s, error: e, sure: a.error == nil || a.error.count == 1 || a.error == e}
		}
		return a
	case runs && len(c.lanes) < 2:
		if e := s.atEnd(); e != nil {
			first := s.sameReason(e)
			return answer{step: s, error: first, sure: first == e || first.count > 1}
		}
	}
	if !runs && !s.stopped && s.wentOn(c.texts) {
		s.errors = slices.DeleteFunc(s.errors, func(e *found) bool { return e.tolerated })
	}
	a := s.answer()
	if a.error == nil && !runs {
		a.error = s.lastGuess(c.texts)
	}
	a.sure = a.sure && (s.stopped || a.error.count > 1 || !s.wentOn(c.texts))
	return a
}

// fewLines is how many lines a program writes after an error that stops it, without stack traces, until
// a line says that it failed. If no line says that, even two lines are too many to be sure.
const fewLines = 3

// wentOn says whether more lines came after the last error than from a program that stops.
func (s *step) wentOn(lines int) bool {
	last := 0
	for _, e := range s.errors {
		last = max(last, e.lastAt)
	}
	return lines-last > 1
}

// lastGuess returns the first of the last lines that says that something didn't work. A tool that
// isn't in handbook/logs.json usually says there why it stopped.
func (s *step) lastGuess(lines int) *found {
	for _, e := range s.errors {
		if e.kind == Likely && lines-e.at < nearLines {
			return e
		}
	}
	return nil
}

// reasons is for a log with several programs. If one of them waits for another one that doesn't
// answer, the reason is an error of a program that doesn't wait, also if it comes later in the log.
// It returns false if there is no such error. Then it keeps all of them.
func (s *step) reasons() bool {
	waits := map[*lane]bool{}
	for _, e := range s.errors {
		waits[e.lane] = waits[e.lane] || e.waits
	}
	if !slices.ContainsFunc(s.errors, func(e *found) bool { return e.waits }) ||
		!slices.ContainsFunc(s.errors, func(e *found) bool { return e.level > maybe && !waits[e.lane] }) {
		return false
	}
	s.errors = slices.DeleteFunc(s.errors, func(e *found) bool { return waits[e.lane] })
	return true
}

// answer returns the first error of the highest level.
func (s *step) answer() answer {
	other := s.reasons() || s.remember()
	e := s.firstError()
	return answer{step: s, error: e, sure: e != nil && !other && s.isSure(e)}
}

// farLines is how far away a line can be and still be the reason of an error.
const farLines = 30

// isSure says whether an error is the cause for sure. It isn't if another line can be the reason too.
func (s *step) isSure(e *found) bool {
	if e.level < clear || e.goesOn || e.vague || e.level == clear && s.wentPast(e) {
		return false
	}
	return !slices.ContainsFunc(s.errors, func(o *found) bool {
		if o.Number >= e.Number || o.goesOn && !isFatal(o) {
			return false
		}
		return o.level >= logged || o.level == maybe && o.kind == Likely && e.at-o.at < farLines
	})
}

// wentPast says whether a step probably went on after an error that looks clear, like "cat: .env: No
// such file or directory" in a script. Then an error of another kind comes later, or more than a few
// lines come before the first one that says that the step failed.
func (s *step) wentPast(e *found) bool {
	if slices.ContainsFunc(s.errors, func(o *found) bool {
		return o.Number > e.Number && o.level >= named && !sameKind(o, e) && !o.vague
	}) {
		return true
	}
	i := slices.IndexFunc(s.results, func(r Line) bool { return r.Number > e.Number })
	return i >= 0 && s.results[i].at-e.lastAt > fewLines
}

func (s *step) firstError() *found {
	failed := s.failed || s.stopped
	var best *found
	for _, e := range s.errors {
		if best == nil || e.rank() > best.rank() {
			best = e
		}
	}
	if best != nil && best.tolerated {
		best = s.afterTolerated(best)
	}
	switch {
	case best != nil && (best.level > maybe && best.level != named || failed):
		return best
	case !failed || len(s.results) == 0:
		return nil
	case s.warning.Number > 0 && slices.ContainsFunc(s.results, isWarning):
		return s.guess(s.warning)
	case len(s.tail) > 0: // nothing looks like an error, so this is the best guess
		i := len(s.tail) - 1
		for i > 0 && onlyFile.MatchString(s.tail[i].Text) {
			i-- // a list of files has its reason above it
		}
		return s.guess(s.tail[i])
	}
	return s.guess(s.results[0])
}

// sameKind says whether two errors are from the same program, like all errors of a compiler.
func sameKind(a, b *found) bool {
	return a.form == b.form && program.FindString(a.Text) == program.FindString(b.Text)
}

// program finds the name of a command in front of its error, like "gpg: can't connect to the agent".
var program = regexp.MustCompile(`^[a-z][\w-]*: `)

// afterTolerated returns the first error of another kind after one that a script often goes on after.
// If there is none, it returns the same one: then the script probably did stop because of it.
func (s *step) afterTolerated(e *found) *found {
	for _, o := range s.errors {
		if o.Number > e.Number && o.level >= clear && !o.goesOn && !o.vague && !o.tolerated {
			return o
		}
	}
	return e
}

// guess makes an error of a line that doesn't look like one, with the lines around it.
func (s *step) guess(l Line) *found {
	e := &found{Line: l, kind: l.kind, level: maybe, count: 1}
	if i := slices.IndexFunc(s.before, func(b Line) bool { return b.Number == l.Number }); i >= 0 {
		e.before, e.after = s.before[max(0, i-linesGuess):i], s.before[i+1:]
	} else if l.kind == Result {
		e.before = s.before[max(0, len(s.before)-linesGuess):]
	}
	return e
}

// isFatal says whether a program stopped itself with this error. If the script around it goes on, what
// it needs later can be missing.
func isFatal(e *found) bool { return e.level >= clear && fatal.MatchString(e.Text) }

var fatal = regexp.MustCompile(`^\s*(?:fatal|FATAL|Fatal|panic|PANIC)\b`)

// maxOthers is how many other errors are returned.
const maxOthers = 8

// keepOthers remembers the other errors of a step that are worth to be known, and how many there are.
// Then it forgets the rest, because a log can have many steps.
func (a *answer) keepOthers() {
	others := slices.DeleteFunc(a.step.errors, func(e *found) bool {
		return e == a.error || a.error != nil && e == a.error.old || e.level != logged && e.level < clear
	})
	slices.SortFunc(others, func(a, b *found) int { return a.Number - b.Number })
	worth := map[*found]int{}
	seen := map[*Line]bool{nil: true}
	if a.error != nil {
		seen[a.error.head] = true
	}
	for _, e := range others {
		worth[e] = e.rank()
		switch {
		case e.goesOn && isFatal(e):
			worth[e] += 3000
		case !seen[e.head]: // the first one of each failed test
			worth[e] += 2000
		case e.head != nil:
			worth[e] += 1000
		}
		seen[e.head] = true
	}
	slices.SortStableFunc(others, func(a, b *found) int { return worth[b] - worth[a] })
	a.more = max(0, len(others)-maxOthers)
	a.others = slices.Clone(others[:len(others)-a.more])
	a.step.errors = nil
}

// isWarning says whether a line is a warning, or counts them. Some tools fail because of a warning.
func isWarning(l Line) bool { return warning.MatchString(l.Text) }

var warning = regexp.MustCompile(`\b(?:WARN|[Ww]arn)(?:INGS?|ings?)?\b`)

// warn remembers the first warning.
func (s *step) warn(l Line) {
	if s.warning.Number == 0 && isWarning(l) {
		s.warning = l
	}
}

// rank says how probable it is that an error is the cause. One that didn't stop the program comes
// after all others that aren't only a word. If several programs write into the log, the ones that
// failed come first.
func (e *found) rank() int {
	rank := e.level * 3
	switch {
	case e.level == maybe && e.kind == Likely, e.level == named && isWeak(e.kind):
		rank++
	case e.level == maybe:
	case e.goesOn:
		rank = maybe*3 + 2
	}
	if e.lane.failed && e.lane.name != "" && e.level > maybe {
		rank += proven * 3
	}
	return rank
}

// minReason is how long the end of an error is that says why, with ": " before it.
const minReason = 12

// addedLines is added to the length of a log when errors are compared, so that a single error in
// the last lines doesn't look like one that comes all the time.
const addedLines = 100

// worst is for an app that runs without an end. People ask about the error that came in and then
// repeats often. So it counts how often each one repeats since its first time: one that is there
// all day, like a missing picture, is less bad than one that began later and comes as often.
func (s *step) worst(lines int) answer {
	s.reasons()
	var best *found
	most, second := 0.0, 0.0
	for _, e := range s.errors {
		if e.level == maybe {
			continue
		}
		first := e.firstTime()
		often := float64(e.count) / float64(lines-first.at+addedLines)
		if e.level == proven {
			often++
		}
		switch {
		case often > most:
			best, most, second = first, often, most
		default:
			second = max(second, often)
		}
	}
	if best == nil {
		return answer{step: s}
	}
	return answer{step: s, error: s.start(best), sure: second*2 <= most}
}

// lastWords returns the error at the end of a log, if the app wrote no line with a time after it.
// This is how many programs crash: the error goes to the log as it is, and then nothing comes.
func (s *step) lastWords(ticked int) (best *found) {
	for _, e := range s.errors {
		if e.last > ticked && e.level >= clear && (best == nil || e.level > best.level) {
			best = e
		}
	}
	return best
}

// atEnd returns the error that ended an app: of the ones close to the line that says that it
// stopped, the first one of the highest level. It returns nil if there is none.
func (s *step) atEnd() (best *found) {
	if len(s.results) == 0 {
		return nil
	}
	end := s.results[0]
	for _, e := range s.errors {
		isNear := max(end.at-e.at, e.at-end.at) <= 2*nearLines
		if isNear && e.level > maybe && (best == nil || e.level > best.level) {
			best = e
		}
	}
	return best
}

// sameReason returns the first error with the same end, like ": No space left on device". An app
// often goes on for a while before the same problem stops it.
func (s *step) sameReason(e *found) *found {
	at := strings.LastIndex(e.key, ": ")
	if at < 0 || len(e.key)-at < minReason {
		return e
	}
	first := e
	for _, o := range s.errors {
		if o = o.firstTime(); o.level > maybe && o.Number < first.Number && strings.HasSuffix(o.key, e.key[at:]) {
			first = o
		}
	}
	return first
}

// start returns the first one of the errors that came directly after each other. One error often
// makes others, and then all of them repeat.
func (s *step) start(e *found) *found {
	for again := true; again; {
		again = false
		for _, o := range s.errors {
			o = o.firstTime()
			if o.level > maybe && o.at <= e.at && o.Number < e.Number && e.at-o.at <= 2*nearLines {
				e, again = o, true
			}
		}
	}
	return e
}

// firstTime returns the same error from before the program went on.
func (e *found) firstTime() *found {
	if e.old == nil {
		return e
	}
	e.old.count = e.count
	return e.old
}
