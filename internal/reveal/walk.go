package reveal

import (
	"bytes"
	"slices"
	"strconv"
	"strings"
)

// value is what is known about a part of the code.
type value struct {
	kind   valueKind
	known  bool   // for a text: false if a part of it only exists while the script runs. Then its code is there instead
	bytes  bool   // the text is a list of bytes, and not of letters
	shut   bool   // nobody knows it, but something hidden is in it, like Base64 from the internet
	own    bool   // nobody else has the memory of text, so it can get longer in its place
	open   bool   // a text ends with a part that is unknown
	how    How    // what hides it
	at     int    // where it is in the code
	text   []byte // of a text. Of a name, what it means, like "buffer.from"
	plain  []byte // the parts of a text that everybody can read in the code, one in each line
	number int64
	list   []value
	block  *block
	from   *known // the variable that it was read from
}

type valueKind uint8

const (
	isUnknown valueKind = iota
	isText
	isNumber
	isList
	isName  // something of the language, like atob
	isBlock // code with values that come later, like c => String.fromCharCode(c)
)

// block is a function in the code, or { ... } in PowerShell.
type block struct {
	code       []byte
	names      []string // of its values
	statements bool     // it is { ... } and not only one value
}

func textOf(s []byte, at int) value {
	return value{kind: isText, known: true, text: s, at: at}
}

// shown is the text as it is put back into a line.
func (v *value) shown() string {
	if len(v.text) > maxShown || bytes.IndexByte(v.text, '\n') >= 0 || !readable(v.text) {
		return "…"
	}
	return string(v.text)
}

// known is a variable.
type known struct {
	value value
	reads int
}

type scope struct {
	names  map[string]*known
	indent int // Python: how far the line with def is from the left
}

// walker goes through the code of PowerShell, JavaScript or Python.
type walker struct {
	*page
	state
	steps  int
	scopes []scope
	depth  int
	loops  []int  // the loops around this place. In Python, how far each one is from the left
	input  *value // $_ in PowerShell
	piped  *value // what comes through a | to the next command
	base   *known // the variable at the start of the last value, like a in a.b[0]
	castOn token  // the variable in [string]$a
	result *value // of the last return

	noComma bool // PowerShell: a comma is between two values of a method, and makes no list
	single  bool // Python: the brackets have one value and no comma
}

func newWalker(p *page) *walker {
	return &walker{page: p, state: state{until: len(p.code)}, scopes: []scope{{names: map[string]*known{}, indent: -1}}}
}

func (w *walker) file() {
	w.next()
	w.statements("")
}

func (w *walker) is(s string) bool { return w.token.kind == sign && w.token.word == s }

func (w *walker) take(s string) bool {
	if w.is(s) {
		w.next()
		return true
	}
	return false
}

// statements reads statements until a closing bracket, which stays there. It gives the last value.
func (w *walker) statements(end string) value {
	var last value
	for w.token.kind != atEnd && !(end != "" && w.is(end)) {
		at, mark, runs := w.token.start, len(w.folds), w.runs
		w.runs = false
		v, ok := w.statement()
		w.finish(mark, at, w.before)
		w.runs = runs
		if ok {
			last = v
		}
		if w.token.start == at && w.token.kind != atEnd {
			w.next() // a sign that fits nowhere
		}
	}
	return last
}

// deeper says whether there can be one more bracket in this one.
func (w *walker) deeper() bool {
	if w.depth >= maxDepth {
		w.r.cut = true
		return false
	}
	w.depth++
	return true
}

// skipped are words before a value that change nothing about it.
var skipped = map[string]map[string]bool{
	"JavaScript": words("const let var await async new void typeof export default throw case else try do yield delete of in static get set extends"),
	"Python":     words("await async not raise assert yield global nonlocal else try del pass print"),
	"PowerShell": words("if elseif else try finally catch do until switch throw begin process end exit trap while class data"),
}

