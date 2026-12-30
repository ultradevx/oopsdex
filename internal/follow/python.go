package follow

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
)

// words makes a set of the words in a text.
func words(s string) map[string]bool {
	set := map[string]bool{}
	for _, word := range strings.Fields(s) {
		set[word] = true
	}
	return set
}

// pythonWalker follows the values through the tree of a file.
//
// In one function, it knows what a variable has at each place. A function can run at any time, so
// for the variables of another function, everything that they ever get counts. The code is read again
// until nothing new comes up about them.
type pythonWalker struct {
	texts
	later []laterFunction // functions whose code wasn't read yet
	again bool            // something came up that was needed before
	round int             // how often the code was read
	known map[question]bool
}

// question is whether a regular expression matches a name. The same names come again and again.
type question struct {
	expression *regexp.Regexp
	name       string
}

func (w *pythonWalker) matches(expression *regexp.Regexp, name string) bool {
	q := question{expression, name}
	answer, ok := w.known[q]
	if !ok {
		answer = expression.MatchString(name)
		w.known[q] = answer
	}
	return answer
}

type laterFunction struct {
	*functionNode
	parameters []value
}

// place is what is known at one place in the code. A block, like the lines after an if, has its own.
type place struct {
	vars    map[*pythonVariable]value
	parent  *place
	names   *names          // the variables that the code sees
	checked map[string]bool // what an if has checked, like request.args["sort"]
}

func (s *place) block() *place { return &place{parent: s, names: s.names, checked: s.checked} }

func (s *place) get(v *pythonVariable) (value, bool) {
	for ; s != nil; s = s.parent {
		if got, ok := s.vars[v]; ok {
			return got, true
		}
	}
	return value{}, false
}

func (s *place) set(v *pythonVariable, got value) {
	if s.vars == nil {
		s.vars = map[*pythonVariable]value{}
	}
	s.vars[v] = got
}

// either is what is known about a value that is a or b.
func either(a, b value) value {
	v := join(a, b)
	v.object = a.object || b.object
	return v
}

// Python follows the values in a file. It gives false if it can't read the file.
func Python(code []byte, rules Rules) (Result, bool) {
	body, file, ok := parsePython(code)
	if !ok {
		return Result{}, false
	}
	w := &pythonWalker{texts: texts{Rules: rules}, known: map[question]bool{}}
	for w.again = true; w.again; {
		w.round++
		w.again, w.worst, w.found = false, map[int]state{}, nil
		w.statements(body, &place{names: file, checked: map[string]bool{}})
		for len(w.later) > 0 {
			f := w.later[0]
			w.later = w.later[1:]
			s := &place{names: f.names, checked: map[string]bool{}}
			for i, p := range f.functionNode.parameters {
				w.give(p.variable, f.parameters[i], s)
			}
			if f.value != nil {
				w.value(f.value, s)
			}
			w.statements(f.body, s)
		}
	}
	slices.SortStableFunc(w.found, func(a, b Flow) int { return cmp.Compare(a.Line, b.Line) })
	return w.result(), true
}

// find returns the variable with this name. own is false if it is of another function.
func (n *names) find(word string) (v *pythonVariable, own bool) {
	own = true
	for at := n; at != nil; at = at.parent {
		if isFile, ok := at.outside[word]; ok {
			return at.outer(word, isFile).vars[word], false
		}
		if v := at.vars[word]; v != nil && (at.kind != ofClass || at == n) {
			return v, own
		}
		if at.kind == ofFunction {
			own = false
		}
	}
	return nil, false
}

// around returns the function or the file that this code is in.
func (n *names) around() *names {
	for n.kind == ofList || n.kind == ofClass {
		n = n.parent
	}
	return n
}

