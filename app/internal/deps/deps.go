// Package deps is the page Packages. It finds the packages of a project, and after a click it asks the public list OSV.dev
// which of them have known security problems, like "oopsdex packages" in the terminal. Before that click, nothing is sent,
// and the page shows exactly what would be.
package deps

import (
	"cmp"
	"fmt"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/ultradevx/oopsdex/app/internal/clean"
	"github.com/ultradevx/oopsdex/app/internal/notice"
	"github.com/ultradevx/oopsdex/app/internal/watch"
	"github.com/ultradevx/oopsdex/internal/guard"
	"github.com/ultradevx/oopsdex/internal/packages"
)

// Options is what a Checker needs.
type Options struct {
	Ask     func([]packages.Package) ([]packages.Result, error) // goes online
	Clean   *clean.Cleaner
	Notify  func(...notice.Notice)
	Changed func()      // the page shows something old now
	Visible func() bool // somebody has the window open
}

// Checker looks at one project after the other. Its methods can be called at the same time.
type Checker struct {
	o Options

	mu     sync.Mutex
	run    int // the number of the last work. An older one has nothing to say any more
	state  string
	folder string
	name   string // of the project, for the page
	list   packages.List
	found  []packages.Result
	err    error
	links  map[int]string
	ids    map[string]int // a problem → its number
	nextID int
}

// New makes a Checker. It reads nothing before somebody chooses a project.
func New(o Options) *Checker {
	return &Checker{o: o, state: StateReady, links: map[int]string{}, ids: map[string]int{}}
}

// The states of the page.
const (
	StateReady   = "ready"
	StateReading = "reading" // the lists of the project, on this computer
	StateFound   = "found"   // it knows the packages, and has sent nothing
	StateAsking  = "asking"  // OSV.dev
	StateDone    = "done"
	StateFailed  = "failed"
)

// View is what the page shows, as JSON. Everything in it is plain text.
type View struct {
	State    string    `json:"state"`
	Title    string    `json:"title"`
	Text     string    `json:"text"`
	Mark     string    `json:"mark"`     // see mark in page.js, or ""
	Who      string    `json:"who"`      // who gets the question, like "OSV.dev"
	Count    int       `json:"count"`    // how many packages
	Notes    []string  `json:"notes"`    // what it left out, in sentences
	Sends    []Sent    `json:"sends"`    // what it would send, or has sent
	More     int       `json:"more"`     // how many aren't in Sends
	Packages []Package `json:"packages"` // the ones with problems, the worst first
}

// Sent is a package that OSV.dev gets to know: its name, its version and where it comes from.
type Sent struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	From    string `json:"from"`
}

// Package is a package with known problems.
type Package struct {
	Name     string    `json:"name"`
	Files    string    `json:"files"` // the lists that have it
	How      string    `json:"how"`   // the worst one, like "High"
	Fixed    string    `json:"fixed"` // the version without the problems, or ""
	Bad      bool      `json:"bad"`   // somebody made it to attack people
	Problems []Problem `json:"problems"`
	More     int       `json:"more"`
	Todo     []string  `json:"todo"`
	Updates  []string  `json:"updates"` // mostly commands
	Else     string    `json:"else"`
}

// Problem is a known security problem.
type Problem struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	How   string `json:"how"`
	Name  string `json:"name"` // like "CVE-2021-23337"
	Use   string `json:"use"`  // for Go: whether the code uses it
}

const (
	mostSends    = 500
	mostPackages = 200
	mostProblems = 10
)

// Read finds the packages of a project. The folder comes from the window of the system, and never from the page. It asks
// nobody, and doesn't wait.
func (c *Checker) Read(folder string) error {
	real, err := guard.FolderOnThisComputer(folder)
	if err != nil {
		return watch.ProblemOf("Oopsdex couldn't read this folder.", err)
	}
	c.mu.Lock()
	c.run++
	run := c.run
	c.state, c.folder, c.name = StateReading, real, c.o.Clean.Name(filepath.Base(folder))
	c.list, c.found, c.err = packages.List{}, nil, nil
	c.mu.Unlock()
	c.o.Changed()
	go func() {
		list, err := packages.Read(real)
		c.finish(run, StateFound, func() { c.list, c.err = list, err })
	}()
	return nil
}

// finish ends a work, if nobody wanted something else in the meantime.
func (c *Checker) finish(run int, state string, keep func()) (mine bool) {
	c.mu.Lock()
	if mine = c.run == run; mine {
		keep()
		if c.state = state; c.err != nil {
			c.state = StateFailed
		}
	}
	c.mu.Unlock()
	c.o.Changed()
	return mine
}

