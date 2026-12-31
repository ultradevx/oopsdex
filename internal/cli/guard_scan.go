package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/term"

	"github.com/ultradevx/oopsdex/internal/dashboard"
	"github.com/ultradevx/oopsdex/internal/guard"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/redact"
)

// guardJob is what somebody wants from guard with --scan, --quarantine or --restore.
type guardJob struct {
	what   string // one of these three
	name   string // the file, the folder or the ID. "" if nobody named one
	asJSON bool
	yes    bool
}

// takeGuardJob reads the arguments for --scan, --quarantine and --restore. ok is false if none of them is there.
func takeGuardJob(args []string) (job guardJob, ok bool, err error) {
	var names, others []string
	for _, a := range args {
		option, value, has := strings.Cut(a, "=")
		switch {
		case option == "--scan" || option == "--quarantine" || option == "--restore":
			if ok {
				return job, true, fmt.Errorf("%s and %s don't work together. Use one of them", job.what, option)
			}
			job.what, ok = option, true
			if has {
				names = append(names, value)
			}
		case a == "--json":
			job.asJSON = true
		case a == "--yes":
			job.yes = true
			others = append(others, a)
		case strings.HasPrefix(a, "-"):
			others = append(others, a)
		default:
			names = append(names, a)
		}
	}
	if !ok {
		return job, false, nil
	}
	for _, o := range others {
		if o != "--yes" || job.what == "--scan" {
			return job, true, fmt.Errorf("%s and %s don't work together", job.what, o)
		}
	}
	switch {
	case len(names) > 1:
		return job, true, fmt.Errorf(`%s takes one name at a time, and %q is a second one. Does it have a space? Then write it in "quotes"`, job.what, names[1])
	case len(names) == 1 && names[0] == "":
		return job, true, fmt.Errorf("%s got an empty name", job.what)
	case len(names) == 1:
		job.name = names[0]
	case job.what == "--restore":
		return job, true, errors.New("--restore needs an ID. This shows them: oopsdex guard --quarantine")
	}
	return job, true, nil
}

// runGuardJob does it. Only --quarantine with a file and --restore change something, and only that one file.
func runGuardJob(job guardJob, c *Computer, book fs.FS, signs []handbook.Sign, checks []handbook.Check, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	families, err := handbook.LoadFamilies(book)
	if err != nil {
		return 0, err
	}
	if c == nil {
		if c, err = thisComputer(); err != nil {
			return 0, err
		}
	}
	hide := redact.New(checks)
	hide.Keep = redact.Keep{IPs: true, Emails: true, Users: true} // it's their own computer
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	context.AfterFunc(ctx, stop) // a second Ctrl+C ends the program at once

	k := keeper{ctx: ctx, c: c, job: job, hide: hide, stdin: stdin, stdout: stdout, stderr: stderr}
	switch {
	case job.what == "--scan":
		return runScan(ctx, job, c, guard.ScanOptions{Families: families, Signs: signs, Home: c.Home}, hide, stdout, stderr)
	case job.what == "--restore":
		return k.restore()
	case job.name == "":
		return k.list()
	}
	return k.move(families, signs)
}

func runScan(ctx context.Context, job guardJob, c *Computer, o guard.ScanOptions, hide *redact.Redactor, stdout, stderr io.Writer) (int, error) {
	known, err := guard.OpenKnown(c.Known)
	if err != nil {
		return 0, err
	}
	o.Known = known
	done := func() {}
	if !job.asJSON {
		fmt.Fprintln(stderr, "Your antivirus program looks at each file too, if there is one. This can take some minutes. Ctrl+C stops it.")
		if f, ok := stderr.(*os.File); ok && term.IsTerminal(int(f.Fd())) {
			line := &progressLine{w: f, columns: func() int { width, _, _ := term.GetSize(int(f.Fd())); return width }}
			o.Progress, done = line.show, line.clear
		}
	}
	report, err := c.Scan(ctx, job.name, o)
	done()
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return 0, fmt.Errorf("there is no file or folder %s", job.name)
	case err != nil:
		return 0, err
	}
	if err := guard.OpenHistory(c.Data).Add(report.Record()); err != nil {
		fmt.Fprintln(stderr, "Oopsdex couldn't write this scan into its history:", printableError(err))
	}
	code := exitOK
	if report.Result() != guard.NothingFound { // also if nobody scanned something, like --file
		code = exitProblem
	}
	if job.asJSON {
		return code, writeJSON(stdout, jsonOfReport(hide, report))
	}
	printScan(stdout, hide, report)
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

func printScan(w io.Writer, hide *redact.Redactor, r guard.Report) {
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

	var malware, look, weak []guard.Found
	for _, f := range r.Findings {
		switch {
		case f.Result() == guard.Malware:
			malware = append(malware, f)
		case f.Weak:
			weak = append(weak, f)
		default:
			look = append(look, f)
		}
	}
	printFound(w, hide, malware)
	if len(malware) > 0 {
		fmt.Fprintln(w)
		dashboard.Heading(w, "What to do")
		printText(w, malware[0].Program.Do())
		fmt.Fprintln(w, "\n   Oopsdex can move a file away, so it can't start any more. You can bring it back later:")
		dashboard.Command(w, `oopsdex guard --quarantine "`+printable(malware[0].Program.File)+`"`)
	}
	printFound(w, hide, look)
	for _, f := range append(look, weak...) {
		if f.Program != nil {
			fmt.Fprintln(w, "\nTo see more about a file:")
			dashboard.Command(w, `oopsdex guard --file "`+printable(f.Program.File)+`"`)
			break
		}
	}
	if len(weak) > 0 {
		fmt.Fprintf(w, "\nNobody signed %s from the internet, so nobody knows who made them. Many small tools are like this:\n", counted(len(weak), "program", "programs"))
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
		fmt.Fprintf(w, "\nIt left out %s that you know.\n", counted(r.Known, "finding", "findings"))
	}
	fmt.Fprintln(w, "\n"+promiseAll(runtime.GOOS))
}

