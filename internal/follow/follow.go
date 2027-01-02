// Package follow finds out where a value comes from, inside of one function. In
//
//	const id = req.query.id;
//	const where = " WHERE id = " + id;
//	db.query("SELECT * FROM users" + where);
//
// it sees that the text of a visitor reaches the database. It also sees when that isn't possible,
// because a value is only fixed text, or went through a function like parseInt.
//
// It knows JavaScript with TypeScript, and Python. It goes the safe way: when it isn't sure, a value
// is unknown, and when it can't read a file at all, it says nothing about it.
//
// This file has what all languages share: what is known about a value, and about the lines that put
// one into a text. JavaScript has no full parser: tokens.go splits the code into words and signs, and
// statements.go and values.go walk through them. guards.go understands checks like
// if (!allowed.includes(sort)) return. Python has a tree: python_tokens.go and
// python_parse.go make it, and python.go and python_values.go walk through it.
package follow

import (
	"cmp"
	"maps"
	"regexp"
	"slices"
)

// Rules say what to follow. The functions and values are written like in the code, without what
// is in the brackets: db.pool().query, and req.get() for the answer of a function.
type Rules struct {
	From *regexp.Regexp // values from a visitor, like req.query
	Safe *regexp.Regexp // functions that make a value safe, like parseInt
	// Into has functions that the value must not reach. Their first argument counts. With #2 behind
	// the name, like in res.redirect#2, it is the second one.
	Into *regexp.Regexp
	Text *regexp.Regexp // the text around the value, like SELECT. Without it, there is no problem. Can be nil

	// The others can be nil too, and only JavaScript knows them.

	// Before is all text in front of the value. In "https://" + host, the visitor chooses the website,
	// but not in "https://shop.example/" + page.
	Before *regexp.Regexp
	// Checked has functions that the code uses to check a value, like file.startsWith. After one of
	// them, nobody knows if the value is still a problem.
	Checked *regexp.Regexp
	// Unless has options that make a function safe, like res.sendFile.root.
	Unless *regexp.Regexp
}

// Flow is a value from a visitor that reaches a function.
type Flow struct {
	Line    int   // of the function
	From    int   // the line where the value comes from the visitor
	Through []int // the lines that put the value into a text
}

// Result says what is known about a file.
type Result struct {
	Found []Flow
	// Safe has the lines that put a value into a text, if all values in this text are safe, also
	// the ones that are put into it on other lines.
	Safe map[int]bool
}

// state says what is known about a value. A higher one wins if two come together.
type state int

const (
	fixed   state = iota // it is in the code
	safe                 // a number, or a cleaning function made it
	unknown              // for example an argument of the function
	visitor              // a visitor can choose it
)

type value struct {
	state   state
	literal bool   // it is written right here, like "a"
	object  bool   // it is a list or an object, so its content can change
	mixed   bool   // it is a list, and only some of it is from a visitor
	from    int    // the line where it comes from a visitor
	isText  bool   // it is a text, so + puts something behind it
	about   bool   // Rules.Text is in it
	lines   []int  // where it was put into a text, if it is from a visitor
	path    string // how it is written, like req.query
	pieces  *piece // what is put into the text that is written right here, or nil
	front   string // the text up to the value from a visitor, or all of it if there is none. See front
}

func join(a, b value) value {
	v := value{state: max(a.state, b.state), isText: a.isText || b.isText, about: a.about || b.about, mixed: a.mixed || b.mixed, from: cmp.Or(a.from, b.from)}
	v.lines = addLines(a.lines, b.lines...)
	v.pieces = together(a.pieces, b.pieces)
	switch {
	case a.state == visitor && b.state == visitor:
		v.front = a.front
		if len(b.front) < len(a.front) {
			v.front = b.front
		}
	case a.state == visitor || b.state != visitor && a.front == b.front:
		v.front = a.front
	case b.state == visitor:
		v.front = b.front
	default:
		v.front = something
	}
	return v
}

// something stands for text in value.front that isn't known.
const something = "\x00"

