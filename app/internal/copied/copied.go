// Package copied warns about a dangerous command in the clipboard. Some websites show a false test for robots, put such a
// command into the clipboard, and want somebody to paste it. What somebody copies is private: this package keeps nothing
// of it, except a command that it warns about, and that one only in the memory.
package copied

import (
	"context"
	"crypto/sha256"
	"strings"
	"sync"
	"time"

	"github.com/ultradevx/oopsdex/app/internal/clean"
	"github.com/ultradevx/oopsdex/app/internal/notice"
	"github.com/ultradevx/oopsdex/internal/guard"
	"github.com/ultradevx/oopsdex/internal/handbook"
)

const (
	// Stays is how long the page shows a warning, if nobody answers it.
	Stays = 30 * time.Minute
	// said is how long it says that the clipboard is empty now.
	said = time.Minute
)

// Options is what a Copied needs.
type Options struct {
	Signs   []handbook.Sign
	Clean   *clean.Cleaner
	Watch   func(ctx context.Context, wanted func() bool, copied func(text string)) error // nil on a system that can't do it
	Empty   func(text string) error                                                       // takes this text out of the clipboard
	Wanted  func() bool                                                                   // somebody wants it, and didn't stop Oopsdex
	Notify  func(...notice.Notice)
	Changed func() // the pages show something old now
}

// Copied remembers the last dangerous command. Its methods can be called at the same time.
type Copied struct {
	o   Options
	now func() time.Time

	mu      sync.Mutex
	command string // the last one, or "" if there is none to look at
	signs   []handbook.Sign
	at      time.Time
	there   bool   // it is still in the clipboard
	fine    string // somebody knows this one
	emptied time.Time
	ours    [32]byte // the SHA-256 of what Oopsdex itself copied, see Ours. The text can be private
	oursAt  time.Time
}

// New makes a Copied. Run starts it.
func New(o Options) *Copied { return &Copied{o: o, now: time.Now} }

// Has says whether this system can do it.
func (c *Copied) Has() bool { return c.o.Watch != nil }

// Run looks at what somebody copies until ctx ends.
func (c *Copied) Run(ctx context.Context) error {
	if !c.Has() {
		return nil
	}
	return c.o.Watch(ctx, c.o.Wanted, c.look)
}

// oursFor is how long a text counts as copied by Oopsdex. The system tells about it at once.
const oursFor = 5 * time.Second

// Ours says that Oopsdex itself copies this text now, for a button Copy. Somebody who sends a dangerous command to a friend
// needs no warning about the website that told them to paste it. If a website copies the same later, the warning comes.
func (c *Copied) Ours(text string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ours, c.oursAt = sum(text), c.now()
}

// sum is the same for the same text with other ends of its lines. Windows changes them in its clipboard.
func sum(text string) [32]byte { return sha256.Sum256([]byte(strings.ReplaceAll(text, "\r\n", "\n"))) }

// look gets each copied text, and forgets it at once if it isn't a dangerous command.
func (c *Copied) look(text string) {
	signs := guard.Pasted(text, c.o.Signs)
	c.mu.Lock()
	before := c.there
	ours := sum(text) == c.ours && c.now().Sub(c.oursAt) < oursFor
	if len(signs) == 0 || text == c.fine || ours {
		c.there = false
		c.mu.Unlock()
		if before {
			c.o.Changed()
		}
		return
	}
	// Windows can tell one change twice, and a website can copy the same again and again.
	same := before && text == c.command
	c.command, c.signs, c.at, c.there, c.emptied = text, signs, c.now(), true, time.Time{}
	c.mu.Unlock()
	if same {
		return
	}
	c.o.Notify(notice.Notice{Title: "Don't paste this", Text: "There is a dangerous command in your clipboard. Don't paste it, and close the website that told you to. Click to see why.", Look: true, Now: true})
	c.o.Changed()
}

// View is what the pages show.
type View struct {
	Has   bool   `json:"has"`   // this system can do it
	Found *Found `json:"found"` // the command to look at, or null
	Said  string `json:"said"`  // what happened after a click
}

// Found is a dangerous command.
type Found struct {
	Title   string `json:"title"`
	Says    string `json:"says"`
	Why     string `json:"why"`
	Do      string `json:"do"`
	Command string `json:"command"`
	There   bool   `json:"there"` // it is still in the clipboard
}

// View gives what the pages show now.
func (c *Copied) View() View {
	c.mu.Lock()
	defer c.mu.Unlock()
	v := View{Has: c.Has()}
	if !c.emptied.IsZero() && c.now().Sub(c.emptied) < said {
		v.Said = "The clipboard is empty now."
	}
	if c.command == "" {
		return v
	}
	if c.now().Sub(c.at) > Stays {
		c.forget()
		return v
	}
	var titles []string
	for _, s := range c.signs {
		titles = append(titles, s.Title+".")
	}
	first := c.signs[0]
	v.Found = &Found{Title: "Don't paste this command", Says: strings.Join(titles, " "), Why: first.Why, Do: first.Do, Command: c.o.Clean.Text(c.command), There: c.there}
	return v
}

// forget is called with the lock.
func (c *Copied) forget() { c.command, c.signs, c.there = "", nil, false }

// Empty takes the command out of the clipboard, and forgets it.
func (c *Copied) Empty() error {
	c.mu.Lock()
	command := c.command
	c.mu.Unlock()
	if command == "" {
		return nil
	}
	if err := c.o.Empty(command); err != nil {
		return err
	}
	c.mu.Lock()
	if c.command == command {
		c.forget()
		c.emptied = c.now()
	}
	c.mu.Unlock()
	c.o.Changed()
	return nil
}

// Close takes the warning away. known is for somebody who wants to use this command: until Oopsdex ends, it doesn't
// warn about exactly this one again.
func (c *Copied) Close(known bool) {
	c.mu.Lock()
	if known {
		c.fine = c.command
	}
	c.forget()
	c.mu.Unlock()
	c.o.Changed()
}
