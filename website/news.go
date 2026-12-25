package main

import (
	"fmt"
	"os"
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

// newsPage is what the page news/ shows.
type newsPage struct {
	*news.Summary
	Checked string // like "25 December at 11:17 UTC"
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
