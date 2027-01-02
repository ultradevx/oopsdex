package guard

import (
	"context"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/logs"
	"github.com/ultradevx/oopsdex/internal/office"
)

// Macros says which small programs a document of Office has in it.
type Macros struct {
	Names  []string // of the parts with at least one line, like "ThisDocument"
	Starts []string // the ones that run by themselves when somebody opens or closes the document, like "Document_Open"
	Sheets bool     // it also has macros in the cells of Excel. They are older than VBA
}

// Any says whether the document has a macro.
func (m Macros) Any() bool { return len(m.Names) > 0 || m.Sheets }

// Text is a line about it, or "" if there is none.
func (m Macros) Text() string {
	var parts []string
	switch n := len(m.Names); {
	case n == 1:
		parts = append(parts, "It has a macro, which is a small program")
	case n > 1:
		parts = append(parts, "It has macros, which are small programs")
	}
	switch {
	case len(m.Names) > 0 && len(m.Starts) > 0:
		parts[0] += ". " + m.Starts[0] + " runs by itself"
	case len(m.Names) > 0:
		parts[0] += ". Oopsdex saw no name that it knows as one that runs by itself"
	}
	if m.Sheets {
		parts = append(parts, "It has very old macros in the cells of a sheet")
	}
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, ". ") + "."
}

// macroStarts are the names that Office runs by itself: when somebody opens or closes a document, and for each thing that
// happens in it. The last ones belong to parts like a picture or a small browser, which draw themselves at once.
var macroStarts = regexp.MustCompile(`(?i)^(?:auto_?(?:open|close|exec|exit|new)|(?:document|workbook|worksheet|chart|presentation)_\w+|\w+_(?:painted|painting|layout|onconnecting|navigatecomplete2|documentcomplete|beforenavigate2|downloadcomplete|statustextchange))$`)

// macroOpens are the ones that run when somebody only opens the document.
var macroOpens = regexp.MustCompile(`(?i)^(?:auto_?(?:open|exec)|\w+_(?:open|activate))$`)

// macroCalls are what a macro does outside of Office. Calls that many documents of companies have, like for the time of the
// computer, for a list in the memory or for facts about the computer, aren't in it.
var macroCalls = []struct {
	does string
	in   *regexp.Regexp
}{
	{"loads something from the internet", regexp.MustCompile(`(?i)urldownloadtofile|msxml2\.\w*xmlhttp|microsoft\.xmlhttp|winhttp\.winhttprequest|internetopen(?:url)?[aw]?\b`)},
	{"starts a program", regexp.MustCompile(`(?i)(?:^|[^.\w"])shell(?:\s*\(|\s+"|\s+[a-z_]\w*\s*(?:[,&(+:]|$))|wscript\.shell|shell\.application|shellexecute|shellbrowserwindow|winexec|createprocess|winmgmts:[^"]*win32_process|\.get\(\s*"win32_process|\bmacscript\b|applescripttask`)},
	{"puts code into the memory", regexp.MustCompile(`(?i)virtualalloc|virtualprotect|createthread|createremotethread|writeprocessmemory|heapcreate|queueuserapc`)},
	{"hides which program it uses", regexp.MustCompile(`(?i)(?:create|get)object\s*\(\s*(?:,\s*)?(?:[^"\s),]|"[^"]*"\s*[&+])`)},
}

var (
	// macroPart is the first line of a part, like "Private Sub Document_Open()".
	macroPart = regexp.MustCompile(`(?i)^(?:(?:public|private|friend|static)\s+)*(?:sub|function|property\s+(?:get|let|set))\s+(\w+)`)
	macroEnd  = regexp.MustCompile(`(?i)(?:^|:\s*)end\s+(?:sub|function|property)\b`)
	// macroDeclares is a function of Windows that a macro can call. It has a name of its own.
	macroDeclares = regexp.MustCompile(`(?i)^(?:(?:public|private)\s+)?declare\s+(?:ptrsafe\s+)?(?:sub|function)\s+(\w+)`)
	macroWord     = regexp.MustCompile(`\w+`)
	// macroHiddenCall calls another part with a name that only exists while it runs.
	macroHiddenCall = regexp.MustCompile(`(?i)callbyname\b|application\.run\s*\(?\s*(?:[^"\s(]|"[^"]*"\s*[&+])|(?:^|[\s:])run\s+(?:[^"\s]|"[^"]*"\s*[&+])|ontime\b[^"]*$`)
)

// macroLine is a line that does something.
type macroLine struct {
	module string
	number int
	text   string
}

// macroPlan is what a document does: each part with its lines, and who calls whom.
type macroPlan struct {
	parts  map[string][]macroLine // the name in small letters → its lines. Two modules can have the same name
	names  map[string]string      // as somebody wrote it
	order  []string
	starts []string
}

func (p *macroPlan) add(name string, l macroLine) {
	key := strings.ToLower(name)
	if _, ok := p.parts[key]; !ok {
		p.names[key] = name
		p.order = append(p.order, key)
	}
	p.parts[key] = append(p.parts[key], l)
}

