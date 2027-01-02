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
		sayFirst(t.stderr, "Your antivirus program looks at each file too, if there is one. This can take some minutes. Ctrl+C stops it.")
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
	var parts []dashboard.Fact
	for _, p := range r.Parts {
		text := p.Text()
		if text == "" {
			text = "stopped before"
		}
		if p.ID == guard.PartChosen {
			dashboard.Quote(w, "", printable(r.Place)+": "+text)
		} else {
			parts = append(parts, dashboard.Fact{Name: p.Title, Text: text})
		}
	}
	dashboard.Facts(w, parts)
	fmt.Fprintln(w)
	printAbout(w, dotOf(r.Result()), r.About())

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
	if len(weak) > 0 {
		fmt.Fprintln(w)
		dashboard.Title(w, dashboard.Careful, fmt.Sprintf("Nobody signed %s from the internet, so nobody knows who made them.", count(len(weak), "program", "programs")))
		dashboard.Note(w, "Many small tools are like this:")
		var names []string
		for _, f := range weak {
			names = append(names, f.Program.File)
		}
		printNames(w, names, len(names))
	}
	for _, f := range append(look, weak...) {
		if f.Program != nil {
			fmt.Fprintln(w)
			dashboard.Copy(w, "Next", "This says more about a file, and what to do:")
			printCommand(w, "oopsdex guard --file", f.Program.File)
			break
		}
	}
	if len(r.Extensions) > 0 {
		printEditorExtensions(w, r.Extensions)
	}
	printMissed(w, r)
	if r.Known > 0 {
		fmt.Fprintln(w)
		dashboard.Note(w, "It left out "+count(r.Known, "finding", "findings")+" that you know.")
	}
	if r.NoAntivirus {
		printNoAntivirus(w, r)
	}
	fmt.Fprintln(w)
	dashboard.Dim(w, promiseAll(runtime.GOOS, saved))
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
		fmt.Fprintln(w)
		if i == mostShown {
			dashboard.Note(w, fmt.Sprintf("And %d more. --json shows all of them.", len(list)-i))
			return
		}
		dashboard.Title(w, dotOf(f.Result()), printable(f.Title()))
		if f.Program != nil {
			dashboard.Quote(w, "  ", printable(f.Program.File))
		}
		for _, reason := range f.Reasons {
			if reason.Start != nil {
				dashboard.Quote(w, "  ", printable(shortened(hide.Line(reason.Start.Command))))
				printHidden(w, hide, reason.Hidden)
				if script := reason.Start.Script; script != "" {
					dashboard.Quote(w, "  ", "Runs "+printable(hide.Line(script)))
				}
				for line := range strings.SplitSeq(startedBy(*reason.Start, hide), "\n") {
					dashboard.Quote(w, "  ", line)
				}
			}
		}
		fmt.Fprintln(w)
		part := "Why"
		why := func(text string) {
			dashboard.Part(w, part, text)
			part = ""
		}
		for _, reason := range f.Reasons {
			why(printableText(reason.Why))
		}
		if f.Program == nil {
			continue
		}
		for _, t := range f.Program.Scan.Threats {
			text := printable(t.Name)
			if t.Family != nil {
				text += ", which is " + t.Family.Title + ": " + t.Family.About
			}
			why(text)
		}
		for _, warning := range f.Program.Warnings {
			if warning.Title != "" && !strings.HasSuffix(strings.ToLower(f.Title()), strings.ToLower(warning.Title)) {
				why(warning.Title + ".")
			}
			why(printableText(warning.Why))
			if warning.Code != "" {
				dashboard.Copy(w, "", "", printable(hide.Line(warning.Code)))
			}
		}
	}
}

// printMissed says what nobody looked at, and why. That is as important as what it found.
func printMissed(w io.Writer, r guard.Report) {
	for _, open := range []bool{true, false} {
		title, dot := "Nobody knows whether there is malware here:", dashboard.Careful
		if !open {
			title, dot = "Oopsdex also left these out:", dashboard.Calm
		}
		start := func() {
			if title != "" {
				fmt.Fprintln(w)
				dashboard.Title(w, dot, title)
			}
			title = ""
		}
		for _, p := range r.Parts {
			for _, m := range p.Missed {
				if m.Reason.Open() != open || r.NoAntivirus && m.Reason == guard.ReasonAntivirus {
					continue // without an antivirus program, that is every file. printNoAntivirus says it once
				}
				start()
				dashboard.Quote(w, "  ", fmt.Sprintf("%s, %s: %s", p.Title, filesAndFolders(m.Count-m.Folders, m.Folders), printable(m.Text)))
				printNames(w, m.Files, m.Count)
			}
			if open && len(p.Unread) > 0 {
				start()
				dashboard.Quote(w, "  ", p.Title+": these need an administrator.")
				printNames(w, p.Unread, len(p.Unread))
			}
		}
	}
}

// printNoAntivirus says why no antivirus program looked at the files, and what helps.
func printNoAntivirus(w io.Writer, r guard.Report) {
	fmt.Fprintln(w)
	part := "Do"
	var said []string
	for _, p := range r.Parts {
		for _, m := range p.Missed {
			if m.Reason == guard.ReasonAntivirus && !slices.Contains(said, m.Text) {
				said = append(said, m.Text)
				dashboard.Part(w, part, printableText(m.Text))
				part = ""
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
		dashboard.Quote(w, "    ", printable(name))
	}
	if more := count - len(shown); more > 0 && len(shown) > 0 {
		dashboard.Quote(w, "    ", "and "+thousands(more)+" more")
	}
}
