package cli

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"unicode/utf8"

	"golang.org/x/term"

	"github.com/ultradevx/oopsdex/internal/dashboard"
	"github.com/ultradevx/oopsdex/internal/guard"
	"github.com/ultradevx/oopsdex/internal/redact"
)

// scan looks at the usual places, or at the file or folder that somebody named.
func (t guardTask) scan() (int, error) {
	known, err := guard.OpenKnown(t.c.Known)
	if err != nil {
		return 0, err
	}
	o := guard.ScanOptions{Families: t.families, Signs: t.signs, Known: known, Home: t.c.Home, Data: t.c.Data}
	done := func() {}
	if !t.asJSON {
		fmt.Fprintln(t.stderr, "Your antivirus program looks at each file too, if there is one. This can take some minutes. Ctrl+C stops it.")
		if f, ok := t.stderr.(*os.File); ok && term.IsTerminal(int(f.Fd())) {
			line := &progressLine{w: f, columns: func() int { width, _, _ := term.GetSize(int(f.Fd())); return width }}
			o.Progress, done = line.show, line.clear
		}
	}
	report, err := t.c.Scan(t.ctx, t.name, o)
	done()
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return 0, fmt.Errorf("there is no file or folder %s", t.name)
	case err != nil:
		return 0, err
	}
	saved := t.remember(report.Record())
	code := exitOK
	if report.Result() != guard.NothingFound { // also if nobody scanned something, or if there was nothing to scan
		code = exitProblem
	}
	if t.asJSON {
		return code, writeJSON(t.stdout, t.jsonOfReport(report))
	}
	t.printScan(report, saved)
	return code, nil
}

// progressLine shows where a scan is, in one line that changes.
type progressLine struct {
	w       io.Writer
	columns func() int
}

func (l *progressLine) show(p guard.Progress) {
	part := p.Parts[p.Now]
	text := part.Title
	if t := part.Text(); t != "" {
		text += ": " + t
	}
	switch {
	case p.File != "":
		text += "  " + filepath.Base(p.File)
	case p.Waiting != "":
		text += "  Waiting for " + p.Waiting
	}
	width := l.columns()
	if width <= 0 {
		width = 80
	}
	fmt.Fprint(l.w, "\r"+oneLine(printable(text), width-1)+"\x1b[K")
}

func (l *progressLine) clear() { fmt.Fprint(l.w, "\r\x1b[K") }

// oneLine cuts a text at its end, so that it fits into one line.
func oneLine(text string, width int) string {
	if utf8.RuneCountInString(text) <= width {
		return text
	}
	return string([]rune(text)[:max(0, width-1)]) + "…"
}

const (
	// mostShown is how many findings are in the text. --json has all of them.
	mostShown = 10
	// mostNames is how many names are shown of what nobody looked at.
	mostNames = 3
)

func (t guardTask) printScan(r guard.Report, saved bool) {
	w, hide := t.stdout, t.hide
	width := 0
	for _, p := range r.Parts {
		width = max(width, len(p.Title))
	}
	for _, p := range r.Parts {
		text := p.Text()
		if text == "" {
			text = "stopped before"
		}
		if p.ID == guard.PartChosen {
			fmt.Fprintf(w, "%s: %s\n", printable(r.Place), text)
		} else {
			fmt.Fprintf(w, "%-*s  %s\n", width, p.Title, text)
		}
	}
	fmt.Fprintln(w)
	dashboard.Rule(w)
	fmt.Fprintln(w, r.About())

	var malware, mild, look, weak []guard.Found
	for _, f := range r.Findings {
		switch {
		case f.Result() == guard.Malware:
			malware = append(malware, f)
		case f.Result().Warned():
			mild = append(mild, f)
		case f.Weak:
			weak = append(weak, f)
		default:
			look = append(look, f)
		}
	}
	printFound(w, hide, malware)
	opened := r.Opened(t.families, t.guides)
	if len(malware) > 0 {
		printMalwareSteps(w, malware[0].Do(t.families), programsOf(malware), opened)
	}
	printFound(w, hide, mild)
	if len(mild) > 0 {
		printWarnedSteps(w, mild[0].Do(t.families), programsOf(mild))
	}
	printFound(w, hide, look)
	for _, f := range append(look, weak...) {
		if f.Program != nil {
			fmt.Fprintln(w, "\n   This says more about a file, and what to do:")
			printCommand(w, "oopsdex guard --file", f.Program.File)
			break
		}
	}
	if len(weak) > 0 {
		fmt.Fprintf(w, "\nNobody signed %s from the internet, so nobody knows who made them. Many small tools are like this:\n", count(len(weak), "program", "programs"))
		var names []string
		for _, f := range weak {
			names = append(names, f.Program.File)
		}
		printNames(w, names, len(names))
	}
	if len(r.Extensions) > 0 {
		fmt.Fprintln(w, "\nThese extensions came from a file, and not from the store of the editor. Do you know them?")
		for _, e := range r.Extensions {
			fmt.Fprintf(w, "   %s %s (%s)\n", printable(e.ID), printable(e.Version), e.Editor)
		}
	}
	printMissed(w, r)
	if r.Known > 0 {
		fmt.Fprintf(w, "\nIt left out %s that you know.\n", count(r.Known, "finding", "findings"))
	}
	if r.NoAntivirus {
		printNoAntivirus(w, r)
	}
	fmt.Fprintln(w, "\n"+promiseAll(runtime.GOOS, saved))
}

