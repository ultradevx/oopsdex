// Package yaml reads the parts of YAML that people use in settings: Kubernetes, Docker Compose
// and GitHub workflows. It keeps the line of every value, so that a check can show it.
//
// It isn't a full reader. Where it isn't sure, it gives an error with the line, and never a
// wrong result.
package yaml

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Kind says what a Node is.
type Kind int

const (
	Scalar Kind = iota // one value, like true or "hello"
	Map
	List
)

// Node is one value in a file.
type Node struct {
	Kind  Kind
	Line  int      // from 1
	Text  string   // of a Scalar, without quotes
	Lines []string // of a Scalar with several lines, like a script after "run: |"
	First int      // the line where the first of Lines is
	Plain bool     // a Scalar without quotes, so true is a yes and not a text
	Pairs []Pair   // of a Map. A key can be there twice, and programs then use another one each
	Items []*Node  // of a List
}

// Pair is a key with its value.
type Pair struct {
	Key   string
	Line  int
	Value *Node
}

// Error says where the reader stopped, and why.
type Error struct {
	Line   int
	Reason string
}

func (e *Error) Error() string { return fmt.Sprintf("line %d: %s", e.Line, e.Reason) }

const (
	maxDepth = 100    // deeper than any real file
	maxNodes = 500000 // with the copies of *names, which can grow very fast
)

type line struct {
	number int
	indent int
	text   string // without the spaces in front, and without a comment that has its own line
}

type reader struct {
	lines   []line
	at      int
	depth   int
	nodes   int
	anchors map[string]*Node
}

// fail stops the reader. Parse catches it. The reason never has text of the file, because that can
// be a password, and people see the reason in public logs.
func fail(number int, format string, a ...any) { panic(&Error{number, fmt.Sprintf(format, a...)}) }

// Parse reads all documents in a file.
func Parse(text []byte) (documents []*Node, err error) {
	defer func() {
		if problem := recover(); problem != nil {
			e, ok := problem.(*Error)
			if !ok {
				panic(problem)
			}
			documents, err = nil, e
		}
	}()
	if !utf8.Valid(text) {
		return nil, errors.New("it isn't UTF-8 text")
	}
	var part []line
	started := false // after "---", even an empty part is a document
	end := func() {
		r := &reader{lines: part, anchors: map[string]*Node{}}
		if r.skipEmpty(); r.at < len(r.lines) {
			documents = append(documents, r.document())
		}
		part, started = nil, true
	}
	for i, text := range strings.Split(string(text), "\n") {
		text = strings.TrimRight(text, " \t\r")
		switch {
		case text == "---" || strings.HasPrefix(text, "--- "):
			end()
			if rest := strings.Trim(text[3:], " \t"); rest != "" && rest[0] != '#' {
				part = append(part, line{i + 1, 4, rest})
			}
			continue
		case text == "...":
			end()
			continue
		case strings.HasPrefix(text, "%") && len(documents) == 0 && !started:
			continue // like %YAML 1.2
		}
		rest := strings.TrimLeft(text, " ")
		part = append(part, line{i + 1, len(text) - len(rest), rest})
	}
	end()
	return documents, nil
}

func (l line) empty() bool { return l.text == "" || l.text[0] == '#' }

func (r *reader) skipEmpty() {
	for r.at < len(r.lines) && r.lines[r.at].empty() {
		r.at++
	}
}

func (r *reader) document() *Node {
	n := r.block(-1)
	if r.skipEmpty(); r.at < len(r.lines) {
		l := r.lines[r.at]
		fail(l.number, "it doesn't fit to the lines above it")
	}
	return n
}

func (r *reader) node(kind Kind, number int) *Node {
	if r.nodes++; r.nodes > maxNodes {
		fail(number, "the file is too big")
	}
	return &Node{Kind: kind, Line: number}
}

// block reads the value that starts at the current line, if it stands further right than
// parent. Otherwise, the value is empty.
func (r *reader) block(parent int) *Node {
	r.skipEmpty()
	if r.at >= len(r.lines) || r.lines[r.at].indent <= parent {
		number := 1
		if r.at > 0 {
			number = r.lines[r.at-1].number
		}
		return r.node(Scalar, number)
	}
	if r.depth++; r.depth > maxDepth {
		fail(r.lines[r.at].number, "it has too many levels")
	}
	defer func() { r.depth-- }()
	l := r.lines[r.at]
	r.noTab(l)
	switch {
	case isItem(l.text):
		return r.list(l.indent)
	case keyEnd(l) >= 0:
		return r.mapping(l.indent)
	}
	return r.value(l.text, parent, l.number)
}

func (r *reader) noTab(l line) {
	if strings.HasPrefix(l.text, "\t") {
		fail(l.number, "it starts with a tab, and YAML only allows spaces there")
	}
}