// lookup returns what is known about a variable at a place in the code.
func (w *pythonWalker) lookup(word string, s *place) value {
	v, own := s.names.find(word)
	if v == nil {
		return value{state: unknown}
	}
	var got value
	if own {
		var ok bool
		if got, ok = s.get(v); !ok {
			got.state = unknown
		}
	} else {
		v.read = true
		if got = v.all; w.round > enough {
			got = value{state: unknown}
		} else if got.state == visitor && (v.places > 1 || v.checked) {
			got.state = unknown // nobody knows which value it is
		}
	}
	if got.state == visitor && !own && s.checked[word] {
		got.state = unknown
	}
	if v.imports < v.home.imports {
		got.state = max(got.state, unknown) // from a import * can have the same name
	}
	v.seen = true
	if got.state = max(got.state, v.inside); v.inside > fixed && w.round > enough {
		got.state = max(got.state, unknown)
	}
	if got.object && v.given {
		got.state = max(got.state, unknown)
	}
	return got
}

// isGiven remembers that another place gets the variable. If it is a list, that place can change it.
func (w *pythonWalker) isGiven(word string, s *place) {
	if v, _ := s.names.find(word); v != nil && !v.given {
		v.given = true
		w.again = w.again || v.seen
	}
}

// give gives a variable a new value.
func (w *pythonWalker) give(v *pythonVariable, got value, s *place) {
	got.literal, got.path, got.pieces = false, "", nil
	if w.remember(v, got, s) {
		s.set(v, got)
	}
}

// putIn puts something into the list, or the object, of a variable.
func (w *pythonWalker) putIn(word string, got value, s *place) {
	v, _ := s.names.find(word)
	if v == nil {
		return
	}
	got.literal, got.path, got.pieces, got.object, got.isText = false, "", nil, true, false
	if w.remember(v, got, s) {
		old, _ := s.get(v)
		got = either(old, got)
		got.isText = old.isText
		s.set(v, got)
	}
}

// enough is how often the code is read before all values from another function, or from an earlier
// round of a loop, count as unknown. Then nothing new can come up.
const enough = 5

// remember adds a value to everything that a variable ever gets. It gives false if the variable is of
// another function.
func (w *pythonWalker) remember(v *pythonVariable, got value, s *place) bool {
	old := v.all
	v.all = either(old, got)
	v.all.pieces = nil
	if v.all.state != old.state || v.all.object != old.object || v.all.isText != old.isText || v.all.about != old.about ||
		len(v.all.lines) != len(old.lines) {
		w.again = w.again || v.read
	}
	if v.home.around() == s.names.around() {
		return true
	}
	if inside := max(v.inside, min(got.state, unknown)); inside != v.inside {
		v.inside = inside
		w.again = w.again || v.seen
	}
	return false
}

// target gives a value to a, a.b, a[b] or a, b.
func (w *pythonWalker) target(target any, got value, s *place) {
	switch t := target.(type) {
	case *targetNode:
		w.give(t.variable, got, s)
	case *starNode:
		got.object = true
		w.target(t.value, got, s)
	case *listNode:
		part := got.one()
		part.object = false
		for _, item := range t.items {
			w.target(item, part, s)
		}
	case *chainNode:
		w.value(t, s)
		base, ok := t.base.(*nameNode)
		if !ok {
			return
		}
		got = inObject(got)
		if last := t.links[len(t.links)-1]; len(t.links) > 1 {
			got.state = max(got.state, unknown)
		} else if last.kind == property {
			got.state = min(got.state, unknown) // one of many, and nobody knows which one is used later
		} else if _, isNumber := last.value.(constNode); !isNumber {
			got.state = min(max(got.state, w.value(last.value, s).state), unknown) // the key can be used later too
		}
		w.putIn(base.word, got, s)
	}
}

func isText(v any) bool {
	_, ok := v.(*textNode)
	return ok
}

// join gives the variables of s what they can have after one of the blocks. If skipped, it is also
// possible that none of the blocks runs.
func (s *place) join(blocks []*place, skipped bool) {
	type sum struct {
		value
		blocks int
	}
	all := map[*pythonVariable]sum{}
	var order []*pythonVariable
	for _, b := range blocks {
		for v, got := range b.vars {
			old, ok := all[v]
			if !ok {
				order = append(order, v)
				all[v] = sum{got, 1}
				continue
			}
			all[v] = sum{either(old.value, got), old.blocks + 1}
		}
	}
	for _, v := range order {
		got := all[v]
		if old, ok := s.get(v); ok && (skipped || got.blocks < len(blocks)) {
			got.value = either(old, got.value)
		}
		got.pieces = nil
		s.set(v, got.value)
	}
}

