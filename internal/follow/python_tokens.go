package follow

import (
	"bytes"
	"strings"
)

// Python has blocks by spaces, so its tokens say where a line of code ends, and where a block starts and
// ends. These are signs too. indent and dedent are a pair, like brackets.
const (
	newline = "\n"
	indent  = "\n{"
	dedent  = "\n}"
)

// signs of Python with more than one letter, the longest first.
var pythonSigns = []string{"**=", "//=", ">>=", "<<=", "...", "->", ":=", "==", "!=", "<=", ">=", "<>", "+=", "-=", "*=", "/=", "%=",
	"@=", "&=", "|=", "^=", "**", "//", "<<", ">>"}

// pythonTokens splits Python into tokens. A text like f"a {b} c" looks like a template of JavaScript:
// a template, "${", the tokens of b, "}" and "`end". The "}" has what is after a ":" in the field.
type pythonTokens struct {
	code  []byte
	i     int
	line  int
	first bool // nothing was on this line yet
	list  []token
	open  []int // the brackets that aren't closed yet
	depth int   // how many f"" are around this place
}

// tokenizePython gives false if the code doesn't fit together. Then nobody should trust the rest
// either.
func tokenizePython(code []byte) ([]token, bool) {
	r := &pythonTokens{code: bytes.TrimPrefix(code, []byte("\ufeff")), line: 1, first: true}
	var blocks []int   // the indent of each open block
	spaces := []int{0} // how many spaces are before the lines of each open block
	for r.i < len(r.code) {
		if r.first && len(r.open) == 0 {
			size, empty := r.spaces()
			if empty {
				r.skipLine()
				continue
			}
			if size > spaces[len(spaces)-1] {
				if len(blocks) > maxDepth {
					return nil, false
				}
				r.add(sign, indent)
				blocks = append(blocks, len(r.list)-1)
				spaces = append(spaces, size)
			}
			for size < spaces[len(spaces)-1] {
				r.close(blocks[len(blocks)-1])
				blocks, spaces = blocks[:len(blocks)-1], spaces[:len(spaces)-1]
			}
			if size != spaces[len(spaces)-1] {
				return nil, false
			}
		}
		if !r.statement() {
			return nil, false
		}
	}
	for len(blocks) > 0 {
		r.close(blocks[len(blocks)-1])
		blocks = blocks[:len(blocks)-1]
	}
	return r.list, len(r.open) == 0
}

func (r *pythonTokens) add(k kind, s string) {
	r.list = append(r.list, token{kind: k, text: s, line: r.line, first: r.first, pair: -1})
	r.first = false
}

// close adds the end of a block.
func (r *pythonTokens) close(start int) {
	r.list[start].pair = len(r.list)
	r.list = append(r.list, token{kind: sign, text: dedent, line: r.line, pair: start})
}

// spaces counts the spaces at the start of a line. empty says that there is no code on it.
func (r *pythonTokens) spaces() (size int, empty bool) {
	for ; r.i < len(r.code); r.i++ {
		switch r.code[r.i] {
		case ' ':
			size++
		case '\t':
			size = size/8*8 + 8
		case '\f':
			size = 0
		case '\r':
		case '\n', '#':
			return 0, true
		default:
			return size, false
		}
	}
	return 0, true
}

// skipLine goes to the start of the next line.
func (r *pythonTokens) skipLine() {
	r.skipComment()
	if r.i < len(r.code) {
		r.i++
		r.line++
		r.first = true
	}
}

func (r *pythonTokens) skipComment() {
	if size := bytes.IndexByte(r.code[r.i:], '\n'); size >= 0 {
		r.i += size
	} else {
		r.i = len(r.code)
	}
}

// statement reads up to the end of a line of code. It goes on in the next line after a "\", and
// inside of brackets.
func (r *pythonTokens) statement() bool {
	for r.i < len(r.code) {
		if r.code[r.i] == '\n' && len(r.open) == 0 {
			break
		}
		if !r.next() {
			return false
		}
	}
	r.add(sign, newline)
	r.skipLine()
	return true
}

