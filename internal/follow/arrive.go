package follow

// This file decides what happens when a value from a visitor reaches a function of Rules.Into.

// isProblem reports whether a value that reaches a function is what the rules look for.
func (w *walker) isProblem(v value) bool {
	return v.state == visitor && (w.Text == nil || v.about) && (w.Before == nil || w.Before.MatchString(v.front))
}

// putArguments remembers that a function gets a value from a visitor on a line. Without Rules.Text, the
// value alone is a problem, so the line isn't safe because another text in it is.
func (w *walker) putArguments(list []value, line int) {
	if w.Text != nil {
		return
	}
	for _, v := range list {
		if v.state == visitor {
			w.put(line, visitor)
		}
	}
}

// putSafe is for a function that gets a value without a text around it, like res.redirect(page). If the
// value is safe, for example after a check, the line is too.
func (w *walker) putSafe(v value, line int) {
	if w.Text == nil && v.pieces == nil {
		w.put(line, v.state)
	}
}

// hasOption reports whether a function gets an option of Rules.Unless, like the root in
// res.sendFile(name, { root: "files" }), also if the options are in a variable.
func (w *walker) hasOption(path string, open int) bool {
	if w.Unless == nil {
		return false
	}
	if w.options == nil {
		w.findOptions()
	}
	for i := open + 1; i < w.at(open).pair; i++ {
		var keys map[string]bool
		switch t := w.at(i); {
		case t.kind == sign && t.text == "{":
			keys = w.keys(i)
		case t.kind == name && !w.is(i-1, ".") && !w.is(i-1, "?."):
			keys = w.options[t.text]
		}
		if w.anyOption(path, keys) {
			return true
		}
		if w.at(i).pair > i {
			i = w.at(i).pair
		}
	}
	return false
}

func (w *walker) anyOption(path string, keys map[string]bool) bool {
	for key := range keys {
		if w.Unless.MatchString(path + "." + key) {
			return true
		}
	}
	return false
}

// findOptions looks for a = { b: c }, a: T = { b: c } and a.b = c.
func (w *walker) findOptions() {
	w.options = map[string]map[string]bool{}
	for i, t := range w.tokens {
		if t.kind != sign || t.text != "=" || w.at(i-1).kind != name {
			continue
		}
		word, keys := w.at(i-1).text, map[string]bool{}
		switch {
		case w.is(i-2, ".") && w.at(i-3).kind == name:
			keys[word] = true
			word = w.at(i - 3).text
		case w.is(i+1, "{") && w.at(i+1).kind == sign:
			if w.is(i-2, ":") && w.at(i-3).kind == name {
				word = w.at(i - 3).text
			}
			keys = w.keys(i + 1)
		}
		if w.options[word] == nil {
			w.options[word] = map[string]bool{}
		}
		for key := range keys {
			w.options[word][key] = true
		}
	}
}

// keys returns the keys of { a: 1, "b": 2, c, ...d }. Those of d count too, if they are known already.
func (w *walker) keys(open int) map[string]bool {
	keys := map[string]bool{}
	for i := open + 1; i < w.at(open).pair && len(keys) < 50; i++ { // more aren't options
		t := w.at(i)
		starts := i == open+1 || w.is(i-1, ",")
		switch {
		case starts && t.kind == name:
			keys[t.text] = true
		case starts && t.kind == text:
			keys[string(t.raw)] = true
		case starts && t.text == "..." && w.at(i+1).kind == name:
			for key := range w.options[w.at(i+1).text] {
				keys[key] = true
			}
		}
		if t.pair > i {
			i = t.pair
		}
	}
	return keys
}
