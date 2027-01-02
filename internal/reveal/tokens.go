package reveal

import (
	"bytes"
	"strconv"
	"strings"
	"unicode/utf8"
)

// token is a word, a sign or a text of the code.
type token struct {
	kind       tokenKind
	start, end int
	word       string // the word or the sign. In PowerShell, in small letters
	text       []byte // what is in a text
	how        How    // what hides the text or the word
	number     int64
	space      bool // there is a space or a new line before it
}

type tokenKind uint8

const (
	atEnd    tokenKind = iota
	newLine            // where a statement can end. Not in JavaScript
	word               // a name, or a command
	variable           // $a in PowerShell
	text
	mixed  // a text with values in it, like `a ${b}`
	number // word is "" if it is no whole number
	sign
	option // -join or -Force in PowerShell
)

var signNames = func() (t [256]string) {
	for i := range t {
		t[i] = string([]byte{byte(i)})
	}
	return t
}()

// The signs with more than one letter, the longer ones first.
var longSigns = map[string][]string{
	"JavaScript": {"===", "!==", "**=", "...", "<<=", ">>=", "&&=", "||=", "??=", "=>", "==", "!=", "<=", ">=", "&&", "||", "??", "?.", "**", "+=", "-=", "*=", "/=", "%=", "^=", "|=", "&=", "++", "--", "<<", ">>"},
	"Python":     {"**=", "//=", "<<=", ">>=", "...", ":=", "**", "//", "<<", ">>", "==", "!=", "<=", ">=", "->", "+=", "-=", "*=", "/=", "%=", "^=", "|=", "&="},
	"PowerShell": {"&&", "||", "::", "..", "$(", "@(", "@{", "+=", "-=", "*=", "/=", "%=", "++", "--"},
}

var signsFrom = func() map[string]*[256][]string {
	all := map[string]*[256][]string{}
	for of, signs := range longSigns {
		all[of] = new([256][]string)
		for _, s := range signs {
			all[of][s[0]] = append(all[of][s[0]], s)
		}
	}
	return all
}()

func isLetter(c byte) bool {
	return c|0x20 >= 'a' && c|0x20 <= 'z' || c == '_' || c >= utf8.RuneSelf
}
func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// state is where the walker is in the code. To read a part again, it goes back to an earlier one.
type state struct {
	at, until int   // the next token is between them
	token     token // the one that is looked at now
	before    int   // where the one before it ended
	brackets  []byte
	outside   int  // how many brackets there were before this token
	after     bool // the token before is a value, so a "/" divides it
	indent    int  // Python: how far this line is from the left
	inLine    bool // the token isn't the first one of its line
	member    bool // the token before is a ".", so the next one is the name of something in a value
}

func (w *walker) next() {
	w.before = w.token.end
	w.member = w.token.kind == sign && (w.token.word == "." || w.token.word == "::")
	switch w.token.kind {
	case word:
		w.after = !(w.of == "JavaScript" && beforeValue[w.token.word])
	case variable, text, mixed, number:
		w.after = true
	case sign:
		w.after = w.token.word == ")" || w.token.word == "]" || w.token.word == "}"
	default:
		w.after = false
	}
	w.inLine = w.token.kind != newLine && w.token.end > 0
	if w.steps++; w.r.all > maxAll || w.steps&0xfff == 0 && w.r.ctx.Err() != nil {
		w.at = w.until // everything ends here
	}
	from := w.at
	space, line := w.blank()
	t := token{kind: sign, start: w.at, space: space}
	if line {
		t.kind, t.start, t.end = newLine, from, w.at
		w.token = t
		return
	}
	if w.at >= w.until {
		t.kind, t.end = atEnd, w.at
		w.token = t
		return
	}
	w.token, w.outside = t, len(w.brackets)
	switch c := w.code[w.at]; w.of {
	case "JavaScript":
		w.nextJavaScript(c)
	case "Python":
		w.nextPython(c)
	default:
		w.nextPowerShell(c)
	}
	w.at = max(w.at, w.token.start+1)
	w.token.end = w.at
}

// beforeValue are words of JavaScript after which a value comes, so a "/" after them starts a pattern.
var beforeValue = words("return typeof case in of delete void throw new else do instanceof yield await")

func words(s string) map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(s) {
		m[w] = true
	}
	return m
}

