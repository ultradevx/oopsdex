// Package help has the guides of the handbook, and what this computer does to protect itself, because many guides
// are about that. It only reads. A guide that opens something only does that after a click.
package help

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/ultradevx/oopsdex/internal/guard"
	"github.com/ultradevx/oopsdex/internal/handbook"
)

// Fresh is how old the answers about the protection can get before Oopsdex asks the computer again.
const Fresh = 10 * time.Minute

// Options is what a Help needs.
type Options struct {
	Guides  []handbook.Guide
	Look    func(context.Context, []handbook.Guide) []guard.Check // guard.Protection
	System  string                                                // runtime.GOOS
	Changed func()                                                // the pages show something old now
}

// Help knows the guides. Its methods can be called at the same time.
type Help struct {
	o   Options
	now func() time.Time

	look sync.Mutex // only one look at a time

	mu      sync.Mutex
	checks  []guard.Check
	at      time.Time // of the last look
	looking bool
}

// New makes a Help. It looks at nothing before somebody asks for it.
func New(o Options) *Help { return &Help{o: o, now: time.Now} }

// Protection is what this computer does to protect itself, for the page.
type Protection struct {
	Looked  bool    `json:"looked"` // otherwise, the answers aren't there yet
	Looking bool    `json:"looking"`
	About   string  `json:"about"`
	Checks  []Check `json:"checks"`
}

// Check is one of the protections. Its texts come from the engine, which made them ready.
type Check struct {
	ID     string      `json:"id"`
	Name   string      `json:"name"`
	State  guard.State `json:"state"`
	Text   string      `json:"text"`
	Reason string      `json:"reason"`
	Guide  string      `json:"guide"` // how to turn it on, or "" if nobody needs that
}

// Protection gives the last answers, and asks the computer again if they are old. It never waits.
func (h *Help) Protection() Protection {
	h.mu.Lock()
	defer h.mu.Unlock()
	if old := h.now().Sub(h.at); !h.looking && (h.at.IsZero() || old > Fresh || old < 0) {
		h.looking = true
		go h.Look()
	}
	p := Protection{Looked: !h.at.IsZero(), Looking: h.looking, Checks: []Check{}}
	if !p.Looked {
		return p
	}
	p.About = guard.ProtectionAbout(h.checks)
	for _, c := range h.checks {
		p.Checks = append(p.Checks, checkOf(c))
	}
	return p
}

func checkOf(c guard.Check) Check {
	out := Check{ID: c.ID, Name: c.Name, State: c.State, Text: c.Text, Reason: c.Reason}
	if c.Guide != nil && c.State != guard.StateOn {
		out.Guide = c.Guide.ID
	}
	return out
}

// Look asks the computer now. It takes less than two seconds.
func (h *Help) Look() {
	h.look.Lock()
	defer h.look.Unlock()
	checks := h.o.Look(context.Background(), h.o.Guides)
	h.mu.Lock()
	h.checks, h.at, h.looking = checks, h.now(), false
	h.mu.Unlock()
	h.o.Changed()
}

// Antivirus says whether Oopsdex saw an antivirus program that works. known is false if nobody could see it.
func (h *Help) Antivirus() (on, known bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, c := range h.checks {
		if c.ID == "antivirus" {
			return c.State == guard.StateOn, c.State != guard.StateUnknown
		}
	}
	return false, false
}

// AntivirusNow asks the computer again, and waits for the answer. name is what the program is called.
func (h *Help) AntivirusNow(context.Context) (name string, on, known bool) {
	h.Look()
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, c := range h.checks {
		if c.ID == "antivirus" {
			return c.Name, c.State == guard.StateOn, c.State != guard.StateUnknown
		}
	}
	return "", false, false
}

// Guide is one of them, for the page. The page only gets the names of links, and never an address.
type Guide struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Why     string `json:"why"`
	Version string `json:"version"` // the system whose names are in the steps
	Opens   bool   `json:"opens"`   // it has a page of the settings of this computer
	Opened  bool   `json:"opened"`  // it is for somebody who opened malware
	Steps   []Step `json:"steps"`
	Check   *Check `json:"check"` // what the computer says about it now
}

// Step is one step of a guide.
type Step struct {
	Title    string `json:"title"`
	Text     string `json:"text"`
	Commands string `json:"commands"`
	Link     string `json:"link"` // the name of an official page
}

var errNoGuide = &noGuide{}

type noGuide struct{}

func (*noGuide) Error() string  { return "the handbook has no such guide" }
func (*noGuide) Advice() string { return "Oopsdex doesn't have this guide." }

// find gives a guide. For malware of a kind without its own guide, it is the one for all kinds.
func (h *Help) find(id string) *handbook.Guide {
	if g := handbook.FindGuide(h.o.Guides, id); g != nil {
		return g
	}
	if _, ok := strings.CutPrefix(id, "guides/"+handbook.GuideOpened+"/"); ok {
		return handbook.OpenedGuide(h.o.Guides, handbook.GuideOther)
	}
	return nil
}

// Guide gives a guide by its ID, like "guides/windows/firewall".
func (h *Help) Guide(id string) (Guide, error) {
	g := h.find(id)
	if g == nil {
		return Guide{}, errNoGuide
	}
	out := Guide{ID: g.ID, Title: g.Title, Why: g.Why, Version: g.Version, Opens: handbook.SettingsPage(g.Opens, h.o.System), Opened: g.Folder() == handbook.GuideOpened, Steps: []Step{}}
	for _, s := range g.Steps {
		out.Steps = append(out.Steps, Step{Title: s.Title, Text: s.Text, Commands: s.Commands, Link: s.LinkName})
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, c := range h.checks {
		if c.Guide != nil && c.Guide.ID == g.ID {
			check := checkOf(c)
			out.Check = &check
		}
	}
	return out, nil
}

// Settings gives the address of the settings that a guide is about. Only addresses that the handbook knows for this
// system come out here, because an address can start a program.
func (h *Help) Settings(id string) (string, error) {
	if g := h.find(id); g != nil && handbook.SettingsPage(g.Opens, h.o.System) {
		return g.Opens, nil
	}
	return "", errNoGuide
}

// Link gives the address of the official page of a step. n counts from 0.
func (h *Help) Link(id string, n int) (string, error) {
	if s := h.step(id, n); s != nil && s.Link != "" {
		return s.Link, nil
	}
	return "", errNoGuide
}

// Commands gives what somebody can copy from a step.
func (h *Help) Commands(id string, n int) (string, error) {
	if s := h.step(id, n); s != nil && s.Commands != "" {
		return s.Commands, nil
	}
	return "", errNoGuide
}

func (h *Help) step(id string, n int) *handbook.GuideStep {
	g := h.find(id)
	if g == nil || n < 0 || n >= len(g.Steps) {
		return nil
	}
	return &g.Steps[n]
}
