package requests

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"strings"
	"unicode/utf8"
)

// message describes what one side sent.
func (h *hider) message(header http.Header, body *copied) Message {
	start, size := body.read()
	m := Message{Headers: h.headers(header), Size: size}
	if size == 0 {
		return m
	}
	cut := size > int64(len(start))
	switch encoding := header.Get("Content-Encoding"); encoding {
	case "", "identity":
	case "gzip":
		r, err := gzip.NewReader(bytes.NewReader(start))
		if err != nil {
			m.Note = "Not shown, because it couldn't be unpacked."
			return m
		}
		// An error at the end is normal here, because only the start is kept.
		start, _ = io.ReadAll(io.LimitReader(r, maxBody+1))
		if len(start) > maxBody {
			start, cut = start[:maxBody], true
		}
	default:
		m.Note = fmt.Sprintf("Not shown, because it is packed with %q.", encoding)
		return m
	}

	kind, params, _ := mime.ParseMediaType(header.Get("Content-Type"))
	if kind == "multipart/form-data" {
		m.Fields = h.parts(start, params["boundary"])
		h.forgetLast(m.Fields, cut)
		m.Body = lines(m.Fields)
	} else if isBinary(start) {
		m.Note = "Not shown, because it isn't text."
		if kind != "" {
			m.Note = fmt.Sprintf("Not shown, because it isn't text (%s).", kind)
		}
		return m
	} else if text := strings.ToValidUTF8(string(start), "\uFFFD"); kind == "application/x-www-form-urlencoded" {
		m.Fields = h.form(text)
		h.forgetLast(m.Fields, cut)
		m.Body = lines(m.Fields)
	} else {
		m.Body = h.body(kind, text)
	}
	if m.Cut = cut; cut {
		m.Note = fmt.Sprintf("Only the first %d KB are shown.", maxBody>>10)
	}
	return m
}

// isBinary reports whether something isn't text. Old text that isn't UTF-8 has a few
// broken characters, and a file that was cut has one at the end.
func isBinary(data []byte) bool {
	if bytes.IndexByte(data, 0) >= 0 {
		return true
	}
	broken := 0
	for rest := data; len(rest) > 0; {
		r, size := utf8.DecodeRune(rest)
		if r == utf8.RuneError && size == 1 {
			broken++
		}
		rest = rest[size:]
	}
	return broken > 1+len(data)/10
}

func (h *hider) body(kind, text string) string {
	first := strings.TrimLeft(text, " \t\r\n\uFEFF")
	switch {
	case kind == "application/x-www-form-urlencoded":
		return lines(h.form(text))
	case strings.Contains(kind, "json"), kind == "" || kind == "text/plain":
		if strings.HasPrefix(first, "{") || strings.HasPrefix(first, "[") {
			if out, ok := h.json(first, false); ok {
				return out
			}
		}
	}
	return h.Text(strings.ReplaceAll(text, "\r\n", "\n"))
}

// form reads the fields of a form.
func (h *hider) form(text string) []Field {
	var fields []Field
	for _, pair := range strings.Split(strings.TrimSpace(text), "&") {
		name, value, _ := strings.Cut(pair, "=")
		fields = append(fields, h.field(unescape(name), unescape(value)))
	}
	return fields
}

// forgetLast is for a form that was cut: its last value isn't whole, so nobody can ask for it.
func (h *hider) forgetLast(fields []Field, cut bool) {
	if n := len(fields) - 1; cut && n >= 0 {
		fields[n].Value, _ = h.keep.take(fields[n].Value, -1)
	}
}

// lines writes each field on its own line.
func lines(fields []Field) string {
	var out []string
	for _, f := range fields {
		if f.File {
			f.Value = fmt.Sprintf("the file %q", f.Value)
		}
		out = append(out, f.Name+" = "+f.Value)
	}
	return strings.Join(out, "\n")
}

func (h *hider) field(name, value string) Field {
	switch {
	case value == "":
	case isSecret(name):
		h.Remember(value)
		value = h.secret(name, value)
	default:
		value = h.body("", value) // it can be JSON
	}
	return Field{Name: name, Value: value}
}

// parts is a form with files. The files aren't shown.
func (h *hider) parts(data []byte, boundary string) []Field {
	var fields []Field
	for r := multipart.NewReader(bytes.NewReader(data), boundary); ; {
		part, err := r.NextRawPart()
		if err != nil {
			break // the end, or where it was cut
		}
		if name := part.FileName(); name != "" {
			fields = append(fields, Field{Name: part.FormName(), Value: name, File: true})
			continue
		}
		value, _ := io.ReadAll(part)
		if isBinary(value) {
			fields = append(fields, Field{Name: part.FormName(), Value: "(not text)"})
			continue
		}
		fields = append(fields, h.field(part.FormName(), strings.ToValidUTF8(string(value), "\uFFFD")))
	}
	return fields
}

