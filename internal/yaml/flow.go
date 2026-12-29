package yaml

import "strings"

// flowReader reads the short form of lists and maps: [a, b] and {a: 1}. It can go over
// several lines.
type flowReader struct {
	*reader
	text   string // of the current line
	i      int
	number int
}

func (r *reader) flow(text string, number int) *Node {
	f := &flowReader{reader: r, text: text, number: number}
	n := f.collection()
	if rest := strings.TrimLeft(f.text[f.i:], " \t"); rest != "" && rest[0] != '#' {
		fail(f.number, "%q is behind the end of %c", short(rest), text[0])
	}
	r.at++
	return n
}

// next goes to the next sign that isn't a space or in a comment, also in the lines below.
func (f *flowReader) next() byte {
	for {
		for f.i < len(f.text) && (f.text[f.i] == ' ' || f.text[f.i] == '\t') {
			f.i++
		}
		if f.i < len(f.text) && !(f.text[f.i] == '#' && (f.i == 0 || f.text[f.i-1] == ' ' || f.text[f.i-1] == '\t')) {
			return f.text[f.i]
		}
		if f.at++; f.at >= len(f.lines) {
			fail(f.number, "a [ or { is never closed")
		}
		f.text, f.i, f.number = f.lines[f.at].text, 0, f.lines[f.at].number
	}
}

func (f *flowReader) collection() *Node {
	if f.depth++; f.depth > maxDepth {
		fail(f.number, "it has too many levels")
	}
	defer func() { f.depth-- }()
	open := f.text[f.i]
	n, end := f.node(List, f.number), byte(']')
	if open == '{' {
		n.Kind, end = Map, '}'
		if strings.HasPrefix(f.text[f.i:], "{{") || strings.HasPrefix(f.text[f.i:], "{%") {
			fail(f.number, "it is a template with %s, and not YAML yet", f.text[f.i:f.i+2])
		}
	}
	f.i++
	for {
		if f.next() == end {
			f.i++
			if n.Kind == Map {
				n.merge()
			}
			return n
		}
		line := f.number
		var value *Node
		if n.Kind == Map {
			key := f.scalar()
			value = f.node(Scalar, line)
			if f.next() == ':' {
				f.i++
				if c := f.next(); c != ',' && c != end {
					value = f.value()
				}
			}
			n.Pairs = append(n.Pairs, Pair{key.Text, line, value})
		} else {
			value = f.value()
			if f.next() == ':' { // [a: 1] is a list with a small map
				if value.Kind != Scalar {
					fail(f.number, "a list or a map as a key isn't supported")
				}
				f.i++
				m := f.node(Map, line)
				m.Pairs = []Pair{{value.Text, line, f.value()}}
				value = m
			}
			n.Items = append(n.Items, value)
		}
		switch f.next() {
		case ',':
			f.i++
		case end:
		default:
			fail(f.number, "there is a , or a %c missing before %q", end, short(f.text[f.i:]))
		}
	}
}

func (f *flowReader) value() *Node {
	var p props
	for {
		c := f.next()
		if c != '&' && c != '*' && c != '!' {
			break
		}
		start := f.i
		for f.i < len(f.text) && strings.IndexByte(" \t,]}", f.text[f.i]) < 0 {
			f.i++
		}
		switch word := f.text[start+1 : f.i]; c {
		case '&':
			p.anchor = word
		case '*':
			return f.copyOf(word, f.number)
		}
	}
	var n *Node
	switch f.next() {
	case '[', '{':
		n = f.collection()
	case ',', ']', '}':
		n = f.node(Scalar, f.number)
	default:
		n = f.scalar()
	}
	f.remember(p, n)
	return n
}

func (f *flowReader) scalar() *Node {
	n := f.node(Scalar, f.number)
	if c := f.next(); c == '"' || c == '\'' {
		var rest string
		n.Text, rest = f.untilQuote(f.text[f.i:], n.Line)
		f.text, f.number = f.lines[f.at].text, f.lines[f.at].number
		f.i = len(f.text) - len(rest)
		return n
	}
	n.Plain = true
	start := f.i
	for ; f.i < len(f.text); f.i++ {
		c := f.text[f.i]
		if strings.IndexByte(",[]{}", c) >= 0 ||
			c == ':' && (f.i+1 == len(f.text) || strings.IndexByte(" \t,[]{}", f.text[f.i+1]) >= 0) ||
			c == '#' && f.i > start && (f.text[f.i-1] == ' ' || f.text[f.i-1] == '\t') {
			break
		}
	}
	if n.Text = strings.TrimRight(f.text[start:f.i], " \t"); n.Text == "" {
		fail(f.number, "can't read %q", short(f.text[start:]))
	}
	return n
}