// stops are calls that end the function, like raise.
var stops = words("abort() flask.abort() sys.exit() exit() quit() os._exit()")

// statements reads some lines. It reports whether the code behind them can't run, like after return.
func (w *pythonWalker) statements(list []any, s *place) bool {
	ends := false
	for _, one := range list {
		ends = w.statement(one, s) || ends
	}
	return ends
}

func (w *pythonWalker) statement(one any, s *place) bool {
	switch n := one.(type) {
	case *assignNode:
		w.assign(n, s)
	case *changeNode:
		w.change(n, s)
	case *returnNode:
		if n.value != nil {
			w.value(n.value, s)
		}
		return true
	case *checkNode:
		w.value(n.value, s)
		w.checks(n.value, s)
	case *ifNode:
		var blocks []*place
		skipped := true
		for i, when := range n.conditions {
			if when == nil {
				skipped = false
			} else {
				w.value(when, s)
				w.checks(when, s)
			}
			if b := s.block(); !w.statements(n.bodies[i], b) {
				blocks = append(blocks, b)
			}
		}
		s.join(blocks, skipped)
		return !skipped && len(blocks) == 0
	case *loopNode:
		w.loop(n, s)
	case *tryNode:
		return w.try(n, s)
	case *withNode:
		return w.with(n, s)
	case *functionNode:
		w.function(n, s)
	case *classNode:
		for _, v := range n.values {
			w.value(v, s)
		}
		n.names.parent = s.names
		inside := s.block()
		inside.names = n.names
		w.statements(n.body, inside)
		s.join([]*place{inside}, false)
		w.give(n.variable, value{state: unknown}, s)
	case *matchNode:
		got := w.value(n.value, s)
		w.mark(n.value, s)
		got.object = false
		var blocks []*place
		for i, body := range n.bodies {
			b := s.block()
			got.state = min(got.state, unknown)
			for _, target := range n.targets[i] {
				w.give(target.variable, got, b)
			}
			if !w.statements(body, b) {
				blocks = append(blocks, b)
			}
		}
		s.join(blocks, !n.all)
		return n.all && len(blocks) == 0
	default:
		w.value(one, s)
		w.checksAlone(one, s)
		return stops[pathOf(one)]
	}
	return false
}

func (w *pythonWalker) assign(n *assignNode, s *place) {
	got := value{state: unknown}
	if n.value != nil {
		// a, b = c, d
		if from, ok := n.value.(*listNode); ok && len(n.targets) == 1 {
			to, ok := n.targets[0].(*listNode)
			if hasStar := func(v any) bool { _, ok := v.(*starNode); return ok }; ok && len(to.items) == len(from.items) &&
				!slices.ContainsFunc(to.items, hasStar) && !slices.ContainsFunc(from.items, hasStar) && from.keys == nil {
				list := make([]value, len(from.items))
				for i, item := range from.items {
					list[i] = w.value(item, s)
				}
				for i, target := range to.items {
					w.target(target, list[i], s)
				}
				return
			}
		}
		got = w.value(n.value, s)
	}
	for _, target := range n.targets {
		if got.object && len(n.targets) > 1 {
			got.state = max(got.state, unknown) // two names for the same list
		}
		w.target(target, got, s)
	}
}

// change reads a += b and the like.
func (w *pythonWalker) change(n *changeNode, s *place) {
	old := w.value(n.old, s)
	sign := n.sign
	sign.text = strings.TrimSuffix(sign.text, "=")
	got := w.calculate(old, sign, w.value(n.value, s))
	w.oneText(got)
	if base, ok := n.old.(*nameNode); ok && old.object {
		w.putIn(base.word, got, s) // it is still the same list
		return
	}
	w.target(n.target, got, s)
}