// blank goes to the next token, over spaces and comments. line is true if a statement ends here.
func (w *walker) blank() (space, line bool) {
	code := w.code[:w.until]
	start := w.at
	for w.at < len(code) {
		switch c := code[w.at]; {
		case c == ' ' || c == '\t' || c == '\r' || c == '\v' || c == '\f' || c == 0:
			w.at++
		case c == '\n':
			w.at++
			if w.of != "JavaScript" && w.token.kind != newLine && w.token.kind != atEnd && (len(w.brackets) == 0 || w.brackets[len(w.brackets)-1] == '{') {
				line = true
			}
			if w.of == "Python" {
				w.indent = 0
				for w.at < len(code) && (code[w.at] == ' ' || code[w.at] == '\t') {
					w.at++
					w.indent++
				}
			}
		case c == '#' && (w.of == "Python" || w.of == "PowerShell" && (w.at == 0 || !isLetter(code[w.at-1]) && !isDigit(code[w.at-1]))), c == '#' && w.at == 0:
			w.skipTo("\n")
		case c == '/' && w.of == "JavaScript" && w.has("//"):
			w.skipTo("\n")
		case c == '/' && w.of == "JavaScript" && w.has("/*"):
			w.at += 2
			w.skipTo("*/")
			w.at = min(w.at+2, len(code))
		case c == '<' && w.of == "PowerShell" && w.has("<#"):
			w.at += 2
			w.skipTo("#>")
			w.at = min(w.at+2, len(code))
		case c == '\\' && w.of == "Python" && w.has("\\\n"), c == '`' && w.of == "PowerShell" && w.has("`\n"):
			w.at += 2
		case c == '\\' && w.of == "Python" && w.has("\\\r\n"), c == '`' && w.of == "PowerShell" && w.has("`\r\n"):
			w.at += 3
		default:
			return w.at > start, line
		}
	}
	return w.at > start, line
}

func (w *walker) has(s string) bool {
	return w.until-w.at >= len(s) && string(w.code[w.at:w.at+len(s)]) == s
}

func (w *walker) skipTo(s string) {
	if n := bytes.Index(w.code[w.at:w.until], []byte(s)); n >= 0 {
		w.at += n
	} else {
		w.at = w.until
	}
}

func (w *walker) nextSign(c byte) {
	w.token.word = signNames[c]
	for _, s := range signsFrom[w.of][c] {
		if w.has(s) {
			w.token.word = s
			break
		}
	}
	w.at += len(w.token.word)
	switch last := w.token.word[len(w.token.word)-1]; last {
	case '(', '[', '{':
		w.brackets = append(w.brackets, last)
	case ')', ']', '}':
		if n := len(w.brackets); n > 0 {
			w.brackets = w.brackets[:n-1]
		}
	}
}

