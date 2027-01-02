package reveal

import (
	"bytes"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	maxList     = 1 << 18 // values in one list
	maxFunction = 400     // the code of a function that is calculated again for its values
	maxCalls    = 4 << 20 // how much of that there can be
)

// called reads the values in the brackets of a function, and calls it. on is what is before the "." of its name.
func (w *walker) called(f value, on *value) value {
	at := w.token.start
	w.next()
	if !w.deeper() {
		return value{}
	}
	comma := w.noComma
	w.noComma = true
	var args []value
	for w.token.kind != atEnd && !w.is(")") {
		if w.token.kind == newLine || w.is(",") {
			w.next()
			continue
		}
		start, named := w.token.start, false
		if w.of == "Python" && w.token.kind == word {
			if rest := bytes.TrimLeft(w.code[w.at:w.until], " "); len(rest) > 1 && rest[0] == '=' && rest[1] != '=' {
				w.next()
				w.next()
				named = true
			}
		}
		from := w.token.start
		v := w.expression(0)
		if w.of == "Python" && w.token.kind == word && w.token.word == "for" {
			v = w.comprehension(from, v)
		}
		if !named && len(args) < maxList {
			args = append(args, v)
		}
		if w.token.start == start {
			if w.is("]") || w.is("}") || w.is(";") {
				break
			}
			w.next()
		}
	}
	w.depth--
	w.noComma = comma
	w.take(")")
	v := w.call(f, on, args, at)
	v.from = nil
	if v.at == 0 {
		v.at = f.at
		for _, a := range args {
			if a.how != 0 && a.at != 0 {
				v.at = a.at
				break
			}
		}
	}
	return v
}

// isShut says whether something hidden goes into a function that gives something unknown.
func isShut(values ...value) bool {
	return slices.ContainsFunc(values, func(v value) bool {
		return v.shut || v.kind != isNumber && v.how&^Pieces != 0
	})
}

func (w *walker) call(f value, on *value, args []value, at int) value {
	arg := func(i int) value {
		if i < len(args) {
			return args[i]
		}
		return value{}
	}
	unknown := value{shut: isShut(args...) || on != nil && isShut(*on)}
	if f.kind == isBlock {
		return w.ownFunction(f.block, args, unknown)
	}
	if f.kind != isName {
		return unknown
	}
	name, path := string(f.text), string(f.text)
	if i := strings.LastIndexByte(name, '.'); i >= 0 {
		name = name[i+1:]
	}
	if on != nil && on.kind == isName {
		path = string(on.text) + "." + path
	}
	first := arg(0)
	switch name {
	case "eval", "iex", "invokescript", "execscript", "invokeexpression":
		return w.runText(first, w.of, at)
	case "exec", "compile", "execfile", "function", "settimeout":
		if name == "function" || name == "settimeout" {
			if w.of != "JavaScript" {
				return unknown
			}
			if name == "function" && len(args) > 0 {
				first = args[len(args)-1]
			}
			return w.runText(first, w.of, at)
		}
		if w.of == "Python" && (on == nil || string(on.text) == "builtins") {
			return w.runText(first, w.of, at)
		}
		fallthrough
	case "execsync", "spawn", "spawnsync", "system", "popen", "run", "call", "check_call", "check_output", "getoutput":
		if name == "call" && w.of != "Python" {
			break
		}
		// Nearly every exec is the one of a pattern, like in /a/.exec(b).
		if on == nil && name != "compile" || on != nil && on.kind == isName && startsPrograms(path) {
			w.runText(first, "Shell", at)
			for _, more := range args[min(1, len(args)):] {
				if more.kind == isList { // spawn("sh", ["-c", "..."])
					w.runText(more, "Shell", at)
				}
			}
		} else if first.kind == isText && name != "compile" {
			w.plainly(&first, "Shell")
		}
		return value{}
	case "create":
		if strings.HasPrefix(path, "scriptblock") {
			return w.runText(first, w.of, at)
		}
	case "require", "__import__", "import_module":
		if first.kind == isText && first.known && len(first.text) < 100 {
			return value{kind: isName, text: bytes.ToLower(bytes.TrimPrefix(first.text, []byte("node:")))}
		}
		return unknown
	case "getattr":
		if name := arg(1); name.kind == isText && name.known && len(name.text) < 100 {
			return w.memberOf(first, string(name.text), name.how, at)
		}
		return unknown

	case "frombase64string", "atob", "b64decode", "standard_b64decode", "urlsafe_b64decode", "a2b_base64", "decodebytes", "decodestring":
		return w.decode(first, Base64, name != "atob", unknown)
	case "fromhex", "unhexlify", "a2b_hex", "fromhexstring":
		return w.decode(first, Hex, true, unknown)
	case "decompress", "gunzipsync", "inflatesync", "inflaterawsync", "unzipsync":
		return w.unpacked(first)
	case "fromcharcode", "fromcodepoint", "chr", "unichr", "chrw":
		return w.letters(args, unknown)
	case "from", "buffer":
		if name == "buffer" || strings.HasSuffix(path, "buffer.from") {
			return w.buffer(first, arg(1), unknown)
		}
		if strings.HasSuffix(path, "array.from") {
			return w.listOf(first)
		}
	case "array", "bytes", "bytearray", "list", "tuple", "uint8array":
		if name == "array" && len(args) > 1 {
			return value{kind: isList, known: true, list: args, at: first.at}
		}
		if v := w.listOf(first); v.kind == isList && name != "list" && name != "tuple" && name != "array" {
			return w.bytesOf(v)
		} else {
			return v
		}
	case "unescape", "decodeuricomponent", "decodeuri", "unquote", "unquote_plus", "urldecode", "unescapedatastring":
		if first.kind == isText {
			v := w.copyOf(first)
			if s, err := url.PathUnescape(string(unescapedPercent(first.text))); err == nil && s != string(first.text) {
				v.text, v.plain, v.how = []byte(s), nil, first.how|Letters
			}
			return v
		}
		return unknown
	case "string", "str":
		if len(args) > 0 {
			return w.toText(first, arg(1))
		}
	case "int", "parseint", "number", "toint32", "toint16", "tobyte", "tochar", "ord":
		n := toNumber(first)
		if base := arg(1); base.kind == isNumber && first.kind == isText && base.number >= 2 && base.number <= 36 {
			n = value{}
			s := strings.ToLower(string(first.text[:min(len(first.text), 70)]))
			if base.number == 16 {
				s = strings.TrimPrefix(s, "0x")
			}
			if i, err := strconv.ParseInt(s, int(base.number), 64); err == nil {
				n = value{kind: isNumber, known: true, number: i, how: first.how | Letters}
			}
		} else if name == "ord" || name == "tochar" {
			n = toCode(first)
		}
		if name == "tochar" {
			return w.letters([]value{n}, unknown)
		}
		if n.kind == isUnknown {
			return unknown
		}
		return n
	case "reversed":
		return turned(w.listOf(first))
	case "range":
		switch {
		case len(args) == 1 && first.kind == isNumber:
			return w.numbers(0, first.number-1)
		case len(args) == 2 && first.kind == isNumber && args[1].kind == isNumber:
			return w.numbers(first.number, args[1].number-1)
		}
		return unknown
	case "len":
		return w.memberOf(first, "length", 0, at)
	case "map":
		if on == nil || on.kind == isName {
			return w.mapped(first, arg(1), unknown)
		}
	case "apply":
		if on != nil && on.kind == isName {
			return w.call(*on, nil, w.listOf(arg(1)).list, at)
		}
	}
	if on == nil {
		return unknown
	}
	if on.kind == isName {
		if v, ok := w.static(string(on.text), name, args, unknown); ok {
			return v
		}
		return unknown
	}
	if v, ok := w.method(on, name, args, unknown); ok {
		return v
	}
	return unknown
}

