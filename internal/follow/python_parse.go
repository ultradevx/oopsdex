package follow

// pythonParser makes a tree from the tokens of a file.
type pythonParser struct {
	tokens []token
	i      int
	depth  int
	lost   bool // something wasn't readable, so nothing about the file is sure
	names  *names
	loops  []*loopNode // the loops of this function around this place
}

// parsePython gives false if it can't read the code.
func parsePython(code []byte) (body []any, file *names, ok bool) {
	tokens, ok := tokenizePython(code)
	if !ok {
		return nil, nil, false
	}
	p := &pythonParser{tokens: tokens, names: &names{kind: ofFile}}
	file = p.names
	for !p.lost && p.i < len(tokens) {
		body = append(body, p.statement()...)
	}
	return body, file, !p.lost
}

// fail stops everything: at gives only the end from now on.
func (p *pythonParser) fail() { p.lost, p.i = true, len(p.tokens) }

func (p *pythonParser) enter() bool {
	if p.depth++; p.depth > maxDepth {
		p.fail()
	}
	return !p.lost
}

func (p *pythonParser) leave() { p.depth-- }

func (p *pythonParser) at(i int) token {
	if i < 0 || i >= len(p.tokens) {
		return token{pair: -1}
	}
	return p.tokens[i]
}

// is reports whether the next token is this word or sign, and not a text.
func (p *pythonParser) is(s string) bool {
	t := p.at(p.i)
	return t.text == s && (t.kind == sign || t.kind == name)
}

// take goes on if the next token is this one.
func (p *pythonParser) take(s string) bool {
	if p.is(s) {
		p.i++
		return true
	}
	return false
}

func (p *pythonParser) need(s string) {
	if !p.take(s) {
		p.fail()
	}
}

// pythonWords can't be the name of a variable.
var pythonWords = words("False None True and as assert async await break class continue def del elif else except finally for from " +
	"global if import in is lambda nonlocal not or pass raise return try while with yield")

// word reads a name.
func (p *pythonParser) word() string {
	t := p.at(p.i)
	if t.kind != name || pythonWords[t.text] {
		p.fail()
		return ""
	}
	p.i++
	return t.text
}

// bind returns the variable that gets a value here.
func (p *pythonParser) bind(word string) *pythonVariable {
	at := p.names
	if ofFile, ok := at.outside[word]; ok {
		at = at.outer(word, ofFile)
	}
	p.changes(word)
	return at.bind(word)
}

// changes tells the loop around this place that a variable, or what is in it, changes.
func (p *pythonParser) changes(word string) {
	if len(p.loops) > 0 {
		loop := p.loops[len(p.loops)-1]
		loop.changes = append(loop.changes, word)
	}
}

func (n *names) bind(word string) *pythonVariable {
	v := n.vars[word]
	if v == nil {
		if n.vars == nil {
			n.vars = map[string]*pythonVariable{}
		}
		v = &pythonVariable{home: n}
		n.vars[word] = v
	}
	v.places++
	v.imports = n.imports
	return v
}

// outer returns whose variable it is after global or nonlocal.
func (n *names) outer(word string, isFile bool) *names {
	var nearest *names
	for n.parent != nil {
		if n = n.parent; n.kind == ofFunction && !isFile {
			if n.vars[word] != nil {
				return n
			}
			if nearest == nil {
				nearest = n
			}
		}
	}
	if nearest != nil {
		return nearest
	}
	return n
}

// block reads the statements after a ":".
func (p *pythonParser) block() []any {
	p.need(":")
	if !p.enter() {
		return nil
	}
	defer p.leave()
	if !p.take(newline) {
		return p.line()
	}
	var body []any
	if !p.take(indent) {
		return nil // there was only a comment, like """a"""
	}
	for !p.lost && !p.take(dedent) {
		body = append(body, p.statement()...)
	}
	return body
}

// line reads statements up to the end of the line, with ";" between them.
func (p *pythonParser) line() []any {
	var list []any
	for !p.lost {
		if s := p.simple(); s != nil {
			list = append(list, s)
		}
		if p.take(newline) || p.take(";") && p.take(newline) {
			break
		}
		if p.at(p.i-1).text != ";" {
			p.fail()
		}
	}
	return list
}