func isItem(text string) bool { return text == "-" || strings.HasPrefix(text, "- ") }

func (r *reader) list(indent int) *Node {
	n := r.node(List, r.lines[r.at].number)
	for {
		r.skipEmpty()
		if r.at >= len(r.lines) || r.lines[r.at].indent != indent || !isItem(r.lines[r.at].text) {
			break
		}
		l := &r.lines[r.at]
		rest := strings.TrimLeft(l.text[1:], " ")
		if rest == "" || rest[0] == '#' {
			r.at++
			n.Items = append(n.Items, r.block(indent))
			continue
		}
		// What is behind the "-" starts there, like the first key of a map.
		l.indent += len(l.text) - len(rest)
		l.text = rest
		n.Items = append(n.Items, r.block(indent))
	}
	r.closed(indent, n)
	return n
}

// closed makes sure that a list or a map didn't end in the middle, because of wrong spaces.
func (r *reader) closed(indent int, n *Node) {
	if r.at < len(r.lines) && r.lines[r.at].indent > indent {
		l := r.lines[r.at]
		fail(l.number, "it has more spaces in front than the lines above it")
	}
}

func (r *reader) mapping(indent int) *Node {
	n := r.node(Map, r.lines[r.at].number)
	for {
		r.skipEmpty()
		if r.at >= len(r.lines) || r.lines[r.at].indent != indent || isItem(r.lines[r.at].text) {
			break
		}
		l := r.lines[r.at]
		r.noTab(l)
		end := keyEnd(l)
		if end < 0 {
			if strings.HasPrefix(l.text, "{{") || strings.HasPrefix(l.text, "{%") {
				fail(l.number, "it is a template with %s, and not YAML yet", l.text[:2])
			}
			fail(l.number, `there is no ":" after the key`)
		}
		key := scalarKey(l, strings.Trim(l.text[:end], " \t"))
		rest := strings.Trim(l.text[end+1:], " \t")
		var value *Node
		if text, props := properties(rest); props.alias == "" && (text == "" || text[0] == '#') {
			r.at++
			r.skipEmpty()
			// A list may stand right below its key, without more spaces.
			if r.at < len(r.lines) && r.lines[r.at].indent == indent && isItem(r.lines[r.at].text) {
				value = r.list(indent)
			} else {
				value = r.block(indent)
			}
			if value.Kind == Scalar && value.Text == "" && value.Lines == nil {
				value.Line = l.number
			}
			r.remember(props, value)
		} else {
			value = r.value(rest, indent, l.number)
		}
		n.Pairs = append(n.Pairs, Pair{key, l.number, value})
	}
	r.closed(indent, n)
	n.merge()
	return n
}

// merge puts the keys of "<<: *name" into the map. The own keys of the map win.
func (n *Node) merge() {
	own := map[string]bool{}
	for _, p := range n.Pairs {
		own[p.Key] = true
	}
	var pairs []Pair
	for _, p := range n.Pairs {
		if p.Key != "<<" {
			pairs = append(pairs, p)
			continue
		}
		from := []*Node{p.Value}
		if p.Value.Kind == List {
			from = p.Value.Items
		}
		for _, m := range from {
			if m.Kind != Map {
				fail(p.Line, `"<<" needs a map, like *name`)
			}
			for _, other := range m.Pairs {
				if !own[other.Key] {
					own[other.Key] = true
					pairs = append(pairs, other)
				}
			}
		}
	}
	n.Pairs = pairs
}

// keyEnd returns where the ":" after the key of a line is, or -1 if the line has no key.
func keyEnd(l line) int {
	text := l.text
	if strings.HasPrefix(text, "? ") || text == "?" {
		fail(l.number, `keys with "?" aren't supported`)
	}
	i := 0
	switch {
	case text == "":
		return -1
	case strings.IndexByte("&!*", text[0]) >= 0:
		rest, _ := properties(text)
		if rest == "" || rest[0] == '#' {
			return -1
		}
		if i = keyEnd(line{number: l.number, text: rest}); i < 0 {
			return -1
		}
		return i + len(text) - len(rest)
	case text[0] == '"' || text[0] == '\'':
		end := quoteEnd(text, 1, text[0])
		if end < 0 {
			return -1 // a text that goes on in the next line
		}
		if i = end; i < len(text) && text[i] == ' ' {
			i += len(text[i:]) - len(strings.TrimLeft(text[i:], " "))
		}
		if i < len(text) && text[i] == ':' && (i+1 == len(text) || text[i+1] == ' ') {
			return i
		}
		return -1
	case strings.IndexByte("[{|>", text[0]) >= 0:
		return -1
	}
	for ; i < len(text); i++ {
		switch text[i] {
		case ':':
			if i+1 == len(text) || text[i+1] == ' ' || text[i+1] == '\t' {
				return i
			}
		case '#':
			if i > 0 && (text[i-1] == ' ' || text[i-1] == '\t') {
				return -1
			}
		}
	}
	return -1
}