// startsPrograms knows the parts of Node.js, Python and Windows that start programs.
func startsPrograms(path string) bool {
	for _, name := range []string{"child_process", "subprocess", "os.", "pty.", "commands.", "shell", "process.", "execa"} {
		if strings.Contains(path, name) {
			return true
		}
	}
	return false
}

// runText looks at a text that the script runs.
func (w *walker) runText(v value, of string, at int) value {
	switch {
	case v.kind == isList && len(v.list) > 0: // ["sh", "-c", "..."]
		for i := range v.list {
			w.run(&v.list[i], of)
		}
	case v.kind == isText:
		w.run(&v, of)
	case v.shut:
		w.shut(at)
	}
	return value{shut: v.shut}
}

// ownFunction calculates a short function of the script, if it knows all values.
func (w *walker) ownFunction(b *block, args []value, unknown value) value {
	use := false
	for _, a := range args {
		if a.kind == isUnknown || a.kind == isText && !a.known {
			return unknown
		}
		use = use || a.kind == isText || a.kind == isList
	}
	if !use || len(b.code) > maxFunction || bytes.Contains(b.code, []byte("for")) || bytes.Contains(b.code, []byte("while")) {
		return unknown
	}
	if slices.Contains(w.r.inside, b) || len(w.r.inside) >= maxInside {
		return unknown // it calls itself
	}
	if w.r.calls += len(b.code); w.r.calls > maxCalls {
		w.r.cut = w.r.cut || w.r.useful
		return unknown
	}
	w.r.inside = append(w.r.inside, b)
	v := w.apply(b, args)
	w.r.inside = w.r.inside[:len(w.r.inside)-1]
	if v.kind == isUnknown {
		return unknown
	}
	w.r.useful = w.r.useful || v.kind == isText && v.how != 0
	return v
}

// apply calculates a block with these values.
func (w *walker) apply(b *block, args []value) value {
	if !w.deeper() {
		return value{shut: true}
	}
	defer func() { w.depth-- }()
	p := &page{r: w.r, job: w.job, quiet: 1}
	p.code = b.code
	in := &walker{page: p, state: state{until: len(b.code)}, scopes: w.scopes, depth: w.depth}
	if len(b.names) > 0 {
		names := make(map[string]*known, len(b.names))
		for i, name := range b.names {
			names[name] = &known{}
			if i < len(args) {
				names[name].value = args[i]
			}
		}
		in.scopes = append(slices.Clip(w.scopes), scope{names: names, indent: -1})
	}
	if w.of == "PowerShell" && len(args) > 0 {
		in.input = &args[0]
	}
	if in.next(); in.is("{") && b.statements && w.of == "JavaScript" {
		in.next()
	}
	v := in.statements("}")
	if in.result != nil {
		v = *in.result
	}
	v.at, v.from = 0, nil
	return v
}