// next reads one token, or spaces.
func (r *pythonTokens) next() bool {
	c := r.code[r.i]
	switch {
	case c == '\n':
		r.i++
		r.line++
		r.first = true
	case c == ' ' || c == '\t' || c == '\r' || c == '\f':
		r.i++
	case c == '#':
		r.skipComment()
	case c == '\\':
		r.i++
		if r.i < len(r.code) && r.code[r.i] == '\r' {
			r.i++
		}
		if r.i >= len(r.code) || r.code[r.i] != '\n' {
			return false
		}
		r.i++
		r.line++
	case c == '"' || c == '\'':
		return r.text("")
	case c != '$' && isLetter(c):
		start := r.i
		for r.i++; r.i < len(r.code) && r.code[r.i] != '$' && (isLetter(r.code[r.i]) || isDigit(r.code[r.i])); r.i++ {
		}
		word := string(r.code[start:r.i])
		if len(word) <= 2 && r.i < len(r.code) && (r.code[r.i] == '"' || r.code[r.i] == '\'') {
			switch prefix := strings.ToLower(word); prefix {
			case "r", "u", "b", "f", "t", "br", "rb", "fr", "rf", "tr", "rt", "ur":
				return r.text(prefix)
			}
		}
		r.add(name, word)
	case isDigit(c) || c == '.' && r.i+1 < len(r.code) && isDigit(r.code[r.i+1]):
		r.number()
	case strings.IndexByte("([{", c) >= 0:
		r.add(sign, string(c))
		r.open = append(r.open, len(r.list)-1)
		r.i++
	case strings.IndexByte(")]}", c) >= 0:
		if len(r.open) == 0 {
			return false
		}
		other := r.open[len(r.open)-1]
		if want := map[string]byte{"(": ')', "[": ']', "{": '}'}[r.list[other].text]; want != c {
			return false
		}
		r.closeBracket(string(c))
		r.i++
	case strings.IndexByte("$?`!", c) >= 0 && !bytes.HasPrefix(r.code[r.i:], []byte("!=")) || c < ' ' || c == 0x7f:
		return false
	default:
		s := string(c)
		for _, long := range pythonSigns {
			if bytes.HasPrefix(r.code[r.i:], []byte(long)) {
				s = long
				break
			}
		}
		r.add(sign, s)
		r.i += len(s)
	}
	return true
}

func (r *pythonTokens) closeBracket(s string) {
	other := r.open[len(r.open)-1]
	r.open = r.open[:len(r.open)-1]
	r.add(sign, s)
	r.list[other].pair, r.list[len(r.list)-1].pair = len(r.list)-1, other
}

// number reads 12, 0xff, 1_000.5e-3 or 2j. In 1if a, the number ends before the if.
func (r *pythonTokens) number() {
	digits := func(also string) {
		for r.i < len(r.code) && (isDigit(r.code[r.i]) || r.code[r.i] == '_' || strings.IndexByte(also, r.code[r.i]) >= 0) {
			r.i++
		}
	}
	if next := r.code[min(r.i+1, len(r.code)-1)]; r.code[r.i] == '0' && strings.IndexByte("xXoObB", next) >= 0 {
		r.i += 2
		digits("abcdefABCDEF")
	} else {
		digits("")
		if r.i < len(r.code) && r.code[r.i] == '.' {
			r.i++
			digits("")
		}
		if rest := r.code[r.i:]; len(rest) > 1 && (rest[0] == 'e' || rest[0] == 'E') &&
			(isDigit(rest[1]) || len(rest) > 2 && (rest[1] == '-' || rest[1] == '+') && isDigit(rest[2])) {
			r.i += 2
			digits("")
		}
	}
	if r.i < len(r.code) && strings.IndexByte("jJlL", r.code[r.i]) >= 0 {
		r.i++
	}
	r.add(number, "0")
}

