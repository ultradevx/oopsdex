package reveal

import (
	"bytes"
	"strings"
)

// pipeline reads a value or a command of PowerShell, and the commands after a "|".
func (w *walker) pipeline() value {
	start := w.token.start
	v := w.expression(0)
	for w.is("|") && !w.r.stopped() {
		w.next()
		for w.token.kind == newLine {
			w.next()
		}
		in := v
		w.piped = &in
		switch {
		case w.is("%"):
			w.next()
			v = w.arguments("foreach-object", start)
		case w.is("?"):
			w.next()
			v = w.arguments("where-object", start)
		case w.token.kind == word:
			v = w.command()
		default:
			v = w.expression(0)
		}
		w.piped = nil
		if v.from = nil; v.at == 0 {
			v.at = start
		}
		w.know(start, &v)
	}
	return v
}

// command reads a command with its arguments.
func (w *walker) command() value {
	t := w.token
	w.next()
	name := t.word
	if more := w.bare(); len(more) > 0 {
		name += strings.ToLower(string(more))
	}
	if t.how != 0 {
		v := textOf([]byte(name), t.start)
		v.how = t.how
		w.fold(t.start, w.before, "", v)
	}
	return w.arguments(name, t.start)
}

// bare goes to the end of a word without quotes, like the rest of https://example.com/a. Its first part is read
// already.
func (w *walker) bare() []byte {
	if w.token.space || w.token.kind == atEnd || w.token.kind == newLine || bytes.IndexByte([]byte("|;(){},'\"$@"), w.code[w.token.start]) >= 0 {
		return nil
	}
	start := w.token.start
	i := start
	for i < w.until && bytes.IndexByte([]byte("|;(){},'\"$ \t\r\n"), w.code[i]) < 0 {
		i++
	}
	w.brackets = w.brackets[:min(w.outside, len(w.brackets))]
	w.at = i
	w.token = token{kind: word, start: start, end: i}
	w.next()
	return w.code[start:i]
}

// arguments reads what comes after the name of a command, and calls it.
func (w *walker) arguments(name string, start int) value {
	piped := w.piped
	w.piped = nil
	if !w.deeper() {
		return value{}
	}
	var args []value
	list := false // the last sign was a comma
	add := func(v value) {
		if n := len(args); list && n > 0 {
			args[n-1] = w.calculate(args[n-1], ",", v, [3]int{})
			list = false
			return
		}
		args = append(args, v)
	}
	for !w.r.stopped() {
		t := w.token
		stop := t.kind == atEnd || t.kind == newLine
		if t.kind == sign {
			switch t.word {
			case "|", ";", ")", "}", "]", "&&", "||":
				stop = true
			case ",":
				w.next()
				list = true
				for w.token.kind == newLine {
					w.next()
				}
				continue
			}
		}
		if stop {
			break
		}
		switch {
		case t.kind == option:
			w.next()
			w.take(":")
		case t.kind == text || t.kind == mixed || t.kind == variable, t.kind == sign && (t.word == "(" || t.word == "$(" || t.word == "@(" || t.word == "[" || t.word == "{" || t.word == "@{" || t.word == ","):
			add(w.one())
		default:
			w.next()
			rest := w.bare()
			v := textOf(w.code[t.start:max(t.end, t.start+len(rest)+t.end-t.start):max(t.end, t.start+len(rest)+t.end-t.start)], t.start)
			v.plain = v.text
			add(v)
		}
		if w.token.start == t.start && w.token.kind != atEnd {
			w.next()
		}
	}
	w.depth--
	return w.runCommand(name, args, piped, start)
}

// callOperator is & and . before a command that is in a text, like & ('ie' + 'x').
func (w *walker) callOperator(t token) value {
	piped := w.piped
	w.piped = nil
	at := w.token.start
	if w.token.kind == word {
		w.piped = piped
		return w.command()
	}
	v := w.one()
	if v.kind != isText || !v.known || len(v.text) > 200 {
		if v.shut {
			w.shut(at)
		}
		w.piped = piped
		return w.arguments("", at)
	}
	if v.how == 0 && v.from != nil { // the name is in a variable
		v.how, v.plain = Pieces, nil
		w.fold(at, w.before, "", v)
	}
	w.piped = piped
	return w.arguments(strings.ToLower(string(v.text)), t.start)
}