func scalarKey(l line, key string) string {
	if key == "" {
		fail(l.number, `there is no key before the ":"`)
	}
	switch key[0] {
	case '"', '\'':
		return unquote(key, l.number)
	case '*', '&', '!':
		text, props := properties(key)
		if props.alias != "" || text == "" {
			fail(l.number, "a key like this isn't supported")
		}
		return scalarKey(l, text)
	case '{', '[':
		fail(l.number, "a key like this isn't supported")
	}
	return key
}

// props are the signs in front of a value: &name, *name and !type.
type props struct{ anchor, alias string }

func properties(text string) (rest string, p props) {
	for text != "" && (text[0] == '&' || text[0] == '!' || text[0] == '*') {
		word, more, _ := strings.Cut(text, " ")
		switch text[0] {
		case '&':
			p.anchor = word[1:]
		case '*':
			p.alias = word[1:]
		}
		text = strings.TrimLeft(more, " \t")
	}
	return text, p
}

func (r *reader) remember(p props, n *Node) {
	if p.anchor != "" {
		r.anchors[p.anchor] = n
	}
}

// value reads a value that starts in the middle of the current line, or as its only text. It
// ends before the first line that isn't further right than parent.
func (r *reader) value(text string, parent, number int) *Node {
	text, p := properties(text)
	if p.alias != "" {
		if text != "" && text[0] != '#' {
			fail(number, "text after a *name isn't supported")
		}
		r.at++
		return r.copyOf(p.alias, number)
	}
	var n *Node
	switch {
	case text == "" || text[0] == '#':
		r.at++
		n = r.block(parent)
	case text[0] == '|' || text[0] == '>':
		n = r.longText(text, parent, number)
	case text[0] == '"' || text[0] == '\'':
		n = r.quoted(text, number)
	case text[0] == '[' || text[0] == '{':
		n = r.flow(text, number)
	case strings.IndexByte("%@`", text[0]) >= 0:
		fail(number, "a value can't start with %q without quotes", text[:1])
	default:
		n = r.plain(text, parent, number)
	}
	r.remember(p, n)
	return n
}

// copyOf gives the value of a *name. It counts what is in it, so that a few lines can't become
// millions of values.
func (r *reader) copyOf(name string, number int) *Node {
	n := r.anchors[name]
	if n == nil {
		fail(number, "it uses a *name, but there is no &name for it above")
	}
	var count func(n *Node)
	count = func(n *Node) {
		if r.nodes++; r.nodes > maxNodes {
			fail(number, "the file is too big")
		}
		for _, p := range n.Pairs {
			count(p.Value)
		}
		for _, item := range n.Items {
			count(item)
		}
	}
	count(n)
	return n
}

// plain reads a text without quotes. It can go on in the next lines.
func (r *reader) plain(text string, parent, number int) *Node {
	n := r.node(Scalar, number)
	n.Plain = true
	n.First = number
	text, comment := withoutComment(text)
	check := func(text string, number int) {
		if at := strings.Index(text+" ", ": "); at >= 0 {
			fail(number, `the value has a ":" in it, so it needs quotes`)
		}
	}
	check(text, number)
	parts := []string{text}
	for r.at++; !comment && r.at < len(r.lines); r.at++ {
		l := r.lines[r.at]
		if l.text == "" {
			parts = append(parts, "")
			continue
		}
		if l.indent <= parent || l.text[0] == '#' {
			break
		}
		text, comment = withoutComment(strings.TrimLeft(l.text, "\t"))
		check(text, l.number)
		parts = append(parts, text)
	}
	for len(parts) > 1 && parts[len(parts)-1] == "" {
		parts = parts[:len(parts)-1]
	}
	n.Text = fold(parts)
	if len(parts) > 1 {
		n.Lines = parts
	}
	return n
}

func withoutComment(text string) (rest string, comment bool) {
	for i := 1; i < len(text); i++ {
		if text[i] == '#' && (text[i-1] == ' ' || text[i-1] == '\t') {
			return strings.TrimRight(text[:i], " \t"), true
		}
	}
	return text, false
}

// fold joins lines like YAML does: a line break is a space, and an empty line is a line break.
func fold(parts []string) string {
	var out strings.Builder
	empty := 0
	for i, p := range parts {
		if p == "" && i > 0 {
			empty++
			continue
		}
		if i > 0 {
			if empty > 0 {
				out.WriteString(strings.Repeat("\n", empty))
			} else {
				out.WriteByte(' ')
			}
		}
		empty = 0
		out.WriteString(p)
	}
	return out.String()
}

