package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ultradevx/oopsdex/internal/news"
)

func TestNews(t *testing.T) {
	s, files := buildSite(t)
	if page := string(files["news/index.html"]); !strings.Contains(page, "no news here") || files["news.json"] != nil {
		t.Error("without -online, the page must say that it has no news")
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
	checkTags(t, "news/", page)
	rest := page
	for _, want := range []string{ // in this order
		"Update now", "PHP fixes 2 security problems", "17 December. Update to 8.5.14.", "&lt;img src=x", "CVERecord?id=CVE-2026-10002",
		"Redis: 1 security problem, no fix yet", "19 December. It is also in the newest version, 8.12.2.",
		"Support ends soon", "PHP 8.5", "31 January 2027",
		"New versions", "Ruby 4.1 is out", "19 December</small>", "PHP 8.6 is out", "1 December. The newest one is 8.6.1",
		"Other security fixes", "Django: 2 security problems", "PHP fixes 1 security problem", "25 November. Update to 8.5.14.",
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

	var saved news.News
	if err := json.Unmarshal(files["news.json"], &saved); err != nil || len(saved.Problems) != len(s.News.Problems) || !saved.Checked.Equal(s.News.Checked) {
		t.Errorf("news.json isn't complete: %v", err)
	}
}

func TestRemember(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "memory")
	for want, n := range map[string]*news.News{`[]`: {}, `["one"]`: {Messages: []string{"one"}, Told: map[string]string{"new PHP 8.6": "2026-12-17"}}} {
		if err := remember(folder, n); err != nil {
			t.Fatal(err)
		}
		messages, _ := os.ReadFile(filepath.Join(folder, "messages.json"))
		all, _ := os.ReadFile(filepath.Join(folder, "news.json"))
		var last news.News
		if err := json.Unmarshal(all, &last); err != nil || string(messages) != want || len(last.Told) != len(n.Told) || last.Messages != nil {
			t.Errorf("got %s and %s, %v", messages, all, err)
		}
	}
}
