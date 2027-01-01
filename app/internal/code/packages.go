package code

import (
	"context"
	"strings"

	"github.com/ultradevx/oopsdex/app/internal/watch"
	"github.com/ultradevx/oopsdex/internal/guard"
	"github.com/ultradevx/oopsdex/internal/project"
)

// Package is an installed npm package that runs something strange when somebody installs it. Malware for developers often
// starts like that.
type Package struct {
	ID      int    `json:"id"`
	Name    string `json:"name"` // with its version
	Title   string `json:"title"`
	When    string `json:"when"` // like "postinstall"
	Command string `json:"command"`
	File    string `json:"file"`
	Why     string `json:"why"`
	Do      string `json:"do"`
}

// pack is such a package with its number.
type pack struct {
	id int
	guard.Finding
}

// scripts looks at what the installed packages of a project run. looked is how many there are. It never runs one of them.
func (c *Code) scripts(ctx context.Context, folder string) (found []guard.Finding, looked int) {
	if len(c.o.Signs) == 0 {
		return nil, 0
	}
	scripts, looked, err := guard.ScriptsUntil(ctx, folder, project.Exclude{})
	if err != nil {
		return nil, 0 // the check itself says that it can't read the folder, or that somebody stopped it
	}
	known, _ := guard.OpenKnown(c.o.Known) // without the list, it only finds more
	for _, s := range scripts {
		for _, f := range s.Judge(c.o.Signs) {
			if !known.Has(f) {
				found = append(found, f)
			}
		}
	}
	return found, looked
}

func (c *Code) packagesView(list []pack) []Package {
	out := []Package{}
	for _, p := range list {
		s := p.Script
		out = append(out, Package{ID: p.id, Name: c.o.Clean.Name(strings.TrimSpace(s.Package + " " + s.Version)), Title: p.Sign.Title, When: s.When,
			Command: c.o.Clean.Text(s.Command), File: c.text(s.File), Why: p.Why, Do: p.Do})
	}
	return out
}

// Know is for somebody who knows a package. "oopsdex guard" knows it then too, until its command changes.
func (c *Code) Know(id int) error {
	c.mu.Lock()
	var one *pack
	if c.last != nil {
		for i := range c.last.packages {
			if c.last.packages[i].id == id {
				one = &c.last.packages[i]
			}
		}
	}
	if one == nil {
		c.mu.Unlock()
		return errGone
	}
	last, f := c.last, one.Finding
	c.mu.Unlock()
	if c.o.Learn == nil {
		return &watch.Problem{Says: "Oopsdex can't save this right now."}
	}
	if err := c.o.Learn(f.Name(), "", []guard.Finding{f}); err != nil {
		return err
	}
	c.mu.Lock()
	var rest []pack
	for _, p := range last.packages {
		if p.id != id {
			rest = append(rest, p)
		}
	}
	last.packages = rest
	c.mu.Unlock()
	c.o.Changed()
	return nil
}
