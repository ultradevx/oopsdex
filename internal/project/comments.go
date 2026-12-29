package project

import (
	"bytes"
	"path"
	"regexp"
	"strings"
)

// withoutComments returns the code of a file with spaces in place of the comments that can go
// over several lines, so every line stays where it is. A comment up to the end of its line
// stays: isComment knows those.
//
// It isn't a full reader for each language. When it isn't sure, the text stays code. Then
// Oopsdex may report something that doesn't run, but it never hides a real problem.
func withoutComments(name string, text []byte) []byte {
	ext := strings.ToLower(path.Ext(name))
	switch {
	case strings.HasSuffix(name, ".blade.php"):
		// Laravel removes these first, wherever they are. It doesn't remove <!-- -->, so
		// {{ }} in there still runs. The same is true for PHP.
		return languages[ext].hide(hideBetween(text, "{{--", "--}}"), bladeTag)
	case ext == ".html" || ext == ".htm" || ext == ".vue" || ext == ".svelte":
		return hideHTML(text, ext == ".html" || ext == ".htm")
	case ext == ".xml":
		return hideBetween(text, "<!--", "-->")
	case ext == ".py":
		return hideDocstrings(text)
	}
	if l, ok := languages[ext]; ok {
		return l.hide(text, l.runs)
	}
	return text
}

// language says how to find /* */ in a language.
type language struct {
	nested   bool     // a comment can have another one inside
	line     bool     // it has // comments too
	quotes   string   // around a text that ends on its line
	long     []string // around a text that can have several lines
	escapes  bool     // "\" works in the long ones too
	patterns bool     // it has patterns between slashes, like /["*]/
	hash     bool     // it has # comments too, but #[ starts an attribute
	runs     *regexp.Regexp
}

// These start code that a server runs first, without looking at the comments around it. So
// /* <?php echo $name ?> */ in a script is still dangerous.
var (
	phpTag      = regexp.MustCompile(`<\?`)
	bladeTag    = regexp.MustCompile(`<\?|\{\{|\{!!|@php\b|@\w+[ \t]*\(`)
	templateTag = regexp.MustCompile(`\{\{|\{%|<%|<\?`)
)

var languages = map[string]language{}

func init() {
	js := language{line: true, quotes: `"'`, long: []string{"`"}, escapes: true, patterns: true}
	for _, ext := range []string{".js", ".jsx", ".mjs", ".cjs", ".ts", ".tsx", ".mts", ".cts"} {
		languages[ext] = js
	}
	languages[".go"] = language{line: true, quotes: `"'`, long: []string{"`"}}
	languages[".java"] = language{line: true, quotes: `"'`, long: []string{`"""`}}
	languages[".cs"] = languages[".java"]
	languages[".php"] = language{line: true, quotes: `"'`, hash: true, runs: phpTag}
	languages[".rs"] = language{line: true, quotes: `"`, nested: true} // 'a is no text there
	languages[".kt"] = language{line: true, quotes: `"'`, long: []string{`"""`}, nested: true}
	languages[".kts"] = languages[".kt"]
	languages[".swift"] = language{line: true, quotes: `"`, long: []string{`"""`}, nested: true}
	languages[".dart"] = language{line: true, quotes: `"'`, long: []string{`"""`, `'''`}, nested: true}
	languages[".css"] = language{quotes: `"'`}
	languages[".scss"] = language{line: true, quotes: `"'`}
	languages[".less"] = languages[".scss"]
}

// hide replaces each /* */ that has an end. One with code that runs inside it stays.
func (l language) hide(text []byte, runs *regexp.Regexp) []byte {
	if !bytes.Contains(text, []byte("/*")) {
		return text
	}
	out := text
	for i := 0; i < len(text); {
		end, comment := l.next(text, i)
		if comment {
			if end < 0 {
				return out // it has no end, so it is something else, or the file is broken
			}
			if inside := text[i:end]; !(runs != nil && runs.Match(inside)) && !(l.patterns && startsAgain(inside)) {
				out = blank(text, out, i, end)
			}
		}
		i = end
	}
	return out
}

