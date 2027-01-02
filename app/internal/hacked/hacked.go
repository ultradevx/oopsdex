// Package hacked leads somebody through the steps of a guide, one at a time, after something bad happened. It remembers
// where they are, also after a restart: many steps need one, or another device. It does nothing with the computer.
package hacked

import (
	"fmt"
	"slices"

	"github.com/ultradevx/oopsdex/app/internal/help"
	"github.com/ultradevx/oopsdex/app/internal/settings"
	"github.com/ultradevx/oopsdex/internal/qr"
)

// answers are what somebody can say about what happened, with the guide for it. Their words are in hacked.js.
var answers = map[string]string{
	"file":     "guides/opened/other",
	"password": "guides/opened/password",
	"person":   "guides/opened/remote",
	"locked":   "guides/opened/ransomware",
	"account":  "guides/opened/password",
	"command":  "guides/opened/stealer",
}

// Options is what a Way needs.
type Options struct {
	Guide func(id string) (help.Guide, error)
	Load  func() settings.Hacked                    // where somebody is
	Save  func(change func(*settings.Hacked)) error // and remembers it
}

// Way is the way through a guide.
type Way struct{ o Options }

// New makes a Way.
func New(o Options) *Way { return &Way{o} }

// View is where somebody is.
type View struct {
	What  string `json:"what"`  // the answer, like "person", or "" if nobody began
	Guide string `json:"guide"` // the ID of the guide
	Step  int    `json:"step"`  // the step that comes now, from 0. After the last one, it is as large as Steps
	Steps int    `json:"steps"`
	Left  []int  `json:"left"` // the steps that somebody couldn't do
}

// View gives where somebody is. If the guide has changed with an update, it never shows a step that isn't there.
func (w *Way) View() View {
	now := w.o.Load()
	id, ok := answers[now.What]
	if !ok {
		return View{Left: []int{}}
	}
	g, err := w.o.Guide(id)
	if err != nil {
		return View{Left: []int{}}
	}
	v := View{What: now.What, Guide: g.ID, Steps: len(g.Steps), Step: min(max(0, now.Step), len(g.Steps)), Left: []int{}}
	for _, n := range now.Left {
		if n >= 0 && n < v.Steps {
			v.Left = append(v.Left, n)
		}
	}
	return v
}

type unknown struct{}

func (unknown) Error() string  { return "nobody can choose this" }
func (unknown) Advice() string { return "Oopsdex doesn't have steps for this." }

// Start begins with the first step.
func (w *Way) Start(what string) error {
	if _, ok := answers[what]; !ok {
		return unknown{}
	}
	return w.o.Save(func(h *settings.Hacked) { *h = settings.Hacked{What: what} })
}

// Done is for a step that somebody has done, or couldn't do. Then the next one comes.
func (w *Way) Done(n int, could bool) error {
	v := w.View()
	if v.What == "" || n < 0 || n >= v.Steps {
		return unknown{}
	}
	return w.o.Save(func(h *settings.Hacked) {
		h.Left = slices.DeleteFunc(slices.Clone(h.Left), func(left int) bool { return left == n })
		if !could {
			h.Left = append(h.Left, n)
			slices.Sort(h.Left)
		}
		h.Step = n + 1
	})
}

// Show goes to a step again.
func (w *Way) Show(n int) error {
	if v := w.View(); v.What == "" || n < 0 || n > v.Steps {
		return unknown{}
	}
	return w.o.Save(func(h *settings.Hacked) { h.Step = n })
}

// End forgets everything about it.
func (w *Way) End() error { return w.o.Save(func(h *settings.Hacked) { *h = settings.Hacked{} }) }

// Picture is a QR code with the address of the guide on our website, as an SVG. So somebody can go on with their phone,
// while this computer is offline. No other address can get into it.
func (w *Way) Picture() (string, error) {
	v := w.View()
	if v.Guide == "" {
		return "", unknown{}
	}
	path, err := qr.Path("https://oopsdex.com/" + v.Guide + "/")
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="-2 -2 %d %[1]d"><path fill="#fff" d="M-2-2h%[1]dv%[1]dH-2z"/><path fill="#0f1118" d="%s"/></svg>`, qr.Size+4, path), nil
}
