package cause

import (
	"bytes"
	"regexp"
	"slices"
	"strconv"
)

// place is a line of somebody's own code.
type place struct {
	File string
	Line int
}

// place returns the first place in the own code that a line names.
func (k *Knowledge) place(text []byte) (best place) {
	if !hasLineNumber(text) {
		return best
	}
	first := len(text)
	for _, re := range k.places {
		for _, at := range re.FindAllSubmatchIndex(text, 3) {
			start, end := at[2], at[3]
			if start >= first || k.isForeign(text[from(text, start):end]) {
				continue
			}
			name := text[start:end]
			for _, root := range k.roots {
				name = root.ReplaceAll(name, nil)
			}
			first = start
			best.File = string(name)
			best.Line, _ = strconv.Atoi(string(text[at[4]:at[5]]))
		}
	}
	return best
}

// onlyLine finds an error with its line and column in front, but without the file. ESLint and other
// tools write the file once, in a line above its errors.
var onlyLine = regexp.MustCompile(`^\s+(\d+):\d+\s`)

// from returns where to begin to look for the name of a library: a bit before the file, because of
// "node:internal", or in a stack trace of Java or .NET at the class, as in "at java.lang.Long.parse(".
func from(text []byte, start int) int {
	if at := indent(text); bytes.HasPrefix(text[at:], []byte("at ")) {
		return at
	}
	return max(0, start-6)
}

// hasLineNumber says whether a line can name a place, like "cart.go:12", "cart.ts(12" and
// "line 12". It is much quicker than the patterns, and most lines don't have one.
func hasLineNumber(text []byte) bool {
	for i := 1; i < len(text); i++ {
		if isDigit(text[i]) && (text[i-1] == ':' || text[i-1] == '(' || text[i-1] == '[' || text[i-1] == ' ') &&
			(i > 1 && text[i-2] != ' ') {
			return true
		}
	}
	return false
}

// isForeign says whether a file isn't from the project, but from a library or a tool. A test in a
// stack trace is always one of the project, also if it is in the folder of an installed library.
func (k *Knowledge) isForeign(name []byte) bool {
	return slices.ContainsFunc(k.foreign, func(f []byte) bool { return bytes.Contains(name, f) }) &&
		!slices.ContainsFunc(k.own, func(re *regexp.Regexp) bool { return re.Match(name) })
}

// maxTest is how many lines a failed test can have before its error.
const maxTest = 1000

// findPlace looks in a line after an error for the place where it happened. In a traceback of
// Python and in a failed test, the last place before the error is the closest one.
func (l *lane) findPlace(k *Knowledge, number int, text []byte) {
	began := l.began > 0 && number-l.began < maxTest
	wants := l.newest != nil && l.newest.place == (place{}) && l.gap <= traceLines
	if !wants && l.chain == nil && l.trace < 0 && !began {
		return
	}
	at := k.place(text)
	switch {
	case at == (place{}):
	case l.chain != nil:
		l.chain.place = at
	case wants && l.trace < 0:
		for e := l.newest; e != nil && e.place == (place{}); e = e.parent {
			e.place = at
		}
	default:
		l.place = at
	}
}

// nearBefore is how many lines before an error can name its place.
const nearBefore = 2

// placeBefore returns the place that the lines before an error name.
func (l *lane) placeBefore(k *Knowledge) place {
	if l.place != (place{}) {
		return l.place
	}
	near := last(l.recent, nearBefore)
	for i := len(near) - 1; i >= 0; i-- {
		if at := k.place([]byte(near[i].Text)); at != (place{}) {
			return at
		}
	}
	return place{}
}