// maxFront is how much of a text Rules.Before gets. It is about the start of an address.
const maxFront = 60

// front puts values behind each other, up to the first one from a visitor.
type front struct {
	text string
	done bool
}

func (f *front) add(v value) {
	if f.done || len(f.text) > maxFront {
		return
	}
	if v.front == "" && v.state != visitor && !(v.literal && v.isText) { // "" is really empty
		v.front = something
	}
	f.text += v.front[:min(len(v.front), maxFront)]
	f.done = v.state == visitor
}

// piece is a value that is put into a text, or two pieces together. A text can go over several lines,
// and then one bad value counts for all of them.
type piece struct {
	line  int   // or 0, if it is a and b together
	state state // each of the lines has at least this one
	a, b  *piece
}

func together(a, b *piece) *piece {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	return &piece{state: min(a.state, b.state), a: a, b: b}
}

func addLines(lines []int, more ...int) []int {
	for _, l := range more {
		if !slices.Contains(lines, l) && len(lines) < 50 {
			lines = append(slices.Clip(lines), l)
		}
	}
	return lines
}

// variable is a name in the code.
type variable struct {
	value
	scope   *scope   // where it was declared
	version int      // it gets higher with each new value that isn't safe
	list    listKind // it starts as a list in which everything is fixed. See listAt
	frozen  bool     // the list can't change
}

// scope is a block, like the lines after an if.
type scope struct {
	vars     map[string]*variable
	parent   *scope
	function int // the number of the function around it
	checked  map[string]bool
	trusted  map[string]trusted // values that are safe in this block, because a check let them through
	exits    bool               // what comes after it doesn't run, because of a return or throw
	hoisted  bool               // a function that can run before the lines above it
	depth    int
}

func (s *scope) block() *scope {
	return &scope{parent: s, function: s.function, checked: s.checked, depth: s.depth + 1}
}

func (s *scope) find(name string) *variable {
	for ; s != nil; s = s.parent {
		if v := s.vars[name]; v != nil {
			return v
		}
	}
	return nil
}

func (s *scope) declare(name string, v value) {
	if s.vars == nil {
		s.vars = map[string]*variable{}
	}
	v.literal, v.path, v.pieces = false, "", nil
	s.vars[name] = &variable{value: v, scope: s}
}

// texts knows what was put into the texts of a file, and where a value from a visitor arrived.
type texts struct {
	Rules
	worst map[int]state // line → the worst value that is put into a text there
	found []Flow
}

// result gives what was found. A line is safe if everything that it puts into a text is.
func (w *texts) result() Result {
	r := Result{Found: w.found, Safe: map[int]bool{}}
	for line, s := range w.worst {
		if s <= safe {
			r.Safe[line] = true
		}
	}
	return r
}

// put remembers that a value is put into a text on a line.
func (w *texts) put(line int, s state) { w.worst[line] = max(w.worst[line], s) }

// putInto is like put, for a text that perhaps isn't at its end yet. oneText must follow.
func (w *texts) putInto(v *value, line int, s state) {
	w.put(line, s)
	v.pieces = together(v.pieces, &piece{line: line, state: s})
}

// oneText says that everything in v is in the same text now, so its state counts for all lines.
func (w *texts) oneText(v value) { w.raise(v.pieces, v.state) }

// raise stops where the state is known already. So it is fast, however often a text gets longer.
func (w *texts) raise(p *piece, s state) {
	for ; p != nil && p.state < s; p = p.a {
		p.state = s
		if p.line > 0 {
			w.put(p.line, s)
		}
		w.raise(p.b, s)
	}
}

type walker struct {
	texts
	tokens    []token
	changed   map[string]state           // variables that get a new value somewhere. After only ++, it is a number
	given     map[string]bool            // variables that are given to another place, which could change what is in them
	line      int                        // of the value that is read now
	start     int                        // where the statement starts that is read now
	seen      []bool                     // each + and ${ that was looked at
	inside    map[string]state           // variables that a function inside of theirs changes → the worst new value
	gotFixed  map[int]bool               // the statements like a = "b", where a gets a safe value
	round     int                        // how often the code was read
	options   map[string]map[string]bool // objects that a variable gets → their keys. Only for Rules.Unless
	functions int
	depth     int
	lost      bool // something wasn't readable, so nothing about the file is sure
}

