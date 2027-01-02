package reveal

import (
	"bytes"
	"strings"
)

// shell goes through the commands of a shell script, like echo aWQ= | base64 -d | sh.
type shell struct {
	*page
	at    int
	names map[string]value
	depth int
	docs  []doc // texts after << that start in the next line
}

// doc is a text like <<EOF. It ends at a line with only its name.
type doc struct {
	name string
	to   *value
}

func (s *shell) file() {
	s.names = map[string]value{}
	s.commands(0)
}

// commands reads commands until this sign, and gives what the last one prints.
func (s *shell) commands(end byte) value {
	if s.depth >= maxShell {
		s.r.cut = true
		s.at = len(s.code)
		return value{}
	}
	s.depth++
	defer func() { s.depth-- }()
	var last value
	for s.at < len(s.code) && !s.r.stopped() {
		switch c := s.code[s.at]; {
		case end != 0 && c == end:
			return last
		case c == '\n':
			s.at++
			s.readDocs()
		case strings.IndexByte(" \t\r;&|(){}", c) >= 0:
			s.at++
		case c == '#':
			s.comment()
		default:
			start, mark, runs := s.at, len(s.folds), s.runs
			s.runs = false
			last = s.pipeline(end)
			s.finish(mark, start, s.at)
			s.runs = runs
			if s.at == start {
				s.at++
			}
		}
	}
	return last
}

func (s *shell) comment() {
	if n := bytes.IndexByte(s.code[s.at:], '\n'); n >= 0 {
		s.at += n
	} else {
		s.at = len(s.code)
	}
}

func (s *shell) blank() {
	for s.at < len(s.code) {
		if c := s.code[s.at]; c == ' ' || c == '\t' || c == '\r' {
			s.at++
		} else if c == '\\' && s.at+1 < len(s.code) && s.code[s.at+1] == '\n' {
			s.at += 2
		} else {
			return
		}
	}
}

// pipeline reads a | b | c.
func (s *shell) pipeline(end byte) value {
	var out value
	piped := false
	for s.at < len(s.code) {
		out = s.command(out, piped, end)
		s.blank()
		if s.at >= len(s.code) || s.code[s.at] != '|' || s.at+1 < len(s.code) && s.code[s.at+1] == '|' {
			break
		}
		for s.at++; s.at < len(s.code) && (s.code[s.at] == '\n' || s.code[s.at] == '&'); {
			s.at++
		}
		piped = true
	}
	return out
}

// beforeCommand are words after which a command starts.
var beforeCommand = words("if then else elif do while until time sudo exec command builtin nohup env export local readonly declare ! {")

func (s *shell) command(in value, piped bool, end byte) value {
	var words []value
	start := true
	at := s.at
	for s.at < len(s.code) {
		s.blank()
		if s.at >= len(s.code) {
			break
		}
		c := s.code[s.at]
		if end != 0 && c == end || c == '\n' || c == ';' || c == '|' || c == ')' || c == '(' || c == '#' {
			break
		}
		if c == '&' {
			if s.at+1 < len(s.code) && s.code[s.at+1] == '>' {
				s.at++
				continue
			}
			break
		}
		if c == '<' || c == '>' {
			if v, ok := s.redirect(c); ok {
				in, piped = v, true
			}
			continue
		}
		from := s.at
		if start {
			if name, ok := s.assigned(); ok {
				v := s.word(end)
				if v.from = nil; len(v.text) > maxShown && v.how == 0 {
					v = value{}
				}
				s.names[name] = v
				continue
			}
		}
		v := s.word(end)
		if s.at == from {
			s.at++
			continue
		}
		if start && v.kind == isText && v.how == 0 && beforeCommand[string(v.text)] {
			at = s.at
			continue
		}
		start = false
		words = append(words, v)
	}
	if len(words) == 0 {
		return in
	}
	out := s.run(words, in, piped, at)
	if out.kind == isText && out.how != 0 && out.at == 0 {
		out.at = at
	}
	return out
}

