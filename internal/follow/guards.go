package follow

import (
	"slices"
	"strings"
)

// This file understands checks that only let fixed values or numbers through, like
//
//	if (!["name", "age"].includes(sort)) return;
//
// Below this line, sort is safe. What a condition says about a value holds in one block: inside
// of the if, or after it, if the other way ends with return or throw. All other checks are in
// check: after them, a value is unknown.

// trusted says that a value was checked, and where.
type trusted struct {
	path    string    // like sort or req.query.sort
	base    *variable // the first name of it, or nil if the file doesn't declare it
	version int       // of the variable. Another one means that it got a new value since then
}

// comparing are the functions in guard. They only look at a value, and do nothing with it.
var comparing = map[string]bool{"includes": true, "has": true, "indexOf": true, "isNaN": true, "isFinite": true, "isInteger": true, "isSafeInteger": true}

// maxTrusted is how many values one condition can check. More of them just stay unknown.
const maxTrusted = 20

// guards reads a condition. yes are the values that are safe if it is true, and no if it is false.
func (w *walker) guards(i, end int, s *scope) (yes, no []trusted) {
	for j := i; j < end; j++ {
		if t := w.at(j); t.kind == sign && (changes[t.text] || t.text == "++" || t.text == "--") {
			return nil, nil // the value can be another one after the check
		}
	}
	trust := func(paths []string) (list []trusted) {
		for _, p := range paths {
			t := trusted{path: p, base: s.find(baseOf(p))}
			if t.base != nil {
				t.version = t.base.version
			}
			list = append(list, t)
		}
		return list
	}
	a, b := w.either(i, end, s)
	return trust(a), trust(b)
}

func baseOf(path string) string {
	base, _, _ := strings.Cut(path, ".")
	return base
}

// either reads a || b, a && b or only one of them.
func (w *walker) either(i, end int, s *scope) (yes, no []string) {
	for _, op := range []string{"||", "&&"} {
		start, found := i, false
		for j := i; j <= end; j++ {
			t := w.at(j)
			if j < end && t.pair > j {
				j = t.pair
				continue
			}
			if j < end && t.kind == sign && (t.text == "?" || t.text == "??" || t.text == "," || t.text == "=>") {
				return nil, nil
			}
			if j < end && (t.kind != sign || t.text != op) || j == end && !found {
				continue
			}
			var a, b []string
			if op == "||" {
				a, b = w.either(start, j, s)
			} else {
				a, b = w.guard(start, j, s)
			}
			if op == "&&" { // !(a && b) is !a || !b
				a, b = b, a
			}
			// Both ways must say it for "or". One is enough for "and".
			if !found {
				yes, no = a, b
			} else {
				yes = slices.DeleteFunc(yes, func(p string) bool { return !slices.Contains(a, p) })
				for _, p := range b {
					if !slices.Contains(no, p) && len(no) < maxTrusted {
						no = append(no, p)
					}
				}
			}
			start, found = j+1, true
		}
		if found {
			if op == "&&" {
				yes, no = no, yes
			}
			return yes, no
		}
	}
	return w.guard(i, end, s)
}

