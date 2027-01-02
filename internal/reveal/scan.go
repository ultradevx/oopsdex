package reveal

import (
	"bytes"
	"strings"
)

// minEncoded is the shortest Base64 that counts: 12 letters. A shorter one is mostly a normal word.
const minEncoded = 16

// findEncoded looks for Base64 and hexadecimal numbers everywhere, also where nobody knows what decodes them.
// Only what somebody can read after that counts, so pictures and fonts are left out at once.
func (p *page) findEncoded() {
	code := p.code
	for i := 0; i < len(code); i++ {
		if isBase64[code[i]] == 0 {
			continue
		}
		start, hexadecimal := i, true
		for ; i < len(code) && isBase64[code[i]] != 0; i++ {
			hexadecimal = hexadecimal && isHex(code[i])
		}
		if i-start < minEncoded {
			continue
		}
		if !hexadecimal && !p.canRead(code[start:i]) {
			continue
		}
		end := i
		for i-start >= 60 { // it goes on in the next line
			next := i + blankLine(code[i:])
			if next == i || next >= len(code) || isBase64[code[next]] == 0 {
				break
			}
			from := next
			for ; next < len(code) && isBase64[code[next]] != 0; next++ {
				hexadecimal = hexadecimal && isHex(code[next])
			}
			i, end = next, next
			if next-from < 60 { // the last line
				break
			}
		}
		if hexadecimal {
			if data, ok := fromHex(joined(code[start:end])); ok {
				p.encoded(data, start, Hex)
			}
			continue
		}
		if data, ok := fromBase64(code[start:end]); ok {
			p.encoded(data, start, Base64)
		}
		if p.r.stopped() {
			return
		}
	}
}

// joined leaves out the line breaks and the "\" before them.
func joined(text []byte) []byte { return bytes.ReplaceAll(text, []byte(`\`), nil) }

// blankLine gives how many signs there are until the next line goes on, or 0 if there is something else.
func blankLine(code []byte) int {
	line := false
	for i, c := range code {
		switch c {
		case '\n':
			if line {
				return 0
			}
			line = true
		case ' ', '\t', '\r', '\\':
		default:
			if line {
				return i
			}
			return 0
		}
	}
	return 0
}

// canRead looks at the first letters of Base64, because most long words in a script are no Base64.
func (p *page) canRead(text []byte) bool {
	var first [16]byte
	copy(first[:], text)
	data, ok := fromBase64(first[:])
	return ok && (bytes.HasPrefix(data, []byte{0x1f, 0x8b}) || isZlib(data) || bytes.HasPrefix(data, []byte("BZh")) || isUTF16(data) || readable(data))
}

func (p *page) encoded(data []byte, at int, how How) {
	text, of, more, ok := p.r.decoded(data)
	if !ok || isSourceMap(text) {
		return
	}
	if of == "" {
		p.show(text, "", p.lineAt(at), how|more)
		return
	}
	line := p.lineAt(at)
	p.give(Text{Code: string(text), Of: of, Line: line, How: p.how | how | more, Layers: p.layers})
	p.r.add(job{code: text, of: of, line: line, how: p.how | how | more, layers: p.layers + 1})
}

// isSourceMap knows the maps that help a browser to show the original code. They have whole programs in them, and
// nobody runs them.
func isSourceMap(text []byte) bool {
	start := strings.ReplaceAll(string(text[:min(len(text), 40)]), " ", "")
	return strings.HasPrefix(start, `{"version":3`)
}

// findPowerShell reads the command of powershell -Command "..." in every script, because it is in a language of its own.
func (p *page) findPowerShell() {
	code := p.code
	for i := 0; i+4 <= len(code); i++ {
		if code[i]|0x20 != 'p' {
			continue
		}
		n := 0
		for _, name := range []string{"powershell", "pwsh"} {
			if len(code)-i >= len(name) && strings.EqualFold(string(code[i:i+len(name)]), name) {
				n = len(name)
			}
		}
		if n == 0 {
			continue
		}
		rest := code[i+n : min(len(code), i+n+maxCommand)]
		if end := bytes.IndexByte(rest, '\n'); end >= 0 {
			rest = rest[:end]
		}
		if command, at := commandOf(rest); len(command) >= minText {
			p.plainly(&value{kind: isText, text: command, at: i + n + at}, "PowerShell")
		}
		i += n
		if p.r.stopped() {
			return
		}
	}
}

// maxCommand is the longest command that Windows starts.
const maxCommand = 32 << 10

// commandOf gives what comes after -Command in the arguments of PowerShell, and where it is.
func commandOf(args []byte) ([]byte, int) {
	i := 0
	if len(args) > 4 && strings.EqualFold(string(args[:4]), ".exe") {
		i = 4
	}
	if i < len(args) && (args[i] == '"' || args[i] == '\'') {
		i++
	}
	if i < len(args) && args[i] != ' ' && args[i] != '\t' {
		return nil, 0
	}
	for words := 0; i < len(args) && words < 20; words++ {
		for i < len(args) && (args[i] == ' ' || args[i] == '\t') {
			i++
		}
		start := i
		for i < len(args) && args[i] != ' ' && args[i] != '\t' {
			i++
		}
		word := strings.ToLower(string(args[start:i]))
		if len(word) < 2 || len(word) > 8 || word[0] != '-' && word[0] != '/' || !strings.HasPrefix("command", word[1:]) {
			continue
		}
		rest := bytes.TrimSpace(args[i:])
		at := i + bytes.Index(args[i:], rest)
		if len(rest) > 1 && (rest[0] == '"' || rest[0] == '\'') {
			if end := bytes.LastIndexByte(rest, rest[0]); end > 0 {
				rest, at = rest[1:end], at+1
			}
		}
		return bytes.ReplaceAll(rest, []byte(`\"`), []byte(`"`)), at
	}
	return nil, 0
}