// assigned reads the start of a=b.
func (s *shell) assigned() (string, bool) {
	i := s.at
	for i < len(s.code) && (isLetter(s.code[i]) || isDigit(s.code[i])) {
		i++
	}
	if i == s.at || i-s.at > 100 || i >= len(s.code) || s.code[i] != '=' {
		return "", false
	}
	name := string(s.code[s.at:i])
	s.at = i + 1
	return name, true
}

// redirect reads <<< "text", <<EOF and > file. It gives what the command reads, if it is a text.
func (s *shell) redirect(c byte) (value, bool) {
	rest := s.code[s.at:]
	switch {
	case bytes.HasPrefix(rest, []byte("<<<")):
		s.at += 3
		s.blank()
		return s.word(0), true
	case bytes.HasPrefix(rest, []byte("<<")):
		s.at += 2
		if s.at < len(s.code) && s.code[s.at] == '-' {
			s.at++
		}
		s.blank()
		name := s.word(0)
		v := new(value)
		if name.kind == isText && len(name.text) > 0 && len(name.text) < 100 && len(s.docs) < 100 {
			// The text is further down, but the command needs it now.
			s.docs = append(s.docs, doc{string(name.text), v})
			*v = s.docText(string(name.text))
		}
		return *v, true
	}
	for s.at < len(s.code) && (s.code[s.at] == '<' || s.code[s.at] == '>' || s.code[s.at] == '&') {
		s.at++
	}
	if s.at < len(s.code) && s.code[s.at] == '(' {
		s.at++
		v := s.commands(')')
		s.at = min(s.at+1, len(s.code))
		return v, c == '<'
	}
	s.blank()
	s.word(0)
	return value{}, false
}

// docText finds the text of <<name from the next line on.
func (s *shell) docText(name string) value {
	from := bytes.IndexByte(s.code[s.at:], '\n')
	if from < 0 {
		return value{}
	}
	from += s.at + 1
	end := docEnd(s.code[from:], name)
	if !s.r.spend(end) {
		return value{}
	}
	v := textOf(s.code[from:from+end:from+end], from)
	v.plain = v.text
	return v
}

// docEnd gives where the line with only this name starts.
func docEnd(code []byte, name string) int {
	for at := 0; at < len(code); {
		line := code[at:]
		next := len(code)
		if n := bytes.IndexByte(line, '\n'); n >= 0 {
			line, next = line[:n], at+n+1
		}
		if string(bytes.TrimSpace(line)) == name {
			return at
		}
		at = next
	}
	return len(code)
}

// readDocs goes over the texts that start in this line.
func (s *shell) readDocs() {
	for _, d := range s.docs {
		s.at += docEnd(s.code[s.at:], d.name)
		s.comment() // the line with its name
	}
	s.docs = nil
}

// word reads one word. It can have quotes in it, so c”url is curl.
func (s *shell) word(end byte) value {
	start := s.at
	out := value{kind: isText, known: true, at: start}
	parts := 0
	before := false // the part before this one is known
	names := false  // there is a variable in it
	add := func(text, plain []byte, how How, known bool) {
		if len(text) == 0 {
			return
		}
		if parts++; parts == 1 {
			out.text = text[:len(text):len(text)]
		} else if s.r.spend(len(text)) {
			out.text = append(out.text, text...)
			if before && known {
				out.how |= Pieces // like in "cu"rl
			}
		}
		if how == 0 {
			plain = text
		}
		if len(plain) > 0 {
			out.plain = append(append(out.plain, plain...), seam)
		}
		before = known
		out.how |= how
		out.known = out.known && known
	}
	for s.at < len(s.code) {
		c := s.code[s.at]
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' || strings.IndexByte(";|&<>()", c) >= 0 || end != 0 && c == end {
			break
		}
		from := s.at
		switch {
		case c == '\'':
			n := bytes.IndexByte(s.code[s.at+1:], '\'')
			if n < 0 {
				n = len(s.code) - s.at - 1
			}
			add(s.code[s.at+1:s.at+1+n], nil, 0, true)
			s.at = min(s.at+n+2, len(s.code))
		case c == '"':
			s.at++
			s.quoted(add)
			names = names || bytes.IndexByte(s.code[from:s.at], '$') >= 0
		case c == '$' && s.at+1 < len(s.code) && s.code[s.at+1] == '\'':
			i := s.at + 2
			for i < len(s.code) && s.code[i] != '\'' {
				if s.code[i] == '\\' {
					i++
				}
				i++
			}
			i = min(i, len(s.code))
			text, how := unescaped(s.code[s.at+2:i], "Python")
			add(text, nil, how, true)
			s.at = min(i+1, len(s.code))
		case c == '$' || c == '`':
			s.value(add)
			names = true
		case c == '\\':
			if s.at++; s.at < len(s.code) {
				if s.code[s.at] != '\n' {
					how := How(0)
					if isLetter(s.code[s.at]) {
						how = Pieces
					}
					add(s.code[s.at:s.at+1], nil, how, true)
				}
				s.at++
			}
		default:
			for s.at < len(s.code) && strings.IndexByte(" \t\n\r;|&<>()'\"$`\\", s.code[s.at]) < 0 && !(end != 0 && s.code[s.at] == end) {
				s.at++
			}
			add(s.code[from:s.at], nil, 0, true)
		}
		if s.at == from {
			break
		}
	}
	if out.how == 0 {
		out.plain = out.text
	}
	if out.how != 0 || names && out.known {
		s.fold(start, s.at, "", out)
	}
	return out
}