// each calculates a block for each value of a list.
func (w *walker) each(b *block, from value) value {
	list := w.listOf(from)
	if list.kind != isList {
		return value{shut: isShut(from)}
	}
	out := value{kind: isList, known: true, at: from.at, how: from.how}
	for _, one := range list.list {
		if !w.r.spend(len(b.code) + 64) {
			return value{shut: true}
		}
		v := w.apply(b, []value{one})
		if v.kind == isUnknown {
			return value{shut: v.shut || isShut(from)}
		}
		out.list = append(out.list, v)
		out.how |= v.how
	}
	return out
}

// mapped is map(chr, list) and [..].map(c => d).
func (w *walker) mapped(f, from, unknown value) value {
	switch f.kind {
	case isBlock:
		return w.each(f.block, from)
	case isName:
		list := w.listOf(from)
		if list.kind != isList || !w.r.spend(64*len(list.list)) {
			return unknown
		}
		out := value{kind: isList, known: true, at: from.at, how: from.how}
		for i := range list.list {
			v := w.call(f, nil, list.list[i:i+1], from.at)
			if v.kind == isUnknown {
				return unknown
			}
			out.list = append(out.list, v)
			out.how |= v.how
		}
		return out
	}
	return unknown
}

// decode decodes Base64 or hexadecimal numbers.
func (w *walker) decode(v value, as How, isBytes bool, unknown value) value {
	if v.kind != isText || !v.known {
		return value{shut: true}
	}
	if !w.r.spend(len(v.text)) {
		return unknown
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
	return value{kind: isText, known: true, bytes: isBytes, text: data, how: v.how | as, at: v.at}
}

func (w *walker) unpacked(v value) value {
	if v = w.bytesOf(v); v.kind != isText || !v.known {
		return value{shut: true}
	}
	data, ok := w.r.unpack(v.text, true)
	if !ok {
		return value{shut: true}
	}
	return value{kind: isText, known: true, bytes: true, text: data, how: v.how | Gzip, at: v.at}
}

// letters makes a text of numbers.
func (w *walker) letters(args []value, unknown value) value {
	if len(args) == 1 && args[0].kind == isList {
		args = args[0].list
	}
	out := value{kind: isText, known: true, how: Letters}
	for _, a := range args {
		if a.kind != isNumber {
			return unknown
		}
		if out.at == 0 {
			out.at = a.at
		}
		out.text = letter(out.text, a.number)
		out.how |= a.how
	}
	return out
}

// buffer is Buffer.from(a, "base64") in JavaScript.
func (w *walker) buffer(v, form, unknown value) value {
	switch strings.ToLower(string(form.text)) {
	case "base64", "base64url":
		return w.decode(v, Base64, true, unknown)
	case "hex":
		return w.decode(v, Hex, true, unknown)
	}
	return w.bytesOf(v)
}

// bytesOf makes bytes of a text or of a list of numbers.
func (w *walker) bytesOf(v value) value {
	switch v.kind {
	case isText:
		v.bytes, v.from, v.own = true, nil, false
		return v
	case isList:
		out := value{kind: isText, known: true, bytes: true, how: v.how | Letters, at: v.at}
		for _, one := range v.list {
			switch one.kind {
			case isNumber:
				out.text = append(out.text, byte(one.number))
				out.how |= one.how
			case isText:
				if !w.r.spend(len(one.text)) {
					return value{shut: true}
				}
				out.text = append(out.text, one.text...)
				out.how |= one.how
			default:
				return value{shut: isShut(v)}
			}
		}
		return out
	}
	return value{shut: v.shut}
}

// toText is str(a) and a.toString(), also with the name of an encoding.
func (w *walker) toText(v, form value) value {
	switch v.kind {
	case isNumber:
		return value{kind: isText, known: true, text: strconv.AppendInt(nil, v.number, 10), how: v.how, at: v.at}
	case isList:
		if v = w.join(v, nil); v.kind != isText {
			return v
		}
	case isText:
	default:
		return value{shut: v.shut}
	}
	v.from, v.own = nil, false
	switch name := strings.NewReplacer("-", "", "_", "").Replace(strings.ToLower(string(form.text))); {
	case strings.HasPrefix(name, "utf16"), name == "ucs2", name == "unicode":
		if v.bytes {
			v.text = fromUTF16(v.text)
		}
	case name == "base64", name == "hex":
		return value{}
	}
	v.bytes = false
	return v
}

func (w *walker) copyOf(v value) value {
	v.from, v.own = nil, false
	return v
}

// unescapedPercent makes %u0069 to %69, and doubles a "%" that stands alone.
func unescapedPercent(s []byte) []byte {
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		switch {
		case s[i] != '%' || i+2 < len(s) && isHex(s[i+1]) && isHex(s[i+2]):
			out = append(out, s[i])
		case i+5 < len(s) && s[i+1] == 'u' && isHex(s[i+2]) && isHex(s[i+3]) && isHex(s[i+4]) && isHex(s[i+5]):
			n, _ := strconv.ParseInt(string(s[i+2:i+6]), 16, 64)
			out = append(out, url.PathEscape(string(rune(n)))...)
			i += 5
		default:
			out = append(out, "%25"...)
		}
	}
	return out
}