// reached gives all lines that run by themselves: the ones of the parts that start, and of all parts that they name. If one
// calls a name that it makes itself, all lines can run.
func (p *macroPlan) reached() (out []macroLine) {
	seen := map[string]bool{}
	next := []string{}
	for _, s := range p.starts {
		next = append(next, strings.ToLower(s))
	}
	visit := func(all bool) {
		for len(next) > 0 {
			key := next[0]
			next = next[1:]
			if seen[key] {
				continue
			}
			seen[key] = true
			for _, l := range p.parts[key] {
				out = append(out, l)
				if !all && macroHiddenCall.MatchString(l.text) {
					next = append(next, p.order...)
				}
				for _, word := range macroWord.FindAllString(strings.ToLower(l.text), -1) {
					if _, ok := p.parts[word]; ok && !seen[word] {
						next = append(next, word)
					}
				}
			}
		}
	}
	visit(false)
	return out
}

const (
	unreadMacros = "There are macros in this document, or there can be, but Oopsdex couldn't read them."
	unreadSheets = "This document has very old macros in the cells of a sheet. Oopsdex can't read these."
	unreadLocked = "This document has a password, so Oopsdex couldn't look for macros in all of it. Many antivirus programs can't either."
	unreadShow   = "Oopsdex can't look for macros in the old format of PowerPoint."
)

// macrosOf looks at the macros of a document. A macro alone is no warning. It is one if it runs by itself and also does
// something outside of Office, or if it has a sign of the handbook.
func macrosOf(ctx context.Context, r io.ReaderAt, size int64, signs []handbook.Sign) (out Macros, warnings []Warning, unread []string) {
	found := office.Read(ctx, r, size)
	out.Sheets = found.Sheets
	closed := found.Closed
	plan := macroPlan{parts: map[string][]macroLine{}, names: map[string]string{}}
	var signed []Warning
	where := map[*handbook.Sign]string{} // the sign → its module. Each one is there once for each module
	for _, m := range found.Modules {
		if m.Closed {
			closed = true
			continue
		}
		name := logs.Shorten([]byte(m.Name), 60)
		used, part := false, ""
		eachMacroLine(m.Text, func(number int, line string) {
			used = true
			l := macroLine{name, number, line}
			if s := macroDeclares.FindStringSubmatch(line); s != nil {
				plan.add(s[1], l)
				return
			}
			if s := macroPart.FindStringSubmatch(line); s != nil {
				if part = s[1]; macroStarts.MatchString(part) || slices.ContainsFunc(found.OnLoad, func(n string) bool { return strings.EqualFold(n[strings.LastIndexByte(n, '.')+1:], part) }) {
					plan.starts = append(plan.starts, part)
				}
				line = strings.TrimSpace(line[len(s[0]):]) // what comes after the name can run too, after a ":"
				l.text = line
			}
			if part != "" {
				plan.add(part, l)
			}
			if macroEnd.MatchString(line) {
				part = ""
			}
		})
		if used {
			out.Names = append(out.Names, name)
		}
		lines, more, _ := scriptWarnings(ctx, strings.NewReader(m.Text), "VBA", " of the macro "+name, signs)
		unread = append(unread, more...)
		for _, w := range lines {
			where[w.Sign] = name
			signed = append(signed, w)
		}
	}
	out.Starts = plan.starts

	var outside *Warning // the first line that runs by itself and does something outside
	at := ""
	for _, l := range plan.reached() {
		for _, c := range macroCalls {
			if outside == nil && c.in.MatchString(l.text) {
				outside, at = &Warning{ID: "macro-starts", Title: "It has a macro that runs by itself and " + c.does, Line: l.number, Code: logs.Shorten([]byte(l.text), maxCode)}, l.module
			}
		}
	}
	if outside != nil {
		first := plan.starts[0]
		when := "by itself while the document is open"
		if n := slices.IndexFunc(plan.starts, macroOpens.MatchString); n >= 0 {
			first, when = plan.starts[n], "when somebody opens the document"
		}
		outside.Why = fmt.Sprintf("Line %d of the macro %s. %s runs %s, if they allow macros. Never allow macros in a document from somebody that you don't know.", outside.Line, at, first, when)
	}
	for _, w := range signed {
		if outside != nil && where[w.Sign] == at && outside.Line == w.Line {
			outside.Sign = w.Sign // one warning for one line is enough
			continue
		}
		warnings = append(warnings, w)
	}
	if outside != nil {
		warnings = append([]Warning{*outside}, warnings...)
	}
	for _, u := range []struct {
		is   bool
		text string
	}{{found.Locked, unreadLocked}, {closed && !found.Locked, unreadMacros}, {found.Sheets, unreadSheets}, {found.OldShow, unreadShow}} {
		if u.is {
			unread = append(unread, u.text)
		}
	}
	return out, warnings, unread
}

// eachMacroLine gives the lines that do something. A line with " _" at its end goes on in the next one, and then it has the
// number of its first one.
func eachMacroLine(text string, does func(number int, line string)) {
	first, whole := 0, ""
	for i, line := range strings.Split(text, "\n") {
		if whole == "" {
			first = i + 1
		}
		if start, ok := strings.CutSuffix(strings.TrimRight(line, " \t"), " _"); ok && len(whole) < maxCode*20 {
			whole += start + " "
			continue
		}
		line, whole = strings.TrimSpace(whole+line), ""
		if line != "" && !isComment("VBA", line) && !macroStart.MatchString(line) {
			does(first, line)
		}
	}
}

// macroStart are lines that each new part has, and that do nothing.
var macroStart = regexp.MustCompile(`(?i)^option\s+(?:explicit|compare|base|private)\b`)
