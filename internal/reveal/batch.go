package reveal

import (
	"bytes"
	"strconv"
	"strings"
)

// batch reads Windows batch. There, c^u^r^l is curl, and the value of a variable can be a part of a word, like in
// %a%rl or %a:~3,2%.
func (p *page) batch() {
	names := map[string]string{}
	for i := 0; i < len(p.code) && !p.r.stopped(); {
		start := i
		var whole []byte // without the "^" before a new line
		longer := false
		for {
			end := bytes.IndexByte(p.code[i:], '\n')
			if end < 0 {
				end = len(p.code) - i
			}
			line := bytes.TrimRight(p.code[i:i+end], "\r")
			i = min(i+end+1, len(p.code))
			if !bytes.HasSuffix(line, []byte("^")) || i == len(p.code) {
				whole = append(whole, line...)
				break
			}
			whole, longer = append(whole, line[:len(line)-1]...), true
		}
		if bytes.IndexByte(whole, '^') < 0 && bytes.IndexByte(whole, '%') < 0 && bytes.IndexByte(whole, '!') < 0 && !isSet(whole) && !longer {
			continue
		}
		parts, ok := p.batchLine(whole, names)
		if !ok {
			return
		}
		line := bytes.ReplaceAll(parts, []byte{seam}, nil)
		if isSet(line) {
			name, value, ok := strings.Cut(strings.Trim(strings.TrimSpace(string(bytes.TrimLeft(line, " \t@(")[3:])), `"`), "=")
			if name = strings.ToLower(strings.TrimSpace(name)); ok && len(name) < 100 && !strings.HasPrefix(name, "/") {
				if names[name] = value; len(value) > maxShown {
					delete(names, name)
				}
			}
		}
		plain := string(p.code[start:i])
		if !startsProgram(line) {
			near := together(parts)
			if near == string(line) && !longer {
				continue
			}
			plain += "\n" + near
		}
		if (longer || !bytes.Equal(line, whole)) && len(line) >= minText && readable(line) {
			at := p.lineAt(start)
			p.give(Text{Code: string(line), Plain: plain, Line: at, How: p.how | Pieces, Layers: p.layers})
			p.r.add(job{code: line, line: at, how: p.how | Pieces, layers: p.layers + 1})
		}
	}
}

// isSet says whether a line gives a variable a value.
func isSet(line []byte) bool {
	line = bytes.TrimLeft(line, " \t@(")
	return len(line) > 4 && strings.EqualFold(string(line[:3]), "set") && (line[3] == ' ' || line[3] == '\t')
}

// programs run what is in their arguments, so malware starts them.
var programs = words("powershell pwsh cmd mshta regsvr32 rundll32 msiexec wscript cscript")

// startsProgram says whether a line starts one of the programs, or gives something to one of them or to sh.
func startsProgram(line []byte) bool {
	for command := range strings.FieldsFuncSeq(strings.ToLower(string(line[:min(len(line), maxShown)])), func(r rune) bool { return r == '|' || r == '&' }) {
		for _, word := range strings.Fields(command) {
			word = strings.Trim(word, `@("`)
			if word = word[strings.LastIndexAny(word, `/\`)+1:]; word == "start" || word == "call" || word == "" {
				continue
			}
			if word = strings.TrimSuffix(word, ".exe"); programs[word] || shells[word] || word == "iex" {
				return true
			}
			break
		}
	}
	return false
}

// batchLine puts the known variables into a line, and leaves out each "^" outside of quotes. A seam is at each place
// where it changed something.
func (p *page) batchLine(line []byte, names map[string]string) ([]byte, bool) {
	out := make([]byte, 0, len(line))
	quoted := false
	for i := 0; i < len(line); i++ {
		switch c := line[i]; c {
		case '"':
			quoted = !quoted
		case '^':
			if !quoted && i+1 < len(line) {
				i++
				out = append(out, seam, line[i])
				continue
			}
		case '%', '!':
			n := bytes.IndexByte(line[i+1:min(len(line), i+200)], c)
			if n <= 0 {
				break
			}
			name, part, cut := strings.Cut(strings.ToLower(string(line[i+1:i+1+n])), ":")
			value, ok := names[name]
			if !ok && name == "comspec" {
				value, ok = usual["env:comspec"], true
			}
			if ok && cut {
				value, ok = batchPart(value, part)
			}
			if !ok {
				break
			}
			if !p.r.spend(len(value)) {
				return nil, false
			}
			out = append(append(append(out, seam), value...), seam)
			i += n + 1
			continue
		}
		out = append(out, line[i])
	}
	return out, p.r.spend(len(out))
}

// batchPart is what %a:~3,2% and %a:b=c% do with a value.
func batchPart(value, how string) (string, bool) {
	if !strings.HasPrefix(how, "~") {
		from, to, ok := strings.Cut(how, "=")
		if !ok || from == "" || len(value) > 1000 {
			return "", false
		}
		return strings.ReplaceAll(value, from, to), true
	}
	first, second, both := strings.Cut(how[1:], ",")
	a, err := strconv.ParseInt(strings.TrimSpace(first), 10, 32)
	if err != nil {
		return "", false
	}
	start := place(a, len(value))
	end := len(value)
	if both {
		b, err := strconv.ParseInt(strings.TrimSpace(second), 10, 32)
		if err != nil {
			return "", false
		}
		if b < 0 {
			end = place(b, len(value))
		} else {
			end = min(start+int(b), len(value))
		}
	}
	return value[start:max(start, end)], true
}
