package main

import (
	"fmt"
	"html/template"
	"regexp"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

// updatePage is the page of one update, like updates/laravel-13/, with everything that changes
// without an error.
type updatePage struct {
	Path     string // like "updates/laravel-13/"
	Folder   string // of the errors about the same framework, like "php/laravel"
	Old, New string // like "Laravel 12"
	Changes  []change
	updateText
}

// updateText is what only fits this update: how somebody sees that there is no error, and what an
// updated app is.
type updateText struct {
	Intro  string // the first part of the description
	Silent string // what our tests looked at
	Apps   template.HTML
}

var updateTexts = map[string]updateText{
	"updates/laravel-13/": {
		Intro:  "Your app starts and the log is empty",
		Silent: "there was no error in the log",
		Apps: "<strong>An updated app</strong> has the new version, but still its own files in <code>config/</code>. " +
			"Many people also copy the new config files from a new project. That can change more, so we tried both.",
	},
	"updates/tailwind-4/": {
		Intro:  "The CSS builds and you see no error",
		Silent: "the build showed no error",
		Apps: "<strong>An updated app</strong> was updated by hand, and still loads its old <code>tailwind.config.js</code> with <code>@config</code>. " +
			"<strong>With the new config files</strong> means that the official upgrade tool did the update: it moves your settings to the CSS file, " +
			"and also changes many classes. <strong>A new app</strong> began with Tailwind CSS 4, and got HTML from an older project or tutorial.",
	},
	"updates/nextjs-16/": {
		Intro:  "The build passes and the server shows no error",
		Silent: "the build and the server showed no error",
		Apps: "<strong>An updated app</strong> was updated by hand, with <code>npm install next@latest</code>. " +
			"<strong>With the new config files</strong> means that the official tool did the update, with its two parts <code>upgrade</code> and <code>next-async-request-api</code>. " +
			"<strong>A new app</strong> began with Next.js 16, and got code from an older project or tutorial.",
	},
}

// Logo is the file in website/logos, without .svg, like "laravel".
func (u updatePage) Logo() string { return u.Folder[strings.LastIndex(u.Folder, "/")+1:] }

// Product is the name of the framework, like "Laravel".
func (p updatePage) Product() string {
	return handbook.FolderName(p.Folder[strings.LastIndex(p.Folder, "/")+1:])
}

// Errors is where the list has the errors of this framework.
func (p updatePage) Errors() string { return "errors/#" + p.Folder }

// Guide is the official upgrade guide: the first link of the first change, without its part.
func (p updatePage) Guide() string {
	guide, _, _ := strings.Cut(p.Changes[0].Links[0], "#")
	return guide
}

// change is one part of this page.
type change struct {
	handbook.Change
	Happens, Fix, Why template.HTML
	Example           string
}

// Name is the short name of the change in the address, like "logged-out".
func (c change) Name() string { return c.ID[strings.LastIndex(c.ID, "/")+1:] }

// app is a kind of app, and whether the change happens to it.
type app struct {
	Name string
	Hit  bool
}

// Apps are all kinds of apps that a test tries.
func (c change) Apps() []app {
	var out []app
	for _, name := range handbook.HitNames {
		out = append(out, app{strings.ToUpper(name[:1]) + name[1:], slices.Contains(c.Hits, name)})
	}
	return out
}

var updateName = regexp.MustCompile(`-[0-9.]+$`)

func loadUpdates(changes []handbook.Change) []updatePage {
	var out []updatePage
	for _, c := range changes {
		address, _, _ := strings.Cut(c.Page(), "#")
		i := slices.IndexFunc(out, func(p updatePage) bool { return p.Path == address })
		if i < 0 {
			i = len(out)
			parts := strings.Split(c.ID, "/")
			out = append(out, updatePage{Path: address, Folder: parts[1] + "/" + updateName.ReplaceAllString(parts[2], ""), Old: c.Old, New: c.New, updateText: updateTexts[address]})
		}
		out[i].Changes = append(out[i].Changes, change{Change: c, Happens: markdown(c.Happens), Fix: markdown(handbook.WithLabels(c.Fix, c.Tests)),
			Why: markdown(c.Why), Example: blockText(c.Example)})
	}
	for _, p := range out {
		// The ones that hit the most kinds of apps come first.
		slices.SortStableFunc(p.Changes, func(a, b change) int { return len(b.Hits) - len(a.Hits) })
	}
	return out
}

// blockText is the code in an example. The template shows it without a button to copy it, because
// this is the code that breaks.
func blockText(text string) string {
	var code []string
	for _, line := range strings.Split(text, "\n") {
		if !strings.HasPrefix(line, "```") {
			code = append(code, line)
		}
	}
	return strings.Join(code, "\n")
}

// UpdatesOf are the updates of a framework, like "php/laravel".
func (s *site) UpdatesOf(folder string) []updatePage {
	var out []updatePage
	for _, p := range s.Updates {
		if p.Folder == folder {
			out = append(out, p)
		}
	}
	return out
}

// Updates are those of the framework that an error is about.
func (p page) Updates() []updatePage {
	folder, ok := strings.CutPrefix(p.Entry.Path, "errors/")
	if !ok {
		return nil
	}
	return p.Site.UpdatesOf(folder[:strings.LastIndex(folder, "/")])
}

// UpdatesNamed are those of a product on the page news/, like "Laravel".
func (s *site) UpdatesNamed(product string) []updatePage {
	var out []updatePage
	for _, p := range s.Updates {
		if p.Product() == product {
			out = append(out, p)
		}
	}
	return out
}

// updatePages are the pages for build.
func (s *site) updatePages() []page {
	var out []page
	for i := range s.Updates {
		u := &s.Updates[i]
		out = append(out, page{Path: u.Path, Title: "Updating to " + u.New + ": what changes without an error", Update: u,
			Description: fmt.Sprintf("%s, but these %d things work in another way in %s than in %s. Each one ran on real apps, with its fix.", u.Intro, len(u.Changes), u.New, u.Old)})
	}
	return out
}

// search is what the search knows about the page: the titles and texts of all its changes.
func (p updatePage) search() searchItem {
	item := searchItem{ID: strings.TrimSuffix(p.Path, "/"), Title: "Updating to " + p.New + ": what changes without an error",
		Match: []string{}, Found: []string{p.Old + " → " + p.New}}
	folder := strings.Split(p.Folder, "/")
	item.Labels = handbook.FolderName(folder[0]) + " / " + handbook.FolderName(folder[1])
	for _, c := range p.Changes {
		item.Why += c.Title + ". " + c.Change.Happens + "\n"
		item.Fix += c.Change.Fix + "\n"
	}
	return item
}
