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
	ID       int       `json:"id"`
	Name     string    `json:"name"` // with its version
	File     string    `json:"file"`
	Commands []Command `json:"commands"`
	Do       string    `json:"do"`
}

// Command is what such a package runs.
type Command struct {
	When string `json:"when"` // like "postinstall"
	Text string `json:"text"`
	Why  string `json:"why"`
}

// pack is such a package with its number, and with all that is strange about it.
type pack struct {
	id       int
	findings []guard.Finding
}

// packages is what Oopsdex knows about the installed packages of a project.
type packages struct {
	strange []pack
	looked  int      // how many there are
	unread  []string // nobody knows what these run
}

// scripts looks at what the installed packages of a project run. It never runs one of them.
func (c *Code) scripts(ctx context.Context, folder string) (out packages) {
	if len(c.o.Signs) == 0 {
		return out
	}
	installed, err := guard.ScriptsUntil(ctx, folder, project.Exclude{})
	if err != nil {
		return out // the check itself says that it can't read the folder, or that somebody stopped it
	}
	out.looked, out.unread = installed.Packages, installed.Unread
	known, _ := guard.OpenKnown(c.o.Known) // without the list, it only finds more
	at := map[string]int{}                 // the file of a package → its place in the list
	for _, s := range installed.Scripts {
		for _, f := range s.Judge(c.o.Signs) {
			if known.Has(f) {
				continue
			}
			n, ok := at[s.File]
			if !ok {
				n = len(out.strange)
				at[s.File] = n
				out.strange = append(out.strange, pack{})
			}
			out.strange[n].findings = append(out.strange[n].findings, f)
		}
	}
	return out
}

func (c *Code) packagesView(list []pack) []Package {
	out := []Package{}
	for _, p := range list {
		first := p.findings[0]
		v := Package{ID: p.id, Name: c.o.Clean.Name(strings.TrimSpace(first.Script.Package + " " + first.Script.Version)), File: c.text(first.Script.File), Do: first.Do}
		for _, f := range p.findings {
			why := f.Why
			if f.Hidden != nil {
				why += " The command is hard to read. " + f.Hidden.Says() + " " + c.o.Clean.Text(f.Hidden.Text)
			}
			v.Commands = append(v.Commands, Command{f.Script.When, c.o.Clean.Text(f.Script.Command), why})
		}
		out = append(out, v)
	}
	return out
}

// Know is for somebody who knows a package. "oopsdex guard" knows it then too, until its command changes.
func (c *Code) Know(id int) error {
	c.mu.Lock()
	var findings []guard.Finding
	if c.last != nil {
		for _, p := range c.last.packages.strange {
			if p.id == id {
				findings = p.findings
			}
		}
	}
	last := c.last
	c.mu.Unlock()
	switch {
	case len(findings) == 0:
		return errGone
	case c.o.Learn == nil:
		return &watch.Problem{Says: "Oopsdex can't save this right now."}
	}
	if err := c.o.Learn(findings[0].Name(), "", findings); err != nil {
		return err
	}
	c.mu.Lock()
	var rest []pack
	for _, p := range last.packages.strange {
		if p.id != id {
			rest = append(rest, p)
		}
	}
	last.packages.strange = rest
	c.mu.Unlock()
	c.o.Changed()
	return nil
}