// text reads a text from its first quote on.
func (r *pythonTokens) text(prefix string) bool {
	quote := r.code[r.i : r.i+1]
	if long := bytes.Repeat(quote, 3); bytes.HasPrefix(r.code[r.i:], long) {
		quote = long
	}
	r.i += len(quote)
	raw := strings.Contains(prefix, "r")
	hasFields := strings.ContainsAny(prefix, "ft")
	if hasFields {
		if r.depth++; r.depth > 20 {
			return false
		}
		defer func() { r.depth-- }()
		r.add(template, prefix[:1])
		if strings.Contains(prefix, "t") {
			r.list[len(r.list)-1].text = "t"
		}
	} else {
		r.add(text, string(quote[:1]))
	}
	at := len(r.list) - 1
	start := r.i
	for r.i < len(r.code) {
		switch c := r.code[r.i]; {
		case c == quote[0] && bytes.HasPrefix(r.code[r.i:], quote):
			if hasFields {
				r.add(sign, "`end")
				at = len(r.list) - 1
			}
			r.list[at].raw = r.code[start:r.i]
			r.i += len(quote)
			return true
		case c == '\n':
			if len(quote) == 1 {
				return false
			}
			r.line++
			r.i++
		case c == '\\':
			r.i++
			rest := r.code[r.i:]
			switch {
			case hasFields && !raw && bytes.HasPrefix(rest, []byte("N{")): // the name of a letter
				r.i += 2
			case bytes.HasPrefix(rest, []byte("\r\n")):
				r.i += 2
				r.line++
			case len(rest) > 0 && rest[0] == '\n':
				r.i++
				r.line++
			case len(rest) > 0 && (!hasFields || rest[0] != '{' && rest[0] != '}'):
				r.i++
			}
		case c == '{' && hasFields:
			if bytes.HasPrefix(r.code[r.i:], []byte("{{")) {
				r.i += 2
				continue
			}
			if !r.field(r.code[start:r.i], quote) {
				return false
			}
			start = r.i
		default:
			r.i++
		}
	}
	return false
}

// field reads {b}, {b!r}, {b=} or {b:>{c}} in f"a {b}". The c comes as a field of its own.
func (r *pythonTokens) field(before, quote []byte) bool {
	r.add(sign, "${")
	start := len(r.list) - 1
	r.list[start].raw = before
	r.open = append(r.open, start)
	brackets := len(r.open)
	r.i++
	for r.i < len(r.code) && !r.endsField(brackets) {
		if !r.next() {
			return false
		}
	}
	if r.i >= len(r.code) {
		return false
	}
	if r.code[r.i] == '!' { // !r, !s or !a
		for r.i++; r.i < len(r.code) && r.code[r.i] != ':' && r.code[r.i] != '}'; r.i++ {
			if c := r.code[r.i]; !isLetter(c) && c != ' ' {
				return false
			}
		}
		if r.i >= len(r.code) {
			return false
		}
	}
	r.closeBracket("}")
	end := len(r.list) - 1
	if r.code[r.i] == '}' {
		r.i++
		return true
	}
	r.i++
	var form []byte // how to write the value, like >10 or .2f
	for r.i < len(r.code) {
		switch c := r.code[r.i]; {
		case c == '}':
			r.i++
			r.list[end].raw = form
			return true
		case c == '{':
			if r.depth++; r.depth > 20 || !r.field(nil, quote) {
				return false
			}
			r.depth--
			form = append(form, '1')
		case bytes.HasPrefix(r.code[r.i:], quote):
			return false // the end of the text
		case c == '\n':
			if len(quote) == 1 {
				return false
			}
			r.line++
			r.i++
		default:
			form = append(form, c)
			r.i++
		}
	}
	return false
}

// endsField reports whether the value of a field ends here.
func (r *pythonTokens) endsField(brackets int) bool {
	if len(r.open) != brackets {
		return false
	}
	c := r.code[r.i]
	return c == '}' || c == ':' || c == '!' && !bytes.HasPrefix(r.code[r.i:], []byte("!="))
}
