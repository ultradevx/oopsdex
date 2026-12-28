package main

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/ultradevx/oopsdex/internal/news"
)

func TestNews(t *testing.T) {
	s, files := buildSite(t)
	if page := string(files["news/index.html"]); !strings.Contains(page, "no news here") || files["news.json"] != nil || files["news/feed.xml"] != nil {
		t.Error("without -online, the page must say that it has no news")
	}
	if strings.Contains(string(files["index.html"]), "atom+xml") || strings.Contains(string(files["news/index.html"]), "atom+xml") {
		t.Error("without -online, no page may link to the feed")
	}

	problem := func(id, product, day, severity, title string, affected ...news.Range) news.Problem {
		return news.Problem{ID: "CVE-2026-" + id, Product: product, Day: day, Severity: severity, Title: title, Affected: affected}
	}
	before := func(version string) news.Range { return news.Range{To: version} }
	s.Today = "2026-12-20"
	s.News = &news.News{
		Checked: time.Date(2026, 12, 20, 11, 17, 0, 0, time.UTC),
		Problems: []news.Problem{
			problem("10001", "Redis", "2026-12-19", "high", "no fix", news.Range{To: "8.12.2", Last: true}),
			problem("10002", "PHP", "2026-12-17", "low", "small", before("8.5.14")),
			problem("10003", "PHP", "2026-12-15", "critical", "<img src=x onerror=alert(1)>", before("8.5.13")),
			problem("10005", "Django", "2026-12-16", "medium", "one", before("6.1.4")),
			problem("10006", "Django", "2026-12-16", "", "nothing is known about the versions"),
			problem("10007", "PHP", "2026-12-17", "critical", "only in an old version", news.Range{From: "5.0", To: "5.6"}),
			problem("10008", "Gone", "2026-12-17", "critical", "we removed this product"),
			problem("10004", "PHP", "2026-11-25", "critical", "earlier", before("8.5.9")),
		},
		Versions: map[string][]news.Line{
			"PHP": {
				{Name: "8.6", Started: "2026-12-01", Latest: "8.6.1", Updated: "2026-12-17", Ends: "2030-12-31"},
				{Name: "8.5", Started: "2025-11-20", Latest: "8.5.14", Updated: "2026-12-17", Ends: "2027-01-31"},
				{Name: "8.0", Started: "2020-11-26", Latest: "8.0.30", Updated: "2023-08-03", Ends: "2023-11-26"},
			},
			"Redis":  {{Name: "8.12", Started: "2026-01-22", Latest: "8.12.2", Updated: "2026-12-01"}},
			"Django": {{Name: "6.1", Started: "2026-08-05", Latest: "6.1.4", Updated: "2026-12-02"}},
			"Ruby":   {{Name: "4.1", Started: "2026-12-19", Latest: "4.1.0", Updated: "2026-12-19"}},
		},
	}
	files, err := s.build()
	if err != nil {
		t.Fatal(err)
	}
	_, page, _ := strings.Cut(string(files["news/index.html"]), `<main id="main">`)
	page, _, _ = strings.Cut(page, "</main>")
	checkTags(t, "news/", strings.ReplaceAll(page, " hidden>", ">"))
	rest := page
	for _, want := range []string{ // in this order
		"Update now", "PHP fixes 2 security problems", "17 December. Update to 8.5.14.", "&lt;img src=x", "CVE-2026-10003</small>", "CVERecord?id=CVE-2026-10002",
		"Redis: 1 security problem, no fix yet", "19 December. It is also in the newest version, 8.12.2.",
		"Support ends soon", "PHP 8.5", "31 January 2027",
		"New versions", "Ruby 4.1 is out", "19 December</small>", "PHP 8.6 is out", "1 December. The newest one is 8.6.1",
		"All security problems", `<option value="Django">Django (2)</option>`, "6 security problems", // each one, the newest first
		"no fix", "CVE-2026-10001", "No fix yet", "small", "CVE-2026-10002", "one", "CVE-2026-10005", "Update to 6.1.4", `data-severity="unknown"`, "CVE-2026-10006",
		`data-severity="critical"`, "CVE-2026-10003", "earlier", "CVE-2026-10004", "25 November", "Update to 8.5.14",
		"Current versions", "8.6.1", "until 31 December 2030", "20 December at 11:17 UTC",
	} {
		_, after, ok := strings.Cut(rest, want)
		if !ok {
			t.Fatalf("the page has no %q, or not in this place", want)
		}
		rest = after
	}
	for _, not := range []string{"<img", "8.0.30", "only in an old version", "we removed this product"} {
		if strings.Contains(page, not) {
			t.Errorf("the page has %q", not)
		}
	}

	if !strings.Contains(string(files["news/index.html"]), `<link rel="alternate" type="application/atom+xml"`) {
		t.Error("the news page doesn't link to its feed")
	}
	if strings.Contains(string(files["index.html"]), "atom+xml") {
		t.Error("only the news page links to the feed")
	}
	feed := readFeed(t, files["news/feed.xml"])
	checkFeed(t, feed)
	if feed.Entries[0].Title != "Redis: no fix" {
		t.Errorf("the newest entry of the feed is %q", feed.Entries[0].Title)
	}

	var saved news.News
	if err := json.Unmarshal(files["news.json"], &saved); err != nil || len(saved.Problems) != len(s.News.Problems) || !saved.Checked.Equal(s.News.Checked) {
		t.Errorf("news.json isn't complete: %v", err)
	}

	// Many more problems: the feed has only its newest feedLength entries.
	day := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	for i := range 40 {
		s.News.Problems = append(s.News.Problems, problem(fmt.Sprintf("2%04d", i), "PHP", day.AddDate(0, 0, i).Format(time.DateOnly), "low", "small", before("8.5.14")))
	}
	more, err := s.build()
	if err != nil {
		t.Fatal(err)
	}
	long := readFeed(t, more["news/feed.xml"])
	checkFeed(t, long)
	if len(long.Entries) != 30 {
		t.Errorf("the feed has %d entries, want 30", len(long.Entries))
	}
}

// testFeed is the Atom feed as the test reads it.
type testFeed struct {
	Updated string `xml:"updated"`
	Entries []struct {
		Title   string `xml:"title"`
		ID      string `xml:"id"`
		Updated string `xml:"updated"`
	} `xml:"entry"`
}

// readFeed reads an Atom feed and fails the test if it has no entries.
func readFeed(t *testing.T, data []byte) testFeed {
	t.Helper()
	var feed testFeed
	if err := xml.Unmarshal(data, &feed); err != nil || len(feed.Entries) == 0 {
		t.Fatalf("news/feed.xml isn't an Atom feed with entries: %v", err)
	}
	return feed
}

// checkFeed checks the times, the ids, the order (newest first) and the number of entries.
func checkFeed(t *testing.T, feed testFeed) {
	t.Helper()
	if _, err := time.Parse(time.RFC3339, feed.Updated); err != nil {
		t.Errorf("the feed has no valid updated time: %v", err)
	}
	var previous time.Time
	for i, e := range feed.Entries {
		updated, err := time.Parse(time.RFC3339, e.Updated)
		if err != nil || e.ID == "" || e.Title == "" {
			t.Errorf("entry %d (%q) has no id, title or valid updated time: %v", i, e.Title, err)
		}
		if i > 0 && updated.After(previous) {
			t.Errorf("entry %d (%q) is newer than the entry before it: the feed must be newest first", i, e.Title)
		}
		previous = updated
	}
}