// guard reads one check. When it doesn't know it, it says nothing.
func (w *walker) guard(i, end int, s *scope) (yes, no []string) {
	if i >= end {
		return nil, nil
	}
	if w.is(i, "(") && w.at(i).pair == end-1 {
		return w.either(i+1, end-1, s)
	}
	if after, isIn := w.position(end); after > i {
		if path := w.indexOf(i, after, s); path == "" {
			return nil, nil
		} else if isIn {
			return []string{path}, nil
		} else {
			return nil, []string{path}
		}
	}
	equal := -1 // where the === is
	for j := i; j < end; j++ {
		t := w.at(j)
		switch {
		case t.pair > j:
			j = t.pair
		case t.kind == name && (t.text == "in" || t.text == "instanceof" || t.text == "as"):
			return nil, nil
		case t.kind != sign || t.text == "." || t.text == "?." || t.text == "!":
		case equal < 0 && (t.text == "===" || t.text == "==" || t.text == "!==" || t.text == "!="):
			equal = j
		default:
			return nil, nil // like a + b or a < b
		}
	}
	if equal > 0 {
		var path string
		if w.isLiteral(equal+1, end) {
			path = w.compared(i, equal, w.at(equal+1))
		} else if w.isLiteral(i, equal) {
			path = w.compared(equal+1, end, w.at(i))
		}
		if path == "" {
			return nil, nil
		}
		if w.at(equal).text[0] == '!' {
			return nil, []string{path}
		}
		return []string{path}, nil
	}
	if w.is(i, "!") {
		yes, no = w.guard(i+1, end, s)
		return no, yes
	}

	open := w.at(end - 1).pair
	if !w.is(end-1, ")") || open <= i || w.at(open-1).kind != name {
		return nil, nil
	}
	path, after := w.pathAt(open+1, end-1)
	if w.is(after, "as") { // of TypeScript, like in allowed.includes(sort as Column)
		after = w.castEnd(after+1, end-1)
	}
	if path == "" || after != end-1 && !w.is(after, ",") {
		return nil, nil
	}
	word := w.at(open - 1).text
	switch {
	case open-1 == i:
		if s.find(word) != nil { // a function of this file with the same name
			return nil, nil
		}
		switch word {
		case "isFinite": // also a text is fine, if all of it is a number
			return []string{path}, nil
		case "isNaN":
			return nil, []string{path}
		}
	case !w.is(open-2, ".") && !w.is(open-2, "?."):
	case open-3 == i && w.is(i, "Number") && s.find("Number") == nil:
		// Number.isNaN isn't here, because it is also false for a text.
		if word == "isInteger" || word == "isSafeInteger" || word == "isFinite" {
			return []string{path}, nil
		}
	case word == "includes" && w.listAt(i, open-2, s) == array, word == "has" && w.listAt(i, open-2, s) == set:
		return []string{path}, nil
	}
	return nil, nil
}

// position reads the end of allowed.indexOf(sort) === -1. It returns where the comparison starts, or 0,
// and whether the value is in the list if it is true.
func (w *walker) position(end int) (start int, isIn bool) {
	number := string(w.at(end - 1).raw)
	i := end - 2
	if w.is(i, "-") {
		number = "-" + number
		i--
	}
	if !w.is(i-1, ")") {
		return 0, false
	}
	switch w.at(i).text + number {
	case "!==-1", "!=-1", ">-1", ">=0":
		return i, true
	case "===-1", "==-1", "<0":
		return i, false
	}
	return 0, false
}

// indexOf returns the value in allowed.indexOf(sort).
func (w *walker) indexOf(i, end int, s *scope) string {
	open := w.at(end - 1).pair
	if open-2 <= i || !w.is(open-1, "indexOf") || !w.is(open-2, ".") {
		return ""
	}
	if path, after := w.pathAt(open+1, end-1); after == end-1 && w.listAt(i, open-2, s) == array {
		return path
	}
	return ""
}

// isLiteral reports whether there is only a text or a number, like "name".
func (w *walker) isLiteral(i, end int) bool {
	t := w.at(i)
	return end == i+1 && (t.kind == number || t.kind == text && t.text != "/")
}

// compared returns the value that is the same as a text or a number, for sort or typeof id.
func (w *walker) compared(i, end int, with token) string {
	isType := w.is(i, "typeof")
	if isType {
		i++
	}
	path, after := w.pathAt(i, end)
	if after != end || isType && string(with.raw) != "number" && string(with.raw) != "bigint" && string(with.raw) != "boolean" {
		return ""
	}
	return path
}

// pathAt reads a.b.c, and returns the place after it.
func (w *walker) pathAt(i, end int) (path string, after int) {
	for ; i < end && w.at(i).kind == name; i += 2 {
		if path += w.at(i).text; len(path) > maxPath {
			return "", i
		}
		if i+1 >= end || !w.is(i+1, ".") && !w.is(i+1, "?.") {
			return path, i + 1
		}
		path += "."
	}
	return "", i
}

