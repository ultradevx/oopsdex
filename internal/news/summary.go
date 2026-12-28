package news

import (
	"cmp"
	"slices"
	"strings"
	"time"
)

const (
	urgentDays = 14 // for how long a serious problem is under "Update now"
	newDays    = 45 // for how long a version is new
	endingDays = 90 // how long before its end a version is under "Support ends soon"
	mostRows   = 10 // in the lists of versions
	mostInARow = 5  // the problems of one product under "Update now"
)

// Summary are the news, sorted for people.
type Summary struct {
	Urgent      []Group
	All         []Listed // every problem, the newest day first, and the worst ones of a day first
	New, Ending []Version
	Current     []Current
}

// Listed is a problem in the list of all problems.
type Listed struct {
	Problem
	Logo   string
	Advice Advice
}

// Do says what to do about it, like "Update to 8.6.1 or 8.5.14". It is empty if we don't know.
func (l Listed) Do() string {
	switch {
	case len(l.Advice.Update) > 0:
		return "Update to " + list(l.Advice.Update, "or")
	case len(l.Advice.Open) > 0:
		return "No fix yet"
	}
	return ""
}

// Count is how many problems a product has.
type Count struct {
	Name     string
	Problems int
}

// Counts are the products with problems, from A to Z.
func (s *Summary) Counts() []Count {
	numbers := map[string]int{}
	for _, l := range s.All {
		numbers[l.Product]++
	}
	var out []Count
	for name, n := range numbers {
		out = append(out, Count{name, n})
	}
	slices.SortFunc(out, func(a, b Count) int { return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return out
}

// Version is one line of versions, like PHP 8.5.
type Version struct {
	Name, Logo string
	Line       Line
}

// Current are all supported versions of one product.
type Current struct {
	Name, Logo string
	Lines      []Line
}

// Sum sorts the news for this day.
func (n *News) Sum(today string) (*Summary, error) {
	now, err := time.Parse(time.DateOnly, today)
	if err != nil {
		return nil, err
	}
	day := func(days int) string { return now.AddDate(0, 0, days).Format(time.DateOnly) }
	page := &Summary{}

	serious := map[string]bool{} // products with a critical or high problem in the last days
	for _, p := range n.Problems {
		if p.Day >= day(-urgentDays) && p.Serious() {
			serious[p.Product] = true
		}
	}
	for _, p := range n.Problems {
		product := ByName(p.Product)
		advice, ok := n.Advise(p, today)
		if product == nil || !ok {
			continue
		}
		page.All = append(page.All, Listed{p, product.Logo, advice})
		if !serious[p.Product] || p.Day < day(-urgentDays) {
			continue
		}
		i := slices.IndexFunc(page.Urgent, func(g Group) bool { return g.Name == p.Product })
		if i < 0 {
			i = len(page.Urgent)
			page.Urgent = append(page.Urgent, Group{Name: p.Product, Logo: product.Logo, Day: p.Day})
		}
		page.Urgent[i].Add(p, advice)
	}
	slices.SortStableFunc(page.Urgent, Worse)
	slices.SortStableFunc(page.All, func(a, b Listed) int {
		return cmp.Or(cmp.Compare(b.Day, a.Day), bySeverity(a.Severity, b.Severity))
	})

	for _, p := range Products {
		c := Current{Name: p.Name, Logo: p.Logo}
		for _, l := range n.Versions[p.Name] {
			if l.Started >= day(-newDays) && l.Started <= today {
				page.New = append(page.New, Version{p.Name, p.Logo, l})
			}
			if !l.Supported(today) {
				continue
			}
			if l.Ends != "" && l.Ends <= day(endingDays) {
				page.Ending = append(page.Ending, Version{p.Name, p.Logo, l})
			}
			c.Lines = append(c.Lines, l)
		}
		if c.Lines != nil {
			page.Current = append(page.Current, c)
		}
	}
	slices.SortStableFunc(page.New, func(a, b Version) int { return cmp.Compare(b.Line.Started, a.Line.Started) })
	slices.SortStableFunc(page.Ending, func(a, b Version) int { return cmp.Compare(a.Line.Ends, b.Line.Ends) })
	page.New = page.New[:min(len(page.New), mostRows)]
	page.Ending = page.Ending[:min(len(page.Ending), mostRows)]
	slices.SortStableFunc(page.Current, func(a, b Current) int { return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return page, nil
}

// Logos are the logos of the list of all problems, each one once.
func (s *Summary) Logos() []string {
	var out []string
	for _, l := range s.All {
		out = append(out, l.Logo)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// Newest is its newest version, if that isn't the first one.
func (v Version) Newest() string {
	if v.Line.Latest == v.Line.Name || v.Line.Latest == v.Line.Name+".0" {
		return ""
	}
	return v.Line.Latest
}

// Shown are the worst problems, and More is how many are left.
func (g Group) Shown() []Problem { return g.Problems[:min(len(g.Problems), mostInARow)] }
func (g Group) More() int        { return len(g.Problems) - len(g.Shown()) }
