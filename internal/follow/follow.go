// Package follow finds out where a value comes from, inside of one function. In
//
//	const id = req.query.id;
//	const where = " WHERE id = " + id;
//	db.query("SELECT * FROM users" + where);
//
// it sees that the text of a visitor reaches the database. It also sees when that isn't possible,
// because a value is only fixed text, or went through a function like parseInt.
//
// It knows JavaScript and TypeScript. It has no full parser, so it goes the safe way: when it
// isn't sure, a value is unknown, and when it can't read a file at all, it says nothing about it.
package follow

import (
	"regexp"
	"slices"
)

// Rules say what to follow. The functions and values are written like in the code, without what
// is in the brackets: db.pool().query, and req.get() for the answer of a function.
type Rules struct {
	From *regexp.Regexp // values from a visitor, like req.query
	Safe *regexp.Regexp // functions that make a value safe, like parseInt
	Into *regexp.Regexp // functions that the value must not reach. Their first argument counts
	Text *regexp.Regexp // the text around the value, like SELECT. Without it, there is no problem
}

// Flow is a value from a visitor that reaches a function.
type Flow struct {
	Line    int   // of the function
	Through []int // the lines that put the value into a text
}

// Result says what is known about a file.
type Result struct {
	Found []Flow
	// Safe has the lines that put a value into a text, if all of these values are safe.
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
	isText  bool   // it is a text, so + puts something behind it
	about   bool   // Rules.Text is in it
	lines   []int  // where it was put into a text, if it is from a visitor
	path    string // how it is written, like req.query
}

func join(a, b value) value {
	v := value{state: max(a.state, b.state), isText: a.isText || b.isText, about: a.about || b.about}
	v.lines = addLines(a.lines, b.lines...)
	return v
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
	scope *scope // where it was declared
}

// scope is a block, like the lines after an if.
type scope struct {
	vars     map[string]*variable
	parent   *scope
	function int // the number of the function around it
	checked  map[string]bool
}

func (s *scope) block() *scope {
	return &scope{parent: s, function: s.function, checked: s.checked}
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
	v.literal, v.path = false, ""
	s.vars[name] = &variable{v, s}
}

type walker struct {
	Rules
	tokens    []token
	changed   map[string]state // variables that get a new value somewhere. After only ++, it is a number
	seen      []bool           // each + and ${ that was looked at
	worst     map[int]state    // line → the worst value that is put into a text there
	found     []Flow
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
	w := &walker{Rules: rules, tokens: tokens, seen: make([]bool, size), worst: map[int]state{}}
	w.findChanged()
	w.statements(0, size, &scope{checked: map[string]bool{}})
	if w.lost {
		return Result{}, false
	}
	r := Result{Found: w.found, Safe: map[int]bool{}}
	for line, s := range w.worst {
		r.Safe[line] = s <= safe
	}
	for i, t := range tokens {
		if !w.seen[i] && (t.text == "${" || t.text == "+" || t.text == "+=") {
			delete(r.Safe, t.line)
		}
	}
	for line, ok := range r.Safe {
		if !ok {
			delete(r.Safe, line)
		}
	}
	return r, true
}

var changes = map[string]bool{"=": true, "+=": true, "-=": true, "*=": true, "/=": true, "%=": true, "**=": true, "&&=": true,
	"||=": true, "??=": true, "&=": true, "|=": true, "^=": true, "<<=": true, ">>=": true, ">>>=": true}

// findChanged looks for variables that don't keep their first value.
func (w *walker) findChanged() {
	w.changed = map[string]state{}
	for i, t := range w.tokens {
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
		case t.text == "(" && i > 1 && w.at(i-1).kind == name && w.at(i-2).text == ".":
			switch w.at(i - 1).text {
			case "push", "unshift", "splice", "fill", "set":
				w.markChanged(i - 2)
			case "assign":
				w.changed[w.at(i+1).text] = unknown
			}
		}
	}
}

// markChanged marks the variable at the start of what ends at i, like a in a.b[0] = 1. After
// const, let and var, a "=" gives the first value. That isn't a change.
func (w *walker) markChanged(i int) {
	last := i
	for ; i >= 0; i-- {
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
				return
			}
			w.changed[t.text] = unknown
			return
		default:
			return
		}
	}
}

func declares(word string) bool { return word == "const" || word == "let" || word == "var" }

