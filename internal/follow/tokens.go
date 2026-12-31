package follow

import (
	"bytes"
	"strings"
)

// kind says what a token is.
type kind byte

const (
	end      kind = iota // behind the last token
	name                 // a word, like id or const
	number               // 12 or 0xff
	text                 // "a" or 'a', and a pattern like /a/
	template             // `a ${b} c`. The tokens of b follow between open and close
	sign                 // like ( or +=
)

// token is a word or a sign of the code.
type token struct {
	kind  kind
	text  string // the word or the sign. A text has only its quote here
	line  int
	first bool   // the first one on its line
	pair  int    // for brackets, and the start of ${ }: where the other one is
	raw   []byte // what is in a text, or in a template before this ${ or the end, and how a number is written
}

// signs with more than one letter, the longest first.
var signs = []string{">>>=", "...", "===", "!==", "**=", "<<=", ">>=", ">>>", "&&=", "||=", "??=",
	"=>", "==", "!=", "<=", ">=", "&&", "||", "??", "?.", "++", "--", "+=", "-=", "*=", "/=", "%=", "&=", "|=", "^=", "<<", ">>", "**"}

// tokenize splits JavaScript or TypeScript into tokens. It gives false if the code doesn't fit
// together, for example because a bracket is missing. Then nobody should trust the rest either.
func tokenize(code []byte) ([]token, bool) {
	var list []token
	var open []int // the brackets that aren't closed yet
	code = bytes.TrimPrefix(code, []byte("\ufeff"))
	line, first := 1, true
	add := func(k kind, s string) {
		list = append(list, token{kind: k, text: s, line: line, first: first, pair: -1})
		first = false
	}
	// inTemplate has, for each ${ that is open, how many brackets were open before it.
	var inTemplate []int
	i := 0
	// readTemplate reads the letters of a template until its end or the next ${.
	readTemplate := func() bool {
		start := i
		for i < len(code) {
			switch code[i] {
			case '\\':
				if i+1 < len(code) && code[i+1] == '\n' {
					line++
				}
				i += 2
				continue
			case '\n':
				line++
			case '`':
				i++
				add(sign, "`end")
				list[len(list)-1].raw = code[start : i-1]
				return true
			case '$':
				if i+1 < len(code) && code[i+1] == '{' {
					i += 2
					add(sign, "${")
					list[len(list)-1].raw = code[start : i-2]
					open = append(open, len(list)-1)
					inTemplate = append(inTemplate, len(open))
					return true
				}
			}
			i++
		}
		return false
	}
	for i < len(code) {
		c := code[i]
		switch {
		case c == '\n':
			line++
			first = true
			i++
		case c == ' ' || c == '\t' || c == '\r':
			i++
		case bytes.HasPrefix(code[i:], []byte("//")) || i == 0 && bytes.HasPrefix(code, []byte("#!")):
			for i < len(code) && code[i] != '\n' {
				i++
			}
		case bytes.HasPrefix(code[i:], []byte("/*")):
			size := bytes.Index(code[i+2:], []byte("*/"))
			if size < 0 {
				return nil, false
			}
			lines := bytes.Count(code[i:i+size+4], []byte("\n"))
			line += lines
			first = first || lines > 0
			i += size + 4
		case isLetter(c) || c == '#' && i+1 < len(code) && isLetter(code[i+1]):
			start := i
			for i++; i < len(code) && (isLetter(code[i]) || isDigit(code[i])); i++ {
			}
			add(name, string(code[start:i]))
		case isDigit(c) || c == '.' && i+1 < len(code) && isDigit(code[i+1]):
			start := i
			for i++; i < len(code) && (isLetter(code[i]) || isDigit(code[i]) || code[i] == '.'); i++ {
			}
			add(number, "0")
			list[len(list)-1].raw = code[start:i]
		case c == '"' || c == '\'':
			size := quoted(code[i:])
			if size < 0 {
				return nil, false
			}
			add(text, string(c))
			list[len(list)-1].raw = code[i+1 : i+size-1]
			line += bytes.Count(code[i:i+size], []byte("\n")) // after a "\"
			i += size
		case c == '`':
			i++
			add(template, "`")
			if !readTemplate() {
				return nil, false
			}
		case c == '/' && startsPattern(list):
			size := pattern(code[i:])
			if size < 0 {
				return nil, false
			}
			add(text, "/")
			for i += size; i < len(code) && isLetter(code[i]); i++ { // like /a/gi
			}
		case strings.IndexByte("([{", c) >= 0:
			add(sign, string(c))
			open = append(open, len(list)-1)
			i++
		case strings.IndexByte(")]}", c) >= 0:
			if len(open) == 0 {
				return nil, false
			}
			other := open[len(open)-1]
			if want := map[string]byte{"(": ')', "[": ']', "{": '}', "${": '}'}[list[other].text]; want != c {
				return nil, false
			}
			closes := len(inTemplate) > 0 && inTemplate[len(inTemplate)-1] == len(open)
			open = open[:len(open)-1]
			add(sign, string(c))
			list[other].pair, list[len(list)-1].pair = len(list)-1, other
			i++
			if closes {
				inTemplate = inTemplate[:len(inTemplate)-1]
				if !readTemplate() {
					return nil, false
				}
			}
		default:
			s := string(c)
			for _, long := range signs {
				if bytes.HasPrefix(code[i:], []byte(long)) {
					s = long
					break
				}
			}
			if s == "?." && i+2 < len(code) && isDigit(code[i+2]) {
				s = "?" // a ? .5 : 1
			}
			add(sign, s)
			i += len(s)
		}
	}
	return list, len(open) == 0
}

func isLetter(c byte) bool {
	return c == '_' || c == '$' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= 0x80
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// quoted returns the size of a text in quotes, or -1 if it doesn't end on its line.
func quoted(code []byte) int {
	for i := 1; i < len(code); i++ {
		switch code[i] {
		case '\\':
			if i++; i < len(code) && code[i] == '\r' {
				i++
			}
		case '\n':
			return -1
		case code[0]:
			return i + 1
		}
	}
	return -1
}

// startsPattern says whether a "/" starts a pattern. After a value, it divides.
func startsPattern(list []token) bool {
	if len(list) == 0 {
		return true
	}
	switch last := list[len(list)-1]; last.kind {
	case number, text:
		return false
	case name:
		switch last.text {
		case "return", "typeof", "case", "in", "of", "delete", "void", "throw", "new", "do", "else", "await", "yield":
			return true
		}
		return false
	default:
		return last.text != ")" && last.text != "]" && last.text != "}" && last.text != "`end" && last.text != "++" && last.text != "--"
	}
}

// pattern returns the size of a pattern like /a/, or -1 if it doesn't end on its line.
func pattern(code []byte) int {
	group := false // in [ ], a "/" is only a letter
	for i := 1; i < len(code); i++ {
		switch code[i] {
		case '\\':
			i++
		case '\n':
			return -1
		case '[':
			group = true
		case ']':
			group = false
		case '/':
			if !group {
				return i + 1
			}
		}
	}
	return -1
}
