package cause

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strconv"
	"sync"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

// File is where the knowledge about tools is.
const File = "handbook/logs.json"

// minLiteral is how many characters of plain text each pattern for a line must have.
const minLiteral = 2

// Knowledge is what handbook/logs.json says about the logs of tools.
type Knowledge struct {
	reading     sync.Mutex // because the patterns learn while they read, only one log at a time
	fronts      []front
	jobs        []*fast
	steps       []stepLine
	ends        []end
	failed      []*regexp.Regexp
	lines       []kindOf
	words       words
	places      []*fast
	unreachable []*regexp.Regexp
	vague       []*regexp.Regexp
	tolerated   []*regexp.Regexp
	own         []*fast
	foreign     [][]byte
	roots       []*regexp.Regexp
}

// Kind says what a line is. The names are the ones in the file, which also explains them.
type Kind string

const (
	Nothing   Kind = ""
	Empty     Kind = "empty"
	Heading   Kind = "heading"
	Ended     Kind = "ended"
	Result    Kind = "result"
	Failed    Kind = "failed"
	Passed    Kind = "passed"
	Fine      Kind = "fine"
	Harmless  Kind = "harmless"
	Again     Kind = "again"
	GoesOn    Kind = "goes on"
	Skip      Kind = "skip"
	Next      Kind = "next"
	Test      Kind = "test"
	Traceback Kind = "traceback"
	Chain     Kind = "chain"
	Deeper    Kind = "deeper"
	Cause     Kind = "cause"
	Logged    Kind = "logged"
	Likely    Kind = "likely"
	Maybe     Kind = "maybe"
)

var kinds = map[Kind]bool{Empty: true, Heading: true, Ended: true, Result: true, Failed: true, Passed: true, Fine: true, Harmless: true, Again: true, GoesOn: true, Skip: true, Next: true,
	Test: true, Traceback: true, Chain: true, Deeper: true, Cause: true, Logged: true, Likely: true, Maybe: true}

// front is what a tool writes in front of each line of another one, like a time.
type front struct {
	log             *form
	pattern         *fast
	lane, job, step int  // the group with it, or 0
	keep            int  // the group that stays in front of the text, or 0
	timed           bool // an app writes such lines while it runs
	fails           bool // the step failed
}

// stepLine is how a line looks that begins a step. The first group is its name.
type stepLine struct {
	log     *form
	pattern *fast
	script  *regexp.Regexp // the line after its commands
	until   *regexp.Regexp // the last line of its head, which only repeats the settings
}

// end finds the names of steps that clean up. They also run after a step that failed.
type end struct {
	log     *form
	pattern *regexp.Regexp
}

type kindOf struct {
	kind    Kind
	pattern *fast
	name    int // the group with the name of a failed test, or 0
}

// form is one kind of log.
type form struct {
	ID, Name string
	order    int
	Front    []struct {
		sample
		Lane, Job, Step, Keep int
		Timed, Fails          bool
	}
	Jobs  []sample
	Steps []struct {
		sample
		Script, Until string
	}
	Ends   []sample
	Failed []sample
}

// stops says whether a step that fails ends the job, like in CI. Such logs name the steps that
// clean up. In the others, a step is only a name for the lines after it.
func (f *form) stops() bool { return len(f.Ends) > 0 }

// sample is a pattern with a real line that it finds.
type sample struct{ Match, Example string }

type file struct {
	About []string
	Logs  []*form
	Lines []struct {
		Is    Kind
		About string
		Like  []struct {
			sample
			Name int
		}
	}
	Places      []sample
	Unreachable []sample
	Vague       []sample
	Tolerated   []sample
	Own         []sample
	Foreign     []string
	Roots       []sample
}

// Load reads handbook/logs.json.
func Load(files fs.FS) (*Knowledge, error) {
	data, err := fs.ReadFile(files, File)
	if err != nil {
		return nil, err
	}
	k, _, err := parse(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", File, err)
	}
	return k, nil
}