// listKind says how a list compares: a text also has includes, but that lets a part of it through.
type listKind int

const (
	noList listKind = iota
	array           // includes
	set             // has
)

// listAt reads a list in which everything is fixed: ["a", B], new Set(["a"]), Object.freeze(["a"]), or a
// variable with one of them that nobody changes.
func (w *walker) listAt(i, end int, s *scope) listKind {
	t := w.at(i)
	if after := max(i, t.pair) + 1; after < end && w.is(after, "as") && w.castEnd(after+1, end) == end {
		end = after // ["a"] as const
	}
	switch {
	case t.text == "(" && t.kind == sign && t.pair == end-1:
		return w.listAt(i+1, end-1, s)
	case t.text == "[" && t.kind == sign && t.pair == end-1:
		for j := i + 1; j < end-1; j++ {
			switch item := w.at(j); {
			case w.is(j, "...") && w.is(j+2, ",") || w.is(j, "...") && j+2 == end-1:
				if j++; w.listAt(j, j+1, s) == noList {
					return noList
				}
			case item.kind == name:
				if v := w.lookup(item.text, s); item.text != "null" && item.text != "true" && item.text != "false" && (v.state > safe || v.object) {
					return noList
				}
			case !w.isLiteral(j, j+1):
				return noList
			}
			if j++; j < end-1 && !w.is(j, ",") {
				return noList
			}
		}
		return array
	case t.kind != name:
		return noList
	case i+1 == end:
		v := s.find(t.text)
		if v == nil || w.changed[t.text] > fixed || w.given[t.text] && !v.frozen {
			return noList
		}
		return v.list
	case t.text == "new" && w.is(i+1, "Set") && s.find("Set") == nil:
		for i += 2; w.is(i, "<"); { // the type
			if i = w.generics(i); i < 0 {
				return noList
			}
		}
		if w.is(i, "(") && w.at(i).pair == end-1 && w.listAt(i+1, end-1, s) == array {
			return set
		}
	case w.isFreeze(i) && w.at(i+3).pair == end-1:
		return w.listAt(i+4, end-1, s)
	}
	return noList
}

func (w *walker) isFreeze(i int) bool {
	return w.is(i, "Object") && w.is(i+1, ".") && w.is(i+2, "freeze") && w.is(i+3, "(")
}

// trust makes values safe in a block.
func (s *scope) trust(list []trusted) {
	for _, t := range list {
		if s.trusted == nil {
			s.trusted = map[string]trusted{}
		}
		s.trusted[t.path] = t
	}
}

// with returns a block for a part of an expression in which more values are safe.
func (s *scope) with(list []trusted) *scope {
	if len(list) == 0 || s.depth > 2*maxDepth {
		return s
	}
	s = s.block()
	s.trust(list)
	return s
}

// isTrusted reports whether a check has let this value through, and it is still the same one.
func (w *walker) isTrusted(path string, s *scope) bool {
	base := baseOf(path)
	var v *variable
	looked := false
	for b := s; b != nil; b = b.parent {
		if t, ok := b.trusted[path]; ok {
			if !looked {
				v, looked = s.find(base), true
			}
			if t.base != v || v != nil && t.version != v.version {
				return false
			}
			// In another function, it can run after each change of the variable.
			sure := w.changed[base] <= safe || v != nil && b.function == s.function
			return sure && w.inside[base] <= safe
		}
		if b.hoisted { // it can also run before the check
			return false
		}
	}
	return false
}

// afterIf makes the values safe that are safe in both ways: it is one of the list, or it gets
// a fixed value, like in if (!allowed.includes(sort)) sort = "name". start is where the statement
// starts that runs otherwise.
func (w *walker) afterIf(list []trusted, start int, s *scope) {
	if w.is(start, "{") {
		start++
	}
	if !w.gotFixed[start] {
		return
	}
	for _, t := range list {
		if t.path == w.at(start).text {
			s.trust([]trusted{t})
		}
	}
}
