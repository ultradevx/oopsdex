// Package scams answers "Is this a scam?" for the page. It gives what internal/scam found, and keeps nothing of the message.
package scams

import (
	"strings"

	"github.com/ultradevx/oopsdex/app/internal/watch"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/scam"
)

// View is what the page shows. An address in it is never a link: the page only writes it.
type View struct {
	Level   string `json:"level"` // see scam.LevelNone
	Signs   []Sign `json:"signs"`
	Text    []Part `json:"text"`  // the message, in parts
	Links   []Link `json:"links"` // the strange ones first
	Check   string `json:"check"`
	Foreign bool   `json:"foreign"` // it isn't in English
}

// Sign is one thing that is strange.
type Sign struct {
	Title string `json:"title"`
	Why   string `json:"why"`
}

// Part is a piece of the message, with the numbers of its signs, from 1.
type Part struct {
	Text  string `json:"text"`
	Signs []int  `json:"signs"`
}

// Link is where a link goes. Only Site says who has it.
type Link struct {
	Before  string `json:"before"`
	Site    string `json:"site"`
	After   string `json:"after"`
	Strange bool   `json:"strange"`
	Not     string `json:"not"` // who it pretends to be
	Mail    bool   `json:"mail"`
}

const mostLinks = 3 // the page has no space for more

// Look looks at a message that somebody pasted.
func Look(text string, signs []handbook.Scam) (View, error) {
	text = strings.TrimSpace(text)
	switch {
	case text == "":
		return View{}, &watch.Problem{Says: "Paste a message or a link first."}
	case len(text) > scam.Most:
		return View{}, &watch.Problem{Says: "This is too long for a message. Paste only the important part, with its link."}
	}
	r := scam.Look(text, signs)
	v := View{Level: r.Level, Check: r.Check, Foreign: r.Foreign, Signs: []Sign{}, Text: []Part{}, Links: []Link{}}
	for _, s := range r.Signs {
		v.Signs = append(v.Signs, Sign{s.Title, s.Why})
	}
	for _, p := range r.Text {
		part := Part{Text: p.Text, Signs: []int{}}
		for _, n := range p.Signs {
			part.Signs = append(part.Signs, n+1)
		}
		v.Text = append(v.Text, part)
	}
	for _, l := range r.Links[:min(len(r.Links), mostLinks)] {
		v.Links = append(v.Links, Link(l))
	}
	return v, nil
}