// json lays JSON out on many lines and hides secrets. It also works if the end is
// missing, which the package encoding/json can't do. ok is false if it isn't JSON.
func (h *hider) json(text string, oneLine bool) (out string, ok bool) {
	p := &printer{rest: text, hide: h, oneLine: oneLine}
	for p.space(); p.rest != ""; p.space() {
		if p.out.Len() > 0 {
			p.out.WriteString("\n") // some send many values, one on each line
		}
		if !p.value("", false, 0) {
			return "", false
		}
	}
	return p.out.String(), true
}

type printer struct {
	rest    string
	out     strings.Builder
	hide    *hider
	oneLine bool
}

func (p *printer) space() { p.rest = strings.TrimLeft(p.rest, " \t\r\n") }

func (p *printer) newLine(depth int) {
	if !p.oneLine {
		p.out.WriteString("\n" + strings.Repeat("  ", min(depth, 20)))
	}
}

// value prints one value. It returns false if this isn't JSON, but not if the text ends.
// errors is true for the messages about the fields of a form: {"errors": {"password":
// ["is too short"]}}. Those aren't secrets.
func (p *printer) value(name string, errors bool, depth int) bool {
	p.space()
	if p.rest == "" {
		return true
	}
	secret := isSecret(name)
	switch c := p.rest[0]; c {
	case '{', '[':
		if secret && !errors {
			p.skip()
			p.out.WriteString(quote(hidden))
			return true
		}
		return p.list(c, name, errors, depth)
	case '"':
		raw := p.string()
		text, whole := unquote(raw)
		switch {
		case secret && !errors && text != "":
			p.hide.Remember(text)
			if !whole {
				text = hidden
				break
			}
			text = p.hide.secret(name, text)
		case strings.HasPrefix(text, "{") || strings.HasPrefix(text, "["):
			if inner, ok := p.hide.json(text, true); ok && whole {
				text = inner
				break
			}
			text = p.hide.Text(text)
		default:
			text = p.hide.Text(text)
		}
		p.out.WriteString(quote(text))
		return true
	}

	end := strings.IndexAny(p.rest, " \t\r\n,:]}[{\"")
	if end < 0 {
		end = len(p.rest)
	}
	word := p.rest[:end]
	p.rest = p.rest[end:]
	if word == "" || !strings.Contains("-0123456789tfn", word[:1]) {
		return false
	}
	// "max_tokens": 200 isn't a secret, and "password": null is good to know.
	if number := strings.Contains("-0123456789", word[:1]); number && secret && !strings.HasSuffix(strings.ToLower(name), "tokens") {
		p.hide.Remember(word)
		if p.rest == "" {
			word = quote(hidden) // it can be cut
		} else {
			word = quote(p.hide.secret(name, word))
		}
	}
	p.out.WriteString(word)
	return true
}

// list prints an object or an array.
func (p *printer) list(open byte, name string, errors bool, depth int) bool {
	object, end := open == '{', byte(']')
	if object {
		end = '}'
	}
	p.out.WriteByte(open)
	p.rest = p.rest[1:]
	for first := true; ; first = false {
		p.space()
		if p.rest == "" {
			return true
		}
		if p.rest[0] == end {
			p.rest = p.rest[1:]
			if !first {
				p.newLine(depth)
			}
			p.out.WriteByte(end)
			return true
		}
		if !first {
			if p.rest[0] != ',' {
				return false
			}
			p.rest = p.rest[1:]
			p.out.WriteByte(',')
			if p.space(); p.rest == "" {
				return true
			}
		}
		p.newLine(depth + 1)
		child, inErrors := name, errors
		if object {
			if p.rest[0] != '"' {
				return false
			}
			child, _ = unquote(p.string())
			p.out.WriteString(quote(p.hide.Text(child)))
			if p.space(); p.rest == "" {
				return true
			}
			if p.rest[0] != ':' {
				return false
			}
			p.rest = p.rest[1:]
			p.out.WriteString(": ")
			inErrors = strings.EqualFold(name, "errors")
		}
		if !p.value(child, inErrors, depth+1) {
			return false
		}
	}
}

// string takes a string with its quotes from the text. The last one can be cut.
func (p *printer) string() string {
	for i := 1; i < len(p.rest); i++ {
		switch p.rest[i] {
		case '\\':
			i++
		case '"':
			s := p.rest[:i+1]
			p.rest = p.rest[i+1:]
			return s
		}
	}
	s := p.rest
	p.rest = ""
	return s
}

// skip passes over an object or an array.
func (p *printer) skip() {
	depth := 0
	for p.rest != "" {
		switch p.rest[0] {
		case '"':
			if text, ok := unquote(p.string()); ok {
				p.hide.RememberLong(text)
			}
			continue
		case '{', '[':
			depth++
		case '}', ']':
			depth--
		}
		p.rest = p.rest[1:]
		if depth == 0 {
			return
		}
	}
}

func unquote(raw string) (text string, ok bool) {
	if json.Unmarshal([]byte(raw), &text) == nil {
		return text, true
	}
	return strings.Trim(raw, `"`), false // it was cut, or it has a mistake
}
