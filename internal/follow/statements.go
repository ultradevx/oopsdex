package follow

import "regexp"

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
	w.start = i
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
			return w.declarations(i+1, end, t.text == "var", s)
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
			for j := i + 1; j < min(end, i+200) && !w.is(j, ";"); j++ {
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
				if w.is(start, "var") {
					w.hoist(start+1, s)
				}
			} else if w.at(start).kind == name {
				w.assign(w.at(start).text, from, true, s)
			} else {
				w.assignAll(start, s)
			}
			return w.statement(after, end, s)
		}
	}
	// for (let i = 0; i < 9; i++)
	i := open + 1
	if i < pair && declares(w.at(i).text) {
		i = w.declarations(i+1, pair, w.is(i, "var"), s)
	}
	w.loop(open, w.after(after, end), s)
	w.statements(i, pair, s)
	return w.statement(after, end, s)
}

// declarations reads a = 1, b = 2 after const, let or var.
func (w *walker) declarations(i, end int, isVar bool, s *scope) int {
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
		if isVar {
			w.hoist(target, s)
		}
		if i >= end || !w.is(i, ",") {
			break
		}
		i++
	}
	return i
}

// hoist declares the names of a var for the whole function, because it doesn't end with its block.
func (w *walker) hoist(i int, s *scope) {
	root := s
	for root.parent != nil && root.parent.function == s.function {
		root = root.parent
	}
	if root == s {
		return
	}
	for _, t := range w.tokens[i:max(i+1, w.at(i).pair)] {
		if t.kind == name {
			root.declare(t.text, value{state: unknown})
		}
	}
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

// pattern gives a value to a name, or to all names in { a, b: c, "d": e } and [a, b].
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
		if t.text == "{" && !rest {
			colon := j + 1
			switch word := key.text; {
			case key.kind == name, key.kind == text:
				if key.kind == text { // like { "x-id": a }
					word = string(key.raw)
				}
				if part = w.property(v, word); word == "length" {
					part.state = v.state // more likely a field with this name than how long a list is
				}
			case key.kind == number:
				part.path = ""
			case word == "[": // like { [name]: a }
				w.expressions(j+1, key.pair, s)
				part.path = ""
				colon = key.pair + 1
			}
			if w.is(colon, ":") {
				j = colon + 1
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
		for w.is(i, "@") { // like @Query("id") id
			for i++; w.at(i).kind == name && (w.is(i+1, ".") || w.is(i-1, ".") || w.is(i-1, "@")) || w.is(i, "."); i++ {
			}
			if w.is(i, "(") {
				i = w.at(i).pair + 1
			}
		}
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
	for ; i < end && !w.lost; i++ {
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
			if other := w.at(i + 1); i > 0 && other.kind == text && len(other.raw) > 0 && w.at(i-1).kind == name &&
				!(string(other.raw) == "string" && w.isTypeOf(i-1)) { // any text is still possible
				w.check(i-1, s)
			}
		}
	}
}

// isTypeOf reports whether typeof is in front of the value whose last name is at i.
func (w *walker) isTypeOf(i int) bool {
	for i >= 2 && (w.is(i-1, ".") || w.is(i-1, "?.")) && w.at(i-2).kind == name {
		i -= 2
	}
	return w.is(i-1, "typeof")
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
