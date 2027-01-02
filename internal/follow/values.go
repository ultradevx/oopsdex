package follow

import "slices"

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
func (w *walker) sum(parts []part, isAnswer bool) value {
	if isAnswer { // of a comparison: true or false
		return value{state: fixed}
	}
	if len(parts) == 1 {
		return parts[0].value
	}
	var v value
	var before front
	isText := slices.ContainsFunc(parts, func(p part) bool { return p.isText })
	for _, p := range parts {
		v = join(v, p.value)
		before.add(p.value)
		if isText && !p.literal {
			w.putInto(&v, p.line, p.state)
			if p.state == visitor {
				v.lines = addLines(v.lines, p.line)
			}
		}
	}
	w.oneText(v)
	v.isText, v.front = isText, before.text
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
	hasResult, isAnswer := false, false
	questions := 0 // how many ? wait for their :
	// After a && b and in a ? b : c, a check says more about b and c.
	type way struct {
		s  *scope
		no []trusted
	}
	var ways []way
	outer := s // without what is on the left of &&
	last := i  // where that starts
	flush := func() {
		if len(parts) > 0 {
			v := w.sum(parts, isAnswer)
			if hasResult {
				v = join(result, v)
			}
			result, hasResult = v, true
		}
		parts, isAnswer = nil, false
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
		for i < end && isCalculation(w.at(i)) { // a + b * c: only b and c are a number
			if w.at(i).text == "-" {
				parts = parts[:1] // a + b - c is one
			}
			_, j := w.operand(i+1, end, s)
			parts[len(parts)-1].value = value{state: min(parts[len(parts)-1].state, safe)}
			i = max(i+1, j)
		}
		t = w.at(i)
		if i >= end || t.kind != sign {
			break
		}
		switch t.text {
		case "+":
			w.seen[i] = true
		case "==", "===", "!=", "!==", "<", ">", "<=", ">=":
			isAnswer = true
		case "&&":
			flush()
			yes, _ := w.guards(last, i, s)
			s, last = s.with(yes), i+1
		case "||", "??":
			flush()
			s, last = outer, i+1
		case "?":
			flush()
			w.checks(start, i, s)
			yes, no := w.guards(start, i, outer)
			ways = append(ways, way{outer, no})
			outer = outer.with(yes)
			s, last = outer, i+1
			start = i + 1
			result, hasResult = value{}, false // it only decides
			questions++
		case ":":
			if questions == 0 {
				flush()
				return result, i
			}
			questions--
			start = i + 1
			flush()
			way := ways[len(ways)-1]
			ways = ways[:len(ways)-1]
			outer = way.s.with(way.no)
			s, last = outer, i+1
		default:
			if changes[t.text] { // a.b = c
				v, j := w.expression(i+1, end, s)
				if t.text == "+=" {
					w.seen[i] = true
					w.put(t.line, v.state)
				}
				if base := w.base(start); base != "" {
					if old := s.find(base); old != nil {
						w.changeInside(base, old, v.state, s)
						old.version++
						if w.Text == nil { // without a text that says more, a.c would be a problem too
							v.state = min(v.state, unknown)
						}
						old.value = join(old.value, value{state: v.state, from: v.from})
					}
				} else {
					w.assignAll(start, s)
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

// isCalculation reports whether the result is always a number.
func isCalculation(t token) bool {
	switch t.text {
	case "-", "*", "/", "%", "**", "&", "|", "^", "<<", ">>", ">>>":
		return t.kind == sign
	}
	return false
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
	w.line = t.line
	switch t.kind {
	case number:
		return w.chain(value{state: fixed, literal: true}, "", i+1, end, s)
	case text:
		v := value{state: fixed, literal: true, isText: true, about: w.isAbout(t.raw), front: string(t.raw[:min(len(t.raw), maxFront)])}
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
			for n, item := range w.arguments(i, s, nil) {
				if n > 0 && v.state != visitor {
					item.front = something // what is before it, for example with join
				}
				v = join(v, inObject(item))
			}
			v.isText, v.object = false, true
			return w.chain(v, "", t.pair+1, end, s)
		case "{":
			v, _ := w.object(i, s)
			v.object = true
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
			v, j := w.operand(i+1, end, s)
			v.object = false // what is in it, and not the object itself
			return v, j
		case "<":
			if after := w.generics(i); w.is(after, "(") && w.arrow(w.at(after).pair+1) > 0 { // <T>(a: T) => a
				return w.operand(after, end, s)
			}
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
	case "yield":
		if next.first || i+1 >= end || next.kind == sign && (next.text == ")" || next.text == "," || next.text == ";" || next.text == "]" || next.text == "}") {
			return value{state: unknown}, i + 1
		}
		if next.text == "*" {
			i++
		}
		_, j := w.expression(i+1, end, s)
		return value{state: unknown}, j // what the caller gives to next()
	case "await", "void", "delete", "new":
		if next.first || i+1 >= end {
			break
		}
		if next.kind == sign && (next.text == ")" || next.text == "," || next.text == ";" || next.text == "=" || next.text == ".") {
			break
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
	for j := i + 1; j < i+60; j++ {
		t := w.at(j)
		switch {
		case t.text == "=>" && t.kind == sign:
			return j
		case t.kind == sign && t.pair > j:
			j = t.pair
		case t.kind == name || t.kind == text || t.kind == number:
		case t.text == "<" || t.text == ">" || t.text == ">>" || t.text == ">>>" || t.text == "." || t.text == "|" || t.text == "&" || t.text == ",":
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
	certain := i == w.start
	line := w.at(i + 1).line
	from := w.at(i + 2).line
	v, j := w.expression(i+2, end, s)
	old := w.lookup(word, s)
	switch op {
	case "=":
	case "+=":
		w.seen[i+1] = true
		both := join(old, v)
		var before front
		before.add(old)
		before.add(v)
		both.front = before.text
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
	w.assign(word, v, certain, s)
	if certain && op == "=" && v.state <= safe {
		w.gotFixed[i] = true
	}
	return v, j
}

// template reads `a ${b} c`. A function in front of it, like in sql`…`, gets the values itself.
// Then nothing is put into a text here.
func (w *walker) template(i int, s *scope, puts bool) (value, int) {
	v := value{state: fixed, isText: true}
	var before front
	only := true
	for i++; !w.lost; i++ {
		t := w.at(i)
		v.about = v.about || w.isAbout(t.raw)
		before.add(value{literal: true, isText: true, front: string(t.raw[:min(len(t.raw), maxFront)])})
		if t.text != "${" {
			w.oneText(v)
			v.literal, v.front = only, before.text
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
		v = join(v, inside)
		before.add(inside)
		if puts {
			w.putInto(&v, t.line, inside.state)
		}
		if inside.state == visitor {
			v.lines = addLines(v.lines, t.line)
		}
		i = t.pair
	}
	return v, i
}

// inObject returns what is known about a value in a list or an object. If it is an object too, it can
// change in many ways, like in for (const a of list) { a.b = c }.
func inObject(v value) value {
	if v.object {
		v.state = max(v.state, unknown)
	}
	return v
}

// isAbout reports whether Rules.Text is in a text.
func (w *walker) isAbout(raw []byte) bool { return w.Text != nil && w.Text.Match(raw) }

// holds reports whether a function can get what it is about with this key, like in
// query({ text: a }) and axios({ url: a }).
func (w *walker) holds(key string) bool {
	switch key {
	case "text", "sql", "query":
		return w.Text != nil
	case "url", "uri":
		return w.Before != nil
	}
	return false
}

// object reads { a: 1, b }. query is the value of the key that holds what a function is about.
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
			v.object = false
		case key.text == "[" && key.kind == sign:
			w.expressions(i+1, key.pair, s)
			if j = key.pair + 1; w.is(j, ":") {
				v, j = w.expression(j+1, close, s)
			} else if w.is(j, "(") {
				v.state = unknown
				j = w.function(j, s)
			}
		case next.text == ":":
			v, j = w.expression(i+2, close, s)
		case next.text == "(" && key.kind != sign || next.text == "<":
			v.state = unknown // like get a() { }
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
		all = join(all, inObject(v))
		word := key.text
		if key.kind == text { // like { "text": a }
			word = string(key.raw)
		}
		if w.holds(word) {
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

// maxPath is how long a.b.c can get. What comes before doesn't matter for longer ones.
const maxPath = 60

// property returns the value of v.key.
func (w *walker) property(v value, key string, s *scope) value {
	path := v.path
	if len(path) > maxPath {
		path = "()"
	}
	if path != "" {
		path += "." + key
	}
	switch {
	case path != "" && w.isTrusted(path, s):
		return value{state: safe, isText: v.isText, path: path}
	case path != "" && w.From.MatchString(path):
		return value{state: visitor, path: path, from: w.line}
	case key == "length" && (v.state != visitor || v.isText || v.object): // a visitor can send { length: "text" }
		return value{state: min(v.state, safe), path: path}
	}
	return value{state: v.state, isText: v.isText, about: v.about, lines: v.lines, from: v.from, path: path, front: v.front}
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
			if v = w.property(v, next.text, s); v.path == "" {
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
			v.object = v.object && v.state > safe // with an object in it, the state is unknown. See inObject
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
	if first, second := w.Into.MatchString(path), w.Into.MatchString(path+"#2"); first || second {
		var list []value
		if w.is(open+1, "{") && w.at(w.at(open+1).pair+1).text != "." {
			_, query := w.object(open+1, s)
			list = append(list, query)
			for i := w.at(open+1).pair + 1; i < w.at(open).pair; i++ {
				if w.is(i, ",") {
					i = w.expressions(i+1, w.at(open).pair, s)
				}
			}
		} else {
			list = w.arguments(open, s, nil)
		}
		w.putArguments(list, word.line)
		for i, v := range list[:min(len(list), 2)] {
			if i == 0 && !first || i == 1 && !second {
				continue
			}
			w.putSafe(v, word.line)
			if w.isProblem(v) && !w.hasOption(path, open) {
				w.found = append(w.found, Flow{Line: word.line, From: v.from, Through: v.lines})
			}
		}
		return value{state: unknown}
	}

	if v := s.find(w.at(open + 1).text); path == "Object.assign" && v != nil {
		v.version++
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
		v.path, v.literal, v.object = path+"()", false, false
		return v
	}
	if w.Checked != nil && w.Checked.MatchString(path) {
		if i := open - 2; w.is(i, ".") || w.is(i, "?.") {
			w.check(i-1, s) // file.startsWith(…)
		}
		for i := open + 1; i < w.at(open).pair; i++ {
			w.check(i, s)
		}
		return result(value{state: unknown})
	}
	if w.From.MatchString(path + "()") {
		return value{state: visitor, path: path + "()", from: word.line}
	}
	if w.Safe.MatchString(path) || w.Safe.MatchString(word.text) {
		return value{state: min(all.state, safe), path: path + "()"}
	}
	if !comparing[word.text] {
		w.putArguments(arguments, word.line)
	}
	switch path {
	case "path.resolve": // path.join is below
		all.isText = true
		return result(all)
	case "String", "decodeURIComponent", "decodeURI", "structuredClone", "JSON.stringify", "Object.keys", "Object.values",
		"Object.entries", "Object.fromEntries":
		all.isText = path == "String" || path == "JSON.stringify"
		return result(all)
	case "Array.from":
		if len(arguments) > 1 {
			return result(arguments[1])
		}
		return result(first)
	case "Object.freeze":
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
		w.oneText(v)
		v.isText = v.isText || word.text == "join" || word.text == "toString"
		if object.state != visitor {
			v.front = something
			if word.text == "concat" {
				var before front
				for _, a := range append([]value{object}, arguments...) {
					before.add(a)
				}
				v.front = before.text
			}
		}
		return result(v)
	case "filter", "find", "pop", "shift", "sort", "toSorted":
		return result(object)
	case "map", "flatMap", "fill":
		if one := w.at(open + 1); one.kind == name && w.is(open+2, ")") && w.Safe.MatchString(one.text) { // ids.map(Number)
			first.state = safe
		}
		return result(first)
	case "replace", "replaceAll":
		v := join(object, all)
		w.oneText(v)
		if v.state == visitor {
			v.state = unknown // it probably removes the bad letters
		}
		return result(v)
	case "includes", "test", "has", "startsWith", "endsWith", "some", "every", "indexOf", "findIndex", "push", "unshift":
		if word.text == "push" || word.text == "unshift" {
			if list := s.find(start); list != nil && object.path == start {
				all.literal, all.pieces, all.front = false, nil, something
				w.changeInside(start, list, all.state, s)
				isText := list.isText
				list.value = join(list.value, all)
				list.isText = isText
			}
		}
		return result(value{state: min(object.state, safe)})
	}
	return result(value{state: unknown})
}
