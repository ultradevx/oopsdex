package discord

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

const website = "https://ultradevx.github.io/oopsdex/"

// Entry is an error, a security check or a service of the handbook.
type Entry struct {
	Path  string    `json:"path"` // like errors/php/laravel/missing-app-key
	Title string    `json:"title"`
	Added time.Time `json:"added"`
}

func (e Entry) kind() string { return strings.Split(e.Path, "/")[0] }

func (e Entry) link() string {
	if e.kind() == "services" { // the website has no page for them
		return "Service: " + link(e.Title, repository+"/blob/main/handbook/"+e.Path+".md")
	}
	return link(e.Title, website+e.Path+"/")
}

// shelf is a channel about one part of the handbook.
type shelf struct {
	name    string // in state
	oopsie  string
	color   int
	kinds   []string // the first one is what the channel is about
	title   string
	unit    string // one of them
	new     string // the headline for new ones, with their number
	page    string
	guide   string
	missing string
}

var errorShelf = shelf{
	name: "errors", oopsie: "Fixer", color: 0x4c98ff, kinds: []string{"errors", "services"},
	title: "Errors with a fix", unit: "error", new: "new in the handbook",
	page: website + "errors/", guide: repository + "/blob/main/CONTRIBUTING.md", missing: "Add an error",
}

var securityShelf = shelf{
	name: "security", oopsie: "Cyber", color: 0x2fc573, kinds: []string{"security"},
	title: "Security checks", unit: "security check", new: "new in the security checks",
	page: website + "security/", guide: repository + "/blob/main/CONTRIBUTING.md#adding-a-security-check", missing: "Add a check",
}

// of returns the entries for this channel, the newest first.
func (s shelf) of(all []Entry) (out []Entry) {
	for _, e := range all {
		if slices.Contains(s.kinds, e.kind()) {
			out = append(out, e)
		}
	}
	slices.SortStableFunc(out, func(a, b Entry) int { return b.Added.Compare(a.Added) })
	return out
}

// board shows how many there are for each language, and the newest ones.
func (s shelf) board(all []Entry, now time.Time) message {
	count, total := map[string]int{}, 0
	var languages, newest []string
	for _, e := range s.of(all) {
		if len(newest) < 8 {
			newest = append(newest, "• "+e.link())
		}
		if e.kind() != s.kinds[0] {
			continue
		}
		total++
		name := handbook.FolderName(strings.Split(e.Path, "/")[1])
		if count[name]++; count[name] == 1 {
			languages = append(languages, name)
		}
	}
	slices.SortFunc(languages, func(a, b string) int {
		return cmp.Or(count[b]-count[a], strings.Compare(a, b))
	})
	for i, name := range languages {
		languages[i] = fmt.Sprintf("**%s** %d", plain(name), count[name])
	}
	return board(s.oopsie, s.color, []part{
		text(fmt.Sprintf("## %s\nOopsdex knows **%d %ss**.\n\n%s", s.title, total, s.unit, strings.Join(languages, ", "))),
		line(),
		text("### The newest ones\n" + strings.Join(newest, "\n")),
		text(fmt.Sprintf("-# Updated <t:%d:R>. This message updates itself.", now.Unix())),
	}, button("Search all "+s.unit+"s", s.page), button(s.missing, s.guide))
}

// arrivals is the message about everything new of one day. Like thanks, a longer one takes its
// place, so there is only one a day.
type arrivals struct {
	Since time.Time `json:"since"` // everything until then was told
	Day   string    `json:"day"`
	ID    string    `json:"id"`
	List  []Entry   `json:"list"`
}

// add returns the message with the entries that are new, and whether there are any. The first
// time, everything would be new, so it only remembers the newest one.
func (a arrivals) add(entries []Entry, now time.Time) (arrivals, bool) {
	if len(entries) == 0 {
		return a, false
	}
	newest := entries[0].Added
	if a.Since.IsZero() {
		return arrivals{Since: newest}, false
	}
	var list []Entry
	for _, e := range entries {
		if e.Added.After(a.Since) {
			list = append(list, e)
		}
	}
	if list == nil {
		return a, false
	}
	if today := now.Format(time.DateOnly); a.Day != today {
		a = arrivals{Day: today}
	}
	a.Since, a.List = newest, append(list, a.List...)
	return a, true
}

func (a arrivals) message(s shelf) message {
	var list []string
	for _, e := range a.List {
		list = append(list, "• "+e.link())
	}
	return note(s.oopsie, fmt.Sprintf("📖 **%d %s**\n\n%s\n\nThey are on the website now, and part of the next release. Is one missing? %s",
		len(a.List), s.new, rows(list, 8), link(s.missing, s.guide)))
}