// lookup returns what is known about a variable at a place in the code.
func (w *walker) lookup(word string, s *scope) value {
	v := s.find(word)
	if v == nil {
		return value{state: unknown}
	}
	got := v.value
	if v.scope.function != s.function {
		// This function can run at any time, so nobody knows which value it sees.
		got.state = w.afterChange(word, got.state)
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

// assign gives a variable a new value. In another block, like after an if, it can also keep
// the old one.
func (w *walker) assign(word string, v value, s *scope) {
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
	if old.scope != s {
		v = join(old.value, v)
	}
	v.literal, v.path = false, ""
	old.value = v
}

// put remembers that a value is put into a text on a line.
func (w *walker) put(line int, s state) { w.worst[line] = max(w.worst[line], s) }

// is reports whether the token at i is this word or sign, and not a text.
func (w *walker) is(i int, text string) bool { return w.at(i).text == text }

// at returns a token. Before the start and behind the end, there is an empty one.
func (w *walker) at(i int) token {
	if i < 0 || i >= len(w.tokens) {
		return token{first: true, pair: -1}
	}
	return w.tokens[i]
}

func (w *walker) statements(i, end int, s *scope) {
	for i < end && !w.lost {
		i = max(i+1, w.statement(i, end, s))
	}
}

// statement reads one statement and returns where the next one starts.
func (w *walker) statement(i, end int, s *scope) int {
	if i >= end {
		return end
	}
	if w.depth++; w.depth > maxDepth {
		w.lost = true
		return end
	}
	defer func() { w.depth-- }()
	t := w.at(i)
	next := w.at(i + 1)
	switch {
	case t.text == ";" || t.text == ",":
		return i + 1
	case t.text == "{" && t.kind == sign:
		w.statements(i+1, t.pair, s.block())
		return t.pair + 1
	case t.text == "@": // like @Get("/")
		for i++; w.at(i).kind == name || w.is(i, "."); i++ {
		}
		if w.is(i, "(") {
			return w.at(i).pair + 1
		}
		return i
	case t.kind != name:
		return w.expressions(i, end, s)
	case next.text == ":" && next.kind == sign: // a label
		return i + 2
	}
	switch t.text {
	case "const", "let", "var":
		if next.kind == name || next.text == "{" || next.text == "[" {
			return w.declarations(i+1, end, s)
		}
	case "function":
		return w.function(i, s)
	case "class":
		return w.class(i, end, s)
	case "if":
		if next.text != "(" {
			break
		}
		w.condition(i+2, next.pair, s)
		i = w.statement(next.pair+1, end, s.block())
		if i < end && w.is(i, ";") && w.is(i+1, "else") {
			i++
		}
		if i < end && w.is(i, "else") {
			i = w.statement(i+1, end, s.block())
		}
		return i
	case "while", "switch", "with":
		if next.text != "(" {
			break
		}
		after := next.pair + 1
		if t.text == "while" {
			w.loop(i, w.after(after, end), s)
		}
		w.condition(i+2, next.pair, s)
		return w.statement(after, end, s.block())
	case "for":
		if next.text == "await" {
			i++
		}
		if open := w.at(i + 1); open.text == "(" {
			return w.forLoop(i+1, end, s)
		}
	case "do":
		w.loop(i, w.after(i+1, end), s)
		return w.statement(i+1, end, s.block())
	case "else", "try", "finally", "export", "default", "declare", "abstract":
		if t.text == "default" || next.kind == name || next.text == "{" {
			return i + 1
		}
	case "catch":
		if next.text == "(" {
			inside := s.block()
			w.parameters(i+2, next.pair, inside)
			return w.statement(next.pair+1, end, inside)
		}
		return i + 1
	case "case":
		v, j := w.expression(i+1, end, s)
		_ = v
		return j + 1
	case "return", "throw":
		if next.first {
			return i + 1
		}
		return w.expressions(i+1, end, s)
	case "break", "continue", "debugger":
		if next.kind == name && !next.first {
			return i + 2
		}
		return i + 1
	case "import":
		if next.text != "(" && next.text != "." {
			return w.lineEnd(i+1, end)
		}
	case "async":
		if next.text == "function" {
			return w.function(i+1, s)
		}
	case "interface", "enum", "namespace", "module":
		if next.kind == name && !next.first {
			for j := i + 1; j < end && !w.is(j, ";"); j++ {
				if w.is(j, "{") {
					if t.text == "namespace" || t.text == "module" {
						return j
					}
					return w.at(j).pair + 1
				}
			}
		}
	case "type":
		if next.kind == name && !next.first {
			return w.typeEnd(i+1, end)
		}
	}
	return w.expressions(i, end, s)
}

// after returns where the statement that starts at i probably ends, without reading it.
func (w *walker) after(i, end int) int {
	if i < end && w.is(i, "{") {
		return w.at(i).pair + 1
	}
	return w.lineEnd(i, end)
}

// lineEnd returns the start of the next line, or the place after the next ";".
func (w *walker) lineEnd(i, end int) int {
	for ; i < end; i++ {
		switch t := w.at(i); {
		case t.kind == sign && t.text == ";":
			return i + 1
		case t.kind == sign && t.pair > i:
			i = t.pair
		case w.at(i + 1).first:
			return i + 1
		}
	}
	return end
}

// typeEnd returns where a type of TypeScript ends, like in type A = "a" | "b".
func (w *walker) typeEnd(i, end int) int {
	for i < end {
		i = w.lineEnd(i, end)
		if i >= end || w.is(i-1, ";") {
			break
		}
		if goesOn := map[string]bool{"|": true, "&": true, "=": true, "=>": true, "?": true, ":": true}; !goesOn[w.at(i).text] && !goesOn[w.at(i-1).text] {
			break
		}
	}
	return i
}

// loop makes the variables unknown that change in a loop, because an earlier line of the loop
// sees the value from the round before.
func (w *walker) loop(i, end int, s *scope) {
	for ; i < end; i++ {
		t := w.at(i)
		if t.kind == name && w.changed[t.text] > fixed {
			if v := s.find(t.text); v != nil {
				v.state = max(v.state, w.changed[t.text])
			}
		}
	}
}

func (w *walker) forLoop(open, end int, s *scope) int {
	pair := w.at(open).pair
	after := pair + 1
	s = s.block()
	for i := open + 1; i < pair; i++ {
		t := w.at(i)
		if t.pair > i {
			i = t.pair
			continue
		}
		if t.kind == name && (t.text == "of" || t.text == "in") && i > open+1 {
			from, _ := w.expression(i+1, pair, s)
			if t.text == "in" && from.state <= safe {
				from.state = fixed
			}
			w.loop(after, w.after(after, end), s)
			start := open + 1
			if declares(w.at(start).text) {
				w.pattern(start+1, from, s)
			} else if w.at(start).kind == name {
				w.assign(w.at(start).text, from, s)
			}
			return w.statement(after, end, s)
		}
	}
	// for (let i = 0; i < 9; i++)
	i := open + 1
	if i < pair && declares(w.at(i).text) {
		i = w.declarations(i+1, pair, s)
	}
	w.loop(open, w.after(after, end), s)
	w.statements(i, pair, s)
	return w.statement(after, end, s)
}

// declarations reads a = 1, b = 2 after const, let or var.
func (w *walker) declarations(i, end int, s *scope) int {
	for i < end {
		target := i
		if w.at(i).pair > i {
			i = w.at(i).pair
		}
		i++
		if w.is(i, "!") {
			i++
		}
		if i < end && w.is(i, ":") {
			i = w.skipType(i+1, end)
		}
		v := value{state: unknown}
		if i < end && w.is(i, "=") {
			v, i = w.expression(i+1, end, s)
		}
		w.pattern(target, v, s)
		if i >= end || !w.is(i, ",") {
			break
		}
		i++
	}
	return i
}

// skipType returns where the type of a variable ends: at the "=", or at the end of the line.
func (w *walker) skipType(i, end int) int {
	for ; i < end; i++ {
		t := w.at(i)
		switch {
		case t.pair > i:
			i = t.pair
		case t.kind == sign && (t.text == "=" || t.text == ";" || t.text == "," || t.text == ")"):
			return i
		}
		if after := w.at(i + 1); after.first && after.text != "|" && after.text != "&" && after.text != "=" && t.text != "|" && t.text != "&" {
			return i + 1
		}
	}
	return end
}

// pattern gives a value to a name, or to all names in { a, b: c } and [a, b].
func (w *walker) pattern(i int, v value, s *scope) {
	t := w.at(i)
	if t.kind == name {
		s.declare(t.text, v)
		return
	}
	if t.pair <= i {
		return
	}
	for j := i + 1; j < t.pair; j++ {
		part := v
		rest := false
		if w.is(j, "...") {
			j++
			rest = true
		}
		key := w.at(j)
		if t.text == "{" && key.kind == name && !rest {
			part = w.property(v, key.text)
			if w.is(j+1, ":") {
				j += 2
			}
		}
		if w.at(j).kind == name || w.at(j).pair > j {
			// A standard value, like in { page = 1 }.
			after := j + 1
			if w.at(j).pair > j {
				after = w.at(j).pair + 1
			}
			if w.is(after, "=") {
				other, _ := w.expression(after+1, t.pair, s)
				path := part.path
				part = join(part, other)
				part.path = path
			}
			w.pattern(j, part, s)
		}
		for j < t.pair && !w.is(j, ",") { // to the next one
			if w.at(j).pair > j {
				j = w.at(j).pair
			}
			j++
		}
	}
}

// parameters declares the names of the arguments of a function. Nobody knows their values.
func (w *walker) parameters(i, end int, s *scope) {
	for ; i < end; i++ {
		if w.is(i, "...") {
			i++
		}
		for w.at(i).kind == name && w.at(i+1).kind == name { // like private readonly db
			i++
		}
		w.pattern(i, value{state: unknown}, s)
		for i < end && !w.is(i, ",") {
			if w.at(i).pair > i {
				i = w.at(i).pair
			}
			i++
		}
	}
}

func (w *walker) newFunction(s *scope) *scope {
	w.functions++
	return &scope{parent: s, function: w.functions, checked: map[string]bool{}}
}

// function reads function a(b) { } from the word function on, or a(b) { } of a class from the
// name on.
func (w *walker) function(i int, s *scope) int {
	open := i
	for open < i+4 && !w.is(open, "(") {
		if w.is(open, "<") {
			if open = w.generics(open); open < 0 {
				return i + 1
			}
			break
		}
		open++
	}
	if !w.is(open, "(") {
		return i + 1
	}
	inside := w.newFunction(s)
	pair := w.at(open).pair
	w.parameters(open+1, pair, inside)
	body := pair + 1
	if w.is(body, ":") { // the type of the result
		for body++; w.at(body).kind != end; body++ {
			if w.is(body, ";") || w.is(body, "}") || w.is(body, ")") {
				return body
			}
			if w.at(body).pair > body {
				before := w.at(body - 1).text
				if w.is(body, "{") && before != ":" && before != "|" && before != "&" && before != "<" && before != "," && before != "=>" {
					break
				}
				body = w.at(body).pair
			}
		}
	}
	if !w.is(body, "{") {
		return body
	}
	w.statements(body+1, w.at(body).pair, inside)
	return w.at(body).pair + 1
}

func (w *walker) class(i, end int, s *scope) int {
	for i++; i < end && !w.is(i, "{"); i++ {
		if w.is(i, "(") {
			i = w.at(i).pair
		}
	}
	if i >= end {
		return end
	}
	close := w.at(i).pair
	inside := w.newFunction(s)
	for i++; i < close && !w.lost; {
		t, next := w.at(i), w.at(i+1)
		switch {
		case t.text == "@" && t.kind == sign:
			i = w.statement(i, close, inside)
		case t.text == "{" && t.kind == sign: // static { }
			i = w.statement(i, close, inside)
		case next.text == "(" && (t.kind == name || t.kind == text), t.kind == name && next.text == "<":
			i = max(i+1, w.function(i, inside))
		case t.text == "=" && t.kind == sign:
			_, j := w.expression(i+1, close, inside)
			i = max(i+1, j)
		case t.text == ":" && t.kind == sign:
			i = max(i+1, w.skipType(i+1, close))
		case t.text == "[" && t.kind == sign:
			i = t.pair + 1
			if w.is(i, "(") {
				i = w.function(i, inside)
			}
		default:
			i++
		}
	}
	return close + 1
}

// condition reads what is in the brackets of an if. A variable that it checks, like with
// allowed.includes(sort) or sort === "name", counts as unknown from then on.
func (w *walker) condition(i, end int, s *scope) {
	w.expressions(i, end, s)
	w.checks(i, end, s)
}

var checking = regexp.MustCompile(`^(?:includes|has|hasOwn|hasOwnProperty|test|exec|match|indexOf|some|every|find|validate|isNaN|isFinite|(?:is|valid|allow|check|assert)[A-Z]\w*)$`)

func (w *walker) checks(i, end int, s *scope) {
	for ; i < end; i++ {
		t := w.at(i)
		if t.kind == name && w.is(i+1, "(") && checking.MatchString(t.text) {
			if i > 1 && w.is(i-1, ".") {
				w.check(i-2, s) // id.match(…)
			}
			for j := i + 2; j < w.at(i+1).pair; j++ {
				w.check(j, s)
			}
		}
		if t.text == "in" && t.kind == name { // sort in columns
			w.check(i-1, s)
		}
		if t.text == "===" || t.text == "!==" || t.text == "==" || t.text == "!=" {
			if other := w.at(i + 1); i > 0 && other.kind == text && len(other.raw) > 0 && w.at(i-1).kind == name {
				w.check(i-1, s)
			}
		}
	}
}

// check marks the value whose last name is at i.
func (w *walker) check(i int, s *scope) {
	if i < 0 || w.at(i).kind != name {
		return
	}
	path := w.at(i).text
	for ; i >= 2 && (w.is(i-1, ".") || w.is(i-1, "?.")) && w.at(i-2).kind == name; i -= 2 {
		path = w.at(i-2).text + "." + path
	}
	if v := s.find(path); v != nil && v.state == visitor {
		v.state = unknown
	}
	s.checked[path] = true
}

// expressions reads a, b, c and returns the place after them.
func (w *walker) expressions(i, end int, s *scope) int {
	for i < end && !w.lost {
		_, j := w.expression(i, end, s)
		if j <= i {
			return i + 1
		}
		if i = j; i >= end || !w.is(i, ",") {
			break
		}
		i++
	}
	return i
}

// part is one of the values between + signs.
type part struct {
	value
	line int
}

// sum is the value of a + b + c. If there is a text in it, the others are put into the text.
func (w *walker) sum(parts []part, isNumber, isAnswer bool) value {
	if isAnswer { // of a comparison: true or false
		return value{state: fixed}
	}
	if len(parts) == 1 && !isNumber {
		return parts[0].value
	}
	var v value
	isText := slices.ContainsFunc(parts, func(p part) bool { return p.isText })
	for _, p := range parts {
		v = join(v, p.value)
		if isText && !p.literal {
			if isNumber {
				w.put(p.line, safe)
			} else {
				w.put(p.line, p.state)
				if p.state == visitor {
					v.lines = addLines(v.lines, p.line)
				}
			}
		}
	}
	if isNumber {
		return value{state: min(v.state, safe)}
	}
	v.isText = isText
	return v
}

// expression reads one value with everything that belongs to it, and returns the place after
// it.
func (w *walker) expression(i, end int, s *scope) (value, int) {
	if w.depth++; w.depth > maxDepth {
		w.lost = true
	}
	defer func() { w.depth-- }()
	if w.lost {
		return value{state: unknown}, end
	}
	start := i
	var result value
	var parts []part
	hasResult, isNumber, isAnswer := false, false, false
	questions := 0 // how many ? wait for their :
	flush := func() {
		if len(parts) > 0 {
			v := w.sum(parts, isNumber, isAnswer)
			if hasResult {
				v = join(result, v)
			}
			result, hasResult = v, true
		}
		parts, isNumber, isAnswer = nil, false, false
	}
	for i < end && !w.lost {
		line := w.at(i).line
		v, j := w.operand(i, end, s)
		if j <= i {
			break
		}
		parts = append(parts, part{v, line})
		i = j
		if i >= end {
			break
		}
		t := w.at(i)
		if t.kind == name {
			switch t.text {
			case "instanceof", "in":
				isAnswer = true
				i++
				continue
			case "as", "satisfies":
				if !t.first {
					i = w.castEnd(i+1, end)
					t = w.at(i)
				}
			}
		}
		if i >= end || t.kind != sign {
			break
		}
		switch t.text {
		case "+":
			w.seen[i] = true
		case "-", "*", "/", "%", "**", "&", "|", "^", "<<", ">>", ">>>":
			if t.text != "-" && len(parts) > 1 {
				// a + b * c: only b and c are a number
				last := parts[len(parts)-1]
				parts = append(parts[:len(parts)-1], part{value{state: min(last.state, safe)}, last.line})
				other, after := w.product(i, end, s)
				_ = other
				if i = after; i < end && w.is(i, "+") {
					w.seen[i] = true
					i++
					continue
				}
				if i < end && w.at(i).kind == sign && isOperator(w.at(i).text) {
					continue
				}
				flush()
				return result, i
			}
			isNumber = true
		case "==", "===", "!=", "!==", "<", ">", "<=", ">=":
			isAnswer = true
		case "&&", "||", "??":
			flush()
		case "?":
			flush()
			w.checks(start, i, s)
			result, hasResult = value{}, false // it only decides
			questions++
		case ":":
			if questions == 0 {
				flush()
				return result, i
			}
			questions--
			flush()
		default:
			if changes[t.text] { // a.b = c
				v, j := w.expression(i+1, end, s)
				if t.text == "+=" {
					w.seen[i] = true
					w.put(t.line, v.state)
				}
				if base := w.base(start); base != "" {
					if old := s.find(base); old != nil {
						old.value = join(old.value, value{state: v.state})
					}
				}
				return v, j
			}
			flush()
			return result, i
		}
		i++
	}
	flush()
	if !hasResult {
		result.state = unknown
	}
	return result, i
}

func isOperator(s string) bool {
	switch s {
	case "-", "*", "/", "%", "**", "&&", "||", "??", "?", ":", "==", "===", "!=", "!==", "<", ">", "<=", ">=":
		return true
	}
	return false
}

// product reads * b / c after a value.
func (w *walker) product(i, end int, s *scope) (value, int) {
	v := value{state: safe}
	for i < end {
		switch w.at(i).text {
		case "*", "/", "%", "**", "&", "|", "^", "<<", ">>", ">>>":
			_, j := w.operand(i+1, end, s)
			if j <= i+1 {
				return v, i + 1
			}
			i = j
		default:
			return v, i
		}
	}
	return v, i
}

// base returns the first name of a.b.c.
func (w *walker) base(i int) string {
	if w.at(i).kind == name {
		return w.at(i).text
	}
	return ""
}

// castEnd returns the place after a type, like in x as string[].
func (w *walker) castEnd(i, end int) int {
	for i < end {
		t := w.at(i)
		switch {
		case t.pair > i:
			i = t.pair + 1
		case t.kind == name, t.kind == text:
			i++
		default:
			return i
		}
		if i >= end || w.at(i).first {
			return i
		}
		switch next := w.at(i); next.text {
		case ".", "|", "&":
			i++
		case "<":
			if after := w.generics(i); after > 0 {
				i = after
			}
			return i
		case "[":
		default:
			return i
		}
	}
	return i
}

// generics returns the place after <T>, or -1 if the "<" compares two values.
func (w *walker) generics(i int) int {
	depth := 0
	for limit := i + 100; i < limit && w.at(i).kind != end; i++ {
		t := w.at(i)
		if t.kind == name || t.kind == text || t.kind == number {
			continue
		}
		switch t.text {
		case "<":
			depth++
		case ">", ">>", ">>>":
			if depth -= len(t.text); depth <= 0 {
				return i + 1
			}
		case "{", "[", "(":
			i = t.pair
		case ".", ",", "|", "&", "?", ":", "=>":
		default:
			return -1
		}
	}
	return -1
}

// operand reads one value, like -a.b(c) or "text".
func (w *walker) operand(i, end int, s *scope) (value, int) {
	t := w.at(i)
	next := w.at(i + 1)
	switch t.kind {
	case number:
		return w.chain(value{state: fixed, literal: true}, "", i+1, end, s)
	case text:
		v := value{state: fixed, literal: true, isText: true, about: w.Text.Match(t.raw)}
		return w.chain(v, "", i+1, end, s)
	case template:
		v, j := w.template(i, s, true)
		return w.chain(v, "", j, end, s)
	case sign:
		switch t.text {
		case "(":
			if arrow := w.arrow(t.pair + 1); arrow > 0 {
				inside := w.newFunction(s)
				w.parameters(i+1, t.pair, inside)
				return w.body(arrow+1, end, inside, value{state: unknown})
			}
			var v value
			for j := i + 1; j < t.pair && !w.lost; {
				var after int
				if v, after = w.expression(j, t.pair, s); after <= j {
					break
				}
				if j = after; w.is(j, ",") {
					j++
				}
			}
			v.literal = false
			return w.chain(v, "", t.pair+1, end, s)
		case "[":
			var v value
			for _, item := range w.arguments(i, s, nil) {
				v = join(v, item)
			}
			v.isText = false
			return w.chain(v, "", t.pair+1, end, s)
		case "{":
			v, _ := w.object(i, s)
			return w.chain(v, "", t.pair+1, end, s)
		case "!":
			_, j := w.operand(i+1, end, s)
			return value{state: fixed}, j
		case "-", "+", "~", "++", "--":
			v, j := w.operand(i+1, end, s)
			if t.text == "+" {
				w.seen[i] = true
			}
			return value{state: min(v.state, safe)}, j
		case "...":
			return w.operand(i+1, end, s)
		case "<":
			w.lost = true // HTML in the code (JSX)
		}
		return value{state: unknown}, i
	case name:
	default:
		return value{state: unknown}, i
	}

	switch t.text {
	case "true", "false", "null", "undefined", "NaN", "Infinity":
		return value{state: fixed, literal: true}, i + 1
	case "typeof":
		_, j := w.operand(i+1, end, s)
		return value{state: fixed}, j
	case "await", "yield", "void", "delete", "new":
		if next.first || i+1 >= end {
			break
		}
		if next.kind == sign && (next.text == ")" || next.text == "," || next.text == ";" || next.text == "=" || next.text == ".") {
			break
		}
		if t.text == "yield" && next.text == "*" {
			i++
		}
		return w.operand(i+1, end, s)
	case "async":
		if next.text == "function" {
			return value{state: unknown}, w.function(i+1, s)
		}
		if next.text == "(" && w.arrow(next.pair+1) > 0 || next.kind == name && w.is(i+2, "=>") {
			return w.operand(i+1, end, s)
		}
	case "function":
		return value{state: unknown}, w.function(i, s)
	case "class":
		return value{state: unknown}, w.class(i, end, s)
	}
	switch {
	case next.text == "=>":
		inside := w.newFunction(s)
		inside.declare(t.text, value{state: unknown})
		return w.body(i+2, end, inside, value{state: unknown})
	case changes[next.text] && next.kind == sign && i+1 < end:
		return w.change(i, end, s)
	}
	v := w.lookup(t.text, s)
	v.path, v.literal = t.text, false
	return w.chain(v, t.text, i+1, end, s)
}

// arrow returns where the => is after the arguments of a function, or 0. In TypeScript, there can
// be a type before it.
func (w *walker) arrow(i int) int {
	if w.is(i, "=>") {
		return i
	}
	if !w.is(i, ":") {
		return 0
	}
	for j := i + 1; j < i+20; j++ {
		t := w.at(j)
		switch {
		case t.text == "=>" && t.kind == sign:
			return j
		case t.kind == sign && t.pair > j:
			j = t.pair
		case t.kind == name || t.text == "<" || t.text == ">" || t.text == "." || t.text == "|" || t.text == ",":
		default:
			return 0
		}
	}
	return 0
}

// body reads what is after =>. A single value there is what the function returns.
func (w *walker) body(i, end int, inside *scope, otherwise value) (value, int) {
	if w.is(i, "{") {
		w.statements(i+1, w.at(i).pair, inside)
		return otherwise, w.at(i).pair + 1
	}
	return w.expression(i, end, inside)
}

// change reads a = b, a += b and the like.
func (w *walker) change(i, end int, s *scope) (value, int) {
	word, op := w.at(i).text, w.at(i+1).text
	line := w.at(i + 1).line
	from := w.at(i + 2).line
	v, j := w.expression(i+2, end, s)
	old := w.lookup(word, s)
	switch op {
	case "=":
	case "+=":
		w.seen[i+1] = true
		both := join(old, v)
		if both.isText && !v.literal && !v.isText {
			w.put(from, v.state)
			if v.state == visitor {
				both.lines = addLines(both.lines, line)
			}
		}
		v = both
	case "&&=", "||=", "??=":
		v = join(old, v)
	default:
		v = value{state: safe}
	}
	w.assign(word, v, s)
	return v, j
}

// template reads `a ${b} c`. A function in front of it, like in sql`…`, gets the values itself.
// Then nothing is put into a text here.
func (w *walker) template(i int, s *scope, puts bool) (value, int) {
	v := value{state: fixed, isText: true}
	only := true
	for i++; !w.lost; i++ {
		t := w.at(i)
		v.about = v.about || w.Text.Match(t.raw)
		if t.text != "${" {
			v.literal = only
			return v, i + 1
		}
		only = false
		w.seen[i] = true
		var inside value
		for j := i + 1; j < t.pair && !w.lost; {
			var after int
			if inside, after = w.expression(j, t.pair, s); after <= j {
				break
			}
			if j = after; w.is(j, ",") {
				j++
			}
		}
		if puts {
			w.put(t.line, inside.state)
		}
		v = join(v, inside)
		if inside.state == visitor {
			v.lines = addLines(v.lines, t.line)
		}
		i = t.pair
	}
	return v, i
}

// object reads { a: 1, b }. text is the value of the first key that can hold a query.
func (w *walker) object(i int, s *scope) (all, query value) {
	close := w.at(i).pair
	for i++; i < close && !w.lost; {
		key := w.at(i)
		next := w.at(i + 1)
		var v value
		j := i + 1
		switch {
		case w.is(i, "..."):
			v, j = w.expression(i+1, close, s)
		case key.text == "[" && key.kind == sign:
			w.expressions(i+1, key.pair, s)
			if j = key.pair + 1; w.is(j, ":") {
				v, j = w.expression(j+1, close, s)
			} else if w.is(j, "(") {
				j = w.function(j, s)
			}
		case next.text == ":":
			v, j = w.expression(i+2, close, s)
		case next.text == "(" && key.kind != sign || next.text == "<":
			j = w.function(i, s)
		case next.kind == name || next.text == "[" || key.text == "*":
			i++ // get, set, async or *
			continue
		case key.kind == name:
			v = w.lookup(key.text, s)
			if w.is(j, "=") {
				_, j = w.expression(j+1, close, s)
			}
		}
		all = join(all, v)
		if key.kind == name && (key.text == "text" || key.text == "sql" || key.text == "query") {
			query = v
		}
		if i = max(i+1, j); w.is(i, ",") {
			i++
		}
	}
	if all.state == visitor {
		all = value{state: unknown} // one key of it, and nobody knows which one is used later
	}
	all.isText, all.about = false, false
	return all, query
}

// arguments reads the values in ( ) or [ ]. If element isn't nil, a function in there gets it, like
// in list.map((element) => …), and its result is the argument.
func (w *walker) arguments(open int, s *scope, element *value) []value {
	var list []value
	close := w.at(open).pair
	for i := open + 1; i < close && !w.lost; {
		if w.is(i, ",") {
			i++
			continue
		}
		var v value
		var j int
		if element != nil {
			if v, j = w.callback(i, close, s, *element); j == 0 {
				v, j = w.expression(i, close, s)
			}
		} else {
			v, j = w.expression(i, close, s)
		}
		list = append(list, v)
		i = max(i+1, j)
	}
	return list
}

// callback reads a => b with a known value for a. It gives 0 if there is another thing.
func (w *walker) callback(i, end int, s *scope, element value) (value, int) {
	if w.is(i, "async") {
		i++
	}
	t := w.at(i)
	inside := w.newFunction(s)
	switch {
	case t.kind == name && w.is(i+1, "=>"):
		inside.declare(t.text, element)
		return w.body(i+2, end, inside, value{state: unknown})
	case t.text == "(" && t.kind == sign && w.arrow(t.pair+1) > 0:
		w.parameters(i+1, t.pair, inside)
		w.pattern(i+1, element, inside)
		if w.at(i+2).text == "," && w.at(i+3).kind == name {
			inside.declare(w.at(i+3).text, value{state: safe}) // the number of the element
		}
		return w.body(w.arrow(t.pair+1)+1, end, inside, value{state: unknown})
	}
	return value{}, 0
}

// property returns the value of v.key.
func (w *walker) property(v value, key string) value {
	path := v.path
	if path != "" {
		path += "." + key
	}
	switch {
	case path != "" && w.From.MatchString(path):
		return value{state: visitor, path: path}
	case key == "length" || key == "size":
		return value{state: min(v.state, safe), path: path}
	}
	return value{state: v.state, isText: v.isText, about: v.about, lines: v.lines, path: path}
}

// chain reads what belongs to a value: .b, [c], (d) and `e`.
func (w *walker) chain(v value, path string, i, end int, s *scope) (value, int) {
	start := path
	v.path = path
	for i < end && !w.lost {
		t := w.at(i)
		next := w.at(i + 1)
		if t.kind == template {
			_, i = w.template(i, s, false)
			v = value{state: unknown}
			continue
		}
		if t.kind != sign {
			break
		}
		switch t.text {
		case ".", "?.":
			if next.kind != name {
				i++ // a?.(b) or a?.[b]
				continue
			}
			before := v
			if v = w.property(v, next.text); v.path == "" {
				v.path = "()." + next.text
			}
			i += 2
			if w.is(i, "<") {
				if after := w.generics(i); after > 0 && w.is(after, "(") {
					i = after
				}
			}
			if w.is(i, "?.") && w.is(i+1, "(") {
				i++
			}
			if i < end && w.is(i, "(") {
				v = w.call(before, v.path, next, i, start, s)
				i = w.at(i).pair + 1
			}
		case "[":
			w.expressions(i+1, t.pair, s)
			v.path = ""
			v.literal = false
			i = t.pair + 1
		case "(":
			v = w.call(value{state: unknown}, v.path, w.at(i-1), i, start, s)
			i = t.pair + 1
		case "<":
			after := w.generics(i)
			if after < 0 || !w.is(after, "(") || t.first {
				return w.known(v, s), i
			}
			i = after
		case "!":
			if t.first || next.kind != sign || next.text == "(" && !w.is(i+1, "(") {
				return w.known(v, s), i
			}
			i++
		case "++", "--":
			if t.first {
				return w.known(v, s), i
			}
			v = value{state: min(v.state, safe)}
			i++
		default:
			return w.known(v, s), i
		}
	}
	return w.known(v, s), i
}

// known makes a value unknown that an if has checked before.
func (w *walker) known(v value, s *scope) value {
	if v.state == visitor && v.path != "" && s.checked[v.path] {
		v.state = unknown
	}
	return v
}

// call reads the arguments of a function and returns what is known about its answer. object is
// what stands before the last ".", and word is the name of the function.
func (w *walker) call(object value, path string, word token, open int, start string, s *scope) value {
	if w.Into.MatchString(path) {
		var first value
		if w.is(open+1, "{") && w.at(w.at(open+1).pair+1).text != "." {
			_, first = w.object(open+1, s)
			for i := w.at(open+1).pair + 1; i < w.at(open).pair; i++ {
				if w.is(i, ",") {
					i = w.expressions(i+1, w.at(open).pair, s)
				}
			}
		} else if list := w.arguments(open, s, nil); len(list) > 0 {
			first = list[0]
		}
		if first.state == visitor && first.about {
			w.found = append(w.found, Flow{Line: word.line, Through: first.lines})
		}
		return value{state: unknown}
	}

	element := object
	element.path, element.literal = "", false
	if path == "Array.from" {
		element = value{state: safe}
	}
	arguments := w.arguments(open, s, &element)
	var all value
	for _, a := range arguments {
		all = join(all, a)
	}
	first := value{state: fixed}
	if len(arguments) > 0 {
		first = arguments[0]
	}
	result := func(v value) value {
		return value{state: v.state, isText: v.isText, about: v.about, lines: v.lines, path: path + "()"}
	}
	if w.From.MatchString(path + "()") {
		return value{state: visitor, path: path + "()"}
	}
	if w.Safe.MatchString(path) || w.Safe.MatchString(word.text) {
		return value{state: min(all.state, safe), path: path + "()"}
	}
	switch path {
	case "String", "decodeURIComponent", "decodeURI", "structuredClone", "JSON.stringify", "Object.keys", "Object.values",
		"Object.entries", "Object.fromEntries":
		all.isText = path == "String" || path == "JSON.stringify"
		return result(all)
	case "Array.from":
		if len(arguments) > 1 {
			return result(arguments[1])
		}
		return result(first)
	case "Array", "Symbol", "Date.now":
		return result(value{state: min(all.state, safe)})
	}
	if path == word.text { // a function, and not one of an object
		return result(value{state: unknown})
	}
	switch word.text {
	case "trim", "trimStart", "trimEnd", "toString", "toLowerCase", "toUpperCase", "concat", "slice", "substring", "substr",
		"padStart", "padEnd", "split", "join", "normalize", "at", "charAt", "flat", "reverse", "toReversed", "repeat", "valueOf":
		v := join(object, all)
		v.isText = v.isText || word.text == "join" || word.text == "toString"
		return result(v)
	case "filter", "find", "pop", "shift", "sort", "toSorted":
		return result(object)
	case "map", "flatMap", "fill":
		return result(first)
	case "replace", "replaceAll":
		v := join(object, all)
		if v.state == visitor {
			v.state = unknown // it probably removes the bad letters
		}
		return result(v)
	case "includes", "test", "has", "startsWith", "endsWith", "some", "every", "indexOf", "findIndex", "push", "unshift":
		if word.text == "push" || word.text == "unshift" {
			if list := s.find(start); list != nil && object.path == start {
				all.literal = false
				isText := list.isText
				list.value = join(list.value, all)
				list.isText = isText
			}
		}
		return result(value{state: min(object.state, safe)})
	}
	return result(value{state: unknown})
}