func (w *walker) statement() (value, bool) {
	if w.of == "Python" && w.token.kind != newLine && !w.inLine {
		w.leave()
	}
	if w.token.kind == newLine || w.token.kind == sign && (w.token.word == ";" || w.token.word == ":" || w.token.word == ",") {
		w.next()
		return value{}, false
	}
	if w.token.kind == word {
		switch name := w.token.word; {
		case name == "return":
			w.next()
			if w.token.kind == newLine || w.is(";") || w.is("}") {
				return value{}, false
			}
			v := w.values()
			w.result = &v
			return v, true
		case name == "for" || name == "while" || name == "foreach" && w.of == "PowerShell":
			w.loop()
			return value{}, false
		case name == "def" && w.of == "Python", (name == "function" || name == "filter") && w.of == "PowerShell":
			w.define()
			return value{}, false
		case name == "param" && w.of == "PowerShell":
			w.next()
			w.forget()
			return value{}, false
		case name == "import" || name == "from" && w.of == "Python":
			w.bring()
			return value{}, false
		case (name == "const" || name == "let" || name == "var") && w.of == "JavaScript":
			w.next()
			if w.token.kind == word {
				if top := w.scopes[len(w.scopes)-1]; len(w.scopes) > 1 && top.names[w.token.word] == nil {
					top.names[w.token.word] = &known{}
				}
			}
			return w.values(), true
		case skipped[w.of][name]:
			w.next()
			return value{}, false
		}
	}
	if w.is("{") && w.of != "Python" {
		w.braces()
		return value{}, false
	}
	return w.values(), true
}

// leave ends the functions and loops of Python that this line isn't in any more.
func (w *walker) leave() {
	for n := len(w.scopes); n > 1 && w.scopes[n-1].indent >= w.indent; n-- {
		w.scopes = w.scopes[:n-1]
	}
	for n := len(w.loops); n > 0 && w.loops[n-1] >= w.indent; n-- {
		w.loops = w.loops[:n-1]
	}
}

// braces reads { ... }.
func (w *walker) braces() value {
	w.next()
	if !w.deeper() {
		return value{}
	}
	v := w.statements("}")
	w.depth--
	w.take("}")
	return v
}

// values reads a, b and gives the last one. In PowerShell, it is a whole line of commands.
func (w *walker) values() value {
	if w.of == "PowerShell" {
		return w.pipeline()
	}
	at := w.token.start
	v := w.expression(0)
	if !w.is(",") {
		return v
	}
	list := value{kind: isList, at: at, list: []value{v}}
	for w.take(",") {
		if w.token.kind == newLine || w.token.kind == atEnd || w.is(")") || w.is("]") || w.is("}") {
			break
		}
		start := w.token.start
		v = w.expression(0)
		list.list = append(list.list, v)
		if w.token.start == start {
			break
		}
	}
	if w.of == "Python" {
		return list
	}
	return v
}

// loop reads a loop. Its lines run many times, and here only once. So a variable that gets longer in it is
// unknown after that.
func (w *walker) loop() {
	each := w.token.word != "while"
	indent := w.indent
	w.next()
	if w.of == "Python" {
		if each {
			w.forget()
			if w.token.kind == word && w.token.word == "in" {
				w.next()
			}
		}
		w.values()
		w.loops = append(w.loops, indent)
		return
	}
	if !w.deeper() {
		return
	}
	if w.take("(") {
		if each {
			for w.token.kind == word && skipped["JavaScript"][w.token.word] {
				w.next()
			}
			if name := w.token; name.kind == word || name.kind == variable {
				if w.next(); w.token.kind == word {
					w.assign(name.word, value{})
				} else if w.is("=") {
					w.next()
					w.expression(0)
					w.assign(name.word, value{}) // it changes each time
				}
			}
		}
		w.statements(")")
		w.take(")")
	}
	w.loops = append(w.loops, 0)
	for w.token.kind == newLine {
		w.next()
	}
	if at, mark := w.token.start, len(w.folds); !w.is("}") && !w.is(")") {
		w.statement()
		w.finish(mark, at, w.before)
	}
	w.loops = w.loops[:len(w.loops)-1]
	w.depth--
}

// forget makes the names unknown that come now, like those in (a, b) after def.
func (w *walker) forget() {
	brackets := 0
	for w.token.kind != atEnd && w.token.kind != newLine {
		switch {
		case w.is("("), w.is("["), w.is("{"), w.is("@("), w.is("$("), w.is("@{"):
			brackets++
		case w.is(")"), w.is("]"), w.is("}"):
			if brackets--; brackets <= 0 {
				w.next()
				return
			}
		case w.token.kind == variable, w.token.kind == word && w.of == "Python":
			if w.token.word == "in" && brackets == 0 {
				return
			}
			w.assign(w.token.word, value{})
		case w.is(":") && brackets == 0 || w.is(";"):
			return
		}
		w.next()
	}
}

// define reads the start of a function: def a(b): in Python, or function a($b) { in PowerShell.
func (w *walker) define() {
	indent := w.indent
	w.next()
	if w.token.kind == word {
		w.assign(w.token.word, value{})
		w.next()
	}
	if w.of == "PowerShell" {
		if w.is("(") {
			w.forget()
		}
		return
	}
	if len(w.scopes) < maxDepth {
		w.scopes = append(w.scopes, scope{names: map[string]*known{}, indent: indent})
	}
	w.forget()
}

