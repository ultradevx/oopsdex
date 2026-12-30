package follow

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// value returns what is known about a value.
func (w *pythonWalker) value(one any, s *place) value {
	switch n := one.(type) {
	case nil:
		return value{state: fixed}
	case constNode:
		return value{state: fixed, literal: true}
	case *textNode:
		return w.text(n, s)
	case *nameNode:
		if n.alone {
			w.isGiven(n.word, s)
		}
		v := w.lookup(n.word, s)
		v.path = n.word
		return v
	case *chainNode:
		return w.chain(n, s)
	case *listNode:
		return w.list(n, s)
	case *eachNode:
		return w.each(n, s)
	case *sumNode:
		return w.sum(n, s)
	case *compareNode:
		for _, v := range n.values {
			w.value(v, s)
		}
		return value{state: fixed}
	case *notNode:
		w.value(n.value, s)
		return value{state: fixed}
	case *eitherNode:
		var all value
		for _, v := range n.values {
			all = either(all, w.value(v, s))
		}
		return all
	case *chooseNode:
		w.value(n.when, s)
		inside := s.block()
		w.checks(n.when, inside)
		return either(w.value(n.a, inside), w.value(n.b, inside))
	case *minusNode:
		return value{state: min(w.value(n.value, s).state, safe)}
	case *starNode:
		v := w.value(n.value, s)
		v.object = false // what is in it, and not the list itself
		return v
	case *namedNode:
		v := w.value(n.value, s)
		w.give(n.target.variable, v, s)
		v.path = n.target.word
		return v
	case *waitNode:
		w.value(n.value, s)
	case *functionNode:
		w.function(n, s)
	}
	return value{state: unknown}
}

// numberForm matches how a number is written in f"{a:d}" and "{:.2f}".format(a). With a text, Python
// stops with an error.
var numberForm = regexp.MustCompile(`^(?:.?[<>=^])?[-+ ]?z?#?0?\d*[,_]?(?:\.\d+)?[bdoxXeEfFgGn%]$`)

// text puts the values of f"a {b}" into the text.
func (w *pythonWalker) text(n *textNode, s *place) value {
	if !n.known {
		n.known = true
		n.about = slices.ContainsFunc(n.parts, func(part textPart) bool { return w.Text.Match(part.raw) })
	}
	v := value{state: fixed, isText: true, about: n.about}
	literal := true
	for _, part := range n.parts {
		if part.value == nil {
			continue
		}
		literal = false
		got := w.value(part.value, s)
		if part.isNumber {
			got = value{state: min(got.state, safe)}
		}
		v = join(v, got)
		v.isText = true
		w.putInto(&v, part.line, got.state)
		if got.state == visitor {
			v.lines = addLines(v.lines, part.line)
		}
	}
	if n.other {
		return value{state: unknown}
	}
	w.oneText(v)
	v.literal = literal
	return v
}

// textIn returns the text that is written right in a value.
func textIn(one any) string {
	n, ok := one.(*textNode)
	if !ok {
		return ""
	}
	var all strings.Builder
	for _, part := range n.parts {
		all.Write(part.raw)
	}
	return all.String()
}

func (w *pythonWalker) list(n *listNode, s *place) value {
	var all value
	for i, item := range n.items {
		if i < len(n.keys) {
			all.state = max(all.state, min(w.value(n.keys[i], s).state, unknown))
		}
		one := inObject(w.value(item, s))
		mixed := i > 0 && (one.state == visitor) != (all.state == visitor)
		all = join(all, one)
		all.mixed = all.mixed || mixed
	}
	all.isText, all.object = false, n.sign == "[" || n.sign == "{"
	if n.keys != nil {
		all = oneOfMany(all)
	}
	return all
}

// oneOfMany is for {a: b}. One key of it can come from the visitor, but nobody knows which one is used
// later.
func oneOfMany(v value) value {
	if v.state == visitor {
		return value{state: unknown, object: v.object}
	}
	return v
}

