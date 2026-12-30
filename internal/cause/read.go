package cause

import (
	"bytes"
	"regexp"
	"strings"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

const (
	maxLine   = 4000 // bytes of a line are read. The rest of a longer line is never shown.
	maxKey    = 300  // lines of a private key. After that, its end is missing.
	maxFailed = 200  // steps that failed are kept
	maxLanes  = 200  // for a log that has a new name in front of each line
	maxScript = 12   // lines with the commands of a step
)

// collector reads a log line by line. It keeps only the errors and a few lines around them.
type collector struct {
	know    *Knowledge
	numbers []int // used again for each line
	log     *form // what kind of log it is, or nil
	job     string
	lines   int
	key     int // the line where a private key began, while in it. It must not be shown.

	step     *step     // the one that is read now
	main     *step     // the last one that doesn't clean up. A job fails because of this one.
	failed   []answer  // of the steps that failed, in the order of the log
	cleaning *answer   // of the first step that failed while it cleaned up
	head     *stepLine // while in the head of a step
	lanes    map[string]*lane

	texts  int // lines with text, without stack traces
	timed  int // and with a time in front
	ticked int // the last line with a time
	errors int // lines that look like an error
	first  int // the first of them
	ending ending
}

// lane is one of several programs that write into the same log at the same time, like the
// containers of Docker Compose. Most logs have only one lane, without a name.
type lane struct {
	name   string
	step   string // what it does now, if the log says so
	failed bool
	recent []Line // the last lines with text
	tail   []Line // the last lines that can be a cause

	mode   Kind   // Next, Test or Skip after such a line
	form   int    // the pattern that found this line
	guess  *found // what the failed test says, as long as no line is clearly its error
	head   *Line  // the name of the failed test
	since  int    // where the failed test began, in lines without stack traces
	about  place  // the place in the line before, if the mode is Next
	file   string // the last line that was only a file, like the ones of ESLint
	diff   bool   // while in the output of git diff
	block  int    // the line where the last block of tests ended
	trace  int    // how far in the first line of a Python traceback is, or -1
	prefix []byte // is in front of each line of it, like "stderr | "

	newest *found   // the last error
	gap    int      // lines since then that don't belong to its stack trace
	open   []*found // errors that still want lines after them

	began int    // the line where the last failed test or traceback began
	place place  // the last place in the own code since then
	chain *found // gets its place from the next traceback
}

func newCollector(know *Knowledge) *collector {
	c := &collector{know: know}
	c.begin(nil, "", "")
	return c
}

// line reads the next line of the log.
func (c *collector) line(number int, line []byte) {
	if number == c.lines {
		return // the rest of a very long line
	}
	c.lines = number
	f := c.strip(line[:min(len(line), maxLine)])
	if f.log != nil && (c.step.log != f.log || c.step.job != f.job || f.step != "" && c.step.name != f.step) {
		c.begin(f.log, f.job, f.step)
	}
	if c.inHead(f.text) || c.newStep(f) || len(bytes.TrimSpace(f.text)) == 0 {
		return
	}
	if !isTrace(f.text) {
		c.texts++
	}
	l := c.lane(f.lane)
	f.text = c.withoutKey(f.text)
	message, trace, ok := jsonLine(f.text)
	if ok {
		f.object, f.text, f.timed = f.text, withoutStart(message), true
		if len(f.text) == 0 {
			return // Docker writes empty lines like this, when they have a color
		}
	}
	if f.timed {
		c.timed++
		c.ticked = c.lines
	}
	c.read(l, f)
	for _, t := range trace {
		l.findPlace(c.know, c.lines, t)
	}
}

// stripped is a line without what other tools wrote in front of it.
type stripped struct {
	text            []byte
	object          []byte // the whole line, if the text was in JSON
	log             *form  // of the step, or nil
	lane, job, step string
	timed, fails    bool
}

func (c *collector) strip(line []byte) stripped {
	f := stripped{text: line}
	for i := range c.know.fronts {
		p := &c.know.fronts[i]
		f.text = bytes.TrimPrefix(f.text, []byte("\uFEFF"))
		at := p.pattern.FindSubmatchIndex(f.text)
		if at == nil || at[1] == 0 {
			continue
		}
		group := func(n int) string {
			if n == 0 || at[2*n] < 0 {
				return ""
			}
			return string(f.text[at[2*n]:at[2*n+1]])
		}
		if p.lane > 0 {
			f.lane = group(p.lane)
		}
		if p.job > 0 {
			f.log, f.job, f.step = p.log, group(p.job), group(p.step)
		}
		f.timed = f.timed || p.timed
		f.fails = f.fails || p.fails
		if kept := group(p.keep); kept != "" {
			f.text = append([]byte(kept+" "), f.text[at[1]:]...)
		} else {
			f.text = f.text[at[1]:]
		}
		c.is(p.log)
	}
	return f
}

// is remembers what kind of log it is. A log can have the lines of several tools, and the
// first one in the file is around the others.
func (c *collector) is(log *form) {
	if log.Name != "" && (c.log == nil || log.order < c.log.order) {
		c.log = log
	}
}

// inHead reads the head of a step. It has the commands of the step, and then only settings.
func (c *collector) inHead(text []byte) bool {
	if c.head == nil {
		return false
	}
	switch s := c.step; {
	case c.head.until.Match(text):
		c.head, c.key = nil, 0
	case s.settings || c.head.script.Match(text):
		s.settings = true
	case len(s.script) < maxScript && len(bytes.TrimSpace(text)) > 0:
		s.script = append(s.script, Line{Number: c.lines, Text: string(c.withoutKey(text))})
	}
	return true
}

// newStep begins a new step, if the line says so.
func (c *collector) newStep(f stripped) bool {
	for _, re := range c.know.jobs {
		if m := re.FindSubmatch(f.text); m != nil {
			c.job = string(m[1])
		}
	}
	for i := range c.know.steps {
		s := &c.know.steps[i]
		m := s.pattern.FindSubmatch(f.text)
		if m == nil {
			continue
		}
		c.is(s.log)
		if !s.log.stops() {
			l := c.lane(f.lane)
			l.step, l.head = string(m[1]), &Line{Number: c.lines, Text: string(f.text)}
			return true
		}
		if f.step == "" {
			c.begin(s.log, f.job, string(m[1]))
		}
		if s.until != nil {
			c.head = s
		}
		return true
	}
	return false
}

func (c *collector) lane(name string) *lane {
	l := c.lanes[name]
	if l == nil {
		l = &lane{name: name, trace: -1, form: -1}
		if len(c.lanes) < maxLanes {
			c.lanes[name] = l
		}
	}
	return l
}

// withoutKey hides a private key. Only its first line says what it is, and that line can be too
// far away from an error to be shown with it.
func (c *collector) withoutKey(text []byte) []byte {
	if c.key == 0 {
		start := withoutStart(text)
		if len(start) != len(text) {
			c.key = c.lines
		}
		return start
	}
	end := bytes.Index(text, []byte("-----END "))
	if end < 0 && c.lines-c.key < maxKey {
		return []byte(handbook.Hidden)
	}
	c.key = 0
	return append([]byte(handbook.Hidden), text[max(end, 0):]...)
}

// withoutStart hides the first line of a private key, if the key doesn't end in this line.
func withoutStart(text []byte) []byte {
	begin := bytes.Index(text, []byte("-----BEGIN "))
	if begin < 0 || !bytes.Contains(text[begin:], []byte("PRIVATE KEY")) || bytes.Contains(text[begin:], []byte("-----END ")) {
		return text
	}
	return append(bytes.Clone(text[:begin]), handbook.Hidden...)
}

// read decides what a line is, and what it says about the lines before it.
func (c *collector) read(l *lane, f stripped) {
	if l.trace >= 0 {
		f.text = bytes.TrimPrefix(f.text, l.prefix)
	}
	line := Line{Number: c.lines, Text: string(f.text), at: c.texts, object: string(f.object)}
	kind, form, again := c.whatIs(l, f.text)
	if kind == Empty {
		return
	}
	c.ending.add(line)
	if again || kind == GoesOn {
		c.step.goOn(l, c.lines, again)
	}
	if kind == Result && !c.result(l, line) {
		kind = Harmless
	}
	if l.trace >= 0 {
		if indent(f.text) > l.trace {
			l.findPlace(c.know, c.lines, f.text)
			l.keep(line, kind, false)
			return
		}
		l.trace = -1
		if kind != Result {
			kind = Cause // the first line after a traceback says what went wrong
		}
	}
	level := levels[kind]
	if f.fails {
		c.step.failed = true
		switch kind {
		case Result, Harmless:
		case Heading: // its text is in the lines after it
			if l.mode == Nothing {
				kind = Test
			}
		default:
			level = max(level, clear)
		}
	}
	c.step.addTest(c.know.name(f.text, form))
	level = c.follow(l, line, kind, form, level)
	if level <= maybe {
		l.findPlace(c.know, c.lines, f.text)
	}
	if level > 0 {
		c.addError(l, line, kind, form, level, again, f.timed)
	} else if kind != Traceback && !isTrace(f.text) {
		l.gap++
	}
	if isWeak(kind) {
		if onlyFile.Match(f.text) {
			l.file = string(bytes.TrimSpace(f.text))
		}
		line.kind = kind
		l.addTail(line)
	}
	l.keep(line, kind, len(l.open) > 0 && frame.Match(f.text) && c.know.isForeign(f.text))
}

// whatIs returns the kind of a line, and the number of the pattern that says it.
func (c *collector) whatIs(l *lane, text []byte) (kind Kind, form int, again bool) {
	kind, form, again = c.know.kind(text, &c.numbers)
	if name := c.know.name(text, form); kind == Test && name != "" { // "✖ Error: no price" is no name
		if k, n, _ := c.know.kind([]byte(name), &c.numbers); k == Cause || k == Result {
			kind, form = k, n
		}
	}
	if kind != Empty && (isWeak(kind) && !canBeCause(text) || l.inDiff(text) && kind != Result) {
		kind = Heading
	}
	return kind, form, again
}

// follow changes what the next lines mean, and what the lines before this one meant. It returns the
// level of the line.
func (c *collector) follow(l *lane, line Line, kind Kind, form, level int) int {
	text := []byte(line.Text)
	switch kind {
	case Traceback:
		l.begin(c.lines)
		at := bytes.Index(text, []byte("Trace"))
		l.trace, l.prefix = 0, bytes.Clone(text[:at])
		if at == indent(text) {
			l.trace, l.prefix = at, nil
		}
	case Chain:
		if l.newest != nil && l.newest.place == (place{}) && l.gap <= nearLines {
			l.chain = l.newest
		}
	case Fine:
		c.step.forgive(l)
	case Passed:
		c.step.pass(l, c.lines)
	case Failed:
		c.step.fail(l, c.lines)
		c.step.addResult(line)
		l.since, l.guess = c.texts, nil
	case Ended:
		l.mode, l.guess, l.head = Nothing, nil, nil
	case Next, Test, Skip:
		l.begin(c.lines)
		l.mode, l.chain, l.form, l.guess, l.since = kind, nil, form, nil, c.texts
		l.head = &line
		switch kind {
		case Next:
			l.about = c.know.place(text)
			if !onlyPlace.Match(text) {
				level = named
			}
		case Test:
			level = named
			c.step.stopped = c.step.stopped || bytes.Contains(text, []byte("FAIL"))
		}
	case Heading:
	case Result:
		l.since = -nearLines // what comes after it isn't from the failed test
	case Harmless:
		c.step.warn(line)
		level = l.expect(kind, level, text, c.texts)
	default:
		level = l.expect(kind, level, text, c.texts)
	}
	return level
}

// addError remembers a line that can be the cause.
func (c *collector) addError(l *lane, line Line, kind Kind, form, level int, again, timed bool) {
	if level >= named && l.guess != nil {
		c.step.takeBack(l.guess) // now there is something better
		l.guess = nil
	}
	e := c.add(l, line, level, kind == Deeper, timed)
	if e == nil {
		return
	}
	if again {
		e.goesOn, e.again = true, true
	}
	if e.Number != c.lines {
		return // it was there before
	}
	l.first(e, kind, form)
	isFirst := c.step.count(clear)+c.step.count(proven) == 1
	if e.vague && isFirst && e.place == (place{}) && strings.HasSuffix(strings.TrimSpace(e.Text), ":") {
		l.mode, l.since = Next, e.at // like "An error occurred while running the hook:"
	}
}

// addTail adds a line to the last ones that can be a cause. Of a list of files, it only keeps one.
func (l *lane) addTail(line Line) {
	if n := len(l.tail); n > 0 && onlyFile.MatchString(line.Text) && onlyFile.MatchString(l.tail[n-1].Text) {
		return
	}
	l.tail = append(l.tail[max(0, len(l.tail)-maxTail+1):], line)
}

// first completes an error that is there for the first time.
func (l *lane) first(e *found, kind Kind, form int) {
	e.kind, e.form = kind, form
	switch e.level {
	case named:
		l.guess = e
	case proven:
		if l.form >= 0 {
			e.form = l.form
		}
	}
	if l.about != (place{}) && l.mode == Nothing {
		e.place, l.about = l.about, place{}
	}
}

// frame finds a line of a stack trace.
var frame = regexp.MustCompile(`^\s*(?:at |File "|#\d+ |from |in )\S`)

// isWeak says whether no pattern knows what a line is, or only that it has a word like "failed".
func isWeak(kind Kind) bool { return kind == Nothing || kind == Maybe || kind == Likely }

// canBeCause says whether a line can say what went wrong. It needs a word, and a heading between two
// rulers only says what comes next.
func canBeCause(text []byte) bool {
	letters, words := 0, 0
	for _, b := range text {
		if b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= 0x80 {
			letters++
			if letters == 2 {
				words++
			}
		} else {
			letters = 0
		}
	}
	return words > 0 && !heading.Match(text)
}

// heading finds a line that begins and ends with a ruler, like "----- stderr -----".
var heading = regexp.MustCompile(`^\s*(?:-{2,}|={2,}|\*{2,}|_{2,}|#{2,}|~{2,}|[─━═]{2,}).*(?:-{2,}|={2,}|\*{2,}|_{2,}|#{2,}|~{2,}|[─━═]{2,}):?\s*$`)

// inDiff says whether a line belongs to the output of git diff. An error in it isn't a real one.
func (l *lane) inDiff(text []byte) bool {
	if bytes.HasPrefix(text, []byte("@@ -")) {
		l.diff = true
	} else if l.diff && !bytes.ContainsRune([]byte(" +-\\"), rune(text[0])) {
		l.diff = false
	}
	return l.diff
}

// begin remembers where a failed test or a traceback begins. The places after it belong to it.
func (l *lane) begin(number int) {
	l.began, l.place = number, place{}
}

// expect changes the level of a line because of what the lines before it promised.
func (l *lane) expect(kind Kind, level int, text []byte, texts int) int {
	switch {
	case l.mode == Next && kind == Harmless:
		l.mode = Nothing
	case l.mode == Next && !onlyPlace.Match(text) && (l.since >= 0 || level > maybe || kind == Likely), l.mode == Test && level == clear:
		l.mode = Nothing
		return proven
	case l.mode == Test && isWeak(kind) && texts-l.since <= nearLines && !onlyPlace.Match(text) && (l.guess == nil || weakness[l.guess.kind] < weakness[kind]):
		return named
	}
	return level
}

// weakness says which line of a failed test is taken if no pattern knows any of them.
var weakness = map[Kind]int{Nothing: 1, Maybe: 2, Likely: 3}

// onlyPlace finds a line that only says where something is wrong, not what. A few words with a : at
// the end only say what comes next.
var onlyPlace = regexp.MustCompile(`^\s*(?:[\w@~]?[\w@./\\~+-]*\.\w+(?::\d+)*:?|(?:\S+ +){0,3}\S*:)$`)

// onlyFile finds a line with nothing but the name of a file.
var onlyFile = regexp.MustCompile(`^\s*(?:[-*•] +)?[\w@~./\\:+-]*[\w@+-]\.\w+$`)

func indent(text []byte) int { return len(text) - len(bytes.TrimLeft(text, " \t")) }

// isTrace says whether a line belongs to a stack trace, or to the message before it.
func isTrace(text []byte) bool {
	return len(text) == 0 || text[0] == ' ' || text[0] == '\t' || text[0] == '#' && len(text) > 1 && isDigit(text[1]) ||
		bytes.HasPrefix(text, []byte("at ")) || bytes.HasPrefix(text, []byte("... "))
}

func isDigit(b byte) bool { return b >= '0' && b <= '9' }
