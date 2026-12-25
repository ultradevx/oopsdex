package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/ultradevx/oopsdex/internal/news"
)

const published = "https://ultradevx.github.io/oopsdex/news.json"

// memory is a folder that website.yml keeps for the next build. The next search continues from
// its news.json, and discord.sh posts its messages.json. The news.json on the website isn't
// enough: GitHub Pages can show an old one for some minutes, and then we'd post things twice.
var memory = filepath.Join("website", "memory")

func (s *site) addNews() error {
	last, err := os.ReadFile(filepath.Join(memory, "news.json"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	found, warnings, err := news.Find(last, published, time.Now())
	for _, w := range warnings {
		fmt.Fprintln(os.Stderr, "Warning: the news are not complete:", w)
	}
	if err != nil {
		return err
	}
	s.News, s.Today = found, time.Now().UTC().Format(time.DateOnly)
	return remember(memory, found)
}

func remember(folder string, n *news.News) error {
	all, err := json.Marshal(n)
	if err != nil {
		return err
	}
	messages, err := json.Marshal(append([]string{}, n.Messages...)) // [] and not null
	if err != nil {
		return err
	}
	return errors.Join(os.MkdirAll(folder, 0o755),
		os.WriteFile(filepath.Join(folder, "news.json"), all, 0o644),
		os.WriteFile(filepath.Join(folder, "messages.json"), messages, 0o644))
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
	news.Group
	Logo string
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

func newNewsPage(n *news.News, today string) (*newsPage, error) {
	now, err := time.Parse(time.DateOnly, today)
	if err != nil {
		return nil, err
	}
	day := func(days int) string { return now.AddDate(0, 0, days).Format(time.DateOnly) }
	page := &newsPage{Checked: n.Checked.UTC().Format("2 January at 15:04 UTC")}

	serious := map[string]bool{} // products with a critical or high problem in the last days
	for _, p := range n.Problems {
		if p.Day >= day(-urgentDays) && p.Serious() {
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
			*list = append(*list, fixes{news.Group{Name: p.Product, Day: p.Day}, product.Logo})
		}
		(*list)[i].Add(p, advice)
	}
	slices.SortStableFunc(page.Urgent, func(a, b fixes) int { return news.Worse(a.Group, b.Group) })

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

// Shown are the worst problems, and More is how many are left.
func (f fixes) Shown() []news.Problem { return f.Problems[:min(len(f.Problems), mostInARow)] }
func (f fixes) More() int             { return len(f.Problems) - len(f.Shown()) }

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