// one returns what is known about one place of a list, like a[0].
func (v value) one() value {
	if v.mixed {
		v.state = min(v.state, unknown)
	}
	return v
}

// elementOf returns what is known about a in for a in b.
func elementOf(v value) value {
	v.literal, v.object, v.path, v.pieces = false, false, "", nil
	return v
}

func (w *pythonWalker) each(n *eachNode, s *place) value {
	n.names.parent = s.names
	inside := s.block()
	inside.names = n.names
	for _, l := range n.loops {
		w.target(l.target, elementOf(w.value(l.in, inside)), inside)
		for _, when := range l.conditions {
			w.value(when, inside)
			w.checks(when, inside)
		}
	}
	key := w.value(n.key, inside)
	v := inObject(w.value(n.value, inside))
	v.state = max(v.state, min(key.state, unknown))
	s.join([]*place{inside}, true)
	v.literal, v.isText, v.object, v.path = false, false, true, ""
	if n.key != nil {
		v = oneOfMany(v)
	}
	return v
}

func (w *pythonWalker) sum(n *sumNode, s *place) value {
	v := w.value(n.values[0], s)
	for i, sign := range n.signs {
		if sign.text == "%" && i == 0 && isText(n.values[0]) {
			v = w.formatted(v, w.numbered(textIn(n.values[0]), n.values[1], s), sign.line)
			continue
		}
		v = w.calculate(v, sign, w.value(n.values[i+1], s))
	}
	w.oneText(v)
	return v
}

// calculate returns a + b, a % b and the like. oneText must follow.
func (w *pythonWalker) calculate(a value, sign token, b value) value {
	switch sign.text {
	case "+":
		v := either(a, b)
		if !v.isText {
			return v
		}
		w.putInto(&v, sign.line, max(a.state, b.state))
		if b.state == visitor || a.state == visitor && len(a.lines) == 0 {
			v.lines = addLines(v.lines, sign.line)
		}
		return v
	case "%":
		if a.isText || a.state > safe {
			return w.formatted(a, b, sign.line)
		}
		return value{state: max(a.state, b.state)}
	case "*": // "?, " * 3 is a text, and [a] * 3 is a list
		if a.isText || a.object {
			return a
		}
		if b.isText || b.object {
			return b
		}
	case "-", "//", "**", "<<", ">>":
		if a.object {
			return a // what is in one set, but not in the other one
		}
		if sign.text == "-" && (b.object || min(a.state, b.state) > safe) {
			return value{state: min(max(a.state, b.state), unknown)} // perhaps these are sets
		}
		return value{state: min(max(a.state, b.state), safe)}
	}
	v := either(a, b)
	v.isText = false
	return v
}

// formatted puts b into the text a, like in "a = %s" % b.
func (w *pythonWalker) formatted(a, b value, line int) value {
	v := join(a, b)
	v.isText = true
	w.putInto(&v, line, max(a.state, b.state))
	if b.state == visitor {
		v.lines = addLines(v.lines, line)
	}
	return v
}

// percent matches %s, %(name)s and %.2f in a text.
var percent = regexp.MustCompile(`%(?:\((\w+)\))?[-+ #0]*(?:\d+|\*)?(?:\.(?:\d+|\*))?[hlL]?([a-zA-Z%])`)

// numbered returns what is known about the values behind "a = %d" %. For %d, it must be a number.
func (w *pythonWalker) numbered(form string, values any, s *place) value {
	isNumber := map[string]bool{}
	var list []bool
	only, hasStar := true, false
	for _, m := range percent.FindAllStringSubmatch(form, -1) {
		if m[2] == "%" {
			continue
		}
		number := strings.Contains("diouxXeEfFgG", m[2])
		only, hasStar = only && number, hasStar || strings.Contains(m[0], "*")
		list = append(list, number)
		if old, ok := isNumber[m[1]]; ok {
			number = number && old
		}
		isNumber[m[1]] = number
	}
	n, ok := values.(*listNode)
	if !ok || hasStar || n.keys == nil && len(n.items) != len(list) {
		v := w.value(values, s)
		if only {
			v = value{state: min(v.state, safe)}
		}
		return v
	}
	var all value
	for i, item := range n.items {
		v := w.value(item, s)
		number := false
		if n.keys == nil {
			number = list[i]
		} else {
			number = isNumber[textIn(n.keys[i])]
			w.value(n.keys[i], s)
		}
		if number {
			v = value{state: min(v.state, safe)}
		}
		all = join(all, v)
	}
	all.object = false
	return all
}