func parse(data []byte) (*Knowledge, *file, error) {
	var f file
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(&f); err != nil {
		return nil, nil, err
	}
	k := &Knowledge{}
	var wrong error
	pattern := func(text string) *regexp.Regexp {
		re, err := regexp.Compile(text)
		if err != nil && wrong == nil {
			wrong = fmt.Errorf("%q isn't a valid regular expression: %w", text, err)
		}
		return re
	}
	quick := func(text string) *fast {
		if re := pattern(text); re != nil {
			return newFast(re)
		}
		return nil
	}
	for i, log := range f.Logs {
		log.order = i
		for _, p := range log.Front {
			k.fronts = append(k.fronts, front{log, quick(p.Match), p.Lane, p.Job, p.Step, p.Keep, p.Timed, p.Fails})
		}
		for _, p := range log.Steps {
			s := stepLine{log: log, pattern: quick(p.Match)}
			if p.Until != "" {
				s.until, s.script = pattern(p.Until), pattern(p.Script)
			}
			k.steps = append(k.steps, s)
		}
		for _, p := range log.Jobs {
			k.jobs = append(k.jobs, quick(p.Match))
		}
		for _, p := range log.Ends {
			k.ends = append(k.ends, end{log, pattern(p.Match)})
		}
		for _, p := range log.Failed {
			k.failed = append(k.failed, pattern(p.Match))
		}
	}
	for _, group := range f.Lines {
		if !kinds[group.Is] {
			return nil, nil, fmt.Errorf("%q isn't a kind of line", group.Is)
		}
		for _, p := range group.Like {
			if text := handbook.Literals(p.Match, minLiteral); text != nil {
				k.words.add(text, len(k.lines))
			} else {
				k.words.always = append(k.words.always, len(k.lines))
			}
			k.lines = append(k.lines, kindOf{group.Is, quick(p.Match), p.Name})
		}
	}
	for _, p := range f.Places {
		k.places = append(k.places, quick(p.Match))
	}
	for _, p := range f.Unreachable {
		k.unreachable = append(k.unreachable, pattern(p.Match))
	}
	for _, p := range f.Vague {
		k.vague = append(k.vague, pattern(p.Match))
	}
	for _, p := range f.Tolerated {
		k.tolerated = append(k.tolerated, pattern(p.Match))
	}
	for _, p := range f.Own {
		k.own = append(k.own, quick(p.Match))
	}
	for _, p := range f.Roots {
		k.roots = append(k.roots, pattern(p.Match))
	}
	for _, p := range f.Foreign {
		k.foreign = append(k.foreign, []byte(p))
	}
	return k, &f, wrong
}

// kind says what a line is: what the first pattern in the file says that fits it. It also returns
// the number of that pattern. again is true if the line says that something is tried again. numbers
// is memory that is used for each line.
func (k *Knowledge) kind(line []byte, numbers *[]int) (kind Kind, of int, again bool) {
	*numbers = k.words.in(line, (*numbers)[:0])
	for _, i := range *numbers {
		if k.lines[i].kind == Again && again || !k.lines[i].pattern.Match(line) {
			continue
		}
		if k.lines[i].kind != Again {
			return k.lines[i].kind, i, again
		}
		again = true // it can still be an error too
	}
	return Nothing, -1, again
}

// name returns the name of the failed test in a line, if its pattern has one.
func (k *Knowledge) name(line []byte, of int) string {
	if of < 0 || k.lines[of].name == 0 {
		return ""
	}
	return string(bytes.TrimSpace(k.lines[of].pattern.FindSubmatch(line)[k.lines[of].name]))
}

// exitCode returns the exit code in a line of the kind Result, or -1.
func (k *Knowledge) exitCode(line []byte, numbers []int) int {
	for _, i := range numbers {
		if k.lines[i].kind != Result || k.lines[i].name > 0 {
			continue
		}
		for j, group := range k.lines[i].pattern.FindSubmatch(line) {
			if code, err := strconv.Atoi(string(group)); err == nil && j > 0 {
				return code
			}
		}
	}
	return -1
}

// isUnreachable says whether an error is about another program that doesn't answer.
func (k *Knowledge) isUnreachable(text string) bool { return fits(k.unreachable, text) }

// isVague says whether an error only says that something failed, not why.
func (k *Knowledge) isVague(text string) bool { return fits(k.vague, text) }

// isTolerated says whether an error is one of a small command, like "cat: .env: No such file or
// directory". A script often goes on after it.
func (k *Knowledge) isTolerated(text string) bool { return fits(k.tolerated, text) }

func fits(patterns []*regexp.Regexp, text string) bool {
	return slices.ContainsFunc(patterns, func(re *regexp.Regexp) bool { return re.MatchString(text) })
}

// words finds out quickly which patterns can fit a line. Most lines have none of the words that
// the patterns look for, and then no pattern has to run.
type words struct {
	starts [1 << 16]uint16 // where in list the words are that start with these two bytes, or 0
	list   [][]word
	always []int // patterns without such a word
}

type word struct {
	text []byte
	of   int // the number of its pattern
}

func (w *words) add(texts [][]byte, of int) {
	if w.list == nil {
		w.list = [][]word{nil}
	}
	for _, t := range texts {
		at := &w.starts[int(t[0])<<8|int(t[1])]
		if *at == 0 {
			*at = uint16(len(w.list))
			w.list = append(w.list, nil)
		}
		w.list[*at] = append(w.list[*at], word{t, of})
	}
}

// in adds the numbers of the patterns to found, in the order of the file.
func (w *words) in(line []byte, found []int) []int {
	found = append(found, w.always...)
	for i := 0; i+1 < len(line); i++ {
		at := w.starts[int(line[i])<<8|int(line[i+1])]
		if at == 0 {
			continue
		}
		for _, word := range w.list[at] {
			if bytes.HasPrefix(line[i:], word.text) {
				if at, ok := slices.BinarySearch(found, word.of); !ok {
					found = slices.Insert(found, at, word.of)
				}
			}
		}
	}
	return found
}
