package cause

import (
	"encoding/binary"
	"regexp"
	"regexp/syntax"
	"slices"
	"unicode/utf8"
)

// fast is a pattern that finds out quickly whether it fits a line at all. Most patterns don't fit
// most lines, and the regexp of Go needs a long time to say that, above all in the browser. fast
// reads each letter of a line only once.
//
// It remembers what it learned: a state is the list of all places in the pattern where the search can be
// after some letters, and it knows the next state for each letter that came after it before.
// It isn't safe for use by several goroutines, see Knowledge.
type fast struct {
	*regexp.Regexp
	prog     *syntax.Prog
	anchored bool // it begins with ^
	start    *state
	known    map[string]*state
}

type state struct {
	places []uint32
	before rune // what kind of letter was before it, for \b and ^
	next   [utf8.RuneSelf]*state
	others map[rune]*state // the same for all letters that aren't ASCII, and noLetter for the end
}

const (
	noLetter  = -1   // before the first letter and after the last one
	maxStates = 1000 // of one pattern. Then it forgets them all and begins again.
)

var fitting, failing = &state{}, &state{} // the end of a search

func newFast(re *regexp.Regexp) *fast {
	f := &fast{Regexp: re}
	if tree, err := syntax.Parse(re.String(), syntax.Perl); err == nil {
		f.prog, _ = syntax.Compile(tree.Simplify())
	}
	if f.prog != nil {
		f.anchored = f.prog.StartCond()&syntax.EmptyBeginText != 0
		f.forget()
	}
	return f
}

func (f *fast) forget() {
	f.known = map[string]*state{}
	f.start = &state{places: []uint32{uint32(f.prog.Start)}, before: noLetter}
}

// Match says whether the pattern fits a line, like the one of regexp.
func (f *fast) Match(line []byte) bool {
	if f.prog == nil {
		return f.Regexp.Match(line)
	}
	s := f.start
	for i := 0; i < len(line); {
		var next *state
		if b := line[i]; b < utf8.RuneSelf {
			if next = s.next[b]; next == nil {
				next = f.after(s, rune(b))
				s.next[b] = next
			}
			i++
		} else {
			r, size := utf8.DecodeRune(line[i:])
			next = f.other(s, r)
			i += size
		}
		if next == fitting || next == failing {
			return next == fitting
		}
		s = next
	}
	return f.other(s, noLetter) == fitting
}

// These are the ones of regexp too, for lines that the pattern fits.

func (f *fast) FindSubmatch(line []byte) [][]byte {
	if !f.Match(line) {
		return nil
	}
	return f.Regexp.FindSubmatch(line)
}

func (f *fast) FindSubmatchIndex(line []byte) []int {
	if !f.Match(line) {
		return nil
	}
	return f.Regexp.FindSubmatchIndex(line)
}

func (f *fast) FindAllSubmatchIndex(line []byte, n int) [][]int {
	if !f.Match(line) {
		return nil
	}
	return f.Regexp.FindAllSubmatchIndex(line, n)
}

func (f *fast) other(s *state, r rune) *state {
	next := s.others[r]
	if next == nil {
		next = f.after(s, r)
		if s.others == nil {
			s.others = map[rune]*state{}
		}
		s.others[r] = next
	}
	return next
}

// after returns the state after one more letter.
func (f *fast) after(s *state, r rune) *state {
	is := syntax.EmptyOpContext(s.before, r)
	todo := slices.Clone(s.places)
	seen := make([]bool, len(f.prog.Inst))
	var places []uint32
	for len(todo) > 0 {
		at := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		if seen[at] {
			continue
		}
		seen[at] = true
		switch in := &f.prog.Inst[at]; in.Op {
		case syntax.InstMatch:
			return fitting
		case syntax.InstFail:
		case syntax.InstAlt, syntax.InstAltMatch:
			todo = append(todo, in.Out, in.Arg)
		case syntax.InstCapture, syntax.InstNop:
			todo = append(todo, in.Out)
		case syntax.InstEmptyWidth:
			if syntax.EmptyOp(in.Arg)&^is == 0 {
				todo = append(todo, in.Out)
			}
		default:
			if r != noLetter && in.MatchRune(r) {
				places = append(places, in.Out)
			}
		}
	}
	if r != noLetter && !f.anchored {
		places = append(places, uint32(f.prog.Start)) // a match can also begin at the next letter
	}
	if len(places) == 0 {
		return failing
	}
	return f.state(places, r)
}

// state returns the one state with these places.
func (f *fast) state(places []uint32, before rune) *state {
	switch {
	case syntax.IsWordChar(before):
		before = 'a'
	case before != '\n':
		before = ' '
	}
	slices.Sort(places)
	places = slices.Compact(places)
	key := []byte{byte(before)}
	for _, p := range places {
		key = binary.LittleEndian.AppendUint32(key, p)
	}
	s := f.known[string(key)]
	if s == nil {
		if len(f.known) == maxStates {
			f.forget()
		}
		s = &state{places: places, before: before}
		f.known[string(key)] = s
	}
	return s
}