func (w *walker) nextNumber() {
	start := w.at
	for w.at < w.until && (isDigit(w.code[w.at]) || isLetter(w.code[w.at])) {
		w.at++
	}
	s := string(w.code[start:w.at])
	w.token.kind = number
	if w.at+1 < w.until && w.code[w.at] == '.' && isDigit(w.code[w.at+1]) {
		w.at++
		for w.at < w.until && isDigit(w.code[w.at]) {
			w.at++
		}
		return
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil && len(s) > 2 {
		n, err = strconv.ParseInt(s, 0, 64)
	}
	if err == nil {
		w.token.number, w.token.word = n, "0"
	}
}

func (w *walker) nextJavaScript(c byte) {
	switch {
	case isLetter(c) || c == '$' || c == '\\':
		w.name(c)
	case isDigit(c):
		w.nextNumber()
	case c == '"' || c == '\'':
		w.at++
		w.quoted(c, false)
	case c == '`':
		w.at++
		start := w.at
		w.template('`')
		w.token.text = w.code[start:max(start, min(w.at-1, w.until))]
		if w.token.kind = mixed; !bytes.Contains(w.token.text, []byte("${")) {
			w.token.kind = text
			w.token.text, w.token.how = unescaped(w.token.text, w.of)
		}
	case c == '/' && !w.after:
		n, read := patternEnd(w.code[w.at:w.until])
		if n == 0 {
			w.r.spend(read) // each "/" of a strange file can go to the end of the line
		} else {
			w.at += n
			w.token.kind, w.token.word = number, "" // a pattern is no text
			return
		}
		w.nextSign(c)
	default:
		w.nextSign(c)
	}
}

// name reads a name. In JavaScript, \u0065val is the same as eval.
func (w *walker) name(c byte) {
	start := w.at
	for w.at < w.until {
		if c = w.code[w.at]; !isLetter(c) && !isDigit(c) && c != '$' {
			if c != '\\' || w.at+1 >= w.until || w.code[w.at+1] != 'u' {
				break
			}
			w.at++
		}
		w.at++
	}
	w.token.kind = word
	name := w.code[start:w.at]
	if bytes.IndexByte(name, '\\') >= 0 {
		name, w.token.how = unescaped(name, w.of)
	}
	if len(name) == 1 {
		w.token.word = signNames[name[0]]
		return
	}
	w.token.word = string(name)
}

// patternEnd gives the length of a pattern like /a[/]b/g, or 0 if it is none, and how much it has read.
func patternEnd(code []byte) (length, read int) {
	inList := false
	for i := 1; i < len(code); i++ {
		switch code[i] {
		case '\n':
			return 0, i
		case '\\':
			i++
		case '[':
			inList = true
		case ']':
			inList = false
		case '/':
			if !inList {
				return i + 1, i
			}
		}
	}
	return 0, len(code)
}

// quoted reads a text until its end. The first quote is behind it already.
func (w *walker) quoted(quote byte, raw bool) {
	start := w.at
	escaped := false
	for w.at < w.until && w.code[w.at] != quote && w.code[w.at] != '\n' {
		if w.code[w.at] == '\\' {
			escaped = true
			if w.at++; w.at+1 < w.until && w.code[w.at] == '\r' && w.code[w.at+1] == '\n' {
				w.at++
			}
		}
		w.at++
	}
	w.at = min(w.at, w.until)
	w.token.kind, w.token.text = text, w.code[start:w.at:w.at]
	if escaped && !raw {
		w.token.text, w.token.how = unescaped(w.token.text, w.of)
	}
	if w.at < w.until && w.code[w.at] == quote {
		w.at++
	}
}

// template goes to the end of a text that can have code in it. In the code, there can be texts again.
func (w *walker) template(quote byte) {
	type part struct {
		quote    byte // "" for code
		brackets int
	}
	stack := []part{{quote: quote}}
	escape := byte('\\')
	if w.of == "PowerShell" {
		escape = '`'
	}
	for w.at < w.until && len(stack) > 0 {
		c, top := w.code[w.at], &stack[len(stack)-1]
		w.at++
		if top.quote != 0 {
			switch {
			case c == escape && top.quote != '\'':
				w.at++
			case c == top.quote:
				if w.of == "PowerShell" && w.at < w.until && w.code[w.at] == c {
					w.at++ // "" is one quote
					continue
				}
				stack = stack[:len(stack)-1]
			case c == '$' && w.at < w.until && top.quote != '\'' && (w.of == "JavaScript" && top.quote == '`' && w.code[w.at] == '{' || w.of == "PowerShell" && w.code[w.at] == '('):
				w.at++
				if len(stack) < maxDepth {
					stack = append(stack, part{})
				}
			}
			continue
		}
		switch c {
		case '"', '\'', '`':
			if c != '`' || w.of == "JavaScript" {
				stack = append(stack, part{quote: c})
			}
		case '(', '{':
			top.brackets++
		case ')', '}':
			if top.brackets--; top.brackets < 0 {
				stack = stack[:len(stack)-1]
			}
		}
	}
	w.at = min(w.at, w.until)
}

// unescaped replaces \x69 and the like. It only counts as hidden if a normal letter is written like that.
func unescaped(s []byte, of string) ([]byte, How) {
	out := make([]byte, 0, len(s))
	var how How
	add := func(n int64, digits int) {
		if n > ' ' && n < 0x7f && digits > 1 {
			how |= Letters
		}
		out = letter(out, n)
	}
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' || i+1 == len(s) {
			out = append(out, s[i])
			continue
		}
		i++
		digits := 0
		switch c := s[i]; c {
		case 'n':
			out = append(out, '\n')
		case 't':
			out = append(out, '\t')
		case 'r':
			out = append(out, '\r')
		case 'a', 'b', 'f', 'v', 'e':
			out = append(out, ' ')
		case '\n':
		case '\r':
			if i+1 < len(s) && s[i+1] == '\n' {
				i++
			}
		case 'x':
			digits = 2
		case 'u':
			digits = 4
			if i+1 < len(s) && s[i+1] == '{' {
				if end := bytes.IndexByte(s[i:min(len(s), i+10)], '}'); end > 2 {
					if n, err := strconv.ParseInt(string(s[i+2:i+end]), 16, 64); err == nil {
						add(n, 4)
						i += end
						continue
					}
				}
			}
		case 'U':
			digits = 8
		case '0', '1', '2', '3', '4', '5', '6', '7':
			n, used := int64(0), 0
			for used < 3 && i+used < len(s) && s[i+used] >= '0' && s[i+used] <= '7' {
				n = n*8 + int64(s[i+used]-'0')
				used++
			}
			add(n, used)
			i += used - 1
		case '\\', '\'', '"', '`', '$':
			out = append(out, c)
		default:
			if of != "JavaScript" {
				out = append(out, '\\')
			}
			out = append(out, c)
		}
		if digits > 0 {
			n, err := int64(0), strconv.ErrSyntax
			if i+digits < len(s) {
				n, err = strconv.ParseInt(string(s[i+1:i+1+digits]), 16, 64)
			}
			if err != nil {
				out = append(out, s[i])
				continue
			}
			add(n, digits)
			i += digits
		}
	}
	return out, how
}