// bring reads import a as b, and from a import b as c.
func (w *walker) bring() {
	if w.of != "Python" {
		w.next()
		return
	}
	path, from := "", w.token.word == "from"
	name := func() string {
		s := ""
		for w.token.kind == word || w.is(".") {
			s += w.token.word
			if w.next(); w.token.kind == word && w.token.word == "as" || !w.is(".") && !strings.HasSuffix(s, ".") || len(s) > 200 {
				break
			}
		}
		return s
	}
	w.next()
	if from {
		path = name() + "."
		if w.token.kind == word && w.token.word == "import" {
			w.next()
		}
		w.take("(")
	}
	for w.token.kind == word {
		full := name()
		short := full
		if w.token.kind == word && w.token.word == "as" {
			w.next()
			short = w.token.word
			w.next()
		} else if i := strings.IndexByte(full, '.'); i > 0 && !from {
			full, short = full[:i], full[:i]
		}
		w.assign(short, value{kind: isName, text: []byte(strings.ToLower(path + full))})
		if !w.take(",") {
			break
		}
	}
}

func (w *walker) find(name string) *known {
	for i := len(w.scopes) - 1; i >= 0; i-- {
		if v := w.scopes[i].names[name]; v != nil {
			return v
		}
	}
	return nil
}

// assign gives a variable a new value.
func (w *walker) assign(name string, v value) {
	v.from = nil
	to := w.find(name)
	if to == nil || w.of == "Python" {
		if top := w.scopes[len(w.scopes)-1].names; top[name] == nil {
			to = &known{}
			top[name] = to
		} else {
			to = top[name]
		}
	}
	if to.reads > 0 && len(w.loops) > 0 && v.kind != isUnknown && v.kind != isName {
		v = value{shut: v.how != 0} // it can be another one each time
	}
	to.value = v
}

// Operators, from the weakest to the strongest.
var strengths = map[string]map[string]int{
	"JavaScript": {
		"=": 1, "+=": 1, "-=": 1, "*=": 1, "/=": 1, "%=": 1, "^=": 1, "|=": 1, "&=": 1, "**=": 1, "<<=": 1, ">>=": 1, "&&=": 1, "||=": 1, "??=": 1,
		"?": 2, "||": 3, "??": 3, "&&": 4, "|": 5, "^": 6, "&": 7, "==": 8, "!=": 8, "===": 8, "!==": 8, "<": 9, ">": 9, "<=": 9, ">=": 9,
		"<<": 10, ">>": 10, "+": 11, "-": 11, "*": 12, "/": 12, "%": 12, "**": 13,
	},
	"Python": {
		"=": 1, "+=": 1, "-=": 1, "*=": 1, "/=": 1, "//=": 1, "%=": 1, "^=": 1, "|=": 1, "&=": 1, "**=": 1, "<<=": 1, ">>=": 1, ":=": 1,
		"==": 6, "!=": 6, "<": 6, ">": 6, "<=": 6, ">=": 6, "|": 7, "^": 8, "&": 9, "<<": 10, ">>": 10, "+": 11, "-": 11, "*": 12, "/": 12, "//": 12, "%": 12, "@": 12, "**": 13,
	},
	"PowerShell": {"=": 1, "+=": 1, "-=": 1, "*=": 1, "/=": 1, "%=": 1, "+": 11, "-": 11, "*": 12, "/": 12, "%": 12, "..": 14, ",": 15},
}

var wordStrengths = map[string]map[string]int{
	"JavaScript": {"in": 9, "of": 9, "instanceof": 9},
	"Python":     {"if": 2, "or": 3, "and": 4, "in": 6, "is": 6, "not": 6},
}

// optionStrengths are operators like -join. Another word with a "-" is an option of a command.
var optionStrengths = func() map[string]int {
	m := map[string]int{"f": 13}
	for name := range words("and or xor") {
		m[name] = 3
	}
	for name := range words("band bor bxor shl shr") {
		m[name] = 4
	}
	for name := range words("join split csplit isplit replace creplace ireplace as is isnot eq ne gt ge lt le like notlike match notmatch in notin contains notcontains ceq cne ieq ine") {
		m[name] = 5
	}
	return m
}()

// operator gives the operator at this place, and how strong it is. 0 if there is none.
func (w *walker) operator() (string, int) {
	switch w.token.kind {
	case sign:
		return w.token.word, strengths[w.of][w.token.word]
	case word:
		return w.token.word, wordStrengths[w.of][w.token.word]
	case option:
		if strength := optionStrengths[w.token.word]; strength > 0 {
			return "-" + w.token.word, strength
		}
	}
	return "", 0
}

