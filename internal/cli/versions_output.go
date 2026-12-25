package cli

import (
	"cmp"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/ultradevx/oopsdex/internal/news"
	"github.com/ultradevx/oopsdex/internal/versions"
)

const newsPage = "https://ultradevx.github.io/oopsdex/news/"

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
	fmt.Fprintf(w, "\nVersions, compared with %s\n\n", newsPage)
	for _, v := range list {
		name, where := v.Product+" "+v.Number, printable(strings.Join(v.Where, ", "))
		switch {
		case v.System:
			fmt.Fprintf(w, "❔ %s came with your system, which can fix problems without a new number.\n   Keep the system up to date.\n", name)
		case !v.known:
			fmt.Fprintf(w, "❔ %s isn't in our list (%s)\n", name, where)
		case v.bad():
			fmt.Fprintf(w, "⚠️  %s\n   %s\n", v.title(), where)
			for i, p := range v.Problems {
				if i == 3 {
					fmt.Fprintf(w, "   - … and %d more\n", len(v.Problems)-i)
					break
				}
				severity := ""
				if p.Severity != "" {
					severity = " (" + p.Severity + ")"
				}
				fmt.Fprintf(w, "   - %s%s\n", printable(cmp.Or(p.Title, p.ID)), severity)
			}
			fmt.Fprintf(w, "   %s\n", v.fix())
		case v.Latest != "":
			fmt.Fprintf(w, "✅ %s has no problem that we know, but %s is out (%s)\n", name, v.Latest, where)
		case v.Update != "" && len(strings.Split(v.Number, ".")) < len(strings.Split(v.Update, ".")):
			fmt.Fprintf(w, "✅ %s still gets fixes. The newest one is %s (%s)\n", name, v.Update, where)
		default:
			fmt.Fprintf(w, "✅ %s has no problem that we know (%s)\n", name, where)
		}
	}
	if len(list) == 0 {
		fmt.Fprintln(w, "Found no version of a language or database. Oopsdex looks at installed programs,")
		fmt.Fprintln(w, "Docker files, and files like .nvmrc and .python-version.")
	}
	fmt.Fprintln(w, "\nThe news have the security problems of the last 30 days.")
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