func toNumber(v value) value {
	switch v.kind {
	case isNumber:
		v.from = nil
		return v
	case isText:
		if !v.known || len(v.text) == 0 || len(v.text) > 20 {
			break
		}
		if n, err := strconv.ParseInt(strings.TrimSpace(string(v.text)), 0, 64); err == nil {
			return value{kind: isNumber, known: true, number: n, how: v.how, at: v.at}
		}
	}
	return value{shut: v.shut}
}

// toCode gives the number of a letter.
func toCode(v value) value {
	if v.kind == isNumber {
		return v
	}
	if v.kind != isText || !v.known || len(v.text) == 0 {
		return value{shut: v.shut}
	}
	n := int64(v.text[0])
	if !v.bytes {
		n = int64([]rune(string(v.text[:min(len(v.text), 4)]))[0])
	}
	return value{kind: isNumber, known: true, number: n, how: v.how, at: v.at}
}

// listOf gives the letters or bytes of a text, or a list as it is.
func (w *walker) listOf(v value) value {
	switch v.kind {
	case isList:
		return v
	case isNumber:
		return value{kind: isList, known: true, list: []value{v}, at: v.at}
	case isText:
		if !v.known || len(v.text) > maxList || !w.r.spend(8*len(v.text)) {
			return value{shut: isShut(v)}
		}
		out := value{kind: isList, known: true, how: v.how, at: v.at}
		for i := 0; i < len(v.text); {
			n := 1
			if v.bytes {
				out.list = append(out.list, value{kind: isNumber, known: true, number: int64(v.text[i]), how: v.how, at: v.at})
			} else {
				for i+n < len(v.text) && v.text[i+n]&0xc0 == 0x80 {
					n++
				}
				one := value{kind: isText, known: true, text: v.text[i : i+n : i+n], how: v.how, at: v.at}
				if v.how == 0 {
					one.plain = one.text
				}
				out.list = append(out.list, one)
			}
			i += n
		}
		return out
	}
	return value{shut: v.shut}
}

func (w *walker) numbers(from, to int64) value {
	step := int64(1)
	if to < from && w.of == "PowerShell" {
		step = -1
	}
	n := (to-from)*step + 1
	if n < 0 {
		n = 0
	}
	if n > maxList || n < 0 || !w.r.spend(int(n)*8) {
		return value{}
	}
	out := value{kind: isList, known: true}
	for i := range n {
		out.list = append(out.list, value{kind: isNumber, known: true, number: from + i*step})
	}
	return out
}

func turned(v value) value {
	switch v.kind {
	case isText:
		if !v.known {
			return value{shut: isShut(v)}
		}
		letters := []rune(string(v.text))
		slices.Reverse(letters)
		return value{kind: isText, known: true, text: []byte(string(letters)), how: v.how | Turned, at: v.at}
	case isList:
		v.list = slices.Clone(v.list)
		slices.Reverse(v.list)
		v.how |= Turned
		v.from = nil
	}
	return v
}

// place makes a place like -1 to one from the start.
func place(n int64, length int) int {
	if n < 0 {
		n += int64(length)
	}
	return int(max(0, min(n, int64(length))))
}

func item(v value, n int64) value {
	switch v.kind {
	case isList:
		if i := place(n, len(v.list)); i < len(v.list) {
			one := v.list[i]
			one.how |= v.how
			if one.at == 0 {
				one.at = v.at
			}
			return one
		}
	case isText:
		if !v.known {
			break
		}
		i := place(n, len(v.text))
		if i >= len(v.text) {
			break
		}
		if v.bytes {
			return value{kind: isNumber, known: true, number: int64(v.text[i]), how: v.how, at: v.at}
		}
		if v.text[i] < 0x80 {
			return value{kind: isText, known: true, text: v.text[i : i+1 : i+1], how: v.how | Pieces, at: v.at}
		}
	}
	return value{shut: isShut(v)}
}

// part is a[from:to].
func part(v, from, to value) value {
	length := len(v.text)
	if v.kind == isList {
		length = len(v.list)
	}
	a, b := 0, length
	if from.kind == isNumber {
		a = place(from.number, length)
	} else if from.shut {
		return value{shut: true}
	}
	if to.kind == isNumber {
		b = place(to.number, length)
	}
	a = min(a, b)
	switch {
	case v.kind == isList:
		v.list, v.from = v.list[a:b:b], nil
		return v
	case v.kind == isText && v.known:
		out := value{kind: isText, known: true, bytes: v.bytes, text: v.text[a:b:b], how: v.how, at: v.at}
		if out.how == 0 {
			out.plain = out.text
		}
		return out
	}
	return value{shut: isShut(v)}
}

// join makes one text of a list.
func (w *walker) join(v value, between *value) value {
	if v.kind == isText {
		if between == nil || v.bytes || len(v.text) < 2 {
			return w.copyOf(v)
		}
		v = w.listOf(v)
	}
	if v.kind != isList || between != nil && (between.kind != isText || !between.known) {
		return value{shut: isShut(v)}
	}
	out := value{kind: isText, known: true, how: v.how, at: v.at, own: true}
	for i, one := range v.list {
		if one.kind == isNumber {
			one = w.toText(one, value{})
		}
		if one.kind != isText || !w.r.spend(len(one.text)+8) || len(out.text) > maxText {
			return value{shut: isShut(v)}
		}
		if i > 0 && between != nil {
			if !w.r.spend(len(between.text)) {
				return value{shut: true}
			}
			out.text = append(out.text, between.text...)
			if between.how == 0 && len(between.text) > 0 {
				out.plain = append(append(out.plain, between.text...), seam)
			}
		}
		out.bytes = one.bytes
		out.known = out.known && one.known
		out.text = append(out.text, one.text...)
		if out.plain = append(out.plain, one.plain...); len(one.plain) > 0 {
			out.plain = append(out.plain, seam)
		}
		if out.how |= one.how; i > 0 {
			out.how |= Pieces
		}
		if out.at == 0 {
			out.at = one.at
		}
	}
	return out
}

