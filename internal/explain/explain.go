// Package explain finds the errors in a log that the handbook knows.
package explain

import (
	"bytes"
	"encoding/json"
	"io"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/hide"
	"github.com/ultradevx/oopsdex/internal/logs"
)

// maxUnknown is how many unexplained error lines are shown when nothing matched.
const maxUnknown = 3

// Finding is one known error in a log. The same error usually repeats many
// times, so repeats are counted instead of listed.
type Finding struct {
	Entry     *handbook.Entry
	Text      string // the error as it appears in the log, shortened
	FirstLine int
	LastLine  int
	Count     int // lines that contain the error
}

// Report is the result of reading one log.
type Report struct {
	Findings []Finding // in the order they first appear
	Unknown  []Unknown // only filled when there are no findings

	// Others are lines that look like errors too, but aren't known and don't belong to a known
	// one. At most maxUnknown, the newest ones. OtherCount is how many there are in the log.
	// Only filled when there are findings.
	Others     []Unknown
	OtherCount int

	// Similar are entries with the same words, the best first. This is a guess, so never
	// show it as the answer. Only filled when there are no findings.
	Similar []*handbook.Entry
}

// Unknown is a line that looks like an error but isn't in the handbook.
type Unknown struct {
	Text string
	Line int
}

// Log looks for every handbook entry in a log.
func Log(r io.Reader, entries []handbook.Entry) (Report, error) {
	report, lines, err := read(r, entries)
	if err == nil && len(report.Findings) == 0 {
		report.Similar = similar(lines, entries)
	}
	return report, err
}

// First returns the entry for the first known error in a few lines, or nil. It doesn't guess what
// is similar, so it is much quicker than Log.
func First(lines []string, entries []handbook.Entry) *handbook.Entry {
	s, f := newScanner(entries), newFinder()
	for i, l := range lines {
		f.add(i+1, s.line([]byte(l)))
	}
	if found := f.findings(); len(found) > 0 {
		return found[0].Entry
	}
	return nil
}

// read also returns the text of the unknown lines, which is longer than what is shown.
func read(r io.Reader, entries []handbook.Entry) (Report, []string, error) {
	c := newCollector(entries)
	if err := c.read(r); err != nil {
		return Report{}, nil, err
	}
	report, lines := c.report()
	return report, lines, nil
}

// collector builds a report from the lines of a log.
type collector struct {
	scanner scanner
	finder  finder
	others  others
	next    int // the number of the next line
	unknown []Unknown
	lines   []string // the text of the unknown lines
}

func newCollector(entries []handbook.Entry) *collector {
	return &collector{scanner: newScanner(entries), finder: newFinder(), others: others{since: near}, next: 1}
}

func (c *collector) line(number int, line []byte) {
	c.add(number, c.scanner.line(line))
}

// add adds the next line of the log to the report.
func (c *collector) add(number int, s seen) {
	known := c.finder.add(number, s)
	c.others.line(number, s, known)
	if known || len(c.finder.found) > 0 || len(c.unknown) >= maxUnknown || !s.wrong {
		return
	}
	line := bytes.TrimSpace(s.line)
	// An error can repeat 100,000 times. Looking for secrets is slow, and this line was shown already.
	if len(line) <= maxLine && slices.ContainsFunc(c.lines, func(old string) bool { return old == string(line) }) {
		return
	}
	text := c.show(line)
	for _, u := range c.unknown {
		if u.Text == text {
			return
		}
	}
	c.unknown = append(c.unknown, Unknown{Text: text, Line: number})
	c.lines = append(c.lines, string(line[:min(len(line), maxLine)]))
}

// show returns a line as people may see it: short, and without secrets. A password that was
// hidden in a known error is hidden here too, also without its name in front of it.
func (c *collector) show(line []byte) string {
	return logs.Excerpt([]byte(c.finder.hide.Hide(string(bytes.TrimSpace(line)))))
}

// report returns the known errors, or without any, the lines that look like errors.
func (c *collector) report() (Report, []string) {
	if len(c.finder.found) == 0 {
		return Report{Unknown: c.unknown}, c.lines
	}
	newest, count := c.others.report(c.show)
	return Report{Findings: c.finder.findings(), Others: newest, OtherCount: count}, nil
}

// finder collects the known errors of a log, line by line.
type finder struct {
	found map[*handbook.Entry]*Finding
	last  int // the last line with a known error, or 0
	hide  hide.Lines
}

func newFinder() finder { return finder{found: map[*handbook.Entry]*Finding{}} }

// add adds the known errors of the next line. It reports whether there is one, also if it is in
// another piece of the same very long line.
func (f *finder) add(number int, s seen) (known bool) {
	for _, k := range s.known {
		f.last = number
		before := f.found[k.entry]
		switch {
		case before == nil:
			if k.inJSON {
				f.rememberSecrets(s.line)
			}
			f.found[k.entry] = &Finding{Entry: k.entry, Text: logs.Excerpt([]byte(f.hide.Hide(string(k.text)))), FirstLine: number, LastLine: number, Count: 1}
		case before.LastLine != number: // a line only counts once
			before.LastLine = number
			before.Count++
		}
	}
	return f.last == number
}

// rememberSecrets finds the secrets in a line of JSON, so that they are also hidden in its
// texts. Many programs write "&" as \u0026, but a text has the letter itself, so this reads
// the line in both ways.
func (f *finder) rememberSecrets(object []byte) {
	f.hide.Hide(string(object))
	var value any
	if json.Unmarshal(object, &value) != nil {
		return
	}
	var plain strings.Builder
	e := json.NewEncoder(&plain)
	e.SetEscapeHTML(false)
	if e.Encode(value) == nil {
		f.hide.Hide(plain.String())
	}
}

// findings returns the known errors in the order they first appear.
func (f *finder) findings() []Finding {
	var list []Finding
	for _, finding := range f.found {
		list = append(list, *finding)
	}
	sort.Slice(list, func(i, j int) bool {
		a, b := list[i], list[j]
		if a.FirstLine != b.FirstLine {
			return a.FirstLine < b.FirstLine
		}
		return a.Entry.ID < b.Entry.ID
	})
	return list
}

var errorWords = [][]byte{
	[]byte("error"), []byte("Error"), []byte("ERR"), []byte("xception"),
	[]byte("fatal"), []byte("Fatal"), []byte("FATAL"), []byte("panic:"),
	[]byte("SQLSTATE"),
}

// missingClass is PHP's message without the word "Error" in front of it. Only "not
// found" would be too much: healthy logs say that too.
var missingClass = regexp.MustCompile(`Class \S+ not found`)

// healthy finds text that has the word "error", but says nothing about one: "0 errors", or the
// name of a log, like error_log or php_errors.log.
var healthy = regexp.MustCompile(`(?i)\b(?:(?:0|zero)\s+errors|no\s+errors?|[a-z0-9_-]*errors?[._]log)\b`)

// looksLikeError has a copy for the Discord bot and the website in bot/search.js.
func looksLikeError(line []byte) bool {
	if !hasErrorWord(line) {
		return missingClass.Match(line)
	}
	// Most lines have none of the words, so the slower search is only for the others.
	return hasErrorWord(healthy.ReplaceAll(line, []byte(" "))) || missingClass.Match(line)
}

func hasErrorWord(line []byte) bool {
	for _, w := range errorWords {
		if bytes.Contains(line, w) {
			return true
		}
	}
	return false
}
