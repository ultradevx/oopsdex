package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/ultradevx/oopsdex/internal/dashboard"
	"github.com/ultradevx/oopsdex/internal/explain"
	"github.com/ultradevx/oopsdex/internal/handbook"
)

func printReports(w io.Writer, sources []source) {
	for i, s := range sources {
		if len(sources) > 1 {
			if i > 0 {
				fmt.Fprintln(w)
			}
			fmt.Fprintf(w, "=== %s ===\n\n", printable(s.name))
		}
		printReport(w, s.report)
	}
}

func printReport(w io.Writer, r explain.Report) {
	printReportIn(w, r, true)
}

// printReportIn leaves out the line numbers if they don't mean much, like in the output of
// a command, where normal output and errors can arrive in another order.
func printReportIn(w io.Writer, r explain.Report, lines bool) {
	for i, f := range r.Findings {
		if i > 0 {
			fmt.Fprint(w, "\n\n")
		}
		at := ""
		if lines {
			at = where(f)
		}
		printKnown(w, f, at)
	}
	printRest(w, r, lines)
}

// printKnown shows one known error: what the log says, the cause and the fix. at is where it is in the log, or "".
func printKnown(w io.Writer, f explain.Finding, at string) {
	dashboard.Title(w, dashboard.Bad, f.Entry.Title)
	dashboard.Quote(w, "  ", f.Text)
	if at != "" {
		dashboard.Note(w, "("+at+")")
	}
	fmt.Fprintln(w)
	printBody(w, f.Entry)
}

// printRest says what else is in the log, or that it has no known error.
func printRest(w io.Writer, r explain.Report, lines bool) {
	if len(r.Findings) > 0 {
		printOthers(w, r, lines)
		return
	}

	switch {
	case len(r.Unknown)+len(r.Similar) == 0:
		fmt.Fprintln(w, "No errors found.")
		return
	case len(r.Unknown) == 0:
		fmt.Fprintln(w, "No known error found.")
	case len(r.Similar) > 0:
		fmt.Fprintln(w, "No known error found. These lines look like errors:")
	default:
		fmt.Fprintln(w, "No known error found. These lines look like errors, but they aren't in the handbook yet:")
	}
	fmt.Fprintln(w)
	printUnknown(w, r.Unknown, lines)
	if len(r.Similar) > 0 {
		if len(r.Unknown) > 0 {
			fmt.Fprintln(w)
		}
		fmt.Fprintln(w, "This looks similar, but it can be something else:")
		for _, e := range r.Similar {
			fmt.Fprintf(w, "\n   %s\n   oopsdex show %s\n", e.Title, e.ID)
		}
	}
	fmt.Fprintf(w, "\nSolved a new one? Help the next developer by adding it: %s\n", handbook.NewEntryURL)
	fmt.Fprintln(w, "(Remove passwords, keys and personal data before you share an error.)")
}

func printUnknown(w io.Writer, list []explain.Unknown, lines bool) {
	for _, u := range list {
		if lines {
			fmt.Fprintf(w, "   line %s: %s\n", thousands(u.Line), u.Text)
		} else {
			fmt.Fprintf(w, "   %s\n", u.Text)
		}
	}
}

// printOthers says below the known errors that they weren't everything.
func printOthers(w io.Writer, r explain.Report, lines bool) {
	if r.OtherCount == 0 {
		return
	}
	fmt.Fprintln(w)
	if r.OtherCount == 1 {
		fmt.Fprintln(w, "1 more line looks like an error, but it isn't in the handbook yet:")
	} else {
		newest := ""
		if r.OtherCount > len(r.Others) {
			newest = ". The newest"
		}
		fmt.Fprintf(w, "%s more lines look like errors, but they aren't in the handbook yet%s:\n", thousands(r.OtherCount), newest)
	}
	fmt.Fprintln(w)
	printUnknown(w, r.Others, lines)
}

// printFollowed explains an error the first time, and then only counts it.
func printFollowed(w io.Writer, f explain.Finding) {
	if f.Count > 1 {
		fmt.Fprintf(w, "\n↻ Again: %s (seen on %s lines)\n", f.Entry.Title, thousands(f.Count))
		return
	}
	fmt.Fprintln(w)
	printKnown(w, f, "")
}

func where(f explain.Finding) string {
	if f.Count == 1 {
		return "line " + thousands(f.FirstLine)
	}
	return fmt.Sprintf("line %s, seen on %s lines, last on line %s",
		thousands(f.FirstLine), thousands(f.Count), thousands(f.LastLine))
}

func printEntry(w io.Writer, e *handbook.Entry) {
	dashboard.Title(w, dashboard.Calm, e.Title)
	dashboard.Note(w, e.ID)
	fmt.Fprintf(w, "\n  Example: %s\n\n", e.Examples[0])
	printBody(w, e)
}

func printBody(w io.Writer, e *handbook.Entry) {
	printSections(w, "Cause", e.Cause, handbook.WithLabels(e.Fix, e.Tests), e.Links)
}