// promiseAll is promise for a scan of many files.
func promiseAll(system string, saved bool) string {
	text := "Oopsdex didn't start or change any of these files, and sent nothing."
	if saved {
		text += " It wrote the result into its history on this computer."
	}
	return text + strings.ReplaceAll(othersAsk(system), "the file", "a file")
}

func printFound(w io.Writer, hide *redact.Redactor, list []guard.Found) {
	for i, f := range list {
		if i == mostShown {
			fmt.Fprintf(w, "\nAnd %d more. --json shows all of them.\n", len(list)-i)
			return
		}
		fmt.Fprintf(w, "\n! %s\n", printable(f.Title()))
		for _, reason := range f.Reasons {
			if reason.Start != nil {
				dashboard.Quote(w, "     ", printable(shortened(hide.Line(reason.Start.Command))))
				if script := reason.Start.Script; script != "" {
					fmt.Fprintf(w, "     Runs %s\n", printable(hide.Line(script)))
				}
				fmt.Fprintln(w, "     "+strings.ReplaceAll(startedBy(*reason.Start, hide), "\n   ", "\n     "))
			}
			printText(w, printable(reason.Why))
		}
		p := f.Program
		if p == nil {
			continue
		}
		dashboard.Quote(w, "     ", printable(p.File))
		for _, t := range p.Scan.Threats {
			text := printable(t.Name)
			if t.Family != nil {
				text += ", which is " + t.Family.Title + ": " + t.Family.About
			}
			printText(w, text)
		}
		for _, warning := range p.Warnings {
			if warning.Title != "" && !strings.HasSuffix(strings.ToLower(f.Title()), strings.ToLower(warning.Title)) {
				printText(w, warning.Title+".")
			}
			if warning.Code != "" {
				dashboard.Quote(w, "     ", printable(hide.Line(warning.Code)))
			}
			printText(w, printable(warning.Why))
		}
	}
}

// printMissed says what nobody looked at, and why. That is as important as what it found.
func printMissed(w io.Writer, r guard.Report) {
	for _, open := range []bool{true, false} {
		title := "\nNobody knows whether there is malware here:\n"
		if !open {
			title = "\nOopsdex also left these out:\n"
		}
		for _, p := range r.Parts {
			for _, m := range p.Missed {
				if m.Reason.Open() != open || r.NoAntivirus && m.Reason == guard.ReasonAntivirus {
					continue // without an antivirus program, that is every file. printNoAntivirus says it once
				}
				fmt.Fprint(w, title)
				title = ""
				fmt.Fprintf(w, "   %s, %s: %s\n", p.Title, filesAndFolders(m.Count-m.Folders, m.Folders), printable(m.Text))
				printNames(w, m.Files, m.Count)
			}
			if open && len(p.Unread) > 0 {
				fmt.Fprint(w, title)
				title = ""
				fmt.Fprintf(w, "   %s: these need an administrator.\n", p.Title)
				printNames(w, p.Unread, len(p.Unread))
			}
		}
	}
}

// printNoAntivirus says why no antivirus program looked at the files, and what helps.
func printNoAntivirus(w io.Writer, r guard.Report) {
	fmt.Fprintln(w)
	dashboard.Heading(w, "What to do")
	var said []string
	for _, p := range r.Parts {
		for _, m := range p.Missed {
			if m.Reason == guard.ReasonAntivirus && !slices.Contains(said, m.Text) {
				said = append(said, m.Text)
				printText(w, printable(m.Text))
			}
		}
	}
	printGetAntivirus(w)
}

func filesAndFolders(files, folders int) string {
	switch {
	case folders == 0:
		return count(files, "file", "files")
	case files == 0:
		return count(folders, "folder", "folders")
	}
	return count(files, "file", "files") + " and " + count(folders, "folder", "folders")
}

func programsOf(list []guard.Found) (out []guard.Program) {
	for _, f := range list {
		out = append(out, *f.Program)
	}
	return out
}

func printNames(w io.Writer, names []string, count int) {
	shown := names[:min(len(names), mostNames)]
	for _, name := range shown {
		dashboard.Quote(w, "     ", printable(name))
	}
	if more := count - len(shown); more > 0 && len(shown) > 0 {
		fmt.Fprintf(w, "     and %s more\n", thousands(more))
	}
}