func (w *walker) nextPython(c byte) {
	switch {
	case isLetter(c):
		start := w.at
		w.name(c)
		if w.at < w.until && w.at-start <= 2 && (w.code[w.at] == '"' || w.code[w.at] == '\'') {
			if kind := strings.ToLower(w.token.word); strings.Trim(kind, "rbfu") == "" {
				w.pythonText(strings.Contains(kind, "r"), strings.Contains(kind, "f"))
			}
		}
	case isDigit(c):
		w.nextNumber()
	case c == '"' || c == '\'':
		w.pythonText(false, false)
	default:
		w.nextSign(c)
	}
}

func (w *walker) pythonText(raw, format bool) {
	quote := w.code[w.at]
	w.token.word, w.token.how = "", 0
	if three := strings.Repeat(string(quote), 3); w.has(three) {
		w.at += 3
		start := w.at
		for w.at < w.until && !w.has(three) {
			if w.code[w.at] == '\\' {
				w.at++
			}
			w.at++
		}
		w.at = min(w.at, w.until)
		w.token.kind, w.token.text = text, w.code[start:w.at:w.at]
		w.at = min(w.at+3, w.until)
		if !raw && bytes.IndexByte(w.token.text, '\\') >= 0 {
			w.token.text, w.token.how = unescaped(w.token.text, w.of)
		}
	} else {
		w.at++
		w.quoted(quote, raw)
	}
	if format && bytes.IndexByte(w.token.text, '{') >= 0 {
		w.token.kind = mixed
	}
}

func (w *walker) nextPowerShell(c byte) {
	code := w.code[:w.until]
	after := func(n int) byte {
		if w.at+n < len(code) {
			return code[w.at+n]
		}
		return 0
	}
	switch {
	case isLetter(c) || c == '`' && isLetter(after(1)):
		w.powerShellWord()
	case isDigit(c):
		w.nextNumber()
	case c == '$' && after(1) == '{':
		w.at += 2
		start := w.at
		for w.at < len(code) && code[w.at] != '}' {
			w.at++
		}
		w.token.kind, w.token.word = variable, strings.ToLower(string(code[start:w.at]))
		w.at++
	case c == '$' && (isLetter(after(1)) || isDigit(after(1))):
		w.at++
		start := w.at
		for w.at < len(code) && (isLetter(code[w.at]) || isDigit(code[w.at]) || code[w.at] == ':' && isLetter(after(1))) {
			w.at++
		}
		w.token.kind, w.token.word = variable, strings.ToLower(string(code[start:w.at]))
	case c == '-' && isLetter(after(1)):
		w.at++
		w.token.kind = option
		w.powerShellWord()
		w.token.kind = option
	case c == '\'':
		w.at++
		start := w.at
		double := false
		for w.at < len(code) && (code[w.at] != '\'' || after(1) == '\'') {
			if code[w.at] == '\'' {
				double = true
				w.at++
			}
			w.at++
		}
		w.at = min(w.at, len(code))
		w.token.kind, w.token.text = text, code[start:w.at:w.at]
		if double {
			w.token.text = bytes.ReplaceAll(w.token.text, []byte("''"), []byte("'"))
		}
		w.at++
	case c == '"':
		w.at++
		start := w.at
		w.template('"')
		w.token.kind, w.token.text = mixed, code[start:max(start, w.at-1)]
	case c == '@' && (after(1) == '\'' || after(1) == '"'):
		quote := after(1)
		w.at += 2
		w.skipTo("\n")
		start := min(w.at+1, len(code))
		w.skipTo("\n" + string(quote) + "@")
		end := max(start, w.at)
		w.at += 3
		w.token.kind, w.token.text = text, bytes.TrimSuffix(code[start:end:end], []byte("\r"))
		if quote == '"' {
			w.token.kind = mixed
		}
	default:
		w.nextSign(c)
	}
	w.at = min(w.at, w.until)
}

// powerShellWord reads a word like Write-Host. A backtick in it does nothing, so I`E`X is iex.
func (w *walker) powerShellWord() {
	start, ticks, big := w.at, false, false
	for w.at < w.until {
		c := w.code[w.at]
		if c == '`' && w.at+1 < w.until && isLetter(w.code[w.at+1]) {
			ticks = true
		} else if !isLetter(c) && !isDigit(c) && (c != '-' || w.member || w.token.kind == option || w.at+1 >= w.until || !isLetter(w.code[w.at+1])) {
			break
		}
		big = big || c >= 'A' && c <= 'Z'
		w.at++
	}
	name := w.code[start:w.at]
	if ticks {
		name, w.token.how = bytes.ReplaceAll(name, []byte("`"), nil), Pieces
	}
	if big {
		name = bytes.ToLower(name)
	}
	w.token.kind, w.token.word = word, string(name)
}