// promiseAll is promise for many files.
func promiseAll(system string) string {
	return strings.Replace(strings.Replace(promise(system), "change the file", "change any file", 1), "about the file", "about a file", 1)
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
				dashboard.Quote(w, "     ", printable(hide.Line(reason.Start.Command)))
				fmt.Fprintf(w, "     Started by %s\n", printable(reason.Start.From))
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
				if m.Reason.Open() != open {
					continue
				}
				fmt.Fprint(w, title)
				title = ""
				fmt.Fprintf(w, "   %s, %s: %s\n", p.Title, countedLong(m.Count, "file or folder", "files or folders"), printable(m.Text))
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

func printNames(w io.Writer, names []string, count int) {
	shown := names[:min(len(names), mostNames)]
	for _, name := range shown {
		dashboard.Quote(w, "     ", printable(name))
	}
	if more := count - len(shown); more > 0 && len(shown) > 0 {
		fmt.Fprintf(w, "     and %s more\n", thousands(more))
	}
}

func countedLong(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return thousands(n) + " " + many
}

// jsonScan is the --json format of guard --scan. Other tools depend on it: add fields freely, but don't
// rename or remove any.
type jsonScan struct {
	Place      string          `json:"place,omitempty"` // empty for a quick scan
	Started    time.Time       `json:"started"`
	Ended      time.Time       `json:"ended"`
	Stopped    bool            `json:"stopped"` // somebody stopped it before the end
	Result     guard.Result    `json:"result"`  // "malware", "look", "not scanned" or "nothing found"
	About      string          `json:"about"`
	Antivirus  string          `json:"antivirus,omitempty"` // which antivirus program answered
	Total      int             `json:"total"`
	NotScanned int             `json:"not_scanned"` // nobody looked at these, which is not the same as nothing found
	Parts      []jsonPart      `json:"parts"`
	Findings   []jsonFound     `json:"findings"` // the worst first
	Files      []jsonExtension `json:"extensions_from_a_file"`
	Known      int             `json:"known"` // how many findings it left out, because you know them
}

type jsonPart struct {
	ID         guard.PartID `json:"id"` // "starts", "running", "downloads", "desktop", "extensions" or "chosen"
	Title      string       `json:"title"`
	Text       string       `json:"text"`
	Folders    []string     `json:"folders"`
	Total      int          `json:"total"`
	Done       int          `json:"done"`
	Scanned    int          `json:"scanned"` // the antivirus program looked at all of these
	Malware    int          `json:"malware"`
	Look       int          `json:"look"`
	NotScanned int          `json:"not_scanned"`
	LeftOut    []jsonMissed `json:"left_out"`
	Unread     []string     `json:"unread"`
}

type jsonMissed struct {
	Reason guard.Reason `json:"reason"`
	Text   string       `json:"text"`
	Open   bool         `json:"open"` // nobody knows whether there is malware in it
	Count  int          `json:"count"`
	Files  []string     `json:"files"` // the first 100
}

type jsonFound struct {
	Title   string         `json:"title"`
	Result  guard.Result   `json:"result"`
	Parts   []guard.PartID `json:"parts"`
	Weak    bool           `json:"weak,omitempty"`    // the only reason is that nobody signed a download
	Program *jsonProgram   `json:"program,omitempty"` // like guard --file --json
	Reasons []jsonSign     `json:"reasons"`           // why it is strange how it starts by itself
}

func jsonOfReport(hide *redact.Redactor, r guard.Report) jsonScan {
	out := jsonScan{Place: r.Place, Started: r.Started, Ended: r.Ended, Stopped: r.Stopped, Result: r.Result(), About: r.About(), Antivirus: r.Antivirus,
		Parts: []jsonPart{}, Findings: []jsonFound{}, Files: []jsonExtension{}, Known: r.Known}
	out.Total, out.NotScanned = r.Count()
	for _, p := range r.Parts {
		part := jsonPart{ID: p.ID, Title: p.Title, Text: p.Text(), Folders: append([]string{}, p.Folders...), Total: p.Total, Done: p.Done, Scanned: p.Scanned,
			Malware: p.Malware, Look: p.Look, NotScanned: p.Open(), LeftOut: []jsonMissed{}, Unread: append([]string{}, p.Unread...)}
		for _, m := range p.Missed {
			part.LeftOut = append(part.LeftOut, jsonMissed{m.Reason, m.Text, m.Reason.Open(), m.Count, append([]string{}, m.Files...)})
		}
		out.Parts = append(out.Parts, part)
	}
	for _, f := range r.Findings {
		found := jsonFound{Title: f.Title(), Result: f.Result(), Parts: f.Parts, Weak: f.Weak, Reasons: []jsonSign{}}
		if f.Program != nil {
			p := jsonOfProgram(hide, *f.Program)
			found.Program = &p
		}
		for _, reason := range f.Reasons {
			found.Reasons = append(found.Reasons, jsonOfFinding(hide, reason))
		}
		out.Findings = append(out.Findings, found)
	}
	for _, e := range r.Extensions {
		out.Files = append(out.Files, jsonExtension{e.ID, e.Version, e.Editor})
	}
	return out
}