// static is a method of a type, like [string]::Join in PowerShell or codecs.decode in Python.
func (w *walker) static(of, name string, args []value, unknown value) (value, bool) {
	arg := func(i int) value {
		if i < len(args) {
			return args[i]
		}
		return value{}
	}
	first := arg(0)
	switch {
	case name == "getstring":
		v := w.bytesOf(first)
		if strings.Contains(of, "unicode") || strings.Contains(of, "utf16") || strings.Contains(of, "utf-16") || strings.HasSuffix(of, ".1200") {
			return w.toText(v, textOf([]byte("utf16"), 0)), true
		}
		return w.toText(v, value{}), true
	case name == "getbytes":
		return w.bytesOf(first), true
	case name == "getencoding":
		if first.kind == isNumber {
			first = w.toText(first, value{})
		}
		return value{kind: isName, text: []byte("encoding." + strings.ToLower(string(first.text[:min(len(first.text), 30)])))}, true
	case name == "join" && strings.HasPrefix(of, "string"):
		if len(args) == 2 {
			return w.join(w.listOf(args[1]), &first), true
		} else if len(args) > 2 {
			return w.join(value{kind: isList, list: args[1:]}, &first), true
		}
	case name == "concat" && strings.HasPrefix(of, "string"):
		return w.join(value{kind: isList, list: args}, nil), true
	case name == "format" && strings.HasPrefix(of, "string"):
		if len(args) > 1 {
			return w.format(first, value{kind: isList, list: args[1:]}), true
		}
	case name == "reverse" && of == "array":
		if first.from != nil {
			first.from.value = turned(w.listOf(first))
		}
		return value{}, true
	case name == "decode" && of == "codecs":
		return w.decodeAs(first, arg(1), unknown), true
	case name == "new":
		return w.construct(of, args, unknown), true
	case name == "raw" && of == "string":
		return first, true
	}
	return unknown, false
}

// decodeAs is a.decode("hex") in Python.
func (w *walker) decodeAs(v, form, unknown value) value {
	switch name := strings.NewReplacer("-", "", "_", "").Replace(strings.ToLower(string(form.text))); name {
	case "hex", "hexcodec":
		return w.decode(v, Hex, true, unknown)
	case "base64", "base64codec":
		return w.decode(v, Base64, true, unknown)
	case "zlib", "zip", "zlibcodec", "bz2":
		return w.unpacked(v)
	case "rot13", "rot_13":
		if v.kind != isText || !w.r.spend(len(v.text)) {
			return unknown
		}
		out := bytes.Map(func(r rune) rune {
			if r >= 'a' && r <= 'z' {
				return 'a' + (r-'a'+13)%26
			} else if r >= 'A' && r <= 'Z' {
				return 'A' + (r-'A'+13)%26
			}
			return r
		}, v.text)
		return value{kind: isText, known: v.known, text: out, how: v.how | Key, at: v.at}
	}
	return w.toText(v, form)
}

// construct is New-Object and [..]::new() in PowerShell.
func (w *walker) construct(of string, args []value, unknown value) value {
	var first value
	if len(args) > 0 {
		first = args[0]
	}
	switch of = strings.TrimPrefix(of, "system."); {
	case strings.HasSuffix(of, "memorystream") && len(args) == 0:
		return value{}
	case strings.HasSuffix(of, "memorystream"), strings.HasSuffix(of, "streamreader"), strings.HasSuffix(of, "binaryreader"):
		v := w.bytesOf(first)
		return v
	case strings.HasSuffix(of, "gzipstream"), strings.HasSuffix(of, "deflatestream"), strings.HasSuffix(of, "zlibstream"):
		return w.unpacked(first)
	case strings.HasSuffix(of, "encoding"):
		return value{kind: isName, text: []byte(of)}
	case of == "string":
		if len(args) == 2 && first.kind == isText && args[1].kind == isNumber {
			return w.repeat(first, args[1].number)
		}
		return w.join(first, nil)
	}
	return unknown
}

func (w *walker) repeat(v value, n int64) value {
	if n < 0 || v.kind != isText || !v.known || len(v.text) > 0 && n > int64(maxText/len(v.text)) || !w.r.spend(len(v.text)*int(n)) {
		return value{shut: isShut(v)}
	}
	return value{kind: isText, known: true, text: bytes.Repeat(v.text, int(n)), plain: v.plain, how: v.how, at: v.at}
}