// quoted reads the rest of a text in "".
func (s *shell) quoted(add func(text, plain []byte, how How, known bool)) {
	from := s.at
	for s.at < len(s.code) {
		switch c := s.code[s.at]; {
		case c == '"':
			add(s.code[from:s.at], nil, 0, true)
			s.at++
			return
		case c == '\\' && s.at+1 < len(s.code) && strings.IndexByte("\"\\$`\n", s.code[s.at+1]) >= 0:
			add(s.code[from:s.at], nil, 0, true)
			if from = s.at + 1; s.code[from] == '\n' {
				from++
			}
			s.at += 2
		case c == '$' || c == '`':
			add(s.code[from:s.at], nil, 0, true)
			before := s.at
			if s.value(add); s.at == before {
				s.at++
				add(s.code[before:s.at], nil, 0, true)
			}
			from = s.at
		default:
			s.at++
		}
	}
	add(s.code[min(from, len(s.code)):], nil, 0, true)
}

// value reads $a, ${a}, $(...) or `...`.
func (s *shell) value(add func(text, plain []byte, how How, known bool)) {
	from := s.at
	known := func(name string) {
		if v, ok := s.names[name]; ok && v.kind == isText && v.known && s.r.spend(len(v.text)) {
			add(v.text, v.plain, v.how, true)
			return
		}
		add(s.code[from:s.at], nil, 0, false)
	}
	next := byte(0)
	if s.at+1 < len(s.code) {
		next = s.code[s.at+1]
	}
	switch {
	case s.code[s.at] == '`', next == '(':
		end := byte(')')
		s.at += 2
		if s.code[from] == '`' {
			end, s.at = '`', from+1
		}
		mark := len(s.folds)
		v := s.commands(end)
		s.folds = s.folds[:min(mark, len(s.folds))]
		s.at = min(s.at+1, len(s.code))
		if v.kind == isText && v.how != 0 && s.r.spend(len(v.text)) {
			add(bytes.TrimRight(v.text, "\n"), v.plain, v.how, v.known)
			return
		}
		add(s.code[from:s.at], nil, 0, false)
	case next == '{':
		n := bytes.IndexByte(s.code[s.at:], '}')
		if n < 0 {
			s.at = len(s.code)
			return
		}
		s.at += n + 1
		known(string(s.code[from+2 : s.at-1]))
	default:
		for s.at++; s.at < len(s.code) && (isLetter(s.code[s.at]) || isDigit(s.code[s.at])); {
			s.at++
		}
		known(string(s.code[from+1 : s.at]))
	}
}

var shells = words("sh bash zsh dash ksh ash source . eval")