// longText reads the lines after "|" or ">".
func (r *reader) longText(text string, parent, number int) *Node {
	n := r.node(Scalar, number)
	head, _ := withoutComment(text)
	indent := 0
	for _, c := range head[1:] {
		switch {
		case c == '+' || c == '-':
		case c >= '1' && c <= '9' && indent == 0:
			indent = max(parent, 0) + int(c-'0')
		default:
			fail(number, "only signs like |, |- and >2 are supported there")
		}
	}
	for r.at++; r.at < len(r.lines); r.at++ {
		l := r.lines[r.at]
		if l.text == "" {
			if indent > 0 && n.First > 0 {
				n.Lines = append(n.Lines, strings.Repeat(" ", max(0, l.indent-indent)))
			}
			continue
		}
		if l.indent <= parent || indent > 0 && l.indent < indent {
			break
		}
		if indent == 0 {
			indent = l.indent
		}
		if n.First == 0 {
			n.First = l.number
		}
		n.Lines = append(n.Lines, strings.Repeat(" ", l.indent-indent)+l.text)
	}
	for len(n.Lines) > 0 && strings.TrimSpace(n.Lines[len(n.Lines)-1]) == "" {
		n.Lines = n.Lines[:len(n.Lines)-1]
	}
	if head[0] == '>' {
		n.Text = fold(n.Lines)
	} else {
		n.Text = strings.Join(n.Lines, "\n")
	}
	return n
}

// quoteEnd returns the place after the quote that ends the text, or -1. start is behind the
// quote at its start.
func quoteEnd(text string, start int, quote byte) int {
	for i := start; i < len(text); i++ {
		switch {
		case quote == '"' && text[i] == '\\':
			i++
		case text[i] != quote:
		case quote == '\'' && i+1 < len(text) && text[i+1] == '\'':
			i++
		default:
			return i + 1
		}
	}
	return -1
}

func (r *reader) quoted(text string, number int) *Node {
	n := r.node(Scalar, number)
	inner, rest := r.untilQuote(text, number)
	if rest = strings.Trim(rest, " \t"); rest != "" && rest[0] != '#' {
		fail(r.lines[r.at].number, "there is something behind the end of a text in quotes")
	}
	n.Text = inner
	r.at++
	return n
}

// untilQuote reads a text in quotes, which starts at the first sign of text. It can go on in the
// next lines, and then the reader goes there. rest is what stands behind the quote.
func (r *reader) untilQuote(text string, number int) (inner, rest string) {
	var out strings.Builder
	quote := text[:1]
	out.WriteString(quote)
	line := text[1:]
	for {
		if end := quoteEnd(line, 0, quote[0]); end >= 0 {
			out.WriteString(line[:end])
			return unquote(out.String(), number), line[end:]
		}
		slashes := len(line) - len(strings.TrimRight(line, `\`))
		goesOn := quote == `"` && slashes%2 == 1 // a "\" at the end, and not a "\\"
		if goesOn {
			line = line[:len(line)-1]
		}
		out.WriteString(line)
		empty := 0
		for {
			if r.at++; r.at >= len(r.lines) {
				fail(number, "the quote %s is never closed", quote)
			}
			if line = strings.TrimLeft(r.lines[r.at].text, "\t"); line != "" {
				break
			}
			empty++
		}
		switch {
		case empty > 0:
			out.WriteString(strings.Repeat("\n", empty))
		case !goesOn:
			out.WriteByte(' ')
		}
	}
}

func unquote(text string, number int) string {
	if text[0] == '\'' {
		return strings.ReplaceAll(text[1:len(text)-1], "''", "'")
	}
	text = text[1 : len(text)-1]
	if !strings.Contains(text, `\`) {
		return text
	}
	var out strings.Builder
	for i := 0; i < len(text); i++ {
		if text[i] != '\\' {
			out.WriteByte(text[i])
			continue
		}
		i++
		size := 0
		switch text[i] {
		case 'n':
			out.WriteByte('\n')
		case 't', '\t':
			out.WriteByte('\t')
		case 'r':
			out.WriteByte('\r')
		case '0':
			out.WriteByte(0)
		case 'a', 'b', 'e', 'f', 'v', '_', 'N', 'L', 'P':
			out.WriteByte(' ') // signs that nobody can see
		case 'x':
			size = 2
		case 'u':
			size = 4
		case 'U':
			size = 8
		case '"', '\\', '/', ' ':
			out.WriteByte(text[i])
		default:
			fail(number, `YAML doesn't know \%c in a text`, text[i])
		}
		if size > 0 {
			if i+size >= len(text) {
				fail(number, "a sign with \\%c is too short", text[i])
			}
			r, err := strconv.ParseUint(text[i+1:i+1+size], 16, 32)
			if err != nil || r > utf8.MaxRune {
				fail(number, "can't read a sign with \\%c", text[i])
			} else {
				out.WriteRune(rune(r))
			}
			i += size
		}
	}
	return out.String()
}