// expression reads a value with all operators that are stronger than that.
func (w *walker) expression(than int) value {
	if !w.deeper() {
		w.next()
		return value{}
	}
	defer func() { w.depth-- }()
	start := w.token.start
	name := w.token
	w.castOn = token{}
	left := w.one()
	base := w.base
	single := w.before == name.end
	if w.castOn.kind == variable && w.castOn.end == w.before {
		name, single = w.castOn, true
	}
	for {
		op, strength := w.operator()
		if strength == 0 || strength <= than || w.r.stopped() {
			return left
		}
		if w.of == "PowerShell" && op == "," && w.noComma {
			return left
		}
		w.next()
		for w.token.kind == newLine && w.of == "PowerShell" {
			w.next()
		}
		at := w.token.start
		switch {
		case strength == 1:
			left = w.change(name, single, base, left, op, start)
			continue
		case op == "?" || op == "if":
			w.expression(1)
			if w.take(":") || w.token.kind == word && w.token.word == "else" {
				if w.token.kind == word && w.token.word == "else" {
					w.next()
				}
				w.expression(1)
			}
			left = value{}
			continue
		case strength == 13 && op == "**":
			strength--
		}
		right := w.expression(strength)
		left = w.calculate(left, op, right, [3]int{start, at, w.before})
		w.know(start, &left)
	}
}

// know remembers a text that is somewhere in the code.
func (w *walker) know(start int, v *value) {
	if v.kind == isText && (v.how != 0 || v.from != nil) {
		w.fold(start, w.before, "", *v)
	}
}

// change reads what comes after a =, += or the like.
func (w *walker) change(name token, single bool, v *known, old value, op string, start int) value {
	reads := 0
	if v != nil {
		reads = v.reads
	}
	n := len(w.folds)
	for n > 0 && w.folds[n-1].start >= start {
		n-- // the name itself isn't a text that is used here
	}
	w.folds = w.folds[:n]
	at := w.token.start
	var right value
	if w.of == "PowerShell" {
		right = w.pipeline()
	} else {
		right = w.expression(0)
	}
	if !single || name.kind != word && name.kind != variable {
		if v != nil { // a[0] = b
			v.value = value{shut: isShut(v.value, right)}
		}
		return right
	}
	switch {
	case op == "=" || op == ":=":
		again := len(w.loops) > 0 && v != nil && v.reads > reads
		if again {
			right = value{shut: isShut(right)}
		}
	case len(w.loops) > 0:
		right = value{shut: isShut(old, right)}
	case op == "+=" && v != nil:
		old = v.value
		v.value = value{} // now nobody else has its memory
		right = w.calculate(old, "+", right, [3]int{start, at, w.before})
	default:
		right = w.calculate(old, strings.TrimSuffix(op, "="), right, [3]int{start, at, w.before})
	}
	if to := w.find(name.word); to != nil {
		to.reads = 0
	}
	w.assign(name.word, right)
	right.own = false
	right.from = nil
	return right
}

// one reads one value, and what belongs to it.
func (w *walker) one() value {
	start := w.token.start
	v := w.first()
	base := v.from
	defer func() { w.base = base }()
	w.know(start, &v)
	for {
		switch {
		case w.token.kind == newLine || w.token.kind == atEnd:
			return v
		case w.is(".") || w.is("?.") || w.is("::"):
			if w.of == "PowerShell" && w.token.space {
				return v
			}
			w.next()
			v = w.inside(v, start)
		case w.is("(") && (w.of != "PowerShell" || v.kind == isName && !w.token.space):
			v = w.called(v, nil)
		case w.is("[") && (w.of != "PowerShell" || !w.token.space):
			v = w.element(v)
		case w.is("++") || w.is("--"):
			if v.from != nil {
				v.from.value = value{}
			}
			w.next()
			v = value{}
		case w.token.kind == mixed && w.of == "JavaScript": // String.raw`a`
			w.next()
			v = value{}
		default:
			return v
		}
		if v.at == 0 {
			v.at = start
		}
		w.know(start, &v)
	}
}

// inside reads the name after a ".", and calls it if a "(" follows.
func (w *walker) inside(v value, start int) value {
	name, how := "", How(0)
	switch w.token.kind {
	case word, variable:
		name, how = w.token.word, w.token.how
		w.next()
	case text, mixed:
		t := w.first()
		if name, how = string(t.text), t.how|Pieces; !t.known {
			return value{shut: v.shut}
		}
	default:
		if !w.is("(") || w.of != "PowerShell" {
			return value{shut: v.shut}
		}
		t := w.first()
		if name, how = string(t.text), t.how|Pieces; !t.known || t.kind != isText {
			return value{shut: v.shut}
		}
	}
	return w.memberOf(v, name, how, start)
}