const maxDepth = 200

// JavaScript follows the values in a file. It gives false if it can't read the file.
func JavaScript(code []byte, rules Rules) (Result, bool) {
	tokens, ok := tokenize(code)
	if !ok {
		return Result{}, false
	}
	size := len(tokens)
	w := &walker{texts: texts{Rules: rules}, tokens: tokens, inside: map[string]state{}}
	w.findChanged()
	// A function further down can change a variable before an earlier line runs. If there is one, the
	// code is read again, and then this is known from the start.
	for again := true; again && !w.lost; {
		w.round++
		before := maps.Clone(w.inside)
		w.seen, w.worst, w.found, w.functions = make([]bool, size), map[int]state{}, nil, 0
		w.gotFixed = map[int]bool{}
		w.statements(0, size, &scope{checked: map[string]bool{}})
		again = !maps.Equal(before, w.inside)
	}
	if w.lost {
		return Result{}, false
	}
	r := w.result()
	for i, t := range tokens {
		if !w.seen[i] && (t.text == "${" || t.text == "+" || t.text == "+=") {
			delete(r.Safe, t.line)
		}
	}
	return r, true
}

var changes = map[string]bool{"=": true, "+=": true, "-=": true, "*=": true, "/=": true, "%=": true, "**=": true, "&&=": true,
	"||=": true, "??=": true, "&=": true, "|=": true, "^=": true, "<<=": true, ">>=": true, ">>>=": true}

// findChanged looks for variables that don't keep their first value.
func (w *walker) findChanged() {
	w.changed, w.given = map[string]state{}, map[string]bool{}
	for i, t := range w.tokens {
		if t.kind == name && w.isGiven(i) {
			w.given[t.text] = true
		}
		if t.kind != sign {
			continue
		}
		switch {
		case t.text == "++" || t.text == "--":
			for _, j := range []int{i - 1, i + 1} {
				if j >= 0 && w.at(j).kind == name {
					w.changed[w.at(j).text] = max(w.changed[w.at(j).text], safe)
				}
			}
		case changes[t.text] && i > 0:
			w.markChanged(i - 1)
		case t.text == "(" && i > 1 && w.is(i-1, "]"): // a["push"](b)
			w.given[w.at(w.markChanged(i-1)).text] = true
		case t.text == "(" && i > 1 && w.at(i-1).kind == name && (w.is(i-2, ".") || w.is(i-2, "?.")):
			switch w.at(i - 1).text {
			case "push", "unshift", "splice", "fill", "set", "add", "copyWithin":
				base := w.markChanged(i - 2)
				if word := w.at(i - 1).text; base != i-3 || word != "push" && word != "unshift" {
					w.given[w.at(base).text] = true // call only follows a.push(b)
				}
			case "assign":
				w.changed[w.at(i+1).text] = unknown
			}
		}
	}
}

// isGiven reports whether the variable at i stands alone, like in fill(a) or b = a. In a.b,
// a + "" and for (const b of a), its content stays the same.
func (w *walker) isGiven(i int) bool {
	before, after := w.at(i-1), w.at(i+1)
	if before.kind != sign && before.text != "return" || before.kind == end {
		return false
	}
	switch before.text {
	case ".", "?.", "...", "+", "${":
		return false
	case "(":
		if w.is(i-2, "Set") && w.is(i-3, "new") { // it makes a copy
			return false
		}
	}
	if after.kind != sign {
		return after.first // the end of the line
	}
	return after.text == ")" || after.text == "," || after.text == "]" || after.text == "}" || after.text == ";" ||
		after.text == "?" || after.text == ":" || after.text == "||" || after.text == "??"
}

