package cli

import (
	"cmp"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/ultradevx/oopsdex/internal/dashboard"
	"github.com/ultradevx/oopsdex/internal/news"
	"github.com/ultradevx/oopsdex/internal/versions"
)

const newsPage = "https://oopsdex.com/news/"

// comparedVersion is a version of the project, and what the news say about it.
type comparedVersion struct {
	versions.Version
	news.Compared
	known bool
}

// bad says whether somebody should do something about it.
func (v comparedVersion) bad() bool {
	return v.known && !v.System && (len(v.Problems) > 0 || v.Ended)
}

func compareVersions(list []versions.Version, n *news.News, now time.Time) (out []comparedVersion) {
	for _, v := range list {
		c, known := n.Compare(v.Product, v.Number, now.UTC().Format(time.DateOnly))
		slices.SortStableFunc(c.Problems, func(a, b news.Problem) int { return cmp.Compare(rank(a), rank(b)) })
		out = append(out, comparedVersion{v, c, known})
	}
	// What needs an update comes first.
	slices.SortStableFunc(out, func(a, b comparedVersion) int {
		if a.bad() == b.bad() {
			return 0
		} else if a.bad() {
			return -1
		}
		return 1
	})
	return out
}

func rank(p news.Problem) int {
	if i := slices.Index([]string{"critical", "high", "medium", "low"}, p.Severity); i >= 0 {
		return i
	}
	return 4
}

// title is like "PHP 8.4.20 has 15 known security problems".
func (v comparedVersion) title() string {
	name := v.Product + " " + v.Number
	if len(v.Problems) == 0 {
		return name + " gets no security fixes any more"
	}
	title := name + " has " + plural(len(v.Problems), "known security problem")
	if v.Ended {
		title += ", and gets no fixes any more"
	}
	return title
}

func (v comparedVersion) fix() string {
	if v.Update == "" {
		return "There is no fixed version yet. Look at " + newsPage
	}
	return "Update to " + v.Update + "."
}

func printVersions(w io.Writer, list []comparedVersion) {
	fmt.Fprint(w, "\n\n")
	dashboard.Title(w, dashboard.Calm, "Versions, compared with "+newsPage)
	var fine []dashboard.Row
	for _, v := range list {
		name, where := v.Product+" "+v.Number, printable(strings.Join(v.Where, ", "))
		row := dashboard.Row{Name: name, Notes: []string{where}}
		switch {
		case v.System:
			row.State, row.Text, row.Notes = dashboard.Unknown, "came with your system, which can fix problems without a new number. Keep the system up to date.", nil
		case !v.known:
			row.State, row.Text = dashboard.Unknown, "isn't in our list"
		case v.bad():
			fmt.Fprintln(w)
			printBadVersion(w, v, where)
			continue
		case v.Latest != "":
			row.Text = "has no problem that we know, but " + v.Latest + " is out"
		case v.Update != "" && len(strings.Split(v.Number, ".")) < len(strings.Split(v.Update, ".")):
			row.Text = "still gets fixes. The newest one is " + v.Update
		default:
			row.Text = "has no problem that we know"
		}
		fine = append(fine, row)
	}
	if len(fine) > 0 {
		fmt.Fprintln(w)
		dashboard.Rows(w, fine)
	}
	if len(list) == 0 {
		dashboard.Note(w, "Found no version of a language or database. Oopsdex looks at installed programs, Docker files, and files like .nvmrc and .python-version.")
	}
	fmt.Fprintln(w)
	dashboard.Dim(w, "The news have the security problems of the last 30 days.")
}

func printBadVersion(w io.Writer, v comparedVersion, where string) {
	dashboard.Title(w, dashboard.Bad, v.title())
	dashboard.Note(w, where)
	fmt.Fprintln(w)
	var facts []dashboard.Fact
	for i, p := range v.Problems {
		if i == 3 {
			facts = append(facts, dashboard.Fact{Text: fmt.Sprintf("… and %d more", len(v.Problems)-i)})
			break
		}
		facts = append(facts, dashboard.Fact{Name: p.Severity, Text: printable(cmp.Or(p.Title, p.ID)), Dot: severityDot(p.Severity)})
	}
	if len(facts) > 0 {
		dashboard.Facts(w, facts)
		fmt.Fprintln(w)
	}
	dashboard.Part(w, "Fix", v.fix())
}

// severityDot is the color for how bad a known problem is.
func severityDot(severity string) dashboard.Dot {
	switch severity {
	case "critical", "high":
		return dashboard.Bad
	case "medium":
		return dashboard.Careful
	}
	return dashboard.Calm
}

// versionsJSON turns them into the format of check. A version has no line of code.
func versionsJSON(list []comparedVersion) (out []jsonProblem) {
	for _, v := range list {
		if !v.bad() {
			continue
		}
		p := jsonProblem{File: strings.Join(v.Where, ", "), Text: v.Product + " " + v.Number, ID: "versions/" + strings.ToLower(v.Product),
			Title: v.title(), Risk: "An attacker can use a known problem that newer versions don't have.", Fix: v.fix()}
		if len(v.Problems) == 0 {
			p.Risk = "The next security problem in it stays open, because nobody fixes it."
		}
		for _, problem := range v.Problems {
			p.Links = append(p.Links, problem.Link())
		}
		out = append(out, p)
	}
	return out
}
