package watch

import (
	"path"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/app/internal/notice"
	"github.com/ultradevx/oopsdex/app/internal/settings"
	"github.com/ultradevx/oopsdex/internal/guard"
)

// looksPerBrowser is how many looks at the connections come for one look at the extensions of the browsers: every 5
// minutes. Their files can have many megabytes, and somebody installs an extension by hand.
const looksPerBrowser = 60

// Browser is an extension of a browser that didn't come from its store, or that a policy installed.
type Browser struct {
	ID       int    `json:"id"` // 0 if somebody knows it
	Name     string `json:"name"`
	Browser  string `json:"browser"`
	Profiles string `json:"profiles"`
	Says     string `json:"says"` // how it got there
	Why      string `json:"why"`
	Folder   string `json:"folder"` // where somebody loaded it from, or ""
	All      bool   `json:"all"`    // it may read all websites
	Fixed    bool   `json:"fixed"`  // the browser doesn't let anybody remove it
	Page     string `json:"page"`   // the address in the browser where somebody can remove it
}

const browserID = "browser "

// browserPages are the addresses with the list of all extensions.
var browserPages = map[string]string{"Chrome": "chrome://extensions", "Edge": "edge://extensions", "Brave": "brave://extensions", "Firefox": "about:addons"}

// knownBrowser is how the settings remember an extension. The folder is a part of it, because every folder can have an
// extension with the same name. The profile isn't: it's the same extension in each one.
func knownBrowser(e guard.BrowserExtension) settings.Browser {
	k := settings.Browser{Browser: e.Browser, ID: e.ID, Name: e.Name, Version: e.Version, How: e.How}
	if e.How == guard.FromFolder {
		k.Folder = e.Folder
	}
	return k
}

func browserKey(b settings.Browser) string {
	return browserID + strings.Join([]string{b.Browser, b.ID, b.Name, b.Version, b.How, b.Folder}, "\x00")
}

func (w *Watch) lookAtBrowsers() {
	if w.o.Computer.Browsers == nil {
		return
	}
	list, unread := w.o.Computer.Browsers()
	w.mu.Lock()
	first := w.browsersSeen == nil
	before := w.browsersUnread
	if first {
		w.browsersSeen = map[string]bool{}
	}
	w.browsers, w.browsersUnread = list, unread
	var notices []notice.Notice
	for _, e := range list {
		known := knownBrowser(e)
		if key := browserKey(known); !w.browsersSeen[key] {
			w.browsersSeen[key] = true
			if first || isClosed(e, before) && !isClosed(e, unread) || slices.Contains(w.o.Settings.Browsers, known) {
				continue
			}
			w.addNews(news{at: w.now(), browser: &e})
			text := "This extension didn't come from the store of the browser. If you just installed it, this is normal."
			if e.How == guard.ByPolicy {
				text = "A policy installed this extension. On a computer from work or school, this is normal."
			}
			notices = append(notices, notice.Notice{Title: w.clean(e.Name, maxName) + " is new in " + e.Browser, Text: text})
		}
	}
	w.mu.Unlock()
	w.Notify(notices...)
	w.o.Changed()
}

// foldersOf are parts of the folders of each browser, in small letters and with /, on all systems.
var foldersOf = map[string][]string{"Chrome": {"/google/chrome", "/google-chrome"}, "Edge": {"/microsoft/edge", "/microsoft edge", "/microsoft-edge"}, "Brave": {"/brave-browser"}, "Firefox": {"/mozilla/firefox", "/.mozilla/firefox", "/application support/firefox"}}

// isClosed says whether nobody can read the profile of an extension. unread has files like …/Default/Preferences, or the
// folder of a whole browser.
func isClosed(e guard.BrowserExtension, unread []string) bool {
	return slices.ContainsFunc(unread, func(file string) bool {
		file = strings.ToLower(strings.ReplaceAll(file, `\`, "/"))
		if !slices.ContainsFunc(foldersOf[e.Browser], func(part string) bool { return strings.Contains(file, part) }) {
			return false
		}
		name, profile := path.Base(file), path.Base(path.Dir(file))
		return profile == strings.ToLower(e.Profile) || name != "preferences" && name != "secure preferences" && name != "extensions.json"
	})
}

func (w *Watch) browsersView() []Browser {
	out := []Browser{}
	where := map[string]int{} // browserKey → its place in the list
	for _, e := range w.browsers {
		known := knownBrowser(e)
		key := browserKey(known)
		profile := w.clean(e.Profile, maxName)
		if n, ok := where[key]; ok {
			out[n].Profiles += ", " + profile
			out[n].All = out[n].All || e.AllWebsites
			continue
		}
		b := Browser{Name: w.clean(strings.TrimSpace(e.Name+" "+e.Version), maxName), Browser: e.Browser, Profiles: profile, All: e.AllWebsites, Page: browserPages[e.Browser]}
		switch e.How {
		case guard.FromFolder:
			b.Says, b.Folder = "From a folder", w.clean(e.Folder, maxText)
			b.Why = "Somebody loaded it from a folder on this computer. Developers do that with their own extensions. Malware does it too, because then the store can't check it."
		case guard.ByPolicy:
			b.Says, b.Fixed = "By a policy", true
			b.Why = "A policy installed it, and the browser doesn't let you remove it. On a computer from work or school, this is normal. At home, it isn't."
		case guard.ByOption:
			b.Says = "By the start of the browser"
			b.Why = "The browser was started with it. Developers and some programs do that. If you don't know why, look at how your browser gets started."
		default:
			b.Says = "Not from the store"
			b.Why = "Another program put it into the browser, or it isn't from the store. Some programs bring an extension of their own."
		}
		if !slices.Contains(w.o.Settings.Browsers, known) {
			b.ID = w.idOf(key)
		}
		where[key] = len(out)
		out = append(out, b)
	}
	return out
}

// KnowBrowser remembers that somebody knows an extension of a browser. A new version of it is new again.
func (w *Watch) KnowBrowser(id int) error {
	w.mu.Lock()
	var known *settings.Browser
	for _, e := range w.browsers {
		if k := knownBrowser(e); id != 0 && w.ids[browserKey(k)] == id {
			known = &k
		}
	}
	w.mu.Unlock()
	if known == nil {
		return errGone
	}
	return w.set(func(s *settings.Settings) {
		if !slices.Contains(s.Browsers, *known) {
			s.Browsers = append(slices.Clone(s.Browsers), *known)
		}
	})
}

func (w *Watch) takeBackBrowser(key, failed string) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	s := w.o.Settings
	before := s.Browsers
	s.Browsers = slices.DeleteFunc(slices.Clone(before), func(b settings.Browser) bool { return browserKey(b) == key })
	if err := s.Save(); err != nil {
		s.Browsers = before
		return ProblemOf(failed, err)
	}
	return nil
}
