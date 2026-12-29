package project

import (
	"bytes"
	"path"
	"regexp"
	"strings"
)

// Insert is a text to add to a file.
type Insert struct {
	Line   int // from 1
	Column int // in bytes, from 0
	Text   string
}

// commentStyle says how to write the mark in a language.
type commentStyle struct {
	start, end string
	above      bool           // on its own line, because at the end it would be part of the value
	reads      language       // how to find the texts of the language, where a comment isn't one
	over       bool           // a text in quotes can go on in the next line
	unclear    *regexp.Regexp // texts that this can't read. After one of them, nobody gets a mark
}

var (
	heredoc     = `<<[-~]?\\?["'` + "`" + `]?[A-Za-z_]`
	hashQuotes  = language{quotes: `"'`}
	dockerfile  = regexp.MustCompile(`(?i)^(?:dockerfile(?:\..*)?|.*\.dockerfile)$`)
	envFile     = regexp.MustCompile(`^\.env(?:\..*)?$|\.env$`)
	yamlText    = regexp.MustCompile(`^\s*(?:- +)*(?:[^\s#][^#]*: +)?(?:[&!]\S+ +)?[|>][-+\d]*\s*(?:#.*)?$`)
	jsxTag      = regexp.MustCompile(`^\s*(?:return |\()?\s*<[A-Za-z][\w.:-]*`)
	endOfATag   = regexp.MustCompile(`(?:^|[^=])>\s*$`)
	startsAsTag = regexp.MustCompile(`^\s*[<{]`)
)

func styleOf(name string) (commentStyle, bool) {
	base := path.Base(name)
	switch ext := strings.ToLower(path.Ext(base)); ext {
	case ".js", ".jsx", ".mjs", ".cjs", ".ts", ".tsx", ".mts", ".cts", ".go", ".java", ".kt", ".kts", ".dart":
		return commentStyle{start: "// ", reads: languages[ext]}, true
	case ".swift":
		return commentStyle{start: "// ", reads: languages[ext], unclear: regexp.MustCompile(`#"`)}, true
	case ".cs":
		return commentStyle{start: "// ", reads: languages[ext], unclear: regexp.MustCompile(`@\$?"|\$@"`)}, true
	case ".rs":
		return commentStyle{start: "// ", reads: languages[ext], over: true, unclear: regexp.MustCompile(`\br#*"`)}, true
	case ".php":
		// Behind ?> there is HTML, where // would be on the page.
		return commentStyle{start: "// ", reads: languages[ext], over: true, unclear: regexp.MustCompile(`<<<|\?>`)}, true
	case ".py":
		return commentStyle{start: "# ", reads: language{quotes: `"'`, long: []string{`"""`, `'''`}, escapes: true}}, true
	case ".rb", ".rake":
		return commentStyle{start: "# ", reads: hashQuotes, over: true, unclear: regexp.MustCompile(heredoc + `|%[qQwWiIrx]?[({\[]`)}, true
	case ".sh", ".bash":
		return commentStyle{start: "# ", reads: hashQuotes, over: true, unclear: regexp.MustCompile(heredoc)}, true
	case ".yml", ".yaml":
		return commentStyle{start: "# "}, true
	case ".conf", ".properties":
		return commentStyle{start: "# ", above: true}, true
	}
	if envFile.MatchString(base) || dockerfile.MatchString(base) {
		return commentStyle{start: "# ", above: true}, true
	}
	return commentStyle{}, false
}