// field matches {}, {0} and {name:d} in the text before .format().
var field = regexp.MustCompile(`\{\{|\}\}|\{(\w*)[^{}!:]*(?:![a-z])?(?::((?:[^{}]|\{[^{}]*\})*))?\}`)

// numbers returns which arguments of "{:d} {a}".format(b, a=c) must be a number.
func numbers(form string) map[string]bool {
	isNumber := map[string]bool{}
	next := 0
	for _, m := range field.FindAllStringSubmatch(form, -1) {
		if m[0] == "{{" || m[0] == "}}" {
			continue
		}
		word := m[1]
		if word == "" {
			word = strconv.Itoa(next)
			next++
		}
		number := numberForm.MatchString(m[2])
		if old, ok := isNumber[word]; ok {
			number = number && old
		}
		isNumber[word] = number
	}
	return isNumber
}

// pathOf returns how a value is written, like app.route().
func pathOf(one any) string {
	c, ok := one.(*chainNode)
	if !ok {
		return ""
	}
	var path strings.Builder
	if base, ok := c.base.(*nameNode); ok {
		path.WriteString(base.word)
	}
	for _, l := range c.links {
		path.WriteString(map[linkKind]string{property: ".", element: "[]", call: "()"}[l.kind] + l.word)
	}
	return path.String()
}

// longer adds .word to a path.
func longer(path, word string) string {
	if path == "" || len(path) > maxPath {
		path = "()"
	}
	return path + "." + word
}

// chain reads a value and what belongs to it: .b, [c] and (d).
func (w *pythonWalker) chain(n *chainNode, s *place) value {
	v := w.value(n.base, s)
	base, _ := n.base.(*nameNode)
	for i := 0; i < len(n.links); i++ {
		l := n.links[i]
		switch {
		case l.kind == element:
			w.value(l.value, s)
			v = v.one()
			v.path, v.literal = longer(v.path, "[]"), false
		case l.kind == call:
			c := called{path: v.path, args: l.args, line: l.line}
			if base != nil && i == 0 {
				c.word, c.line = base.word, base.line
			}
			v = w.call(c, s)
		case i+1 < len(n.links) && n.links[i+1].kind == call:
			c := called{object: v, path: longer(v.path, l.word), word: l.word, line: l.line, args: n.links[i+1].args, isMethod: true}
			if i == 0 {
				c.base = n.base
			}
			i++
			v = w.call(c, s)
		default:
			path := longer(v.path, l.word)
			if v.path, v.literal = path, false; w.matches(w.From, path) {
				v = value{state: visitor, path: path, from: l.line}
			}
		}
	}
	if v.state == visitor && len(s.checked) > 0 && s.checked[written(n, len(n.links))] {
		v.state = unknown
	}
	return v
}

// called is a call of a function.
type called struct {
	object   value // what is before the last "."
	base     any   // the same as code, if it is only a name or a text
	path     string
	word     string // the name of the function
	line     int
	args     []argument
	isMethod bool
}

