package cli

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/cause"
	"github.com/ultradevx/oopsdex/internal/clipboard"
	"github.com/ultradevx/oopsdex/internal/dashboard"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/logs"
)

// runCause reads a whole log and names its first real error, the one that made the rest fail.
func runCause(args []string, book fs.FS, entries []handbook.Entry, checks []handbook.Check, copied func() (string, error), stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	asJSON, fromClipboard := false, false
	var inputs []string
	for _, a := range args {
		switch {
		case a == "--json":
			asJSON = true
		case a == "--clipboard":
			fromClipboard = true
		case strings.HasPrefix(a, "-") && a != "-":
			return 0, fmt.Errorf("unknown option %s", a)
		default:
			inputs = append(inputs, a)
		}
	}

	var in io.Reader
	name := ""
	switch {
	case fromClipboard && len(inputs) > 0:
		return 0, errors.New("--clipboard reads the text you copied, so it takes no file")
	case fromClipboard:
		if copied == nil {
			copied = clipboard.Read
		}
		text, err := copied()
		if err != nil {
			return 0, err
		}
		in = strings.NewReader(text)
	default:
		var done func()
		var err error
		in, name, done, err = openLog("cause", inputs, stdin, stderr)
		if err != nil {
			return 0, err
		}
		defer done()
	}

	know, err := cause.Load(book)
	if err != nil {
		return 0, err
	}
	r, err := cause.Log(in, know, entries, checks)
	if err != nil {
		if errors.Is(err, logs.ErrDamaged) && name != "" {
			err = fmt.Errorf("%s: %w", name, err)
		}
		return 0, err
	}
	code := exitOK
	if r.Error == nil {
		code = exitNothing
	}
	if asJSON {
		return code, printHandbookJSON(stdout, causeJSON(r))
	}
	printCause(stdout, r)
	return code, nil
}

// openLog opens the one log that a command reads: a file, or without one, what is piped in. The
// name is empty if it isn't a file.
func openLog(cmd string, inputs []string, stdin io.Reader, stderr io.Writer) (in io.Reader, name string, done func(), err error) {
	if len(inputs) > 1 {
		return nil, "", nil, fmt.Errorf("%s reads one log at a time. Give one file, or - for what you pipe in", cmd)
	}
	if len(inputs) == 0 || inputs[0] == "-" {
		if f, ok := stdin.(*os.File); ok && isTerminal(f) {
			fmt.Fprintf(stderr, "Paste the log, then press Ctrl+D (on Windows: Ctrl+Z, then Enter). Or give a file: oopsdex %s app.log\n", cmd)
		}
		return stdin, "", func() {}, nil
	}
	name = inputs[0]
	f, err := os.Open(name)
	if errors.Is(err, os.ErrNotExist) {
		return nil, "", nil, fmt.Errorf("there is no file called %q", name)
	}
	if err != nil {
		return nil, "", nil, err
	}
	if info, err := f.Stat(); err == nil && info.IsDir() {
		f.Close()
		return nil, "", nil, isFolder(name)
	}
	return f, name, func() { f.Close() }, nil
}

func printCause(w io.Writer, r cause.Report) {
	fmt.Fprintf(w, "%s\n\n", aboutLog(r))
	e := r.Error
	switch {
	case e != nil && r.Sure:
		fmt.Fprintf(w, "❌ The first real error is in line %s:\n\n", thousands(e.Number))
	case e != nil:
		fmt.Fprintf(w, "❌ This is probably the first real error, in line %s:\n\n", thousands(e.Number))
	default:
		fmt.Fprintln(w, "✅ This log has no error that stopped anything.")
		if r.Before > 0 {
			fmt.Fprintln(w, "\nThere "+lookLikeErrors(r))
		}
		return
	}
	width := len(fmt.Sprint(r.Lines))
	printLogLines(w, closeLines(e), width, e.Number)
	if e.NoReason {
		printCommands(w, r)
	}
	printPlace(w, e)
	if e.Known != nil {
		fmt.Fprintf(w, "   %s\n\n", e.Known.Title)
		printBody(w, e.Known)
		fmt.Fprintln(w)
	}
	if len(r.After) > 0 {
		fmt.Fprint(w, "What came after it, and is only a result of it:\n\n")
		printLogLines(w, someResults(r.After), width, 0)
	}
	if r.Before > 0 {
		fmt.Fprintln(w, "Before it there "+lookLikeErrors(r))
	}
	if e.Known == nil {
		fmt.Fprintf(w, "The handbook doesn't know this error yet. Solved it? Add it: %s\n", handbook.NewEntryURL)
	}
}

const (
	shownBefore  = 2 // lines before the error that people see
	shownAfter   = 6
	shownResults = 3
)

// closeLines returns the lines next to the error. An AI gets more of them.
func closeLines(e *cause.Error) []cause.Line {
	main := slices.IndexFunc(e.Around, func(l cause.Line) bool { return l.Number == e.Number })
	return e.Around[max(0, main-shownBefore):min(len(e.Around), main+1+shownAfter)]
}

// someResults returns the first lines after the error, and the last one.
func someResults(lines []cause.Line) []cause.Line {
	if len(lines) <= shownResults {
		return lines
	}
	return append(slices.Clone(lines[:shownResults-1]), lines[len(lines)-1])
}

// printCommands shows what a step did that failed without a reason in the log.
func printCommands(w io.Writer, r cause.Report) {
	fmt.Fprint(w, "   The log doesn't say why. ")
	if len(r.Commands) == 0 {
		fmt.Fprint(w, "Look at the lines before it.\n\n")
		return
	}
	fmt.Fprint(w, "These are the commands of the step:\n\n")
	for _, c := range r.Commands {
		fmt.Fprintf(w, "     %s\n", logs.Excerpt([]byte(printable(c.Text))))
	}
	fmt.Fprintln(w)
}

// aboutLog says what kind of log it is, and which part of it failed.
func aboutLog(r cause.Report) string {
	about := "Read " + plural(r.Lines, "line") + "."
	if r.Name != "" {
		about = r.Name + ", " + plural(r.Lines, "line") + "."
	}
	switch {
	case r.Step == "":
	case r.Program:
		about += ` The error is from "` + r.Step + `".`
	default:
		about += ` It failed in the step "` + r.Step + `".`
	}
	return about
}

// printLogLines prints lines with their numbers, and an arrow in front of the main one.
func printLogLines(w io.Writer, lines []cause.Line, width, main int) {
	for _, l := range lines {
		dashboard.Numbered(w, l.Number, width, logs.Excerpt([]byte(l.Text)), l.Number == main)
	}
	fmt.Fprintln(w)
}

// printPlace says where the error is in the code, and how often in the log.
func printPlace(w io.Writer, e *cause.Error) {
	if e.Count > 1 {
		fmt.Fprintf(w, "   It is in this log %s times.\n", thousands(e.Count))
	}
	if e.File != "" {
		fmt.Fprintf(w, "   In your code: %s:%d\n", printable(e.File), e.FileLine)
	}
	if e.Count > 1 || e.File != "" {
		fmt.Fprintln(w)
	}
}

// lookLikeErrors is the end of a sentence about the lines that somebody could take for the cause.
func lookLikeErrors(r cause.Report) string {
	if r.Before == 1 {
		return fmt.Sprintf("is 1 line that looks like an error but didn't stop anything (line %s).", thousands(r.First))
	}
	return fmt.Sprintf("are %s lines that look like errors but didn't stop anything (first: line %s).", thousands(r.Before), thousands(r.First))
}