// next returns the place after the comment, the text or the pattern that starts at i, or i+1
// if none starts there. comment says that it is a /* */. It gives -1 if that one has no end.
func (l language) next(text []byte, i int) (end int, comment bool) {
	rest := text[i:]
	switch c := text[i]; {
	case bytes.HasPrefix(rest, []byte("/*")) && startsComment(text, i):
		return l.commentEnd(text, i), true
	case l.line && bytes.HasPrefix(rest, []byte("//")), l.hash && c == '#' && !bytes.HasPrefix(rest, []byte("#[")):
		return lineEnd(text, i), false
	case l.longQuote(rest) != "":
		quote := l.longQuote(rest)
		return textEnd(text, i+len(quote), quote, l.escapes), false
	case strings.IndexByte(l.quotes, c) >= 0:
		line := text[:lineEnd(text, i)]
		return textEnd(line, i+1, string(c), true), false
	case l.patterns && c == '/':
		return patternEnd(text, i), false
	}
	return i + 1, false
}

// startsComment leaves out a "/*" that is probably part of a path or a type, like in
// src/*.js or image/*, in a place where we don't know that it is a text.
func startsComment(text []byte, i int) bool {
	return i == 0 || bytes.IndexByte([]byte(" \t\n\r(){}[];,:=<>+&|?!"), text[i-1]) >= 0 ||
		i > 1 && text[i-1] == '/' && text[i-2] == '*' // right after another comment
}

// startsAgain finds a comment in a comment. In JavaScript, nobody writes that. So the first
// "/*" is probably the text of a page, like in <p>Write /* to start</p>, and not a comment.
func startsAgain(comment []byte) bool {
	for i := 2; i+3 < len(comment); i++ {
		if comment[i] == '/' && comment[i+1] == '*' && startsComment(comment, i) {
			return true
		}
	}
	return false
}

func (l language) commentEnd(text []byte, start int) int {
	depth := 1
	for i := start + 2; i+1 < len(text); i++ {
		switch {
		case text[i] == '*' && text[i+1] == '/':
			i++
			if depth--; depth == 0 {
				return i + 1
			}
		case l.nested && text[i] == '/' && text[i+1] == '*':
			i++
			depth++
		}
	}
	return -1
}

func (l language) longQuote(rest []byte) string {
	for _, quote := range l.long {
		if bytes.HasPrefix(rest, []byte(quote)) {
			return quote
		}
	}
	return ""
}

func lineEnd(text []byte, i int) int {
	if n := bytes.IndexByte(text[i:], '\n'); n >= 0 {
		return i + n
	}
	return len(text)
}

// textEnd returns the place after the quote that ends a text, or the end of everything.
func textEnd(text []byte, i int, quote string, escapes bool) int {
	for ; i < len(text); i++ {
		if escapes && text[i] == '\\' {
			i++
		} else if bytes.HasPrefix(text[i:], []byte(quote)) {
			return i + len(quote)
		}
	}
	return len(text)
}

var beforePattern = regexp.MustCompile(`(?:^|[(,=:\[!&|?{;+>\n]|\b(?:return|case|typeof))[ \t]*$`)