func (p *pythonParser) statement() []any {
	t, next := p.at(p.i), p.at(p.i+1)
	if t.kind == sign && t.text == "@" {
		return []any{p.decorated()}
	}
	if t.kind != name {
		return p.line()
	}
	switch t.text {
	case "async":
		if next.text != "def" && next.text != "for" && next.text != "with" {
			p.fail()
			return nil
		}
		p.i++
		return p.statement()
	case "if":
		return []any{p.condition()}
	case "while":
		p.i++
		loop := p.startLoop()
		loop.when = p.expression()
		p.endLoop(loop)
		return []any{loop}
	case "for":
		p.i++
		loop := p.startLoop()
		loop.target = p.targets()
		p.need("in")
		loop.in = p.values()
		p.endLoop(loop)
		return []any{loop}
	case "try":
		return []any{p.try()}
	case "with":
		return []any{p.with()}
	case "def":
		return []any{p.function(nil)}
	case "class":
		return []any{p.class(nil)}
	case "match":
		if p.isMatch() {
			return []any{p.match()}
		}
	}
	return p.line()
}

func (p *pythonParser) condition() any {
	s := &ifNode{}
	for !p.lost {
		p.i++ // if or elif
		s.conditions = append(s.conditions, p.expression())
		s.bodies = append(s.bodies, p.block())
		if !p.is("elif") {
			break
		}
	}
	if p.take("else") {
		s.conditions = append(s.conditions, nil)
		s.bodies = append(s.bodies, p.block())
	}
	return s
}

func (p *pythonParser) startLoop() *loopNode {
	loop := &loopNode{}
	if len(p.loops) > 0 {
		around := p.loops[len(p.loops)-1]
		around.inner = append(around.inner, loop)
	}
	p.loops = append(p.loops, loop)
	return loop
}

func (p *pythonParser) endLoop(loop *loopNode) {
	loop.body = p.block()
	p.loops = p.loops[:len(p.loops)-1]
	if p.take("else") {
		loop.otherwise = p.block()
	}
}

func (p *pythonParser) try() any {
	p.i++
	s := &tryNode{body: p.block()}
	for p.take("except") {
		p.take("*")
		var body []any
		if !p.is(":") {
			body = append(body, p.expression())
			if p.take("as") || p.is(",") && p.at(p.i+1).kind == name && p.at(p.i+2).text == ":" && p.take(",") {
				body = append(body, &assignNode{targets: []any{p.target(&nameNode{word: p.word()})}})
			}
			for p.take(",") {
				body = append(body, p.expression())
			}
		}
		s.handlers = append(s.handlers, append(body, p.block()...))
	}
	if p.take("else") {
		s.otherwise = p.block()
	}
	if p.take("finally") {
		s.finally = p.block()
	}
	return s
}

func (p *pythonParser) with() any {
	p.i++
	s := &withNode{}
	inside := false // with (a as b, c as d):
	if open := p.at(p.i); open.text == "(" && open.kind == sign && p.at(open.pair+1).text == ":" {
		for j := p.i + 1; j < open.pair && !inside; j++ {
			if t := p.at(j); t.pair > j {
				j = t.pair
			} else {
				inside = t.kind == name && t.text == "as"
			}
		}
	}
	if inside {
		p.i++
	}
	for !p.lost && !p.is(")") {
		v := p.expression()
		if p.take("as") {
			v = &assignNode{targets: []any{p.target(p.sum(0))}, value: v}
		}
		s.items = append(s.items, v)
		if !p.take(",") {
			break
		}
	}
	if inside {
		p.need(")")
	}
	s.body = p.block()
	return s
}

func (p *pythonParser) decorated() any {
	var decorators []any
	for p.take("@") {
		decorators = append(decorators, p.expression())
		p.need(newline)
	}
	p.take("async")
	switch {
	case p.is("def"):
		return p.function(decorators)
	case p.is("class"):
		return p.class(decorators)
	}
	p.fail()
	return nil
}

// newNames starts a function or a class. What it returns ends it.
func (p *pythonParser) newNames(kind namesKind) (*names, func()) {
	before, loops := p.names, p.loops
	p.names, p.loops = &names{parent: before, kind: kind}, nil
	return p.names, func() { p.names, p.loops = before, loops }
}

// skipTypes goes behind the [T] of def a[T](b).
func (p *pythonParser) skipTypes() {
	if p.is("[") {
		p.i = p.at(p.i).pair + 1
	}
}