// The functions and methods that are the same in every Python program.
var (
	// These give back what they get, as a text.
	asText = words("str repr ascii bytes format chr json.dumps html.escape html.unescape escape dedent textwrap.dedent unquote " +
		"unquote_plus parse.unquote urllib.parse.unquote parse.unquote_plus urllib.parse.unquote_plus b64decode base64.b64decode")
	imported = words("escape dedent unquote unquote_plus b64decode deepcopy")
	// These give back what they get, or what is in it.
	asIs = words("tuple next min max json.loads copy.copy copy.deepcopy deepcopy")
	// These make a new list of it.
	asList   = words("list set frozenset sorted reversed iter enumerate zip dict")
	asNumber = words("len ord hash id abs round bool isinstance issubclass any all callable hasattr range")

	sameText = words("strip lstrip rstrip lower upper title capitalize casefold swapcase removeprefix removesuffix ljust rjust center " +
		"zfill expandtabs encode decode read")
	parts         = words("split rsplit splitlines partition rpartition copy items keys values to_dict dict lists getlist")
	oneElement    = words("get pop popitem getlist setdefault")
	changesText   = words("replace translate")
	isNumberOrNot = words("isdigit isdecimal isnumeric isalnum isalpha isidentifier isspace islower isupper startswith endswith count " +
		"index rindex issubset issuperset isdisjoint")
	addsToList = words("append appendleft add insert extend extendleft update setdefault")
	// withQuery are the names of an argument with the query, like in read_sql(sql=a).
	withQuery = words("sql query statement operation raw_query text clause stmt")
)

func (w *pythonWalker) call(c called, s *place) value {
	if w.matches(w.Into, c.path) {
		var query value
		for i, a := range c.args {
			if v := w.value(a.value, s); i == 0 && a.name == "" || withQuery[a.name] {
				query = v
			}
		}
		if query.state == visitor && query.about {
			w.found = append(w.found, Flow{Line: c.line, From: query.from, Through: query.lines})
		}
		return value{state: unknown}
	}
	if (c.path == "map" || c.path == "filter") && len(c.args) > 1 {
		return w.eachOf(c, s)
	}

	var all value // of the arguments
	list := make([]value, len(c.args))
	for i, a := range c.args {
		list[i] = w.value(a.value, s)
		all = either(all, list[i])
	}
	at := func(i int) value {
		if i < len(list) && c.args[i].name == "" {
			return list[i]
		}
		return value{state: fixed}
	}
	result := func(v value, object bool) value {
		v.path, v.literal, v.object = c.path+"()", false, object
		return v
	}
	switch {
	case w.matches(w.From, c.path+"()"):
		return value{state: visitor, path: c.path + "()", from: c.line}
	case w.matches(w.Safe, c.path) || c.word != "" && w.matches(w.Safe, c.word):
		return result(value{state: min(all.state, safe)}, false)
	}
	if !c.isMethod {
		if v, _ := s.names.find(c.word); v != nil && !imported[c.word] {
			return result(value{state: unknown}, false) // the project has its own function with this name
		}
	}
	switch {
	case asText[c.path]:
		all.isText = true
		return result(all, false)
	case asIs[c.path]:
		return result(all, all.object)
	case asList[c.path]:
		all.isText = false
		all.mixed = all.mixed || c.path == "enumerate" || c.path == "zip"
		if c.path == "dict" && (all.mixed || slices.ContainsFunc(c.args, func(a argument) bool { return a.name != "" })) {
			all = oneOfMany(all)
		}
		return result(all, true)
	case asNumber[c.path]:
		return result(value{state: min(all.state, safe)}, c.path == "range")
	case !c.isMethod:
		return result(value{state: unknown}, false)
	}

	switch object := c.object; {
	case c.word == "join":
		v := join(object, all)
		v.isText = true
		w.oneText(v)
		return result(v, false)
	case c.word == "format" || c.word == "format_map":
		isNumber := numbers(textIn(c.base))
		var all value
		for i, a := range c.args {
			word := a.name
			if word == "" {
				word = strconv.Itoa(i)
			}
			if isNumber[word] {
				list[i] = value{state: min(list[i].state, safe)}
			}
			all = join(all, list[i])
		}
		v := w.formatted(object, all, c.line)
		w.oneText(v)
		return result(v, false)
	case sameText[c.word]:
		return result(join(object, all), object.object)
	case changesText[c.word]:
		v := join(object, all)
		w.oneText(v)
		if v.state == visitor {
			v.state = unknown // it probably removes the bad letters
		}
		return result(v, false)
	case addsToList[c.word]:
		base, ok := c.base.(*nameNode)
		if ok {
			got := all
			switch c.word {
			case "append", "appendleft", "add":
				got = inObject(got)
			case "insert", "setdefault":
				got = inObject(at(1))
				got.state = max(got.state, min(at(0).state, unknown))
			case "update":
				got = oneOfMany(got)
			}
			w.putIn(base.word, got, s)
		}
		if c.word != "setdefault" {
			return result(value{state: min(object.state, unknown)}, false)
		}
		return result(either(object, at(1)), false)
	case oneElement[c.word]:
		v := object
		if object.state == visitor {
			v = w.withType(v, c)
		}
		if c.word != "getlist" { // a.get(b, c). It doesn't matter what b is
			v = either(v, at(1))
		}
		return result(v, parts[c.word])
	case parts[c.word]:
		object.isText = false
		return result(object, true)
	case isNumberOrNot[c.word], c.word == "find" && (object.isText || object.state <= safe):
		return result(value{state: min(object.state, safe)}, false)
	}
	return result(value{state: unknown}, false)
}