// AddIgnore says where to write a comment with the mark, so that a line (from 1) isn't
// reported again. It gives false if it doesn't know a safe place: in a text that goes over
// several lines, for example, the comment would become a part of the text.
func AddIgnore(name string, content []byte, line int) (Insert, bool) {
	lines := bytes.SplitAfter(content, []byte("\n"))
	if line < 1 || line > len(lines) {
		return Insert{}, false
	}
	style, ok := styleOf(name)
	if strings.HasSuffix(name, ".blade.php") {
		style, ok = commentStyle{start: "{{-- ", end: " --}}"}, true
	}
	if !ok {
		return Insert{}, false
	}
	full := lines[line-1]
	text := bytes.TrimRight(full, " \t\r\n")
	from := 0 // where the line starts in the file
	for _, l := range lines[:line-1] {
		from += len(l)
	}
	before := ""
	if line > 1 {
		before = string(bytes.TrimRight(lines[line-2], " \t\r\n"))
	}
	comment := style.start + string(ignoreMark) + style.end
	atEnd := Insert{Line: line, Column: len(text), Text: " " + comment}
	if strings.HasSuffix(name, ".py") {
		atEnd.Text = " " + atEnd.Text // two spaces, or the tools for its style complain
	}
	eol := "\n"
	if bytes.HasSuffix(full, []byte("\r\n")) || line > 1 && bytes.HasSuffix(lines[line-2], []byte("\r\n")) {
		eol = "\r\n"
	}
	indent := string(full[:len(full)-len(bytes.TrimLeft(full, " \t"))])
	above := Insert{Line: line, Text: indent + comment + eol}

	switch ext := strings.ToLower(path.Ext(name)); {
	case style.end != "":
		// Blade removes its comments first, but it leaves @php blocks alone.
		php := bytes.Count(content[:from], []byte("@php")) != bytes.Count(content[:from], []byte("@endphp"))
		return atEnd, !php && !bytes.Contains(text, []byte("@php")) && bytes.ContainsAny(text[max(0, len(text)-1):], ">}")
	case style.above:
		if strings.HasSuffix(before, `\`) && !dockerfile.MatchString(path.Base(name)) {
			return Insert{}, false
		}
		return above, bytes.Count(content[:from], []byte(`"`))%2 == 0
	case ext == ".yml" || ext == ".yaml":
		quotes := bytes.Count(text, []byte(`"`))%2 == 0 && bytes.Count(text, []byte("'"))%2 == 0
		return atEnd, quotes && !yamlText.Match(text) && !inYAMLText(lines, line)
	case ext == ".js" || ext == ".jsx" || ext == ".tsx":
		// Between tags, // would be a text on the page. In a tag, /* */ is fine.
		if tag := jsxTag.Find(text); tag != nil && endOfATag.Match(text) {
			at := Insert{Line: line, Column: len(tag), Text: " /* " + string(ignoreMark) + " */"}
			return at, !style.inside(content, from)
		}
		if startsAsTag.Match(text) || endOfATag.Match(text) || endOfATag.MatchString(before) {
			return Insert{}, false
		}
	}
	if style.unclear != nil && style.unclear.Match(content[:from+len(text)]) {
		return Insert{}, false
	}
	switch goesOn := bytes.HasSuffix(text, []byte(`\`)); {
	case !goesOn && !style.inside(content, from+len(text)):
		return atEnd, true
	case !strings.HasSuffix(before, `\`) && !style.inside(content, from):
		return above, true
	}
	return Insert{}, false
}

// inside reports whether a place is in a comment or in a text that goes over several lines.
func (style commentStyle) inside(content []byte, at int) bool {
	l := style.reads
	hash := style.start == "# "
	for i := 0; i < at; {
		c := content[i]
		var end int
		switch {
		case hash && c == '#' && (i == 0 || content[i-1] <= ' '):
			end = lineEnd(content, i)
		case style.over && strings.IndexByte(l.quotes, c) >= 0:
			end = textEnd(content, i+1, string(c), true)
		case c == '\\':
			end = i + 2
		default:
			end, _ = l.next(content, i)
		}
		if end < 0 || end > at {
			return true
		}
		i = end
	}
	return false
}

// inYAMLText reports whether a line belongs to a block of text, like after "key: |".
func inYAMLText(lines [][]byte, line int) bool {
	indent := func(l []byte) int { return len(l) - len(bytes.TrimLeft(l, " ")) }
	inside := indent(lines[line-1])
	for i := line - 2; i >= 0 && inside > 0; i-- {
		if l := lines[i]; len(bytes.TrimSpace(l)) > 0 && indent(l) < inside {
			if inside = indent(l); yamlText.Match(bytes.TrimRight(l, "\r\n")) {
				return true
			}
		}
	}
	return false
}
