package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/news"
)

func TestUpdates(t *testing.T) {
	s, files := buildSite(t)
	if len(s.Updates) == 0 {
		t.Fatal("there are no updates")
	}
	for _, u := range s.Updates {
		if u.Intro == "" || u.Silent == "" || u.Apps == "" {
			t.Errorf("%s needs its texts in updateTexts", u.Path)
		}
		page := string(files[u.Path+"index.html"])
		_, main, _ := strings.Cut(page, `<main id="main">`)
		main, _, _ = strings.Cut(main, "</main>")
		checkTags(t, u.Path, main)
		for _, c := range u.Changes {
			for _, want := range []string{`<li><a href="#` + c.Name() + `">`, `<section class="wide text change" id="` + c.Name() + `">`, "labs/evidence/" + c.ID + ".md"} {
				if !strings.Contains(page, want) {
					t.Errorf("%s has no %s", u.Path, want)
				}
			}
			if strings.Count(main, c.Proof.Hit().With[0]+", the same code") == 0 {
				t.Errorf("%s doesn't show what the test of %s showed", u.Path, c.Name())
			}
		}
		if !strings.Contains(string(files["search.json"]), `"id":"`+strings.TrimSuffix(u.Path, "/")+`"`) {
			t.Errorf("the search doesn't know %s", u.Path)
		}
	}
	if !json.Valid(files["search.json"]) {
		t.Error("search.json is broken")
	}

	// People find it from the errors of Laravel, in every language, and from the news.
	for _, name := range []string{"errors/index.html", "ar/errors/index.html", "errors/php/laravel/missing-app-key/index.html"} {
		if !strings.Contains(string(files[name]), `updates/laravel-13/">`) {
			t.Errorf("%s has no link to the page about Laravel 13", name)
		}
	}
	for _, name := range []string{"errors/index.html", "errors/js/tailwind/unknown-utility/index.html"} {
		if !strings.Contains(string(files[name]), `updates/tailwind-4/">`) {
			t.Errorf("%s has no link to the page about Tailwind CSS 4", name)
		}
	}
	for _, name := range []string{"errors/index.html", "errors/js/nextjs/use-search-params/index.html"} {
		if !strings.Contains(string(files[name]), `updates/nextjs-16/">`) {
			t.Errorf("%s has no link to the page about Next.js 16", name)
		}
	}
	for _, name := range []string{"errors/php/undefined-variable/index.html", "security/index.html"} {
		if strings.Contains(string(files[name]), "updates/laravel-13/") {
			t.Errorf("%s has a link to the page about Laravel 13", name)
		}
	}
	found := news.News{Versions: map[string][]news.Line{
		"Laravel": {{Name: "13", Started: "2026-03-17", Latest: "13.50.0", Updated: "2026-12-17", Ends: "2028-03-17"}}}}
	sum, err := found.Sum("2026-12-30")
	if err != nil {
		t.Fatal(err)
	}
	page, err := render("news.html", page{Site: s, Language: s.languages[0], Path: "news/", Root: "../", Home: "../", News: &newsPage{sum, ""}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(page), `<a href="../updates/laravel-13/">What changes in Laravel 13 without an error</a>`) {
		t.Error("the news have no link to the page about Laravel 13")
	}
	for _, u := range s.Updates {
		if !strings.Contains(string(page), `<a href="../`+u.Path+`">Updating to `+u.New+"</a>") {
			t.Errorf("the news don't list the page about %s", u.New)
		}
		if logo(u.Logo()) == logo("other") {
			t.Errorf("%s has no logo %s.svg", u.New, u.Logo())
		}
	}
}
