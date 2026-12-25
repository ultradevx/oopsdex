package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/ultradevx/oopsdex/internal/news"
)

// lastNews is where the news of the last build are. The next one continues from there.
const lastNews = "https://ultradevx.github.io/oopsdex/news.json"

func (s *site) addNews() error {
	found, warnings, err := news.Find(lastNews, time.Now())
	for _, w := range warnings {
		fmt.Fprintln(os.Stderr, "Warning: the news are not complete:", w)
	}
	s.News, s.Today = found, time.Now().UTC().Format(time.DateOnly)
	return err
}

const (
	urgentDays = 14 // for how long a serious problem is under "Update now"
	newDays    = 45 // for how long a version is new
	endingDays = 90 // how long before its end a version is under "Support ends soon"
	mostRows   = 10 // in the lists of versions
	mostInARow = 12 // the problems of one product
)

// newsPage is what the page news/ shows.
type newsPage struct {
	Checked       string // like "25 December at 11:17 UTC"
	Urgent, Fixes []fixes
	New, Ending   []version
	Current       []current
}

// fixes are the security problems of one product.
type fixes struct {
	Name, Logo string
	Day        string // of the newest one
	Severity   string // of the worst one
	Problems   []news.Problem
	Advice     news.Advice
	Unclear    bool // for some problems, we don't know what to do
}

// version is one line of versions, like PHP 8.5.
type version struct {
	Name, Logo string
	Line       news.Line
}

// current are all supported versions of one product.
type current struct {
	Name, Logo string
	Lines      []news.Line
}

var severities = []string{"critical", "high", "medium", "low", ""}

func worst(a, b string) string {
	return severities[min(slices.Index(severities, a), slices.Index(severities, b))]
}

func newNewsPage(n *news.News, today string) (*newsPage, error) {
	now, err := time.Parse(time.DateOnly, today)
	if err != nil {
		return nil, err
	}
	day := func(days int) string { return now.AddDate(0, 0, days).Format(time.DateOnly) }
	page := &newsPage{Checked: n.Checked.UTC().Format("2 January at 15:04 UTC")}

	serious := map[string]bool{} // products with a critical or high problem in the last days
	for _, p := range n.Problems {
		if p.Day >= day(-urgentDays) && (p.Severity == "critical" || p.Severity == "high") {
			serious[p.Product] = true
		}
	}
	for _, p := range n.Problems {
		product := news.ByName(p.Product)
		advice, ok := n.Advise(p, today)
		if product == nil || !ok {
			continue
		}
		// A product is once under "Update now", and below that once for each day.
		list, urgent := &page.Fixes, serious[p.Product] && p.Day >= day(-urgentDays)
		if urgent {
			list = &page.Urgent
		}
		i := slices.IndexFunc(*list, func(f fixes) bool { return f.Name == p.Product && (urgent || f.Day == p.Day) })
		if i < 0 {
			i = len(*list)
			*list = append(*list, fixes{Name: p.Product, Logo: product.Logo, Day: p.Day})
		}
		f := &(*list)[i]
		f.Severity = worst(f.Severity, p.Severity)
		f.Problems = append(f.Problems, p)
		f.Advice.Join(advice)
		f.Unclear = f.Unclear || len(advice.Open)+len(advice.Update) == 0
	}
	for _, list := range [][]fixes{page.Urgent, page.Fixes} {
		for _, f := range list {
			slices.SortStableFunc(f.Problems, func(a, b news.Problem) int {
				return cmp.Compare(slices.Index(severities, a.Severity), slices.Index(severities, b.Severity))
			})
		}
	}
	slices.SortStableFunc(page.Urgent, func(a, b fixes) int {
		return cmp.Or(cmp.Compare(slices.Index(severities, a.Severity), slices.Index(severities, b.Severity)), cmp.Compare(b.Day, a.Day))
	})

	for _, p := range news.Products {
		c := current{Name: p.Name, Logo: p.Logo}
		for _, l := range n.Versions[p.Name] {
			if l.Started >= day(-newDays) && l.Started <= today {
				page.New = append(page.New, version{p.Name, p.Logo, l})
			}
			if !l.Supported(today) {
				continue
			}
			if l.Ends != "" && l.Ends <= day(endingDays) {
				page.Ending = append(page.Ending, version{p.Name, p.Logo, l})
			}
			c.Lines = append(c.Lines, l)
		}
		if c.Lines != nil {
			page.Current = append(page.Current, c)
		}
	}
	slices.SortStableFunc(page.New, func(a, b version) int { return cmp.Compare(b.Line.Started, a.Line.Started) })
	slices.SortStableFunc(page.Ending, func(a, b version) int { return cmp.Compare(a.Line.Ends, b.Line.Ends) })
	page.New = page.New[:min(len(page.New), mostRows)]
	page.Ending = page.Ending[:min(len(page.Ending), mostRows)]
	slices.SortStableFunc(page.Current, func(a, b current) int { return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return page, nil
}

// Newest is its newest version, if that isn't the first one.
func (v version) Newest() string {
	if v.Line.Latest == v.Line.Name || v.Line.Latest == v.Line.Name+".0" {
		return ""
	}
	return v.Line.Latest
}

// Title is like "PHP fixes 15 security problems".
func (f fixes) Title() string {
	what := fmt.Sprintf("%d security problems", len(f.Problems))
	if len(f.Problems) == 1 {
		what = "1 security problem"
	}
	switch {
	case f.Unclear || len(f.Advice.Open) > 0 && len(f.Advice.Update) > 0:
		return f.Name + ": " + what
	case len(f.Advice.Open) > 0:
		return f.Name + ": " + what + ", no fix yet"
	}
	return f.Name + " fixes " + what
}

// Do says what to do, like "Update to 8.6.1 or 8.5.14."
func (f fixes) Do() string {
	var out []string
	if len(f.Advice.Update) > 0 {
		out = append(out, "Update to "+either(f.Advice.Update)+".")
	}
	if len(f.Advice.Open) > 0 {
		if out == nil {
			out = append(out, "It is also in the newest version, "+f.Advice.Open[0]+".")
		} else {
			out = append(out, "Some have no fix yet.")
		}
	}
	return strings.Join(out, " ")
}

// Shown are the worst problems, and More is how many are left.
func (f fixes) Shown() []news.Problem { return f.Problems[:min(len(f.Problems), mostInARow)] }
func (f fixes) More() int             { return len(f.Problems) - len(f.Shown()) }

func either(versions []string) string {
	last := len(versions) - 1
	if last == 0 {
		return versions[0]
	}
	return strings.Join(versions[:last], ", ") + " or " + versions[last]
}

// date writes 2026-12-17 as "17 December". The year is only there if it's a different one
// than in from.
func date(day, from string) string {
	t, err := time.Parse(time.DateOnly, day)
	if err != nil {
		return day
	}
	if len(from) >= 4 && day[:4] == from[:4] {
		return t.Format("2 January")
	}
	return t.Format("2 January 2006")
}
