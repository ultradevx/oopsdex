package main

import (
	"encoding/xml"
	"slices"
	"strings"
	"time"

	"github.com/ultradevx/oopsdex/internal/news"
)

// feedLength is how many entries a feed has at most.
const feedLength = 30

// atomFeed is an Atom feed. Feed readers show it. We have two: news/feed.xml with the news, and
// feed.xml with the newest entries of the handbook.
type atomFeed struct {
	XMLName xml.Name    `xml:"http://www.w3.org/2005/Atom feed"`
	Title   string      `xml:"title"`
	ID      string      `xml:"id"`
	Updated string      `xml:"updated"`
	Author  atomAuthor  `xml:"author"`
	Links   []atomLink  `xml:"link"`
	Entries []atomEntry `xml:"entry"`
}

type atomAuthor struct {
	Name string `xml:"name"`
}

type atomLink struct {
	Rel  string `xml:"rel,attr,omitempty"`
	Type string `xml:"type,attr,omitempty"`
	Href string `xml:"href,attr"`
}

type atomEntry struct {
	Title   string   `xml:"title"`
	ID      string   `xml:"id"`
	Updated string   `xml:"updated"`
	Link    atomLink `xml:"link"`
	Summary string   `xml:"summary"`
}

// handbookFeed returns the newest entries of the handbook as an Atom feed, feed.xml. It is nil
// if we don't know when they were added.
func (s *site) handbookFeed() ([]byte, error) {
	feed := atomFeed{
		Title:  "Oopsdex: new security checks and errors",
		ID:     s.URL,
		Author: atomAuthor{Name: "Oopsdex"},
		Links: []atomLink{
			{Rel: "alternate", Type: "text/html", Href: s.URL},
			{Rel: "self", Type: "application/atom+xml", Href: s.URL + "feed.xml"},
		},
	}
	for _, e := range slices.Concat(s.Errors, s.Checks) {
		if e.Added.IsZero() {
			continue // it only got another name
		}
		kind := "Error"
		if e.IsCheck() {
			kind = "Security check"
		}
		page := s.URL + e.Path + "/"
		feed.Entries = append(feed.Entries, atomEntry{
			Title:   kind + ": " + e.Title,
			ID:      page,
			Updated: e.Added.UTC().Format(time.RFC3339),
			Link:    atomLink{Rel: "alternate", Type: "text/html", Href: page},
			Summary: strings.Join(e.Labels(), " / ") + ": " + e.Summary,
		})
	}
	if len(feed.Entries) == 0 {
		return nil, nil
	}
	slices.SortStableFunc(feed.Entries, func(a, b atomEntry) int { return strings.Compare(b.Updated, a.Updated) })
	feed.Entries = feed.Entries[:min(len(feed.Entries), feedLength)]
	feed.Updated = feed.Entries[0].Updated
	out, err := xml.MarshalIndent(feed, "", "  ")
	return append([]byte(xml.Header), out...), err
}

// newsFeed returns the newest news as an Atom feed: the same problems and new versions that
// the news page shows, newest first.
func (s *site) newsFeed(sum *news.Summary) ([]byte, error) {
	page := s.URL + "news/"
	feed := atomFeed{
		Title:   "Oopsdex news",
		ID:      page,
		Updated: s.News.Checked.UTC().Format(time.RFC3339),
		Author:  atomAuthor{Name: "Oopsdex"},
		Links: []atomLink{
			{Rel: "alternate", Type: "text/html", Href: page},
			{Rel: "self", Type: "application/atom+xml", Href: page + "feed.xml"},
		},
	}
	for _, problem := range sum.All {
		feed.Entries = append(feed.Entries, atomEntry{
			Title:   problem.Product + ": " + problem.Title,
			ID:      problem.Link() + "#" + problem.Product,
			Updated: problem.Day + "T00:00:00Z",
			Link:    atomLink{Rel: "alternate", Type: "text/html", Href: problem.Link()},
			Summary: "Security problem " + problem.ID + " in " + problem.Product + ".",
		})
	}
	for _, v := range sum.New {
		title, summary := v.Name+" "+v.Line.Name+" is out", ""
		if newest := v.Newest(); newest != "" {
			summary = "The newest one is " + newest + "."
		}
		feed.Entries = append(feed.Entries, atomEntry{
			Title:   title,
			ID:      page + "#" + strings.ToLower(v.Name+"-"+v.Line.Name),
			Updated: v.Line.Started + "T00:00:00Z",
			Link:    atomLink{Rel: "alternate", Type: "text/html", Href: page},
			Summary: summary,
		})
	}
	slices.SortStableFunc(feed.Entries, func(a, b atomEntry) int { return strings.Compare(b.Updated, a.Updated) })
	feed.Entries = feed.Entries[:min(len(feed.Entries), feedLength)]
	out, err := xml.MarshalIndent(feed, "", "  ")
	return append([]byte(xml.Header), out...), err
}