// method is a method of a text or a list.
func (w *walker) method(on *value, name string, args []value, unknown value) (value, bool) {
	arg := func(i int) value {
		if i < len(args) {
			return args[i]
		}
		return value{}
	}
	v, first := *on, arg(0)
	if v.kind == isText {
		switch name { // these make a copy
		case "tostring", "decode", "encode", "tolower", "lower", "tolowercase", "toupper", "upper", "touppercase", "trim", "strip", "trimend", "trimstart",
			"rstrip", "lstrip", "readtoend", "read", "toarray", "valueof", "invoke", "replace", "replaceall", "split", "substring", "slice", "substr", "charat", "charcodeat", "codepointat":
			if !w.r.spend(len(v.text)/8 + 8) {
				return unknown, true
			}
		}
	}
	switch name {
	case "join":
		if v.kind == isList && w.of == "JavaScript" {
			if first.kind == isUnknown {
				first = textOf([]byte(","), 0)
			}
			return w.join(v, &first), true
		}
		if v.kind == isText && w.of == "Python" {
			return w.join(w.listOf(first), &v), true
		}
	case "map":
		return w.mapped(first, v, unknown), true
	case "push", "append", "extend", "unshift", "add":
		if v.from != nil {
			v.from.value = value{shut: isShut(v, first)}
			if v.kind == isList && len(w.loops) == 0 && len(args) == 1 && name != "unshift" && len(v.list) < maxList && first.kind != isUnknown {
				more := []value{first}
				if name == "extend" {
					more = w.listOf(first).list
				}
				v.list = append(slices.Clip(v.list), more...)
				if !w.r.spend(8 * len(v.list)) {
					return unknown, true
				}
				v.from.value = w.copyOf(v)
			}
		}
		return value{}, true
	case "reverse":
		if v.kind == isList {
			out := turned(v)
			if on.from != nil {
				on.from.value = out
			}
			return out, true
		}
	case "sort", "splice", "shift", "pop", "insert", "clear", "remove", "fill":
		if v.from != nil && v.kind == isList {
			v.from.value = value{shut: isShut(v)}
			return value{}, true
		}
	}
	if v.kind == isList && (name == "slice" || name == "concat" || name == "tostring") {
		switch name {
		case "slice":
			return part(v, first, arg(1)), true
		case "concat":
			if first.kind == isList && len(v.list)+len(first.list) < maxList && w.r.spend(8*(len(v.list)+len(first.list))) {
				v.list, v.from = append(slices.Clip(v.list), first.list...), nil
				v.how |= first.how
				return v, true
			}
		case "tostring":
			return w.toText(v, first), true
		}
		return unknown, true
	}
	if v.kind != isText {
		return unknown, false
	}
	same := func(s []byte) value {
		out := w.copyOf(v)
		if out.text = s; v.how == 0 {
			out.plain = s
		}
		return out
	}
	switch name {
	case "tostring", "valueof", "readtoend", "read", "invoke":
		return w.toText(v, first), true
	case "toarray", "encode":
		return w.bytesOf(v), true
	case "decode":
		return w.decodeAs(v, first, unknown), true
	case "tolower", "lower", "tolowercase":
		return same(bytes.ToLower(v.text)), true
	case "toupper", "upper", "touppercase":
		return same(bytes.ToUpper(v.text)), true
	case "trim", "strip", "trimend", "trimstart", "rstrip", "lstrip":
		cut := " \t\r\n"
		if first.kind == isText {
			cut = string(first.text[:min(len(first.text), 50)])
		}
		return same(bytes.Trim(v.text, cut)), true
	case "tochararray", "getchars":
		return w.listOf(v), true
	case "concat":
		return w.join(value{kind: isList, list: append([]value{v}, args...)}, nil), true
	case "repeat":
		if first.kind == isNumber {
			return w.repeat(v, first.number), true
		}
	case "format":
		return w.format(v, value{kind: isList, list: args}), true
	case "split":
		return w.split(v, first), true
	case "replace", "replaceall":
		if first.kind == isText && first.known && arg(1).kind == isText {
			return w.replace(v, string(regexp.QuoteMeta(string(first.text[:min(len(first.text), 500)]))), args[1].text, w.of == "JavaScript" && name == "replace"), true
		}
	case "substring", "slice":
		from, to := first, arg(1)
		if w.of == "PowerShell" && to.kind == isNumber {
			to.number += from.number
		}
		if name == "substring" && (from.number < 0 || to.number < 0) {
			return unknown, true
		}
		return part(v, from, to), true
	case "substr":
		to := arg(1)
		if to.kind == isNumber {
			to.number += int64(place(first.number, len(v.text)))
		}
		return part(v, first, to), true
	case "charat":
		return item(v, first.number), true
	case "charcodeat", "codepointat":
		if first.kind == isUnknown && len(args) > 0 {
			return unknown, true
		}
		return toCode(item(v, first.number)), true
	case "remove":
		if first.kind == isNumber {
			a := place(first.number, len(v.text))
			b := len(v.text)
			if n := arg(1); n.kind == isNumber {
				b = place(first.number+max(n.number, 0), len(v.text))
			}
			return w.pieces(v, v.text[:a], v.text[b:]), true
		}
	case "insert":
		if more := arg(1); first.kind == isNumber && more.kind == isText {
			a := place(first.number, len(v.text))
			return w.pieces(v, v.text[:a], more.text, v.text[a:]), true
		}
	case "copyto":
		if first.from != nil {
			first.from.value = w.copyOf(v)
		}
		return value{}, true
	}
	return unknown, false
}

// pieces makes a new text of parts of v.
func (w *walker) pieces(v value, parts ...[]byte) value {
	out := bytes.Join(parts, nil)
	if !w.r.spend(len(out)) {
		return value{shut: true}
	}
	plain := v.plain
	if v.how == 0 {
		plain = bytes.Join(parts, []byte{seam})
	}
	return value{kind: isText, known: v.known, text: out, plain: plain, how: v.how | Pieces, at: v.at}
}

