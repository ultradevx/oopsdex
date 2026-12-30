package cli

import (
	"fmt"
	"strings"

	"github.com/ultradevx/oopsdex/internal/cause"
)

// aiCause is what an AI reads about a log. It has more than what people see, but it is still short:
// the report has at most a few thousand letters, also for a log of many megabytes.
func aiCause(r cause.Report) string {
	var b strings.Builder
	b.WriteString(aboutLog(r))
	if r.Job != "" {
		fmt.Fprintf(&b, " The job is %q.", r.Job)
	}
	if r.ExitCode >= 0 {
		fmt.Fprintf(&b, " The exit code is %d.", r.ExitCode)
	}
	b.WriteString("\n\n")
	e := r.Error
	if e == nil {
		b.WriteString("This log has no error that stopped anything.")
		if r.Before > 0 {
			b.WriteString(" There " + lookLikeErrors(r))
		}
		return b.String()
	}
	aiError(&b, r)
	aiTests(&b, r)
	aiOthers(&b, r)
	aiLines(&b, "What came after it, and is only a result of it:", r.After, 0)
	if r.Before > 0 {
		fmt.Fprintf(&b, "Before it there %s\n\n", lookLikeErrors(r))
	}
	aiLines(&b, "The commands of this step:", r.Commands, 0)
	aiLines(&b, "The last lines until it failed, without the ones above:", r.End, 0)
	if k := e.Known; k != nil {
		fmt.Fprintf(&b, "The handbook knows this error: %s (%s)\nCause: %s\nFix: %s\n", k.Title, k.ID, k.Cause, k.Fix)
	}
	return strings.TrimSpace(b.String())
}

func aiError(b *strings.Builder, r cause.Report) {
	e := r.Error
	switch {
	case e.NoReason:
		fmt.Fprintf(b, "The log doesn't say why it failed. Only line %d says that it did:", e.Number)
	case r.Sure:
		fmt.Fprintf(b, "The first real error is in line %d:", e.Number)
	default:
		fmt.Fprintf(b, "Line %d is probably the first real error, but it isn't sure. Look at the other lines too:", e.Number)
	}
	aiLines(b, "", e.Around, e.Number)
	if e.File != "" {
		fmt.Fprintf(b, "In the code of the project: %s:%d\n", printable(e.File), e.FileLine)
	}
	if e.Count > 1 {
		fmt.Fprintf(b, "It is in this log %d times.\n", e.Count)
	}
	if e.File != "" || e.Count > 1 {
		b.WriteString("\n")
	}
}

func aiTests(b *strings.Builder, r cause.Report) {
	if len(r.Tests) == 0 {
		return
	}
	fmt.Fprintf(b, "What failed (%d):\n", len(r.Tests)+r.MoreTests)
	for _, t := range r.Tests {
		fmt.Fprintf(b, "- %s\n", t)
	}
	aiMore(b, r.MoreTests)
	b.WriteString("\n")
}

func aiOthers(b *strings.Builder, r cause.Report) {
	if len(r.Others) == 0 {
		return
	}
	b.WriteString("Other errors in the same step:\n")
	for _, o := range r.Others {
		times := ""
		if o.Count > 1 {
			times = fmt.Sprintf(" (%d times)", o.Count)
		}
		fmt.Fprintf(b, "%d: %s%s\n", o.Number, strings.TrimSpace(o.Text), times)
	}
	aiMore(b, r.MoreOthers)
	b.WriteString("\n")
}

func aiMore(b *strings.Builder, n int) {
	if n > 0 {
		fmt.Fprintf(b, "and %d more\n", n)
	}
}

// aiLines writes lines with their numbers, so that an AI can find them in the log again.
func aiLines(b *strings.Builder, title string, lines []cause.Line, main int) {
	if len(lines) == 0 {
		return
	}
	b.WriteString(title + "\n")
	for _, l := range lines {
		mark := ""
		if l.Number == main {
			mark = "> "
		}
		fmt.Fprintf(b, "%s%d: %s\n", mark, l.Number, l.Text)
	}
	b.WriteString("\n")
}

// jsonCause is the --json format of cause, and what the tool find_cause returns. Other tools
// depend on it: add fields freely, but don't rename or remove any.
type jsonCause struct {
	Kind     string     `json:"kind"` // like "github-actions" or "plain"
	Lines    int        `json:"lines"`
	Job      string     `json:"job"`      // "" if the log doesn't say it
	Step     string     `json:"step"`     // "" if the log has no steps
	Commands []jsonLine `json:"commands"` // of the step
	ExitCode *int       `json:"exitCode"` // null if the log doesn't say it
	Sure     bool       `json:"sure"`

	Cause  *jsonError `json:"cause"` // null if nothing failed
	Failed jsonFailed `json:"failed"`
	Others jsonOthers `json:"others"`
	After  []jsonLine `json:"after"`
	Before jsonBefore `json:"before"`
	End    []jsonLine `json:"end"` // the last lines until it failed, without the ones above
}

type jsonError struct {
	Line     int        `json:"line"`
	Text     string     `json:"text"`
	Count    int        `json:"count"`
	File     string     `json:"file"` // the place in the own code, or ""
	FileLine int        `json:"fileLine"`
	NoReason bool       `json:"noReason"` // the log only says that it failed, not why
	Around   []jsonLine `json:"around"`
	Known    *jsonKnown `json:"known"` // null if the handbook doesn't know it
}

type jsonKnown struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Cause string `json:"cause"`
	Fix   string `json:"fix"`
	Page  string `json:"page"`
}

// jsonFailed has the tests, or the checks, that failed.
type jsonFailed struct {
	Names []string `json:"names"`
	More  int      `json:"more"` // how many others there are
}

// jsonOthers has other errors of the same step.
type jsonOthers struct {
	Errors []jsonOther `json:"errors"`
	More   int         `json:"more"`
}

type jsonOther struct {
	jsonLine
	Count int `json:"count"`
}

type jsonBefore struct {
	Count int `json:"count"`
	First int `json:"first"` // 0 if there are none
}

func causeJSON(r cause.Report) jsonCause {
	lines := func(list []cause.Line) []jsonLine {
		out := []jsonLine{} // so that it prints [], not null
		for _, l := range list {
			out = append(out, jsonLine{l.Number, l.Text})
		}
		return out
	}
	out := jsonCause{Kind: r.Kind, Lines: r.Lines, Job: r.Job, Step: r.Step, Commands: lines(r.Commands), Sure: r.Sure,
		Failed: jsonFailed{append([]string{}, r.Tests...), r.MoreTests},
		Others: jsonOthers{[]jsonOther{}, r.MoreOthers},
		After:  lines(r.After), Before: jsonBefore{r.Before, r.First}, End: lines(r.End)}
	for _, o := range r.Others {
		out.Others.Errors = append(out.Others.Errors, jsonOther{jsonLine{o.Number, o.Text}, o.Count})
	}
	if r.ExitCode >= 0 {
		out.ExitCode = &r.ExitCode
	}
	if e := r.Error; e != nil {
		out.Cause = &jsonError{Line: e.Number, Text: e.Text, Count: e.Count, File: e.File, FileLine: e.FileLine, NoReason: e.NoReason, Around: lines(e.Around)}
		if k := e.Known; k != nil {
			out.Cause.Known = &jsonKnown{ID: k.ID, Title: k.Title, Cause: k.Cause, Fix: k.Fix, Page: website + "errors/" + k.ID + "/"}
		}
	}
	return out
}