// Ask sends the names and versions of the packages that Read found. It needs a click each time, and doesn't wait.
func (c *Checker) Ask() error {
	c.mu.Lock()
	if c.state != StateFound && c.state != StateDone && c.state != StateFailed || len(c.list.Packages) == 0 {
		c.mu.Unlock()
		return &watch.Problem{Says: "Choose a project first."}
	}
	c.run++
	run, list, folder := c.run, slices.Clone(c.list.Packages), c.folder
	c.state, c.found, c.err = StateAsking, nil, nil
	c.mu.Unlock()
	c.o.Changed()
	go func() {
		found, err := c.o.Ask(list)
		if err == nil {
			packages.Uses(folder, found)
		}
		if c.finish(run, StateDone, func() { c.found, c.err = found, err }) && !c.o.Visible() {
			c.o.Notify(notice.Notice{Title: "The check of your packages is finished", Text: "Open Oopsdex to see the result."})
		}
	}()
	return nil
}

// Stop forgets the question that runs. What is sent already is sent.
func (c *Checker) Stop() {
	c.mu.Lock()
	switch c.state {
	case StateAsking:
		c.run++
		c.state = StateFound
	case StateReading:
		c.run++
		c.state = StateReady
	}
	c.mu.Unlock()
	c.o.Changed()
}

// Link gives the address of the page about a problem.
func (c *Checker) Link(id int) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if link := c.links[id]; strings.HasPrefix(link, "https://") {
		return link, nil
	}
	return "", &watch.Problem{Says: "There is no page about this one."}
}

// View gives what the page shows now.
func (c *Checker) View() View {
	c.mu.Lock()
	defer c.mu.Unlock()
	v := View{State: c.state, Count: len(c.list.Packages), Who: who(c.list), Notes: c.notes(), Sends: []Sent{}, Packages: []Package{}}
	for _, p := range c.list.Packages[:min(len(c.list.Packages), mostSends)] {
		v.Sends = append(v.Sends, Sent{c.text(p.Name), c.text(p.Version), p.Ecosystem})
	}
	v.More = len(c.list.Packages) - len(v.Sends)
	n := counted(len(c.list.Packages), "package", "packages")
	switch c.state {
	case StateReady:
		v.Title, v.Text = "Check your packages", "Choose the folder of a project first. Oopsdex only reads it then, and sends nothing."
	case StateReading:
		v.Title, v.Text = "Reading "+c.name, "Looking for the lists of packages. Nothing is sent."
	case StateFound:
		c.foundView(&v, n)
	case StateAsking:
		v.Title, v.Text = "Asking "+v.Who, "About "+n+" of "+c.name+"."
	case StateFailed:
		v.Mark = "ask"
		v.Title, v.Text = "Nobody knows yet", c.text(clean.Sentence(c.err.Error()))
		if len(c.list.Packages) == 0 {
			v.Title = "Oopsdex couldn't read " + c.name
		} else {
			v.Text += " So Oopsdex can't say anything about the packages. Look at your internet connection, and ask again."
		}
	case StateDone:
		c.doneView(&v, n)
	}
	return v
}

func (c *Checker) foundView(v *View, n string) {
	switch l := c.list; {
	case len(l.Packages) > 0:
		v.Title = c.name + " has " + n
		v.Text = "Nothing is sent yet. With a click, " + v.Who + " gets the names and versions below, and nothing else: no code, and nothing about you."
	case len(l.Files) == 0 && len(l.Unread) == 0:
		v.Title, v.Mark = "Oopsdex found no list of packages in "+c.name, "ask"
		v.Text = "It reads " + packages.Formats + ". If yours is missing, install the packages first: that writes it."
	case len(l.Unread) > 0:
		v.Title, v.Mark, v.Text = "Oopsdex couldn't read the packages of "+c.name, "ask", "So nobody knows whether they have a problem."
	default:
		v.Title, v.Mark, v.Text = "There is nothing to ask about "+c.name, "ask", "Its lists have no public package with an exact version."
	}
}