// memberOf is a.name or a["name"].
func (w *walker) memberOf(v value, name string, how How, start int) value {
	name = strings.ToLower(name)
	if w.is("(") && !(w.of == "PowerShell" && w.token.space) {
		return w.called(value{kind: isName, text: []byte(name), how: how, at: start}, &v)
	}
	switch v.kind {
	case isText, isList:
		if name == "length" || name == "count" {
			n := len(v.list)
			if v.kind == isText {
				n = len(v.text)
			}
			return value{kind: isNumber, known: true, number: int64(n)}
		}
		if name == "tostring" || name == "join" {
			return value{}
		}
		return value{shut: v.how != 0}
	case isName:
		if len(v.text)+len(name) < 200 {
			path := append(append(slices.Clip(v.text), '.'), name...)
			return value{kind: isName, text: path, how: v.how | how, at: v.at}
		}
	}
	return value{kind: isName, text: []byte(name), shut: v.shut, how: how}
}

// element reads a[b].
func (w *walker) element(v value) value {
	open := w.token.start
	w.next()
	if !w.deeper() {
		return value{}
	}
	comma := w.noComma
	w.noComma = false
	var index, last value
	slice := false
	parts := 0
	if !w.is(":") {
		index = w.expression(0)
	}
	for w.take(":") { // a[1:5:2]
		slice = true
		if parts++; w.is(":") || w.is("]") {
			if parts == 2 {
				last = value{}
			}
			continue
		}
		start := w.token.start
		if n := w.expression(0); parts == 1 {
			last = n
		} else if n.kind == isNumber && n.number == -1 && index.kind == isUnknown && last.kind == isUnknown {
			w.depth--
			w.noComma = comma
			w.close("]")
			return turned(v)
		} else {
			v = value{shut: v.how != 0}
		}
		if w.token.start == start {
			break
		}
	}
	w.depth--
	w.noComma = comma
	w.close("]")
	if slice {
		return part(v, index, last)
	}
	if index.kind == isText && index.known && index.how != 0 && w.of == "JavaScript" && len(index.text) < 100 {
		w.fold(open, w.before, ".", index)
	}
	switch {
	case index.kind == isText && index.known:
		return w.memberOf(v, string(index.text), index.how, open)
	case index.kind == isNumber:
		return item(v, index.number)
	case index.kind == isList && (v.kind == isText || v.kind == isList):
		out := value{kind: isList, at: v.at, how: v.how | Pieces}
		for _, i := range index.list {
			if i.kind != isNumber || !w.r.spend(8) {
				return value{shut: v.how != 0}
			}
			out.list = append(out.list, item(v, i.number))
		}
		return out
	}
	return value{shut: v.shut || v.how != 0}
}

// close goes behind a closing bracket. If there is something else before it, that is left out.
func (w *walker) close(end string) {
	for w.token.kind != atEnd && !w.is(end) {
		if w.token.kind == newLine && w.of == "Python" || w.is(")") || w.is("]") || w.is("}") || w.is(";") {
			return
		}
		start := w.token.start
		w.expression(0)
		if w.token.start == start {
			w.next()
		}
	}
	w.take(end)
}

// first reads the start of a value.
func (w *walker) first() value {
	t := w.token
	switch t.kind {
	case text, mixed:
		v := w.quotedText()
		for w.of == "Python" && (w.token.kind == text || w.token.kind == mixed) && !w.r.stopped() { // "a" "b"
			at := w.token.start
			v = w.calculate(v, "+", w.quotedText(), [3]int{t.start, at, w.before})
		}
		return v
	case number:
		w.next()
		if t.word == "" {
			return value{}
		}
		return value{kind: isNumber, known: true, number: t.number, at: t.start}
	case variable:
		w.next()
		return w.variable(t)
	case word:
		return w.nameOrCommand(t)
	case option:
		w.next()
		if t.word == "join" || t.word == "split" {
			v := w.expression(13)
			if t.word == "join" {
				return w.join(v, nil)
			}
			return value{shut: v.shut || v.how != 0}
		}
		w.expression(13)
		return value{}
	case sign:
		return w.bracket(t)
	}
	return value{}
}

// quotedText reads one text in quotes.
func (w *walker) quotedText() value {
	t := w.token
	if w.next(); t.kind == mixed {
		return w.mix(t)
	}
	v := textOf(t.text, t.start)
	if v.how = t.how; v.how == 0 {
		v.plain = t.text
	}
	return v
}

