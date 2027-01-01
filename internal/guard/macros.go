package guard

import (
	"fmt"
	"io"
	"regexp"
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
		parts[0] += ". None of them has a name that runs by itself"
		if len(m.Names) == 1 {
			parts[0] = "It has a macro, which is a small program. It has no name that runs by itself"
		}
	}
	if m.Sheets {
		parts = append(parts, "It has very old macros in the cells of a sheet")
	}
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, ". ") + "."
}

// macroStarts are the names that Office runs by itself: [MS-VBAL] doesn't have them, but the guides of Word and Excel do.
var macroStarts = regexp.MustCompile(`(?i)^\s*(?:(?:public|private|friend|static)\s+)*(?:sub|function)\s+(auto_?(?:open|close|exec|exit|new)|(?:document|workbook|presentation)_(?:open|close|new|beforeclose|beforesave|activate|deactivate|contentcontrolonenter|windowactivate))\b`)

// macroCalls are what a macro does outside of Office. Calls that many documents of companies have, like for the time of the
// computer or for a list in the memory, aren't in it.
var macroCalls = []struct {
	does string
	in   *regexp.Regexp
}{
	{"loads something from the internet", regexp.MustCompile(`(?i)urldownloadtofile|msxml2\.\w*xmlhttp|microsoft\.xmlhttp|winhttp\.winhttprequest|internetopen(?:url)?[aw]?\b|bitsadmin|new-object\s+net\.webclient`)},
	{"starts a program", regexp.MustCompile(`(?i)(?:^|[^.\w"])shell(?:\s*\(|\s+"|\s+[a-z_]\w*\s*(?:[,&(+]|$))|wscript\.shell|shell\.application|shellexecute|shellbrowserwindow|winexec|createprocess|win32_process|winmgmts:|powershell|cmd(?:\.exe)?\s+/[ck]\b|mshta|\bmacscript\b|applescripttask`)},
	{"puts code into the memory", regexp.MustCompile(`(?i)virtualalloc|virtualprotect|createthread|createremotethread|writeprocessmemory|heapcreate|queueuserapc`)},
	{"hides which program it uses", regexp.MustCompile(`(?i)(?:create|get)object\s*\(\s*(?:[^"\s)]|"[^"]*"\s*[&+])`)},
}

const (
	unreadMacros = "There are macros in this document, or there can be, but Oopsdex couldn't read them."
	unreadSheets = "This document has very old macros in the cells of a sheet. Oopsdex can't read these."
	unreadLocked = "This document has a password, so Oopsdex couldn't look for macros in all of it. No antivirus program can without the password."
	unreadShow   = "Oopsdex can't look for macros in the old format of PowerPoint."
)

// macrosOf looks at the macros of a document. A macro alone is no warning. It is one if it runs by itself and also does
// something outside of Office, or if it has a sign of the handbook.
func macrosOf(r io.ReaderAt, size int64, signs []handbook.Sign) (out Macros, warnings []Warning, unread []string) {
	found := office.Read(r, size)
	out.Sheets = found.Sheets
	closed := found.Closed
	var outside *Warning // the first line that does something outside
	at := ""             // the part with this line
	for _, m := range found.Modules {
		if m.Closed {
			closed = true
			continue
		}
		name := logs.Shorten([]byte(m.Name), 60)
		used := false
		eachMacroLine(m.Text, func(number int, line string) {
			used = true
			if s := macroStarts.FindStringSubmatch(line); s != nil {
				out.Starts = append(out.Starts, s[1])
			}
			for _, c := range macroCalls {
				if outside == nil && c.in.MatchString(line) {
					outside, at = &Warning{ID: "macro-starts", Title: "It has a macro that runs by itself and " + c.does, Line: number, Code: logs.Shorten([]byte(line), maxCode)}, name
				}
			}
		})
		if used {
			out.Names = append(out.Names, name)
		}
		lines, _ := scriptWarnings(strings.NewReader(m.Text), "VBA", " of the macro "+name, signs)
		for _, w := range lines {
			if outside == nil || at != name || outside.Line != w.Line {
				warnings = append(warnings, w)
			} else {
				outside.Sign = w.Sign
			}
		}
	}
	if outside != nil {
		switch {
		case len(out.Starts) > 0:
			outside.Why = fmt.Sprintf("Line %d of the macro %s. %s runs when somebody opens or closes the document and allows macros. Never allow macros in a document from somebody that you don't know.", outside.Line, at, out.Starts[0])
			warnings = append([]Warning{*outside}, warnings...)
		case outside.Sign != nil: // it doesn't start by itself, but the line is bad enough
			outside.ID, outside.Title = outside.Sign.ID, outside.Sign.Title
			outside.Why = fmt.Sprintf("Line %d of the macro %s has a sign that malware often has. Good programs have it only sometimes.", outside.Line, at)
			warnings = append([]Warning{*outside}, warnings...)
		}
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