// doneView never says that a project is fine: the list only has the problems that somebody found and reported.
func (c *Checker) doneView(v *View, n string) {
	problems := 0
	for _, r := range c.found {
		problems += len(r.Problems)
	}
	for _, r := range c.found[:min(len(c.found), mostPackages)] {
		v.Packages = append(v.Packages, c.packageView(r))
	}
	open := len(c.list.Unread) > 0
	switch {
	case problems > 0:
		v.Title = counted(problems, "known security problem", "known security problems") + " in " + counted(len(c.found), "package", "packages")
		v.Text = "Of " + n + ". Begin with the critical and high ones. Your app maybe doesn't use the part with the problem. Run your tests after an update."
		if more := len(c.found) - len(v.Packages); more > 0 {
			v.Text += fmt.Sprintf(" The page has the worst %d. “oopsdex packages --json” in the terminal has all.", len(v.Packages))
		}
	case open:
		v.Title, v.Mark = "No known problem in what Oopsdex could read", "ask"
		v.Text = "It asked about " + n + ". But it couldn't read all lists."
	default:
		v.Title, v.Mark = "No known security problem in "+n, "ok"
		v.Text = "That doesn't prove that they have none. The list only has the problems that somebody found and reported."
	}
}

func (c *Checker) packageView(r packages.Result) Package {
	p := Package{Name: c.text(r.Name + " " + r.Version), Files: c.text(strings.Join(r.Files, ", ")), Fixed: c.text(r.UpdateTo), Problems: []Problem{}, Todo: []string{}, Updates: []string{}}
	if r.Above != "" { // only the last bad version is known
		p.Fixed = "newer than " + c.text(r.Above)
	}
	for _, one := range r.Problems[:min(len(r.Problems), mostProblems)] {
		p.Bad = p.Bad || one.Malicious
		name := one.ID
		if n := slices.IndexFunc(one.Aliases, func(a string) bool { return strings.HasPrefix(a, "CVE-") }); n >= 0 {
			name = one.Aliases[n]
		}
		p.Problems = append(p.Problems, Problem{ID: c.idOf(one), Title: c.text(cmp.Or(one.Title, one.ID)), How: word(one.Severity), Name: c.text(name), Use: c.use(r.Ecosystem, one)})
	}
	p.More = len(r.Problems) - len(p.Problems)
	if len(r.Problems) > 0 {
		p.How = word(r.Problems[0].Severity)
	}
	if p.Bad {
		p.How = "Malware"
	}
	fix := r.Fix()
	for line := range strings.SplitSeq(fix.Todo, "\n") {
		p.Todo = append(p.Todo, c.text(line))
	}
	for _, line := range fix.Updates {
		p.Updates = append(p.Updates, c.text(line))
	}
	p.Else = c.text(fix.Else)
	return p
}

// idOf gives a number to the page. It never gets an address to send back.
func (c *Checker) idOf(p packages.Problem) int {
	if u, err := url.Parse(p.Link); err != nil || u.Scheme != "https" {
		return 0
	}
	if c.ids[p.Link] == 0 {
		c.nextID++
		c.ids[p.Link] = c.nextID
		c.links[c.nextID] = p.Link
	}
	return c.ids[p.Link]
}

func word(s packages.Severity) string {
	return map[packages.Severity]string{packages.Critical: "Critical", packages.High: "High", packages.Medium: "Medium", packages.Low: "Low"}[s]
}

// use says whether the code of a Go project uses the part with the problem. What nobody knows must never sound fine.
func (c *Checker) use(ecosystem string, p packages.Problem) string {
	switch {
	case ecosystem != "Go":
		return ""
	case p.Use == packages.Imported:
		return c.text("Your code uses it: " + p.UsedAt)
	case p.Use == packages.NotImported:
		return "Your code doesn't use the part with this problem"
	}
	return "Nobody knows whether your code uses it"
}

func (c *Checker) notes() []string {
	out := []string{}
	l := c.list
	if n := len(l.Unread); n > 0 {
		out = append(out, "Oopsdex couldn't read "+c.text(strings.Join(l.Unread[:min(n, 5)], ", "))+", so nobody knows about the packages in there.")
	}
	if l.Elsewhere > 0 {
		out = append(out, counted(l.Elsewhere, "package comes", "packages come")+" from another place, like a private one of your company. These are never sent.")
	}
	if l.Unclear > 0 {
		out = append(out, counted(l.Unclear, "package has", "packages have")+" no exact version, so Oopsdex left them out.")
	}
	if len(l.Direct) > 0 {
		out = append(out, c.text(strings.Join(l.Direct[:min(len(l.Direct), 5)], ", "))+" doesn't have the packages that your packages need.")
	}
	return out
}

func who(l packages.List) string {
	if slices.ContainsFunc(l.Packages, func(p packages.Package) bool { return p.Ecosystem == "Packagist" }) {
		return "OSV.dev and Packagist"
	}
	return "OSV.dev"
}

func (c *Checker) text(s string) string { return c.o.Clean.Cut(s, 400) }

func counted(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}
