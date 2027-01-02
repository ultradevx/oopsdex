package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

// guide is one page of guides/, from a file in handbook/guides/ with the same name.
type guide struct{ handbook.Guide }

// Path is the page, like "guides/windows/firewall/".
func (g guide) Path() string { return g.ID + "/" }

// Opened says whether it is about malware that already ran, and not about a protection of one system.
func (g guide) Opened() bool { return g.Folder() == handbook.GuideOpened }

// For is the system whose buttons are in the steps, or when somebody needs it.
func (g guide) For() string {
	if g.Opened() {
		return "After malware ran"
	}
	return g.Version
}

// guideFolder is one part of the page guides/: a system, or what to do after malware ran.
type guideFolder struct {
	ID, Title string
	Guides    []guide
}

// loadGuides puts the guides in the order of the website: first the systems that most people have, and a new system after
// them. In each one, the most important protection comes first.
func loadGuides(list []handbook.Guide) []guide {
	folders := []string{handbook.GuideOpened, "windows", "macos", "debian", "fedora", "linux"}
	things := append([]string{handbook.GuideOther, handbook.GuidePassword}, handbook.GuideThings...)
	things = slices.Insert(things, 3, handbook.GuideScanner)
	for _, k := range handbook.FamilyKinds {
		things = append(things, k.ID)
	}
	place := func(names []string, name string) int {
		if i := slices.Index(names, name); i >= 0 {
			return i
		}
		return len(names)
	}
	var out []guide
	for _, g := range list {
		out = append(out, guide{g})
	}
	slices.SortStableFunc(out, func(a, b guide) int {
		if a.Folder() != b.Folder() {
			if d := place(folders, a.Folder()) - place(folders, b.Folder()); d != 0 {
				return d
			}
			return strings.Compare(a.Folder(), b.Folder())
		}
		return place(things, a.About()) - place(things, b.About())
	})
	return out
}

// openedGuide is what to do after malware of this kind ran, or nil if the handbook has no guides.
func openedGuide(list []guide, kind string) *guide {
	var plain []handbook.Guide
	for _, g := range list {
		plain = append(plain, g.Guide)
	}
	if g := handbook.OpenedGuide(plain, kind); g != nil {
		return &guide{*g}
	}
	return nil
}

// GuideFolders are the parts of the page guides/.
func (s *site) GuideFolders() []guideFolder {
	var out []guideFolder
	for _, g := range s.guides {
		if n := len(out); n == 0 || out[n-1].ID != g.Folder() {
			title := g.For()
			if g.Opened() {
				title = "Did you open something bad?"
			}
			out = append(out, guideFolder{ID: g.Folder(), Title: title})
		}
		part := &out[len(out)-1]
		part.Guides = append(part.Guides, g)
	}
	return out
}

// MoreGuides are the other guides for the same system, and the same guide for the other systems. After malware ran, only
// the general one helps too.
func (s *site) MoreGuides(g guide) []guide {
	var here, there []guide
	for _, other := range s.guides {
		switch {
		case other.ID == g.ID:
		case g.Opened():
			if other.Opened() && (other.About() == handbook.GuideOther || g.About() == handbook.GuideOther) {
				here = append(here, other)
			}
		case other.Folder() == g.Folder():
			here = append(here, other)
		case other.About() == g.About():
			there = append(there, other)
		}
	}
	return append(here, there...)
}

// KindOf is the kind of malware that a guide in opened/ is about, or nil for the general one.
func (s *site) KindOf(g guide) *kindOfMalware {
	for i := range s.Malware {
		if g.Opened() && s.Malware[i].ID == g.About() {
			return &s.Malware[i]
		}
	}
	return nil
}

// guidePages are the page with all guides and the page of each one.
func (s *site) guidePages() []page {
	if len(s.guides) == 0 {
		return nil // a handbook without them, like in a test
	}
	all := page{Path: "guides/", Title: "Protect your computer, step by step",
		Description: fmt.Sprintf("%d short guides: turn the protection of Windows, macOS and Linux on, and what to do if you opened something bad.", len(s.guides))}
	out := []page{all}
	for i := range s.guides {
		g := &s.guides[i]
		out = append(out, page{Path: g.Path(), Title: g.Title, SearchTitle: guideTitle(*g), Guide: g,
			Above: []folder{{"Guides", "guides/"}, {g.For(), "guides/#" + g.Folder()}}, Source: []string{g.ID},
			Description: summary(g.steps() + ". " + g.Why)})
	}
	return out
}

// steps is like "6 steps for Windows 11", so that two systems never have the same description.
func (g guide) steps() string {
	text := fmt.Sprintf("%d steps", len(g.Steps))
	if !g.Opened() {
		text += " for " + g.Version
	}
	return text
}

// happened is one answer on the page hacked/, with the guide for it. The app asks the same, see app/internal/hacked.
type happened struct{ Says, More, Path string }

// Happened are the answers on the page hacked/.
func (page) Happened() []happened {
	return []happened{
		{"I opened a bad file", "a program, a crack or an email", "guides/opened/other/"},
		{"My password is stolen", "or I typed it on a wrong page", "guides/opened/password/"},
		{"Somebody was on my computer", "they called me, or the mouse moved", "guides/opened/remote/"},
		{"My files are locked", "and somebody wants money for them", "guides/opened/ransomware/"},
		{"Somebody uses my account", "strange posts, messages or orders", "guides/opened/password/"},
		{"I pasted a command", "because a website told me to", "guides/opened/stealer/"},
	}
}

// guideSearch are the titles of the guides in opened/ for search engines: what somebody types in this moment.
var guideSearch = map[string]string{
	"other":      "I opened a virus: what to do now, step by step",
	"password":   "My password was stolen: what to do now, step by step",
	"remote":     "Someone hacked my computer remotely: what to do now",
	"ransomware": "Ransomware: what to do if your files are locked",
	"stealer":    "Password stealer on your PC: what to do now",
	"phone":      "Is your phone hacked? What to do now, step by step",
	"bank":       "Bank malware on your device: what to do now",
	"miner":      "Crypto miner on your PC: how to remove it",
	"package":    "Malicious npm or PyPI package: what to do now",
	"server":     "Is your server hacked? What to do now, step by step",
}

// guideTitle is the title for search engines. It needs the system, because each one has a guide with this title.
func guideTitle(g guide) string {
	if g.Opened() {
		if title := guideSearch[g.About()]; title != "" {
			return title
		}
		return fit(60, g.Title+": step by step", g.Title)
	}
	short, _, _ := strings.Cut(g.Title, ", ") // "Install the updates, and let them come by themselves"
	system := " (" + g.Version + ")"
	return fit(60, g.Title+system+": step by step", g.Title+system, short+system+": step by step", short+system,
		short+" ("+handbook.FolderName(g.Folder())+")")
}