// markChanged marks the variable at the start of what ends at i, like a in a.b[0] = 1. After
// const, let and var, a "=" gives the first value. That isn't a change. It returns where the
// variable is, or -1.
func (w *walker) markChanged(i int) int {
	last := i
	for steps := 0; i >= 0; i, steps = i-1, steps+1 {
		if steps > 200 {
			w.lost = true
			return -1
		}
		switch t := w.at(i); {
		case (t.text == "]" || t.text == "}") && t.pair >= 0:
			if i == last { // [a, b] = or {a, b} =
				if before := t.pair - 1; before < 0 || !declares(w.at(before).text) {
					for _, inside := range w.tokens[t.pair:i] {
						if inside.kind == name {
							w.changed[inside.text] = unknown
						}
					}
				}
			}
			i = t.pair
		case t.text == ")" && t.pair >= 0:
			i = t.pair
		case t.text == "." || t.text == "?.":
		case t.kind == name:
			if i > 0 && (w.at(i-1).text == "." || w.at(i-1).text == "?.") {
				continue
			}
			if i == last && i > 0 && declares(w.at(i-1).text) {
				return -1
			}
			w.changed[t.text] = unknown
			return i
		default:
			return -1
		}
	}
	return -1
}

func declares(word string) bool { return word == "const" || word == "let" || word == "var" }

// lookup returns what is known about a variable at a place in the code.
func (w *walker) lookup(word string, s *scope) value {
	v := s.find(word)
	if w.isTrusted(word, s) {
		return value{state: safe, isText: v != nil && v.isText}
	}
	if v == nil {
		return value{state: unknown}
	}
	got := v.value
	if v.scope.function != s.function {
		// This function can run at any time, so nobody knows which value it sees.
		got.state = w.afterChange(word, got.state)
	}
	got.state = max(got.state, w.inside[word])
	if got.object && w.given[word] {
		got.state = max(got.state, unknown)
	}
	if got.state != v.state {
		got.front = something
	}
	return got
}

// afterChange returns the state of a variable that perhaps got another value in the meantime.
func (w *walker) afterChange(word string, s state) state {
	if w.changed[word] == unknown {
		return unknown
	}
	return max(s, w.changed[word])
}

// changeInside remembers that code in s gives a variable a value. That matters if the variable
// belongs to a function further out, because nobody knows when the code runs.
func (w *walker) changeInside(word string, v *variable, given state, s *scope) {
	if v.scope.function == s.function {
		return
	}
	if w.round > 2 {
		given = unknown // enough of reading it again
	}
	w.inside[word] = max(w.inside[word], min(given, unknown))
}

// assign gives a variable a new value. In another block, like after an if, or if it isn't
// certain that this runs, like in a && (b = c), it can also keep the old one.
func (w *walker) assign(word string, v value, certain bool, s *scope) {
	old := s.find(word)
	if old == nil {
		root := s
		for root.parent != nil {
			root = root.parent
		}
		v.state = max(v.state, unknown)
		root.declare(word, v)
		return
	}
	w.changeInside(word, old, v.state, s)
	if v.state > safe {
		old.version++
	}
	if old.scope != s && w.Text == nil && v.state == unknown {
		// Like if (to) to = check(to). Without a text that says more, it isn't sure enough.
	} else if old.scope != s {
		v = join(old.value, v)
	} else if !certain && old.state > v.state {
		v.state = unknown
	}
	v.literal, v.path, v.pieces = false, "", nil
	old.value = v
}

// assignAll makes all variables unknown that get a value in [a, b] = c or { a, b: c } = d.
func (w *walker) assignAll(i int, s *scope) {
	for _, t := range w.tokens[i:max(i, w.at(i).pair)] {
		if t.kind == name && s.find(t.text) != nil {
			w.assign(t.text, value{state: unknown}, true, s)
		}
	}
}

// is reports whether the token at i is this word or sign, and not a text.
func (w *walker) is(i int, text string) bool { return w.at(i).text == text }

// at returns a token. Before the start and behind the end, there is an empty one.
func (w *walker) at(i int) token {
	if i < 0 || i >= len(w.tokens) {
		return token{first: true, pair: -1}
	}
	return w.tokens[i]
}