func (w *walker) variable(t token) value {
	if t.word == "_" && w.input != nil {
		return *w.input
	}
	name := strings.TrimPrefix(strings.TrimPrefix(t.word, "script:"), "global:")
	if v := w.find(name); v != nil {
		return w.readVariable(v, t.start)
	}
	if s := usual[name]; s != "" {
		return textOf([]byte(s), t.start)
	}
	return value{}
}

// usual are variables of Windows that are the same on nearly every computer. Single letters of them make a new word.
var usual = map[string]string{
	"env:comspec": `C:\WINDOWS\system32\cmd.exe`, "shellid": "Microsoft.PowerShell", "verbosepreference": "SilentlyContinue",
	"pshome": `C:\Windows\System32\WindowsPowerShell\v1.0`, "env:public": `C:\Users\Public`, "env:windir": `C:\WINDOWS`,
}

func (w *walker) readVariable(v *known, at int) value {
	v.reads++
	got := v.value
	got.from, got.own = v, false
	if got.at == 0 {
		got.at = at
	}
	return got
}

func (w *walker) nameOrCommand(t token) value {
	if w.of == "PowerShell" {
		return w.command()
	}
	w.next()
	if w.of == "JavaScript" {
		switch {
		case t.word == "function":
			return w.function()
		case w.is("=>"):
			return w.arrow([]string{t.word})
		case t.word == "class":
			return value{}
		}
	}
	if t.word == "lambda" && w.of == "Python" {
		var names []string
		for w.token.kind != atEnd && w.token.kind != newLine && !w.is(":") {
			if w.token.kind == word {
				names = append(names, w.token.word)
			}
			w.next()
		}
		return w.arrow(names)
	}
	if v := w.find(t.word); v != nil {
		return w.readVariable(v, t.start)
	}
	if skipped[w.of][t.word] {
		for w.token.kind == word && skipped[w.of][w.token.word] && w.find(w.token.word) == nil {
			w.next()
		}
		if w.depth >= maxDepth {
			return value{}
		}
		w.depth++
		defer func() { w.depth-- }()
		return w.one()
	}
	return value{kind: isName, text: []byte(strings.ToLower(t.word)), how: t.how, at: t.start}
}

// function reads function a(b, c) { ... }.
func (w *walker) function() value {
	w.take("*")
	name := ""
	if w.token.kind == word {
		name = w.token.word
		w.next()
	}
	if !w.is("(") || !w.deeper() {
		return value{}
	}
	start := w.token.start
	w.next()
	w.statementsQuietly(")")
	names := namesIn(w.code[start:w.token.start])
	w.take(")")
	v := w.body(names)
	w.depth--
	if name != "" {
		w.assign(name, v)
	}
	return v
}

func (w *walker) statementsQuietly(end string) {
	w.quiet++
	w.statements(end)
	w.quiet--
}

// arrow reads what comes after b in b => c, or in lambda b: c.
func (w *walker) arrow(names []string) value {
	w.next()
	return w.body(names)
}

// body reads the code of a function once, without knowing its values.
func (w *walker) body(names []string) value {
	start := w.token.start
	b := &block{names: names, statements: w.is("{") && w.of != "Python"}
	top := scope{names: map[string]*known{}, indent: -1}
	if n := len(w.scopes); w.of == "Python" {
		top.indent = w.scopes[n-1].indent
	}
	for _, n := range names {
		top.names[n] = &known{}
	}
	if len(w.scopes) >= maxScopes {
		return value{}
	}
	w.scopes = append(w.scopes, top)
	n := len(w.scopes)
	loops := w.loops
	w.loops = nil
	if b.statements {
		w.braces()
	} else {
		w.expression(0)
	}
	w.loops = loops
	w.scopes = w.scopes[:n-1]
	b.code = w.code[start:max(start, w.before)]
	return value{kind: isBlock, block: b, at: start}
}

// namesIn gives the names of (a, b).
func namesIn(code []byte) []string {
	if len(code) > 200 || bytes.ContainsAny(code, "{[=") {
		return nil
	}
	return strings.FieldsFunc(string(code), func(r rune) bool { return strings.ContainsRune("(), \t\r\n.", r) })
}

