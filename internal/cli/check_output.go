package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"unicode"

	"github.com/ultradevx/oopsdex/internal/check"
	"github.com/ultradevx/oopsdex/internal/dashboard"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/logs"
)

// maxPlaces is how many places are printed for one problem. --json has all.
const maxPlaces = 5

func printCheck(w io.Writer, r check.Report, frameworks []string) {
	if len(frameworks) > 0 {
		fmt.Fprintln(w, "Found:", strings.Join(frameworks, ", "))
	}
	kind := "code file"
	if r.Staged > 0 {
		kind = "staged code file"
	}
	fmt.Fprintf(w, "Read %s. Tests and installed packages are left out.\n", plural(r.Files, kind))
	if r.Others > 0 {
		fmt.Fprintf(w, "Looked for passwords and keys in %s too.\n", plural(r.Others, "other file"))
	}
	fmt.Fprintln(w)

	places, fixes := 0, 0
	for _, f := range r.Findings {
		places += len(f.Places)
		dashboard.Rule(w)
		fmt.Fprintf(w, "⚠️  Possible problem: %s\n", f.Check.Title)
		for i, p := range f.Places {
			if p.Fix != nil {
				fixes++
			}
			if i >= maxPlaces {
				continue
			}
			fmt.Fprintf(w, "   %s:%d\n", printable(p.File), p.Line)
			dashboard.Quote(w, "     ", p.Text)
			if p.From > 0 {
				fmt.Fprintf(w, "     A visitor can choose the value. It comes from line %d.\n", p.From)
			}
			if p.Fix != nil {
				fmt.Fprintf(w, "     Fix it: %s\n", logs.Excerpt([]byte(strings.TrimSpace(p.Fix.New))))
			}
		}
		if len(f.Places) > maxPlaces {
			fmt.Fprintf(w, "   … and %s (--json shows all)\n", plural(len(f.Places)-maxPlaces, "more place"))
		}
		fmt.Fprintln(w)
		printSections(w, "Risk", f.Check.Risk, handbook.WithLabels(f.Check.Fix, f.Check.Tests), f.Check.Links)
		fmt.Fprintln(w)
	}

	if len(r.Unread) > 0 {
		fmt.Fprintf(w, "Couldn't read %s, for example %s.\n\n", plural(len(r.Unread), "file or folder"), printable(r.Unread[0]))
	}
	if len(r.Unclear) > 0 {
		fmt.Fprintf(w, "Couldn't check the settings in %s:\n", plural(len(r.Unclear), "YAML file"))
		for _, u := range r.Unclear[:min(len(r.Unclear), maxPlaces)] {
			fmt.Fprintf(w, "   %s: %s\n", printable(u.File), printable(u.Reason))
		}
		if len(r.Unclear) > maxPlaces {
			fmt.Fprintf(w, "   … and %s\n", plural(len(r.Unclear)-maxPlaces, "more file"))
		}
		fmt.Fprintln(w)
	}
	if len(r.Findings) == 0 {
		fmt.Fprintln(w, "No known problems found. That doesn't prove the project is secure: Oopsdex only")
		fmt.Fprintln(w, "finds the patterns in its handbook.")
		return
	}
	dashboard.Rule(w)
	// The end is what people see first after a long result, so it says everything once more.
	fmt.Fprintf(w, "%s in %s:\n\n", plural(len(r.Findings), "possible problem"), plural(places, "place"))
	for _, f := range r.Findings {
		fmt.Fprintf(w, "%6s  %s\n", thousands(len(f.Places)), f.Check.Title)
	}
	fmt.Fprintln(w, "\nOopsdex reads most code line by line, so some of them can be fine. Look at each one.")
	fmt.Fprintln(w, "To hide one that is fine, add this comment to its line: oopsdex:ignore and the reason")
	if fixes > 0 && r.Staged == 0 {
		fmt.Fprintf(w, "\nOopsdex can fix %s by itself: oopsdex check --fix\n", plural(fixes, "place"))
		fmt.Fprintln(w, "Only show the changes: oopsdex check --fix --dry-run")
	}
}

func printCheckEntry(w io.Writer, c *handbook.Check) {
	fmt.Fprintf(w, "%s\n(%s)\n\n", c.Title, c.ID)
	if strings.Contains(c.Unsafe[0]+c.Safe[0], "\n") { // a part of a file
		indent := func(text string) string { return "      " + strings.ReplaceAll(text, "\n", "\n      ") }
		fmt.Fprintf(w, "   Unsafe:\n%s\n   Safe:\n%s\n\n", indent(c.Unsafe[0]), indent(c.Safe[0]))
	} else {
		fmt.Fprintf(w, "   Unsafe: %s\n   Safe:   %s\n\n", c.Unsafe[0], c.Safe[0])
	}
	printSections(w, "Risk", c.Risk, handbook.WithLabels(c.Fix, c.Tests), c.Links)
}

// printable removes control characters from a file name, which could otherwise
// change what the terminal shows, or show the name in another order than it is.
func printable(name string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) {
			return '?'
		}
		return r
	}, name)
}

// printableError is an error for the terminal. It can have the name of a file in it, and
// some errors have several lines.
func printableError(err error) string {
	lines := strings.Split(err.Error(), "\n")
	for i := range lines {
		lines[i] = printable(lines[i])
	}
	return strings.Join(lines, "\n")
}

// jsonProblem is the --json format of check. Other tools depend on it: add
// fields freely, but don't rename or remove any.
type jsonProblem struct {
	File  string `json:"file"`
	Line  int    `json:"line"` // with Commit, the line in that commit
	Text  string `json:"text"`
	From  int    `json:"from,omitempty"` // the line where the value comes from a visitor
	ID    string `json:"id"`
	Title string `json:"title"`
	Risk  string `json:"risk"`
	Fix   string `json:"fix"`

	// The steps of the fix that ran on a real app. Without any, it is []. The check of a plugin
	// and the versions of --online don't have this field.
	Tests []handbook.Test `json:"tests,omitzero"`

	Links []string `json:"links,omitempty"`
	Page  string   `json:"page,omitempty"` // only in the MCP tools
	// With --history, the commit that brought it in, and its day, like 2025-03-04.
	Commit string `json:"commit,omitempty"`
	Date   string `json:"date,omitempty"`
	// Autofix is a change that always fixes the problem. A program that applies it must
	// first check that the line is still Old, and leave it alone if not.
	Autofix *jsonAutofix `json:"autofix,omitempty"`
}

type jsonAutofix struct {
	Title string `json:"title"` // like "Check the certificate again"
	Line  int    `json:"line"`  // the same as in jsonProblem, counted from 1
	Old   string `json:"old"`   // the whole line, without its line ending
	New   string `json:"new"`
}

func printCheckJSON(w io.Writer, r check.Report, more []jsonProblem) error {
	list := append(problemsJSON(r), more...)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(list)
}

func problemsJSON(r check.Report) []jsonProblem {
	list := []jsonProblem{} // so that nothing found prints [], not null
	for _, f := range r.Findings {
		for _, p := range f.Places {
			problem := jsonProblem{
				File: p.File, Line: p.Line, Text: p.Text, From: p.From, ID: f.Check.ID,
				Title: f.Check.Title, Risk: f.Check.Risk, Fix: f.Check.Fix, Tests: f.Check.Tests, Links: f.Check.Links,
				Commit: p.Commit, Date: p.Date,
			}
			if p.Fix != nil {
				problem.Autofix = &jsonAutofix{Title: p.Fix.Title, Line: p.Line, Old: p.Fix.Old, New: p.Fix.New}
			}
			list = append(list, problem)
		}
	}
	return list
}
