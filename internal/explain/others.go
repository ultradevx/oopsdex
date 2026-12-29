package explain

import (
	"bytes"
	"regexp"
	"slices"
)

const (
	// near is how many lines away from a known error a line still belongs to it, if both are
	// in the same message. Lines of a stack trace don't count.
	near       = 30
	maxWaiting = 100
)

// others collects the lines that look like errors, but aren't known and don't belong to a
// known error. So nobody thinks that the known ones were everything.
//
// Many lines around a known error repeat it, like "Caused by" and the names of files. So a
// log is split into messages, and only another message can have another error. Some programs
// also write one error as several messages, but in the same second.
type others struct {
	newest  []other // at most maxUnknown
	count   int
	waiting []other // a known error can still follow and explain them
	since   int     // lines since the last known error; near or more is far away
	time    string  // of the last known error
}

type other struct {
	text []byte
	line int
	time string
	ago  int // lines
}

var (
	// newMessage is how a message starts: with a time, its kind, the place in the code like
	// "main.go:5:2:", or as JSON. Docker Compose writes the name of the service before it.
	newMessage = regexp.MustCompile(`^(?:\S{1,40} +\| )?(?:\[?[\w/:., +-]{0,24}?\d\d:\d\d` +
		`|\[(?i:error|fatal|warn(?:ing)?|info|debug)\]|\S+\.\w+[:(]\d+[:,]|\{")`)
	timeOf    = regexp.MustCompile(`^.{0,40}?\d\d:\d\d:\d\d`)
	traceLine = regexp.MustCompile(`^(?:\s|at |#\d|\.\.\. )`)
	// belongs is how a line starts that says more about the error before it.
	belongs = regexp.MustCompile(`^(?:\[previous exception\]|Caused by|During handling of|The above exception)`)
)

func (o *others) line(number int, line []byte, known bool) {
	wrong := !known && looksLikeError(line)
	if !known && !wrong && o.since >= near && len(o.waiting) == 0 {
		return // most lines of a log
	}
	empty, trace := len(bytes.TrimSpace(line)) == 0, traceLine.Match(line)
	switch {
	case empty || newMessage.Match(line):
		o.pass(near)
	case !trace:
		o.pass(1)
	}
	if empty {
		return
	}
	time := string(timeOf.Find(line))
	if known {
		o.waiting = slices.DeleteFunc(o.waiting, func(w other) bool { return w.ago < near || time != "" && w.time == time })
		o.since, o.time = 0, time
		return
	}
	for len(o.waiting) > 0 && (o.waiting[0].ago >= near && (time == "" || o.waiting[0].time != time) || len(o.waiting) >= maxWaiting) {
		o.add(o.waiting[0])
		o.waiting = o.waiting[1:]
	}
	if wrong && !trace && !belongs.Match(line) && o.since >= near && (time == "" || time != o.time) {
		o.waiting = append(o.waiting, other{text: bytes.Clone(line), line: number, time: time})
	}
}

// pass moves everything that was read so far some lines away.
func (o *others) pass(lines int) {
	o.since += lines
	for i := range o.waiting {
		o.waiting[i].ago += lines
	}
}

var digits = regexp.MustCompile(`\d+`)

// add shows a line that repeats only once, also if its time is another one.
func (o *others) add(line other) {
	o.count++
	same := digits.ReplaceAll(bytes.TrimSpace(line.text), nil)
	o.newest = slices.DeleteFunc(o.newest, func(old other) bool {
		return bytes.Equal(digits.ReplaceAll(bytes.TrimSpace(old.text), nil), same)
	})
	o.newest = append(o.newest, line)
	if len(o.newest) > maxUnknown {
		o.newest = o.newest[1:]
	}
}

// report returns the newest lines, in the order of the log, and how many there are.
func (o *others) report(show func(line []byte) string) (newest []Unknown, count int) {
	for _, w := range o.waiting {
		o.add(w)
	}
	o.waiting = nil
	for _, line := range o.newest {
		newest = append(newest, Unknown{Text: show(line.text), Line: line.line})
	}
	return newest, o.count
}