// bracket reads a value that starts with a sign.
func (w *walker) bracket(t token) value {
	switch t.word {
	case "(", "$(", "@(", "[", "{", "@{":
	case "-", "+", "~", "!", ",", "*", "**", "...", "++", "--", "&", ".":
		return w.unary(t)
	default:
		return value{} // the one who called this goes on
	}
	w.next()
	if !w.deeper() {
		return value{}
	}
	comma := w.noComma
	w.noComma = false
	defer func() { w.depth--; w.noComma = comma }()
	switch {
	case t.word == "@{":
		w.statements("}")
		w.take("}")
		return value{}
	case t.word == "{" && w.of == "PowerShell":
		start, input := w.token.start, w.input
		w.input = &value{}
		w.statements("}")
		w.input = input
		b := &block{code: w.code[start:max(start, w.token.start)], statements: true}
		w.take("}")
		return value{kind: isBlock, block: b, at: t.start}
	case t.word == "{":
		w.statements("}")
		w.take("}")
		return value{}
	case t.word == "[" && w.of == "PowerShell":
		return w.cast()
	case t.word == "[":
		v := w.items("]", t.start)
		return v
	case w.of == "PowerShell":
		var v value
		for w.token.kind == newLine {
			w.next()
		}
		if t.word == "(" && !(w.token.kind == word && skipped["PowerShell"][w.token.word]) {
			v = w.pipeline()
		}
		if !w.is(")") {
			v = w.statements(")")
		}
		w.take(")")
		v.from = nil
		if t.word == "@(" && v.kind != isList && v.kind != isUnknown {
			v = value{kind: isList, list: []value{v}, at: v.at, how: v.how}
		}
		return v
	case w.of == "Python":
		v := w.items(")", t.start)
		if v.kind == isList && len(v.list) == 1 && w.single {
			v = v.list[0]
		}
		return v
	}
	v := w.values()
	if !w.is(")") {
		v = w.statements(")")
	}
	w.take(")")
	if w.is("=>") {
		return w.arrow(namesIn(w.code[t.start:w.before]))
	}
	return v
}

// items reads the values of a list until its end. In Python, it can also be [a for b in c].
func (w *walker) items(end string, at int) value {
	out := value{kind: isList, known: true, at: at}
	w.single = true
	single := true
	for w.token.kind != atEnd && !w.is(end) {
		start := w.token.start
		if w.take(",") {
			single = false
			continue
		}
		v := w.expression(0)
		if w.of == "Python" && w.token.kind == word && w.token.word == "for" {
			v = w.comprehension(start, v)
			w.close(end)
			w.single = false
			return v
		}
		out.list = append(out.list, v)
		if w.token.start == start || !w.is(",") && !w.is(end) {
			if w.is(")") || w.is("]") || w.is("}") || w.is(";") {
				break
			}
			if w.token.start == start {
				w.next()
			}
		}
	}
	w.take(end)
	w.single = single
	return out
}

// comprehension reads for b in c after the value a, and calculates a again for each b.
func (w *walker) comprehension(start int, first value) value {
	end := w.token.start
	w.next()
	var names []string
	for w.token.kind != atEnd && !(w.token.kind == word && w.token.word == "in") && len(names) < 10 {
		if w.token.kind == word {
			names = append(names, w.token.word)
		}
		w.next()
	}
	w.next()
	from := w.expression(2)
	if w.token.kind == word { // if, or a second for
		return value{shut: from.shut || from.how != 0 || first.shut}
	}
	return w.each(&block{code: w.code[start:end], names: names}, from)
}

// unary reads what comes after a sign like "-".
func (w *walker) unary(t token) value {
	w.next()
	if w.depth >= maxDepth {
		return value{} // a row of signs, like a line of stars, and nothing that somebody hides
	}
	w.depth++
	defer func() { w.depth-- }()
	switch {
	case t.word == "&" || t.word == "." && w.of == "PowerShell":
		return w.callOperator(t)
	case t.word == ",":
		v := w.expression(15)
		return value{kind: isList, list: []value{v}, at: v.at, how: v.how}
	case t.word == "+" && w.of == "JavaScript":
		v := w.one()
		return toNumber(v)
	}
	v := w.one()
	if v.kind == isNumber {
		switch t.word {
		case "-":
			v.number = -v.number
		case "~":
			v.number = ^v.number
		}
		v.from = nil
		return v
	}
	if t.word == "*" || t.word == "..." {
		return v
	}
	return value{shut: v.shut}
}