func printSections(w io.Writer, name, text, fix string, links []string) {
	dashboard.Part(w, name, text)
	fmt.Fprintln(w)
	dashboard.Part(w, "Fix", fix)
	if len(links) > 0 {
		fmt.Fprintln(w)
		dashboard.LinkPart(w, "More", links)
	}
}

// printChange prints a silent change of an update.
func printChange(w io.Writer, c *handbook.Change) {
	fmt.Fprintf(w, "%s\n(%s)\n\n", c.Title, c.ID)
	fmt.Fprintf(w, "   From %s to %s, without an error. It can happen in %s.\n\n", c.Old, c.New, strings.Join(c.Hits, ", "))
	for _, part := range [][2]string{{"What happens", c.Happens}, {"Example", c.Example}, {"Why it changed", c.Why}} {
		dashboard.Heading(w, part[0])
		printIndented(w, part[1])
		fmt.Fprintln(w)
	}
	dashboard.Heading(w, "Fix")
	printIndented(w, handbook.WithLabels(c.Fix, c.Tests))
	fmt.Fprintln(w)
	dashboard.Heading(w, "More")
	dashboard.Links(w, c.Links)
}

// printIndented prints Markdown as it is, minus the ``` lines, which only
// matter on GitHub. In a terminal it is laid out.
func printIndented(w io.Writer, text string) {
	if dashboard.Markdown(w, text) {
		return
	}
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			continue
		}
		if line == "" {
			fmt.Fprintln(w)
			continue
		}
		// In Markdown, two spaces at the end start a new line. Here it is one already.
		fmt.Fprintf(w, "     %s\n", strings.TrimRight(line, " "))
	}
}

// jsonFinding is the --json format. Other tools depend on it: add fields
// freely, but don't rename or remove any.
type jsonFinding struct {
	File      string `json:"file,omitempty"`
	ID        string `json:"id"`
	Title     string `json:"title"`
	Text      string `json:"text"`
	FirstLine int    `json:"first_line"`
	LastLine  int    `json:"last_line"`
	Count     int    `json:"count"`
	Cause     string `json:"cause"`
	Fix       string `json:"fix"`

	// The steps of the fix that ran on a real app. Without any, it is [].
	Tests []handbook.Test `json:"tests"`

	Links []string `json:"links,omitempty"`
	Page  string   `json:"page,omitempty"` // only in the MCP tools

	// Lines of this log that look like errors too, but aren't known. Only the first finding of
	// each log has them: at most three, the newest ones.
	Others []jsonLine `json:"other_errors,omitempty"`
}

type jsonLine struct {
	Line int    `json:"line"`
	Text string `json:"text"`
}

func printJSON(w io.Writer, sources []source) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(findingsJSON(sources))
}

func findingsJSON(sources []source) []jsonFinding {
	list := []jsonFinding{} // so that nothing found prints [], not null
	for _, s := range sources {
		for i, f := range s.report.Findings {
			var others []jsonLine
			if i == 0 {
				for _, u := range s.report.Others {
					others = append(others, jsonLine{u.Line, u.Text})
				}
			}
			list = append(list, jsonFinding{
				File: s.name, ID: f.Entry.ID, Title: f.Entry.Title, Text: f.Text,
				FirstLine: f.FirstLine, LastLine: f.LastLine, Count: f.Count,
				Cause: f.Entry.Cause, Fix: f.Entry.Fix, Tests: f.Entry.Tests, Links: f.Entry.Links,
				Others: others,
			})
		}
	}
	return list
}

// jsonShow is the --json format of show: one handbook entry. Kind says which
// fields it has: an error has cause and fix, a security check risk and fix,
// a service about and hosts. An error and a security check also have tests, like jsonFinding.
// Other tools depend on it: add fields freely, but don't rename or remove any.
type jsonShow struct {
	ID      string          `json:"id"`
	Kind    string          `json:"kind"` // "error", "security", "service" or "update"
	Title   string          `json:"title"`
	Old     string          `json:"old,omitempty"`
	New     string          `json:"new,omitempty"`
	Hits    []string        `json:"hits,omitempty"`
	Happens string          `json:"happens,omitempty"`
	Example string          `json:"example,omitempty"`
	Cause   string          `json:"cause,omitempty"`
	Risk    string          `json:"risk,omitempty"`
	About   string          `json:"about,omitempty"`
	Fix     string          `json:"fix,omitempty"`
	Tests   []handbook.Test `json:"tests,omitzero"`
	Why     string          `json:"why,omitempty"`
	Hosts   []string        `json:"hosts,omitempty"`
	Warning string          `json:"warning,omitempty"`
	Shared  bool            `json:"shared,omitempty"`
	Links   []string        `json:"links,omitempty"`
}

func writeJSON(w io.Writer, value any) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(value)
}

func thousands(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	if strings.HasSuffix(word, "ss") {
		return thousands(n) + " " + word + "es" // addresses
	}
	return thousands(n) + " " + word + "s"
}
