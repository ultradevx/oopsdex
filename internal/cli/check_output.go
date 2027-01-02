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

// printCheck shows what a check found. Each problem looks like in printProblem.
func printCheck(w io.Writer, r check.Report, frameworks []string) {
	dashboard.Dim(w, aboutCheck(r, frameworks))
	places, fixes := 0, 0
	for i, f := range r.Findings {
		places += len(f.Places)
		for _, p := range f.Places {
			if p.Fix != nil {
				fixes++
			}
		}
		if fmt.Fprintln(w); i > 0 {
			fmt.Fprintln(w)
		}
		printProblem(w, f, i+1, len(r.Findings))
	}
	fmt.Fprintln(w)

	if len(r.Unread) > 0 {
		dashboard.Title(w, dashboard.Careful, fmt.Sprintf("Couldn't read %s, for example %s.", plural(len(r.Unread), "file or folder"), printable(r.Unread[0])))
		fmt.Fprintln(w)
	}
	if len(r.Unclear) > 0 {
		dashboard.Title(w, dashboard.Careful, fmt.Sprintf("Couldn't check the settings in %s:", plural(len(r.Unclear), "YAML file")))
		for _, u := range r.Unclear[:min(len(r.Unclear), maxPlaces)] {
			fmt.Fprintf(w, "  %s: %s\n", printable(u.File), printable(u.Reason))
		}
		if len(r.Unclear) > maxPlaces {
			dashboard.Note(w, "… and "+plural(len(r.Unclear)-maxPlaces, "more file"))
		}
		fmt.Fprintln(w)
	}
	if len(r.Findings) == 0 {
		dashboard.Title(w, dashboard.Good, "No known problems found.")
		dashboard.Note(w, "That doesn't prove the project is secure: Oopsdex only finds the patterns in its handbook.")
		return
	}
	fmt.Fprintln(w)
	// The end is what people see first after a long result, so it says everything once more.
	dashboard.Title(w, dashboard.Bad, plural(len(r.Findings), "possible problem")+" in "+plural(places, "place"))
	if len(r.Findings) > 1 {
		for _, f := range r.Findings {
			fmt.Fprintf(w, "%6s  %s\n", thousands(len(f.Places)), f.Check.Title)
		}
		fmt.Fprintln(w)
	}
	dashboard.Note(w, "Oopsdex reads most code line by line, so some of them can be fine. Look at each one.")
	dashboard.Note(w, "To hide one that is fine, add this comment to its line: `oopsdex:ignore` and the reason")
	if fixes > 0 && r.Staged == 0 {
		fmt.Fprintln(w)
		dashboard.Note(w, "Oopsdex can fix "+plural(fixes, "place")+" by itself: `oopsdex check --fix`")
		dashboard.Note(w, "Only show the changes: `oopsdex check --fix --dry-run`")
	}
}

// aboutCheck says in one line what was read, and what wasn't.
func aboutCheck(r check.Report, frameworks []string) string {
	kind := "code file"
	if r.Staged > 0 {
		kind = "staged code file"
	}
	var parts []string
	if len(frameworks) > 0 {
		parts = append(parts, strings.Join(frameworks, ", "))
	}
	parts = append(parts, plural(r.Files, kind))
	if r.Others > 0 {
		parts = append(parts, plural(r.Others, "other")+" for passwords and keys")
	}
	return strings.Join(append(parts, "left out: tests, packages"), " · ")
}

// printProblem shows one problem: where it is, what can happen, and how to fix it. It is number of all problems.
func printProblem(w io.Writer, f check.Finding, number, all int) {
	dashboard.Title(w, dashboard.Bad, f.Check.Title)
	if all > 1 {
		dashboard.Note(w, fmt.Sprintf("Possible problem %d of %d", number, all))
	} else {
		dashboard.Note(w, "Possible problem")
	}
	fmt.Fprintln(w)
	few := len(f.Places) <= mostWithLines
	for i, p := range f.Places[:min(len(f.Places), maxPlaces)] {
		if i > 0 {
			fmt.Fprintln(w)
		}
		printProblemPlace(w, p, few)
	}
	if len(f.Places) > maxPlaces {
		fmt.Fprintln(w)
		dashboard.Note(w, fmt.Sprintf("… and %s (--json shows all)", plural(len(f.Places)-maxPlaces, "more place")))
	}
	fmt.Fprintln(w)
	printSections(w, "Risk", f.Check.Risk, handbook.WithLabels(f.Check.Fix, f.Check.Tests), f.Check.Links)
}

// mostWithLines is for how many places of a problem the lines around them are shown. With more, nobody sees all of them.
const mostWithLines = 2

// printProblemPlace shows a line of code, and the lines around it.
func printProblemPlace(w io.Writer, p check.Place, around bool) {
	dashboard.Place(w, fmt.Sprintf("%s:%d", printable(p.File), p.Line))
	lines := []dashboard.CodeLine{{Number: p.Line, Text: p.Near.Indent + p.Text, Main: true}}
	if p.Near.End > 0 {
		lines[0].Start, lines[0].End = len(p.Near.Indent)+p.Near.Start, len(p.Near.Indent)+p.Near.End
	}
	if around && p.Near.Before != "" {
		lines = append([]dashboard.CodeLine{{Number: p.Line - 1, Text: p.Near.Before}}, lines...)
	}
	if around && p.Near.After != "" {
		lines = append(lines, dashboard.CodeLine{Number: p.Line + 1, Text: p.Near.After})
	}
	dashboard.Code(w, lines)
	if p.From > 0 {
		dashboard.Note(w, fmt.Sprintf("A visitor can choose the value. It comes from line %d.", p.From))
	}
	if p.Fix != nil {
		dashboard.Quote(w, "  ", "Fix it: "+logs.Excerpt([]byte(strings.TrimSpace(p.Fix.New))))
	}
}

func printCheckEntry(w io.Writer, c *handbook.Check) {
	dashboard.Title(w, dashboard.Calm, c.Title)
	dashboard.Note(w, c.ID)
	fmt.Fprintln(w)
	if strings.Contains(c.Unsafe[0]+c.Safe[0], "\n") { // a part of a file
		indent := func(text string) string { return "    " + strings.ReplaceAll(text, "\n", "\n    ") }
		fmt.Fprintf(w, "  Unsafe:\n%s\n  Safe:\n%s\n\n", indent(c.Unsafe[0]), indent(c.Safe[0]))
	} else {
		fmt.Fprintf(w, "  Unsafe: %s\n  Safe:   %s\n\n", c.Unsafe[0], c.Safe[0])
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
func printableError(err error) string { return printableText(err.Error()) }

// printableText is printable for a text with several lines.
func printableText(text string) string {
	lines := strings.Split(text, "\n")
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