// loop reads the body of a loop once. An earlier line of it can see what a later one did in the round
// before, so the variables that change in it start with everything that they ever get.
func (w *pythonWalker) loop(n *loopNode, s *place) {
	var in value
	if n.in != nil {
		in = w.value(n.in, s)
	}
	body := s.block()
	w.fromBefore(n, body)
	if n.in != nil {
		w.target(n.target, elementOf(in), body)
	} else {
		w.value(n.when, body)
		w.checks(n.when, body)
	}
	w.statements(n.body, body)
	if t, ok := n.target.(*targetNode); ok && t.variable.checked { // for a in b: if a not in COLUMNS: abort(400)
		w.mark(n.in, s)
	}
	s.join([]*place{body}, true)
	if n.jumps {
		w.fromBefore(n, s)
	}
	otherwise := s.block()
	if !w.statements(n.otherwise, otherwise) {
		s.join([]*place{otherwise}, true)
	}
}

func (w *pythonWalker) fromBefore(n *loopNode, s *place) {
	for _, word := range n.changes {
		if v, own := s.names.find(word); own {
			w.everything(v, s)
		}
	}
	for _, inner := range n.inner {
		w.fromBefore(inner, s)
	}
}

// everything makes it possible that a variable has any of its values here.
func (w *pythonWalker) everything(v *pythonVariable, s *place) {
	v.read = true
	old, ok := s.get(v)
	got := v.all
	if w.round > enough {
		got = value{state: unknown}
	}
	if !ok || old.state != visitor {
		got.state = min(got.state, unknown)
	}
	if ok {
		got = either(old, got)
	}
	s.set(v, got)
}

func (w *pythonWalker) try(n *tryNode, s *place) bool {
	body := s.block()
	ends := w.statements(n.body, body)
	// The body can stop at any line.
	stopped := s.block()
	for v, got := range body.vars {
		if old, ok := s.get(v); ok {
			got = either(old, got)
		}
		stopped.set(v, got)
		if v.places > 1 {
			w.everything(v, stopped)
		}
	}
	ends = w.statements(n.otherwise, body) || ends
	var handlers, after []*place
	for _, handler := range n.handlers {
		if b := stopped.block(); !w.statements(handler, b) {
			handlers = append(handlers, b)
		}
	}
	if !ends {
		after = append(after, body)
	}
	if len(handlers) > 0 {
		stopped.join(handlers, false)
		after = append(after, stopped)
	}
	s.join(after, false)
	return w.statements(n.finally, s) || len(after) == 0
}

func (w *pythonWalker) with(n *withNode, s *place) bool {
	hides := false // it hides errors, so perhaps not everything in it runs
	for _, item := range n.items {
		if a, ok := item.(*assignNode); ok {
			w.assign(a, s)
			item = a.value
		} else {
			w.value(item, s)
		}
		if c, ok := item.(*chainNode); ok {
			hides = hides || strings.HasSuffix(pathOf(c), "suppress()")
		}
	}
	if !hides {
		return w.statements(n.body, s)
	}
	w.try(&tryNode{body: n.body, handlers: [][]any{nil}}, s)
	return false
}

// function reads what is around the code of a function. The code itself comes later.
func (w *pythonWalker) function(n *functionNode, s *place) {
	for _, d := range n.decorators {
		w.value(d, s)
	}
	n.names.parent = s.names
	parameters := make([]value, len(n.parameters))
	for i, p := range n.parameters {
		if p.standard != nil {
			w.value(p.standard, s)
		}
		parameters[i] = value{state: unknown}
	}
	w.fromURL(n, parameters)
	w.later = append(w.later, laterFunction{n, parameters})
	if n.variable != nil {
		w.give(n.variable, value{state: unknown}, s)
	}
}

// In "/users/<int:id>" and "/users/{id:int}", a visitor chooses the id.
var inURL = regexp.MustCompile(`<(?:(\w+)(?:\([^<>]*\))?:)?(\w+)>|\{(\w+)(?::(\w+))?\}`)