func (p *pythonParser) function(decorators []any) any {
	p.i++
	f := &functionNode{variable: p.bind(p.word()), decorators: decorators}
	p.skipTypes()
	p.need("(")
	f.parameters = p.parameters(")")
	if p.take("->") {
		p.expression()
	}
	inside, done := p.newNames(ofFunction)
	f.names = inside
	p.bindParameters(f)
	f.body = p.block()
	done()
	return f
}

// parameters reads a, *b, c: d = e up to this sign.
func (p *pythonParser) parameters(last string) []parameter {
	var list []parameter
	for !p.lost && !p.take(last) {
		if !p.take("/") {
			a := parameter{many: p.take("*") || p.take("**"), line: p.at(p.i).line}
			if !a.many || !p.is(",") {
				a.word = p.word()
				if last == ")" && p.take(":") {
					if a.many {
						p.take("*")
					}
					a.kind = p.expression()
				}
				if p.take("=") {
					a.standard = p.expression()
				}
				list = append(list, a)
			}
		}
		if !p.take(",") && !p.is(last) {
			p.fail()
		}
	}
	return list
}

func (p *pythonParser) bindParameters(f *functionNode) {
	for i := range f.parameters {
		f.parameters[i].variable = p.names.bind(f.parameters[i].word)
	}
}

func (p *pythonParser) class(decorators []any) any {
	p.i++
	c := &classNode{variable: p.bind(p.word()), values: decorators}
	p.skipTypes()
	if p.take("(") {
		for _, a := range p.arguments() {
			c.values = append(c.values, a.value)
		}
	}
	inside, done := p.newNames(ofClass)
	c.names = inside
	c.body = p.block()
	done()
	return c
}

// isMatch reports whether the word match starts a statement here. It can be a variable too.
func (p *pythonParser) isMatch() bool {
	for i := p.i + 1; i < len(p.tokens); i++ {
		switch t := p.at(i); {
		case t.kind == sign && t.text == newline:
			return p.at(i-1).text == ":" && p.at(i+1).text == indent && p.at(i+2).text == "case"
		case t.pair > i:
			i = t.pair
		}
	}
	return false
}

func (p *pythonParser) match() any {
	p.i++
	s := &matchNode{value: p.values()}
	p.need(":")
	p.need(newline)
	p.need(indent)
	for !p.lost && !p.take(dedent) {
		p.need("case")
		s.all = p.is("_") && p.at(p.i+1).text == ":"
		stop := p.i
		for t := p.at(stop); t.kind != end && t.text != newline && t.text != ":" && t.text != "if"; t = p.at(stop) {
			stop = max(stop, t.pair) + 1
		}
		// A name alone gets the value, or a part of it.
		var got []*targetNode
		for ; p.i < stop; p.i++ {
			t, before, next := p.at(p.i), p.at(p.i-1).text, p.at(p.i+1).text
			if t.kind == name && !pythonWords[t.text] && t.text != "_" && before != "." && next != "." && next != "(" && next != "=" {
				got = append(got, &targetNode{p.bind(t.text), t.text})
			}
		}
		s.targets = append(s.targets, got)
		var body []any
		if p.take("if") {
			body = append(body, &checkNode{p.expression()})
		}
		s.bodies = append(s.bodies, append(body, p.block()...))
	}
	return s
}

// changesOfPython are the signs that give a variable a new value made of its old one.
var changesOfPython = map[string]bool{"+=": true, "-=": true, "*=": true, "/=": true, "//=": true, "%=": true, "**=": true, "@=": true,
	"&=": true, "|=": true, "^=": true, "<<=": true, ">>=": true}