// run calculates what a command prints. Of most commands, nobody knows it.
func (s *shell) run(words []value, in value, piped bool, at int) value {
	name := string(words[0].text)
	name = strings.TrimSuffix(name[strings.LastIndexAny(name, `/\`)+1:], ".exe")
	args := words[1:]
	has := func(options ...string) bool {
		for _, a := range args {
			for _, o := range options {
				if string(a.text) == o {
					return true
				}
			}
		}
		return false
	}
	unknown := value{shut: isShut(in)}
	switch {
	case name == "echo" || name == "printf":
		out := value{kind: isText, known: true}
		for i, a := range args {
			if i == 0 && len(a.text) > 1 && a.text[0] == '-' && len(a.text) < 5 && name == "echo" {
				continue
			}
			if a.kind != isText || !s.r.spend(len(a.text)+1) {
				return value{}
			}
			if len(out.text) > 0 {
				out.text = append(out.text, ' ')
			} else if out.at = a.at; name == "printf" && bytes.Equal(a.text, []byte("%s")) {
				continue
			}
			out.text = append(out.text, a.text...)
			out.how |= a.how
			out.known = out.known && a.known
		}
		if bytes.IndexByte(out.text, '\\') >= 0 {
			text, how := unescaped(out.text, "Python")
			out.text, out.how = text, out.how|how
		}
		return out
	case name == "cat" || name == "tee":
		return in
	case name == "base64" && has("-d", "-D", "--decode", "-di", "-id") || name == "openssl" && has("base64", "-base64") && has("-d"):
		return s.decode(in, Base64, piped)
	case name == "xxd" && has("-r"):
		return s.decode(in, Hex, piped)
	case name == "gunzip", name == "zcat", (name == "gzip" || name == "bzip2" || name == "pigz") && has("-d", "-dc", "-cd", "--decompress"), name == "bunzip2":
		if !piped || in.kind != isText || !in.known {
			return unknown
		}
		data, ok := s.r.unpack(in.text, false)
		if !ok {
			return value{shut: true}
		}
		return value{kind: isText, known: true, text: data, how: in.how | Gzip, at: in.at}
	case name == "rev" && in.kind == isText && in.known && s.r.spend(len(in.text)):
		lines := bytes.Split(bytes.TrimRight(in.text, "\n"), []byte("\n"))
		for i, l := range lines {
			v := turned(textOf(l, 0))
			lines[i] = v.text
		}
		return value{kind: isText, known: true, text: bytes.Join(lines, []byte("\n")), how: in.how | Turned, at: in.at}
	case name == "openssl":
		return value{shut: piped}
	}
	of := ""
	switch {
	case shells[name]:
		of = "Shell"
	case strings.HasPrefix(name, "python"):
		of = "Python"
	case name == "node" || name == "nodejs" || name == "bun" || name == "deno":
		of = "JavaScript"
	case name == "pwsh" || name == "powershell":
		of = "PowerShell"
	case name == "mshta" || name == "osascript" || name == "cmd" || name == "regsvr32":
		s.runs = true
		return unknown
	default:
		return unknown
	}
	code := in
	for i, a := range args {
		if option := string(a.text); name == "eval" || len(option) > 1 && len(option) < 6 && option[0] == '-' && (strings.HasSuffix(option, "c") || option == "-e" || option == "-p") && i+1 < len(args) {
			code = a
			if name != "eval" {
				code = args[i+1]
			}
			piped = true
			break
		}
	}
	s.runs = s.runs || piped
	switch {
	case !piped:
	case code.kind == isText && code.how != 0:
		if s.quiet == 0 && readable(code.text) {
			s.show(code.text, plainOf(code.plain, true), s.lineAt(code.at), code.how)
		}
	case code.kind == isText:
		s.plainly(&code, of)
	case code.shut:
		s.shut(at)
	}
	return value{}
}

func (s *shell) decode(v value, as How, piped bool) value {
	if !piped {
		return value{}
	}
	if v.kind != isText || !v.known || !s.r.spend(len(v.text)) {
		return value{shut: true}
	}
	data, ok := []byte(nil), false
	if as == Hex {
		data, ok = fromHex(v.text)
	} else {
		data, ok = fromBase64(v.text)
	}
	if !ok {
		return value{}
	}
	return value{kind: isText, known: true, text: data, how: v.how | as, at: v.at}
}