func (w *walker) runCommand(name string, args []value, piped *value, at int) value {
	var first value
	switch {
	case len(args) > 0:
		first = args[0]
	case piped != nil:
		first = *piped
	}
	unknown := value{shut: isShut(args...) || piped != nil && isShut(*piped)}
	switch strings.TrimSuffix(strings.TrimPrefix(name, `microsoft.powershell.utility\`), ".exe") {
	case "iex", "invoke-expression", "invoke-command", "icm":
		return w.runText(first, "PowerShell", at)
	case "mshta", "regsvr32", "rundll32", "powershell", "pwsh", "cmd", "msiexec", "wscript", "cscript":
		w.runs = true
		return unknown
	case "write-output", "echo", "write", "out-string", "tee-object", "select-object", "select":
		if piped != nil {
			first = *piped
		}
		return first
	case "foreach-object", "foreach":
		if first.kind == isBlock && piped != nil {
			if v := w.each(first.block, *piped); v.kind != isUnknown {
				return v
			}
		}
		return unknown
	case "new-object":
		if first.kind != isText || len(first.text) > 100 {
			return unknown
		}
		list := args[1:]
		if len(list) == 1 && list[0].kind == isList && len(list[0].list) > 0 {
			list = list[0].list
		}
		return w.construct(strings.ToLower(string(first.text)), list, unknown)
	case "set-variable", "sv", "set-item", "si":
		if len(args) == 2 && first.kind == isText && len(first.text) < 100 {
			w.assign(strings.TrimPrefix(strings.ToLower(string(first.text)), "variable:"), args[1])
		}
		return value{}
	case "get-variable", "gv", "get-item", "gi", "get-content", "gc":
		if name := strings.ToLower(string(first.text[:min(len(first.text), 100)])); first.kind == isText && (name != "" && strings.HasPrefix(name, "variable:") || strings.HasSuffix(strings.SplitN(name, "-", 2)[0], "v")) {
			if v := w.find(strings.TrimPrefix(name, "variable:")); v != nil {
				return w.readVariable(v, at)
			}
		}
		return unknown
	}
	return unknown
}

// cast reads a type like [char], and the value after it.
func (w *walker) cast() value {
	var name strings.Builder
	at := w.token.start
	for open := 1; w.token.kind != atEnd && w.token.kind != newLine && name.Len() < 200; {
		if w.is("[") {
			open++
		} else if w.is("]") {
			if open--; open == 0 {
				break
			}
		}
		name.WriteString(w.token.word)
		w.next()
	}
	w.take("]")
	of := strings.TrimPrefix(name.String(), "system.")
	switch t := w.token; {
	case t.kind == text, t.kind == mixed, t.kind == number, t.kind == variable, t.kind == option && (t.word == "join" || t.word == "split"),
		t.kind == sign && (t.word == "(" || t.word == "$(" || t.word == "@(" || t.word == "[" || t.word == "," || t.word == "-"):
		v := w.one()
		if t.kind == variable && w.before == t.end {
			w.castOn = t
		}
		return w.convert(of, v)
	}
	return value{kind: isName, text: []byte(of), at: at}
}

// convert is [char]105 and the like.
func (w *walker) convert(of string, v value) value {
	v = w.copyOf(v)
	switch of {
	case "char":
		if v.kind == isNumber {
			return w.letters([]value{v}, value{})
		}
		if v.kind == isText && len(v.text) > 1 {
			return w.letters([]value{toNumber(v)}, v)
		}
		return v
	case "char[]":
		list := w.listOf(v)
		if list.kind != isList || len(list.list) == 0 || list.list[0].kind != isNumber {
			return list
		}
		return w.mapped(value{kind: isName, text: []byte("chr")}, list, value{shut: isShut(v)})
	case "string", "regex":
		if v.kind == isList && len(v.list) > 1 {
			space := textOf([]byte(" "), 0)
			return w.join(v, &space)
		}
		return w.toText(v, value{})
	case "byte[]":
		if v.kind == isUnknown {
			return v
		}
		return w.bytesOf(v)
	case "int", "byte", "int32", "int16", "uint16", "int64", "long", "uint32", "sbyte":
		if n := toNumber(v); n.kind == isNumber {
			return n
		}
		return toCode(v)
	case "int[]", "string[]", "object[]", "array", "object", "scriptblock", "io.memorystream", "io.streamreader", "void":
		return v
	}
	return value{shut: isShut(v)}
}