// simple reads a statement without a block.
func (p *pythonParser) simple() any {
	t, next := p.at(p.i), p.at(p.i+1)
	if t.kind == name {
		switch t.text {
		case "pass":
			p.i++
			return nil
		case "break", "continue":
			p.i++
			if len(p.loops) > 0 {
				p.loops[len(p.loops)-1].jumps = true
			}
			return nil
		case "return", "raise":
			p.i++
			s := &returnNode{}
			if !p.endsValue() {
				s.value = p.values()
			}
			if p.take("from") {
				p.expression()
			}
			return s
		case "assert":
			p.i++
			s := &checkNode{p.expression()}
			if p.take(",") {
				p.expression()
			}
			return s
		case "del":
			p.i++
			p.values()
			return nil
		case "global", "nonlocal":
			p.i++
			for {
				if p.names.outside == nil {
					p.names.outside = map[string]bool{}
				}
				p.names.outside[p.word()] = t.text == "global"
				if !p.take(",") {
					return nil
				}
			}
		case "import", "from":
			return p.importing()
		case "type":
			if next.kind == name && !pythonWords[next.text] { // type A = str
				for !p.lost && !p.is(newline) && !p.is(";") {
					p.i++
				}
				return nil
			}
		case "print", "exec":
			if next.kind == text || next.kind == template || next.kind == number || next.kind == name && !pythonWords[next.text] {
				p.i++ // of Python 2
			}
		}
	}
	v := p.values()
	switch t := p.at(p.i); {
	case t.kind != sign:
		return v
	case t.text == ":": // a: str = b
		p.i++
		p.expression()
		target := p.target(v)
		if !p.take("=") {
			return &assignNode{targets: []any{target}}
		}
		return &assignNode{targets: []any{target}, value: p.values()}
	case t.text == "=":
		s := &assignNode{}
		for p.take("=") {
			s.targets = append(s.targets, p.target(v))
			v = p.values()
		}
		s.value = v
		return s
	case changesOfPython[t.text]:
		p.i++
		if old, ok := v.(*nameNode); ok {
			old.alone = false
		}
		return &changeNode{target: p.target(v), old: v, sign: t, value: p.values()}
	}
	return v
}

func (p *pythonParser) importing() any {
	s := &assignNode{}
	isFrom := p.is("from")
	p.i++
	if isFrom {
		for !p.lost && !p.take("import") {
			if !p.take(".") && !p.take("...") {
				p.word()
			}
		}
		if p.take("*") {
			p.names.imports++
			return nil
		}
		p.take("(")
	}
	for !p.lost {
		word := p.word()
		for p.take(".") {
			p.word()
		}
		if p.take("as") {
			word = p.word()
		}
		s.targets = append(s.targets, &targetNode{p.bind(word), word})
		if !p.take(",") || p.is(")") {
			break
		}
	}
	if isFrom {
		p.take(")")
	}
	return s
}

// target makes the place that gets a value from what was read as a value.
func (p *pythonParser) target(v any) any {
	switch v := v.(type) {
	case *nameNode:
		return &targetNode{p.bind(v.word), v.word}
	case *starNode:
		return &starNode{p.target(v.value)}
	case *listNode:
		if v.keys == nil && v.sign != "{" {
			list := &listNode{sign: v.sign}
			for _, item := range v.items {
				list.items = append(list.items, p.target(item))
			}
			return list
		}
	case *chainNode:
		if v.links[len(v.links)-1].kind != call {
			if base, ok := v.base.(*nameNode); ok {
				p.changes(base.word)
			}
			return v
		}
	}
	p.fail()
	return nil
}

// targets reads what is between for and in.
func (p *pythonParser) targets() any {
	first := p.star(func() any { return p.sum(0) })
	if !p.is(",") {
		return p.target(first)
	}
	list := &listNode{items: []any{first}}
	for p.take(",") && !p.is("in") {
		list.items = append(list.items, p.star(func() any { return p.sum(0) }))
	}
	return p.target(list)
}

// star reads *a, or another value.
func (p *pythonParser) star(read func() any) any {
	if p.take("*") {
		return &starNode{p.sum(0)}
	}
	return read()
}

// endsValue reports whether no value can start here.
func (p *pythonParser) endsValue() bool {
	t := p.at(p.i)
	switch t.text {
	case newline, ";", ")", "]", "}", "=", ":":
		return t.kind == sign
	}
	return t.kind == end
}

// values reads a or a, b.
func (p *pythonParser) values() any {
	if p.is("yield") {
		p.i++
		p.take("from")
		if p.endsValue() {
			return &waitNode{}
		}
		return &waitNode{p.values()}
	}
	first := p.star(p.expression)
	if !p.is(",") {
		return first
	}
	list := &listNode{items: []any{first}}
	for p.take(",") && !p.endsValue() {
		list.items = append(list.items, p.star(p.expression))
	}
	return list
}

// expression reads one value.
func (p *pythonParser) expression() any {
	if !p.enter() {
		return nil
	}
	defer p.leave()
	if p.is("lambda") {
		f := &functionNode{}
		p.i++
		f.parameters = p.parameters(":")
		inside, done := p.newNames(ofFunction)
		f.names = inside
		p.bindParameters(f)
		f.value = p.expression()
		done()
		return f
	}
	v := p.either("or")
	if p.take("if") {
		when := p.either("or")
		p.need("else")
		return &chooseNode{v, when, p.expression()}
	}
	if word, ok := v.(*nameNode); ok && p.take(":=") {
		// In [a := b for c in d], the a belongs to the function around the list.
		target := &targetNode{p.bind(word.word), word.word}
		return &namedNode{target, p.expression()}
	}
	return v
}