// patternEnd returns the place after a pattern of JavaScript, or after the "/" if it only
// divides. A quote in a pattern doesn't start a text.
func patternEnd(text []byte, start int) int {
	if !beforePattern.Match(text[max(0, start-30):start]) {
		return start + 1
	}
	group := false // in [ ], a "/" is only a letter
	for i := start + 1; i < len(text) && text[i] != '\n'; i++ {
		switch text[i] {
		case '\\':
			i++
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
	return start + 1
}

// blank puts spaces into a part of out. It copies the text first if nobody has done it.
func blank(text, out []byte, from, to int) []byte {
	if &text[0] == &out[0] {
		out = bytes.Clone(text)
	}
	for i := from; i < to; i++ {
		if out[i] != '\n' {
			out[i] = ' '
		}
	}
	return out
}

// hideBetween replaces every part from start to end, without looking at quotes.
func hideBetween(text []byte, start, end string) []byte {
	out := text
	for i := 0; ; {
		from := bytes.Index(text[i:], []byte(start))
		if from < 0 {
			return out
		}
		from += i
		size := bytes.Index(text[from+len(start):], []byte(end))
		if size < 0 {
			return out
		}
		i = from + len(start) + size + len(end)
		out = blank(text, out, from, i)
	}
}

var (
	htmlPart  = regexp.MustCompile(`(?i)<!--|<script\b|<style\b`)
	scriptEnd = regexp.MustCompile(`(?i)</script`)
	styleEnd  = regexp.MustCompile(`(?i)</style`)
)

// hideHTML replaces <!-- -->, and /* */ in scripts and styles. An .html file can also be a
// template for a server, like for Django. It runs its {{ }} and {% %} in comments too.
func hideHTML(text []byte, template bool) []byte {
	out := text
	var runs *regexp.Regexp
	if template {
		runs = templateTag
	}
	for i := 0; ; {
		at := htmlPart.FindIndex(text[i:])
		if at == nil {
			return out
		}
		from, inside := i+at[0], i+at[1]
		if text[from+1] == '!' {
			size := bytes.Index(text[inside:], []byte("-->"))
			if size < 0 {
				return out
			}
			i = inside + size + len("-->")
			if runs == nil || !runs.Match(text[from:i]) {
				out = blank(text, out, from, i)
			}
			continue
		}
		l, end := languages[".ts"], scriptEnd
		if text[from+2]|0x20 == 't' { // <style
			l, end = languages[".css"], styleEnd
		}
		i = len(text)
		if close := end.FindIndex(text[inside:]); close != nil {
			i = inside + close[0]
		}
		if part := text[inside:i]; len(part) > 0 {
			if hidden := l.hide(part, runs); &hidden[0] != &part[0] {
				out = blank(text, out, 0, 0) // only to copy it
				copy(out[inside:i], hidden)
			}
		}
	}
}

var stringPrefix = regexp.MustCompile(`(?i)^(?:r|u|b|br|rb)?$`)

// hideDocstrings replaces the texts of Python in """ or ”' that stand alone. The code doesn't
// use them, unlike a text in brackets, after a "=", or with ".format" behind it.
func hideDocstrings(text []byte) []byte {
	if !bytes.Contains(text, []byte(`"""`)) && !bytes.Contains(text, []byte(`'''`)) {
		return text
	}
	out := text
	depth := 0    // how many brackets are open
	start := true // nothing of this statement was there yet
	prefix := -1  // where the word before a quote starts
	for i := 0; i < len(text); {
		c := text[i]
		if c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= 0x80 {
			if prefix < 0 {
				prefix = i
			}
			i++
			continue
		}
		word := []byte(nil)
		from := i
		if prefix >= 0 {
			word, from, prefix = text[prefix:i], prefix, -1
		}
		switch c {
		case '"', '\'':
			quote := string(c)
			if long := strings.Repeat(quote, 3); bytes.HasPrefix(text[i:], []byte(long)) {
				quote = long
			}
			alone := start && len(quote) == 3 && stringPrefix.Match(word)
			line := text
			if len(quote) == 1 {
				line = text[:lineEnd(text, i)]
			}
			i = textEnd(line, i+len(quote), quote, true)
			if after := bytes.TrimLeft(text[i:], " \t\r"); alone && (len(after) == 0 || after[0] == '\n' || after[0] == '#') &&
				bytes.HasSuffix(text[:i], []byte(quote)) {
				out = blank(text, out, from, i)
			}
			start = false
			continue
		case '#':
			i = lineEnd(text, i)
			continue
		case '\n':
			start = depth == 0
		case '\\': // the statement goes on in the next line
			start = false
			for i+1 < len(text) && (text[i+1] == '\r' || text[i+1] == '\n') {
				i++
			}
		case '(', '[', '{':
			depth++
			start = false
		case ')', ']', '}':
			depth = max(depth-1, 0)
			start = false
		case ' ', '\t', '\r', '\f':
			start = start && word == nil
		default:
			start = false
		}
		i++
	}
	return out
}