func (w *walker) split(v, by value) value {
	if !v.known || by.kind != isText || !by.known {
		return value{shut: isShut(v)}
	}
	if len(by.text) == 0 {
		return w.listOf(v)
	}
	if bytes.Count(v.text, by.text) > maxList || !w.r.spend(len(v.text)) {
		return value{shut: isShut(v)}
	}
	out := value{kind: isList, known: true, how: v.how, at: v.at}
	for _, s := range bytes.Split(v.text, by.text) {
		one := value{kind: isText, known: true, text: s[:len(s):len(s)], how: v.how, at: v.at}
		if v.how == 0 {
			one.plain = one.text
		}
		out.list = append(out.list, one)
	}
	return out
}

// replace replaces a pattern. once is for JavaScript, which replaces only the first one.
func (w *walker) replace(v value, pattern string, with []byte, once bool) value {
	if !v.known || len(pattern) > 1000 || !w.r.spend(len(v.text)) {
		return value{shut: isShut(v)}
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return value{shut: isShut(v)}
	}
	var parts [][]byte
	at, n := 0, 0
	for _, m := range re.FindAllIndex(v.text, maxList) {
		if parts = append(parts, v.text[at:m[0]], with); !w.r.spend(len(with)) {
			return value{shut: true}
		}
		at = m[1]
		if n += m[1] - m[0]; once {
			break
		}
	}
	if len(parts) == 0 {
		return w.copyOf(v)
	}
	return w.pieces(v, append(parts, v.text[at:])...)
}

// format puts values into "{1}{0}", in PowerShell, in Python and in C#.
func (w *walker) format(v, values value) value {
	if v.kind != isText || !v.known {
		return value{shut: isShut(v, values)}
	}
	out := value{kind: isList, known: true, how: v.how, at: v.at}
	add := func(s []byte) {
		if len(s) > 0 {
			one := value{kind: isText, known: true, text: s, how: v.how, at: v.at}
			if v.how == 0 {
				one.plain = s
			}
			out.list = append(out.list, one)
		}
	}
	s, next := v.text, 0
	for {
		i := bytes.IndexByte(s, '{')
		if i < 0 || i+1 >= len(s) {
			break
		}
		if s[i+1] == '{' {
			add(s[:i+1])
			s = s[i+2:]
			continue
		}
		end := bytes.IndexByte(s[i:], '}')
		if end < 0 {
			break
		}
		add(s[:i])
		n := next
		next++
		if name, _, _ := strings.Cut(string(s[i+1:i+end]), ":"); name != "" {
			var err error
			if n, err = strconv.Atoi(strings.TrimSpace(name)); err != nil || n < 0 {
				return value{shut: isShut(v, values)}
			}
		}
		if n >= len(values.list) || len(out.list) > maxList {
			return value{shut: isShut(v, values)}
		}
		out.list = append(out.list, values.list[n])
		s = s[i+end+1:]
	}
	add(s)
	return w.join(out, nil)
}

// percent puts values into "%s%s" in Python.
func (w *walker) percent(v, values value) value {
	if !v.known {
		return value{shut: isShut(v, values)}
	}
	list := values.list
	if values.kind != isList {
		list = []value{values}
	}
	var form bytes.Buffer
	for s := bytes.ReplaceAll(bytes.ReplaceAll(v.text, []byte("{"), []byte("{{")), []byte("}"), nil); ; {
		i := bytes.IndexByte(s, '%')
		if i < 0 || i+1 >= len(s) {
			form.Write(s)
			break
		}
		form.Write(s[:i])
		switch s[i+1] {
		case '%':
			form.WriteByte('%')
		case 's', 'd', 'r':
			form.WriteString("{}")
		case 'c':
			form.WriteString("{}")
		default:
			return value{shut: isShut(v, values)}
		}
		s = s[i+2:]
	}
	form2 := v
	form2.text, form2.from, form2.own = form.Bytes(), nil, false
	return w.format(form2, value{kind: isList, list: list})
}

