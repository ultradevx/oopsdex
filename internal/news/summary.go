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
	mostInARow = 12 // the problems of one product
)

// Summary are the news, sorted for people.
type Summary struct {
	Urgent, Fixes []Group
	New, Ending   []Version
	Current       []Current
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
		// A product is once under "Update now", and below that once for each day.
		list, urgent := &page.Fixes, serious[p.Product] && p.Day >= day(-urgentDays)
		if urgent {
			list = &page.Urgent
		}
		i := slices.IndexFunc(*list, func(f Group) bool { return f.Name == p.Product && (urgent || f.Day == p.Day) })
		if i < 0 {
			i = len(*list)
			*list = append(*list, Group{Name: p.Product, Logo: product.Logo, Day: p.Day})
		}
		(*list)[i].Add(p, advice)
	}
	slices.SortStableFunc(page.Urgent, Worse)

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