// withType reads the type of Flask in request.args.get("id", type=int).
func (w *pythonWalker) withType(v value, c called) value {
	for i, a := range c.args {
		if a.name != "type" && (a.name != "" || i != 2 || c.word != "get") {
			continue
		}
		path := pathOf(a.value)
		if name, ok := a.value.(*nameNode); ok {
			path = name.word
		}
		switch {
		case w.matches(w.Safe, path):
			v.state = safe
		case path != "str":
			v.state = unknown
		}
	}
	return v
}

// eachOf reads map(a, b) and filter(a, b).
func (w *pythonWalker) eachOf(c called, s *place) value {
	var element value
	for _, a := range c.args[1:] {
		element = either(element, elementOf(w.value(a.value, s)))
	}
	v := value{state: unknown}
	switch f := c.args[0].value.(type) {
	case *functionNode:
		f.names.parent = s.names
		inside := s.block()
		inside.names = f.names
		for _, p := range f.parameters {
			w.give(p.variable, element, inside)
		}
		v = w.value(f.value, inside)
		if c.path == "filter" {
			if w.checks(f.value, inside); len(f.parameters) > 0 {
				v, _ = inside.get(f.parameters[0].variable)
			}
		}
	default:
		w.value(f, s)
		path := pathOf(f)
		if name, ok := f.(*nameNode); ok {
			path = name.word
		}
		word, isText := strings.CutPrefix(path, "str.")
		switch {
		case w.matches(w.Safe, path) && c.path == "map":
			v = value{state: min(element.state, safe)}
		case c.path == "filter", asText[path], isText && sameText[word]:
			v = element
		}
	}
	v = inObject(v)
	v.path, v.literal, v.isText, v.object = c.path+"()", false, false, true
	return v
}

// written returns the code of the first links of a value, like request.args["id"], or "" if it is long or
// has other things in it.
func written(n *chainNode, links int) string {
	base, ok := n.base.(*nameNode)
	if !ok {
		return ""
	}
	path := base.word
	for _, l := range n.links[:links] {
		switch l.kind {
		case property:
			path += "." + l.word
		case element:
			if !isText(l.value) {
				return ""
			}
			path += "[" + textIn(l.value) + "]"
		case call:
			path += "("
			for _, a := range l.args {
				if path += a.name + textIn(a.value) + ","; !isText(a.value) {
					return ""
				}
			}
			path += ")"
		}
		if len(path) > 200 {
			return ""
		}
	}
	return path
}