// either reads a or b, or a and b.
func (p *pythonParser) either(word string) any {
	read := p.not
	if word == "or" {
		read = func() any { return p.either("and") }
	}
	first := read()
	if !p.is(word) {
		return first
	}
	list := &eitherNode{[]any{first}}
	for p.take(word) {
		list.values = append(list.values, read())
	}
	return list
}

func (p *pythonParser) not() any {
	if !p.take("not") {
		return p.compare()
	}
	if !p.enter() {
		return nil
	}
	defer p.leave()
	return &notNode{p.not()}
}

func (p *pythonParser) compare() any {
	first := p.sum(0)
	var list *compareNode
	for !p.lost {
		t := p.at(p.i)
		switch t.text {
		case "==", "!=", "<", ">", "<=", ">=", "<>", "in":
		case "is":
			if p.at(p.i+1).text == "not" {
				p.i++
			}
		case "not":
			if p.at(p.i+1).text != "in" {
				p.fail()
			}
			p.i++
		default:
			t.text = ""
		}
		if t.text == "" || t.kind != sign && t.kind != name {
			break
		}
		p.i++
		if list == nil {
			list = &compareNode{values: []any{first}}
		}
		list.signs = append(list.signs, t.text)
		list.values = append(list.values, p.sum(0))
	}
	if list == nil {
		return first
	}
	return list
}

// levels are the signs between two values. A later level is read first, like * before +.
var levels = []map[string]bool{words("|"), words("^"), words("&"), words("<< >>"), words("+ -"), words("* / // % @")}

func (p *pythonParser) sum(level int) any {
	if level == len(levels) {
		return p.minus()
	}
	first := p.sum(level + 1)
	var list *sumNode
	for !p.lost {
		t := p.at(p.i)
		if t.kind != sign || !levels[level][t.text] {
			break
		}
		p.i++
		if list == nil {
			list = &sumNode{values: []any{first}}
		}
		list.signs = append(list.signs, t)
		list.values = append(list.values, p.sum(level+1))
	}
	if list == nil {
		return first
	}
	return list
}

func (p *pythonParser) minus() any {
	if !p.enter() {
		return nil
	}
	defer p.leave()
	if p.take("-") || p.take("+") || p.take("~") {
		return &minusNode{p.minus()}
	}
	p.take("await")
	v := p.chain()
	if t := p.at(p.i); p.take("**") {
		return &sumNode{values: []any{v, p.minus()}, signs: []token{t}}
	}
	return v
}

// chain reads a value and what belongs to it: .b, [c] and (d).
func (p *pythonParser) chain() any {
	base := p.one()
	var links []link
	for !p.lost {
		l := link{line: p.at(p.i).line}
		switch {
		case p.take("."):
			l.line = p.at(p.i).line
			l.word = p.word()
		case p.is("["):
			l.kind = element
			p.i++
			l.value = p.index()
		case p.take("("):
			l.kind = call
			l.args = p.arguments()
			if base, ok := base.(*nameNode); ok && len(links) == 1 && addsToList[links[0].word] {
				p.changes(base.word)
			}
		default:
			if links == nil {
				return base
			}
			return &chainNode{base, links}
		}
		links = append(links, l)
	}
	return base
}

// index reads what is in a[b] or a[b:c, d].
func (p *pythonParser) index() any {
	list := &listNode{sign: "["}
	for !p.lost && !p.take("]") {
		if !p.take(":") && !p.take(",") {
			list.items = append(list.items, p.star(p.expression))
			if !p.is(":") && !p.is(",") && !p.is("]") {
				p.fail()
			}
		}
	}
	if len(list.items) == 1 {
		return list.items[0]
	}
	return list
}

// arguments reads a, *b, c=d) of a call.
func (p *pythonParser) arguments() []argument {
	var list []argument
	for !p.lost && !p.take(")") {
		var a argument
		t := p.at(p.i)
		switch {
		case p.take("*") || p.take("**"):
			a.name = t.text
			a.value = p.expression()
		case t.kind == name && p.at(p.i+1).kind == sign && p.at(p.i+1).text == "=":
			a.name = p.word()
			p.i++
			a.value = p.expression()
		default:
			a.value = p.each(nil, p.expression())
		}
		list = append(list, a)
		if !p.take(",") && !p.is(")") {
			p.fail()
		}
	}
	return list
}