// fromURL finds the parameters that a visitor chooses, because of a decorator like
// @app.route("/users/<id>") or @app.get("/users/{id}"). In FastAPI, the type says what can be in it,
// and also the ones that aren't in the address come from the visitor.
func (w *pythonWalker) fromURL(n *functionNode, parameters []value) {
	said := make([]bool, len(parameters)) // a decorator before said something about it
	for _, d := range n.decorators {
		c, ok := d.(*chainNode)
		if !ok || !w.matches(w.From, "@"+pathOf(c)) {
			continue
		}
		url := ""
		for i, a := range c.links[len(c.links)-1].args {
			if i == 0 && a.name == "" || a.name == "rule" || a.name == "path" {
				url = textIn(a.value)
			}
		}
		if url != "" && url[0] != '/' {
			continue // like @mock.patch("os.path")
		}
		kinds := map[string]string{}
		isFlask := strings.HasSuffix(pathOf(c), "route()")
		for _, m := range inURL.FindAllStringSubmatch(url, -1) {
			kinds[m[2]+m[3]] = cmp.Or(m[1], m[4], "str")
			isFlask = isFlask || m[2] != ""
		}
		for i, p := range n.parameters {
			var got state
			switch kind, inURL := kinds[p.word]; {
			case p.many:
				continue
			case inURL && (isFlask || p.kind == nil):
				got = w.kindInURL(kind)
			case !isFlask && p.kind != nil:
				got = w.kind(p.kind)
			default:
				continue
			}
			if got == visitor && isChecked(p.standard) {
				got = unknown
			}
			if said[i] {
				got = max(got, parameters[i].state)
			}
			parameters[i], said[i] = value{state: got}, true
			if got == visitor {
				parameters[i].from = p.line
			}
		}
	}
}

// kindInURL returns the state of a value like id in <int:id>.
func (w *pythonWalker) kindInURL(kind string) state {
	switch kind {
	case "str", "string", "path":
		return visitor
	case "int", "float", "uuid", "any":
		return safe
	}
	return unknown
}

// kind returns the state of a parameter with this type in FastAPI. FastAPI makes a number of it if the
// type says so. A type is safe if a function with its name is, like int.
func (w *pythonWalker) kind(n any) state {
	word := ""
	switch n := n.(type) {
	case constNode: // None
		return fixed
	case *nameNode:
		word = n.word
	case *sumNode: // str | None
		worst := fixed
		for _, v := range n.values {
			worst = max(worst, w.kind(v))
		}
		return worst
	case *listNode:
		worst := fixed
		for _, v := range n.items {
			worst = max(worst, w.kind(v))
		}
		return worst
	case *chainNode:
		last := n.links[len(n.links)-1]
		if last.kind == property { // uuid.UUID
			word = last.word
			break
		}
		of := pathOf(n)
		if last.kind != element {
			return unknown
		}
		switch of = strings.TrimSuffix(of, "[]"); of[strings.LastIndex(of, ".")+1:] {
		case "Literal":
			return fixed
		case "Annotated":
			if list, ok := last.value.(*listNode); ok && len(list.items) > 0 {
				got := w.kind(list.items[0])
				if got == visitor && slices.ContainsFunc(list.items[1:], isChecked) {
					return unknown
				}
				return got
			}
		case "Optional", "Union", "List", "list", "Set", "set", "Sequence", "Iterable", "Tuple", "tuple", "FrozenSet", "frozenset":
			return w.kind(last.value)
		}
	}
	switch {
	case word == "str" || word == "bytes" || word == "Any":
		return visitor
	case word != "" && w.matches(w.Safe, word):
		return safe
	}
	return unknown
}

// isChecked reports whether FastAPI checks a parameter, or gets it from another function, like in
// Query(pattern="^[a-z]+$") or Depends(user).
func isChecked(standard any) bool {
	c, ok := standard.(*chainNode)
	if !ok {
		return false
	}
	path := pathOf(c)
	if strings.HasSuffix(path, "Depends()") || strings.HasSuffix(path, "Security()") {
		return true
	}
	return slices.ContainsFunc(c.links[len(c.links)-1].args, func(a argument) bool { return a.name == "regex" || a.name == "pattern" })
}