// pythonChecks are functions that say if a value is fine.
var pythonChecks = regexp.MustCompile(`^(?:match|fullmatch|search|isdigit|isdecimal|isnumeric|isalnum|isalpha|isidentifier|issubset|isinstance|` +
	`_*(?:is|valid|validate|check|verify|allow|allowed|ensure|assert)(?:_\w+)?|(?:is|valid|validate|check|verify|allow|assert)[A-Z]\w*)$`)

// checks looks at a condition. A value that it checks, like with sort in COLUMNS, counts as unknown from
// then on.
func (w *pythonWalker) checks(one any, s *place) {
	switch n := one.(type) {
	case *eitherNode:
		for _, v := range n.values {
			w.checks(v, s)
		}
	case *notNode:
		w.checks(n.value, s)
	case *namedNode:
		w.checks(n.value, s)
	case *compareNode:
		for i, sign := range n.signs {
			a, b := n.values[i], n.values[i+1]
			switch sign {
			case "in", "not":
				w.mark(a, s)
			case "==", "!=", "<>":
				if textIn(b) != "" {
					w.mark(a, s)
				}
				if textIn(a) != "" {
					w.mark(b, s)
				}
			}
		}
	case *chainNode:
		last := n.links[len(n.links)-1]
		if last.kind != call {
			return
		}
		word := ""
		if len(n.links) > 1 {
			word = n.links[len(n.links)-2].word
		} else if base, ok := n.base.(*nameNode); ok {
			word = base.word
		}
		switch {
		case word == "all" || word == "any":
			for _, a := range last.args {
				if each, ok := a.value.(*eachNode); ok { // all(c in COLUMNS for c in a)
					w.mark(each.loops[0].in, s)
				}
			}
		case w.matches(pythonChecks, word):
			if len(last.args) == 2 && word == "isinstance" {
				if kind, ok := last.args[1].value.(*nameNode); ok && kind.word == "str" {
					return
				}
			}
			w.markCall(n, s)
		}
	}
}

// checksAlone looks at a call that stands alone. It stops with an error if the value isn't fine.
func (w *pythonWalker) checksAlone(one any, s *place) {
	n, ok := one.(*chainNode)
	if !ok || n.links[len(n.links)-1].kind != call {
		return
	}
	path := strings.TrimSuffix(pathOf(n), "()")
	word := path[strings.LastIndex(path, ".")+1:]
	if w.matches(pythonChecks, word) || word != "" && w.matches(w.Safe, path) {
		w.markCall(n, s)
	}
}

// markCall marks a, b and c of a.is_valid(b, c).
func (w *pythonWalker) markCall(n *chainNode, s *place) {
	if len(n.links) > 1 {
		if before := n.links[:len(n.links)-2]; len(before) > 0 {
			w.mark(&chainNode{n.base, before}, s)
		} else {
			w.mark(n.base, s)
		}
	}
	for _, a := range n.links[len(n.links)-1].args {
		w.mark(a.value, s)
	}
}

// mark makes a value unknown, because the code has checked it.
func (w *pythonWalker) mark(one any, s *place) {
	switch n := one.(type) {
	case *nameNode:
		v, own := s.names.find(n.word)
		if v == nil {
			return
		}
		if !own {
			s.checked[n.word] = true
			return
		}
		if got, ok := s.get(v); ok && got.state == visitor {
			got.state = unknown
			s.set(v, got)
			w.again = w.again || v.read && !v.checked
			v.checked = true
		}
	case *namedNode:
		w.mark(&nameNode{word: n.target.word}, s)
	case *listNode:
		for _, v := range n.items {
			w.mark(v, s)
		}
	case *chainNode:
		size := len(n.links)
		for size > 1 && n.links[size-1].kind == call && (sameText[n.links[size-2].word] || changesText[n.links[size-2].word]) { // sort.lower()
			size -= 2
		}
		if size == 0 {
			w.mark(n.base, s)
		} else if path := written(n, size); path != "" {
			s.checked[path] = true
		}
	}
}