// each reads the rest of [a for b in c if d]. Without a for, it returns only the value.
func (p *pythonParser) each(key, value any) any {
	if !p.is("for") && !p.is("async") {
		return value
	}
	before := p.names
	list := &eachNode{key: key, value: value, names: &names{parent: before, kind: ofList}}
	for !p.lost && (p.is("for") || p.is("async")) {
		p.take("async")
		p.need("for")
		p.names = list.names
		l := eachLoop{target: p.targets()}
		p.names = before
		p.need("in")
		l.in = p.either("or")
		for p.take("if") {
			l.conditions = append(l.conditions, p.either("or"))
		}
		list.loops = append(list.loops, l)
	}
	return list
}

// one reads a value without what is behind it.
func (p *pythonParser) one() any {
	t := p.at(p.i)
	switch t.kind {
	case number:
		p.i++
		return constNode{}
	case text, template:
		return p.text()
	case name:
		switch t.text {
		case "True", "False", "None":
			p.i++
			return constNode{}
		}
		v := &nameNode{line: t.line, alone: p.isGiven(p.i)}
		v.word = p.word()
		return v
	case sign:
		switch t.text {
		case "...":
			p.i++
			return constNode{}
		case "(", "[", "{":
			p.i++
			return p.list(t.text)
		}
	}
	p.fail()
	return nil
}

// isGiven reports whether the variable at i stands alone, like in fill(a) or b = a. In a.b, a + b
// and for b in a, its content stays the same.
func (p *pythonParser) isGiven(i int) bool {
	before, after := p.at(i-1), p.at(i+1)
	switch before.text {
	case "+", "%", "==", "!=", "<", ">", "<=", ">=", "${", "*", "in", "not", "is", "if", "elif", "while":
		return false
	case "(":
		if only := p.at(i - 2); only.kind == name && onlyRead[only.text] {
			return false
		}
	}
	switch after.text {
	case ".", "[", "(", "+", "%", "==", "!=", "<", ">", "<=", ">=", "in", "not", "is":
		return false
	}
	return true
}

// onlyRead are functions that don't change the list that they get, and don't give it back.
var onlyRead = words("join len str repr sorted list tuple set frozenset enumerate zip any all sum min max isinstance print bool dict")

// text reads one or more texts next to each other.
func (p *pythonParser) text() any {
	v := &textNode{}
	for !p.lost {
		t := p.at(p.i)
		if t.kind == text {
			p.i++
			v.parts = append(v.parts, textPart{raw: t.raw, line: t.line})
			continue
		}
		if t.kind != template {
			break
		}
		v.other = v.other || t.text == "t"
		p.i++
		for !p.lost && !p.is("`end") {
			field := p.at(p.i)
			p.need("${")
			part := textPart{raw: field.raw, line: field.line, value: p.values()}
			p.take("=") // {a=}
			part.isNumber = numberForm.Match(p.at(p.i).raw)
			p.need("}")
			v.parts = append(v.parts, part)
		}
		v.parts = append(v.parts, textPart{raw: p.at(p.i).raw, line: p.at(p.i).line})
		p.i++
	}
	return v
}

// list reads up to the end of a bracket.
func (p *pythonParser) list(open string) any {
	last := map[string]string{"(": ")", "[": "]", "{": "}"}[open]
	list := &listNode{sign: open}
	if open == "(" && p.is("yield") {
		v := p.values()
		p.need(last)
		return v
	}
	comma := false
	for !p.lost && !p.take(last) {
		var key, value any
		if open == "{" && p.take("**") {
			value = p.sum(0)
			list.keys = append(list.keys, nil)
		} else {
			value = p.star(p.expression)
			if open == "{" && p.take(":") {
				key, value = value, p.expression()
				list.keys = append(list.keys, key)
			}
			if each := p.each(key, value); each != value {
				p.need(last)
				return each
			}
		}
		list.items = append(list.items, value)
		if comma = p.take(","); !comma && !p.is(last) {
			p.fail()
		}
	}
	if list.keys != nil && len(list.keys) != len(list.items) {
		p.fail()
	}
	if open == "(" && len(list.items) == 1 && !comma && !p.lost {
		return list.items[0]
	}
	return list
}