// mix reads a text with values in it, like "a $b" or `a ${b}`.
func (w *walker) mix(t token) value {
	out := value{kind: isText, known: true, at: t.start, own: true}
	s := t.text
	from := 0
	add := func(piece []byte) {
		plain := piece
		if w.of == "PowerShell" && bytes.IndexByte(piece, '`') >= 0 {
			var how How
			if piece, how = withoutTicks(piece); how == 0 {
				plain = piece
			}
			out.how |= how
		} else if w.of == "PowerShell" && bytes.Contains(piece, []byte(`""`)) {
			piece = bytes.ReplaceAll(piece, []byte(`""`), []byte(`"`))
			plain = piece
		} else if w.of == "JavaScript" && bytes.IndexByte(piece, '\\') >= 0 {
			var how How
			if piece, how = unescaped(piece, w.of); how == 0 {
				plain = piece
			}
			out.how |= how
		}
		out.text = append(out.text, piece...)
		if len(piece) > 0 {
			out.plain = append(append(out.plain, plain...), seam)
		}
	}
	simple := true
	for i := 0; i < len(s); i++ {
		start, end, code := i, 0, [2]int{}
		switch {
		case w.of == "PowerShell" && s[i] == '`':
			i++
			continue
		case w.of == "JavaScript" && s[i] == '\\':
			i++
			continue
		case w.of == "Python" && s[i] == '{':
			if i+1 < len(s) && s[i+1] == '{' {
				i++
				continue
			}
			n := bytes.IndexByte(s[i:], '}')
			if n < 0 {
				i = len(s)
				continue
			}
			end, code = i+n+1, [2]int{i + 1, i + n}
		case w.of != "Python" && s[i] == '$' && i+1 < len(s) && (s[i+1] == '{' || w.of == "PowerShell" && s[i+1] == '('):
			n := closing(s[i+1:])
			end, code = i+1+n, [2]int{i + 2, i + n}
			if w.of == "PowerShell" && s[i+1] == '{' {
				code[0] = i
				code[1] = end
			}
		case w.of == "PowerShell" && s[i] == '$' && i+1 < len(s) && isLetter(s[i+1]):
			end = i + 1
			for end < len(s) && (isLetter(s[end]) || isDigit(s[end]) || s[end] == ':' && end+1 < len(s) && isLetter(s[end+1])) {
				end++
			}
			code = [2]int{i, end}
		default:
			continue
		}
		simple = false
		add(s[from:start])
		v := value{}
		if code[1] > code[0] && w.r.spend(code[1]-code[0]) && w.deeper() {
			v = w.readPart(s[code[0]:code[1]])
			w.depth--
		}
		switch {
		case v.kind == isNumber:
			out.text = strconv.AppendInt(out.text, v.number, 10)
		case v.kind == isText && w.r.spend(len(v.text)):
			out.text = append(out.text, v.text...)
			out.plain = append(append(out.plain, v.plain...), seam)
			out.how |= v.how | Pieces
			out.known = out.known && v.known
			out.open = v.open
		default:
			out.text = append(out.text, s[start:end]...)
			out.plain = append(append(out.plain, s[start:end]...), seam)
			out.known, out.open = false, true
			out.shut = out.shut || v.shut
		}
		from, i = end, end-1
	}
	if simple {
		out.text, out.own = nil, false
	}
	out.open = out.open && from == len(s)
	if add(s[from:]); simple && out.how == 0 {
		out.text, out.plain = s, s
		if w.of == "PowerShell" {
			out.text = bytes.ReplaceAll(s, []byte(`""`), []byte(`"`))
		}
	}
	return out
}

// readPart reads the code in a text, as if it stood alone.
func (w *walker) readPart(code []byte) value {
	p := &page{r: w.r, job: w.job, quiet: 1}
	p.code = code
	in := &walker{page: p, state: state{until: len(code)}, scopes: w.scopes, depth: w.depth, input: w.input, loops: w.loops}
	in.next()
	v := in.statements("")
	v.at, v.from = 0, nil
	return v
}

// closing gives how long a part like {a} or (a) is.
func closing(s []byte) int {
	open, end := s[0], byte('}')
	if open == '(' {
		end = ')'
	}
	n := 0
	for i, c := range s {
		switch c {
		case open:
			n++
		case end:
			if n--; n == 0 {
				return i + 1
			}
		}
	}
	return len(s)
}

// withoutTicks replaces `n and the like in a text of PowerShell, and leaves out a backtick that does nothing.
func withoutTicks(s []byte) ([]byte, How) {
	out := make([]byte, 0, len(s))
	var how How
	for i := 0; i < len(s); i++ {
		if s[i] != '`' || i+1 == len(s) {
			if s[i] == '"' && i+1 < len(s) && s[i+1] == '"' {
				i++
			}
			out = append(out, s[i])
			continue
		}
		i++
		switch c := s[i]; c {
		case 'n':
			out = append(out, '\n')
		case 't':
			out = append(out, '\t')
		case 'r':
			out = append(out, '\r')
		case '0', 'a', 'b', 'f', 'v':
			out = append(out, ' ')
		default:
			if isLetter(c) {
				how = Pieces
			}
			out = append(out, c)
		}
	}
	return out, how
}