// calculate is a + b and the like. span is where a starts, where b starts and where it ends.
func (w *walker) calculate(a value, op string, b value, span [3]int) value {
	unknown := value{shut: isShut(a, b)}
	switch op {
	case "+":
		switch {
		case a.kind == isNumber && b.kind == isNumber:
			return value{kind: isNumber, known: true, number: a.number + b.number, how: a.how | b.how, at: a.at}
		case a.kind == isList && w.of != "JavaScript":
			b = w.listIn(b)
			if b.kind != isList || len(a.list)+len(b.list) > maxList || !w.r.spend(8*len(b.list)) {
				return unknown
			}
			a.list, a.how, a.from = append(slices.Clip(a.list), b.list...), a.how|b.how, nil
			return a
		case a.kind == isText || b.kind == isText:
			return w.glue(a, b, span)
		}
		return unknown
	case ",":
		if a.kind == isList && a.own && len(a.list) < maxList {
			a.list = append(a.list, b)
			a.how |= b.how
			return a
		}
		return value{kind: isList, known: true, own: true, list: []value{a, b}, how: a.how | b.how, at: a.at}
	case "..":
		if a.kind == isNumber && b.kind == isNumber {
			return w.numbers(a.number, b.number)
		}
		return unknown
	case "-f":
		return w.format(a, w.listIn(b))
	case "-join":
		return w.join(a, &b)
	case "-split", "-csplit", "-isplit":
		if a.kind == isText && b.kind == isText {
			return w.splitBy(a, b)
		}
		return unknown
	case "-replace", "-creplace", "-ireplace":
		pattern, with := b, value{}
		if b.kind == isList && len(b.list) > 0 {
			if pattern = b.list[0]; len(b.list) > 1 {
				with = b.list[1]
			}
		}
		if a.kind == isText && pattern.kind == isText && pattern.known {
			p := string(pattern.text[:min(len(pattern.text), 1000)])
			if op != "-creplace" {
				p = "(?i)" + p
			}
			return w.replace(a, p, with.text, false)
		}
		return unknown
	case "-as":
		return w.copyOf(a)
	case "%":
		if w.of == "Python" && a.kind == isText {
			return w.percent(a, b)
		}
	case "*":
		if a.kind == isText && b.kind == isNumber && w.of != "JavaScript" {
			return w.repeat(a, b.number)
		}
	}
	if w.of == "PowerShell" && a.kind == isText && len(a.text) == 1 && strings.HasPrefix(op, "-b") {
		a = toCode(a)
	}
	if b.kind == isText && len(b.text) < 20 && a.kind == isNumber {
		b = toNumber(b)
	}
	if a.kind != isNumber || b.kind != isNumber {
		return unknown
	}
	out := value{kind: isNumber, known: true, how: a.how | b.how, at: a.at}
	x, y := a.number, b.number
	switch op {
	case "-":
		out.number = x - y
	case "*":
		out.number = x * y
	case "/", "//":
		if y == 0 || op == "/" && x%y != 0 {
			return unknown
		}
		out.number = x / y
	case "%":
		if y == 0 {
			return unknown
		}
		if out.number = x % y; w.of == "Python" && out.number != 0 && (out.number < 0) != (y < 0) {
			out.number += y
		}
	case "^", "-bxor":
		out.number = x ^ y
		out.how |= Key
	case "&", "-band":
		out.number = x & y
	case "|", "-bor":
		out.number = x | y
	case "<<", "-shl", ">>", "-shr":
		if y < 0 || y > 62 {
			return unknown
		}
		if out.number = x << y; op == ">>" || op == "-shr" {
			out.number = x >> y
		}
	default:
		return unknown
	}
	return out
}

// listIn is the same list, or a list with this one value.
func (w *walker) listIn(v value) value {
	if v.kind == isList || v.kind == isUnknown {
		return v
	}
	return value{kind: isList, known: true, list: []value{v}, how: v.how, at: v.at}
}

// splitBy is a -split b. b is a pattern, or some signs.
func (w *walker) splitBy(a, b value) value {
	if !a.known || !b.known || len(b.text) > 200 {
		return value{shut: isShut(a)}
	}
	if string(regexp.QuoteMeta(string(b.text))) == string(b.text) {
		return w.split(a, b)
	}
	re, err := regexp.Compile("(?i)" + string(b.text))
	if err != nil || !w.r.spend(len(a.text)) {
		return value{shut: isShut(a)}
	}
	out := value{kind: isList, known: true, how: a.how, at: a.at}
	for _, s := range re.Split(string(a.text), maxList) {
		one := textOf([]byte(s), a.at)
		if one.how = a.how; a.how == 0 {
			one.plain = one.text
		}
		out.list = append(out.list, one)
	}
	return out
}

// glue puts two texts together. If one of them is unknown, its code is there instead.
func (w *walker) glue(a, b value, span [3]int) value {
	side := func(v value, from, to int) value {
		switch v.kind {
		case isText:
			return v
		case isNumber:
			return w.toText(v, value{})
		}
		code := bytes.TrimRight(w.code[from:max(from, to)], "+=& \t\r\n")
		if len(code) > 60 {
			code = []byte("…")
		}
		code = slices.Concat([]byte{' '}, code, []byte{' '})
		return value{kind: isText, text: code, plain: code, at: from, shut: v.shut, open: true}
	}
	touch := (a.kind == isText && !a.open || a.kind == isNumber) && (b.kind == isText || b.kind == isNumber) // "a" + b + "c" is no secret
	a, b = side(a, span[0], span[1]), side(b, span[1], span[2])
	if len(a.text)+len(b.text) > maxText {
		w.r.cut = true
		return value{shut: true}
	}
	if !a.own {
		if !w.r.spend(len(a.text)) {
			return value{shut: true}
		}
		a.text = append(make([]byte, 0, 2*len(a.text)+len(b.text)), a.text...)
		a.plain = append(make([]byte, 0, 2*len(a.plain)+len(b.plain)+2), a.plain...)
		a.own = true
	}
	if !w.r.spend(len(b.text)) {
		return value{shut: true}
	}
	a.text = append(a.text, b.text...)
	if len(b.plain) > 0 {
		a.plain = append(append(a.plain, seam), b.plain...)
	}
	if a.how |= b.how; touch {
		a.how |= Pieces
	}
	a.open = b.open
	if a.how&^Pieces == 0 && b.at != 0 && a.at == 0 {
		a.at = b.at
	}
	a.known = a.known && b.known
	a.bytes = a.bytes && b.bytes
	a.shut = a.shut || b.shut
	a.from = nil
	return a
}
