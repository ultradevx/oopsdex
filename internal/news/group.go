package news

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// Group are security problems of one product.
type Group struct {
	Name     string
	Logo     string
	Day      string // of the newest one
	Severity string // of the worst one
	Problems []Problem
	Advice   Advice
	Unclear  bool // for some problems, we don't know what to do
}

var severities = []string{"critical", "high", "medium", "low", ""}

func bySeverity(a, b string) int {
	return cmp.Compare(slices.Index(severities, a), slices.Index(severities, b))
}

// Serious says whether people should update soon.
func (p Problem) Serious() bool { return p.Severity == "critical" || p.Severity == "high" }

// Add adds a problem, and what Advise says about it. The worst ones come first.
func (g *Group) Add(p Problem, a Advice) {
	g.Name, g.Day = p.Product, max(g.Day, p.Day)
	g.Problems = append(g.Problems, p)
	slices.SortStableFunc(g.Problems, func(a, b Problem) int { return bySeverity(a.Severity, b.Severity) })
	g.Severity = g.Problems[0].Severity
	g.Advice.Join(a)
	g.Unclear = g.Unclear || len(a.Open)+len(a.Update) == 0
}

// Worse sorts groups: the most serious first, and then the newest.
func Worse(a, b Group) int {
	return cmp.Or(bySeverity(a.Severity, b.Severity), cmp.Compare(b.Day, a.Day))
}

// Title is like "PHP fixes 15 security problems".
func (g Group) Title() string {
	what := fmt.Sprintf("%d security problems", len(g.Problems))
	if len(g.Problems) == 1 {
		what = "1 security problem"
	}
	switch {
	case g.Unclear || len(g.Advice.Open) > 0 && len(g.Advice.Update) > 0:
		return g.Name + ": " + what
	case len(g.Advice.Open) > 0:
		return g.Name + ": " + what + ", no fix yet"
	}
	return g.Name + " fixes " + what
}

// Do says what to do, like "Update to 8.6.1 or 8.5.14."
func (g Group) Do() string {
	var out []string
	if len(g.Advice.Update) > 0 {
		out = append(out, "Update to "+list(g.Advice.Update, "or")+".")
	}
	if len(g.Advice.Open) > 0 {
		if out == nil {
			out = append(out, "It is also in the newest version, "+g.Advice.Open[0]+".")
		} else {
			out = append(out, "Some have no fix yet.")
		}
	}
	return strings.Join(out, " ")
}

// list writes "a, b or c".
func list(words []string, last string) string {
	n := len(words) - 1
	if n <= 0 {
		return strings.Join(words, "")
	}
	return strings.Join(words[:n], ", ") + " " + last + " " + words[n]
}
