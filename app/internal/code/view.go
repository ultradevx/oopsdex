package code

import (
	"fmt"
	"net/url"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/app/internal/blocks"
	"github.com/ultradevx/oopsdex/app/internal/editor"
	"github.com/ultradevx/oopsdex/internal/check"
	"github.com/ultradevx/oopsdex/internal/project"
)

// Summary is what every page needs to know, as JSON.
type Summary struct {
	Asks    string `json:"asks"`    // the name of a project: the page asks what to do with it
	Project string `json:"project"` // the name of the last one that somebody wanted to check
	Running bool   `json:"running"`
}

// View is what the page about the code shows, as JSON. Everything in it is plain text.
type View struct {
	State string `json:"state"` // one of the words below
	Title string `json:"title"`
	Text  string `json:"text"`
	Mark  string `json:"mark"` // see mark in page.js, or "" if there is something to look at

	Percent  int    `json:"percent"` // -1 if nobody knows it yet
	File     string `json:"file"`    // the file that it reads now
	Stopping bool   `json:"stopping"`

	Findings []Finding `json:"findings"`
	More     int       `json:"more"`     // how many problems aren't in Findings
	Packages []Package `json:"packages"` // npm packages that run something strange
	Missed   []Missed  `json:"missed"`   // what Oopsdex should have read, but couldn't
	Left     []Missed  `json:"left"`     // what it left out on purpose
	Editors  []string  `json:"editors"`  // the names of the editors that can open a place, or none
}

// The states of the page.
const (
	StateReady   = "ready"
	StateRunning = "running"
	StateDone    = "done"
)

// Finding is one kind of problem.
type Finding struct {
	ID     int            `json:"id"`
	Title  string         `json:"title"`
	Risk   string         `json:"risk"` // can have `code` in it
	Places []Place        `json:"places"`
	Count  int            `json:"count"` // of all places
	Fix    []blocks.Block `json:"fix"`
	Fine   []string       `json:"fine"`  // lines of the handbook without the problem
	Links  []string       `json:"links"` // only the names of the websites
}

// Place is a line of code.
type Place struct {
	ID    int    `json:"id"`
	File  string `json:"file"`
	Line  int    `json:"line"`
	Text  string `json:"text"`  // without passwords and keys, like in the terminal
	From  int    `json:"from"`  // the line where a visitor can choose the value, or 0
	Fixed string `json:"fixed"` // the same line without the problem, if that is certain
	Whole bool   `json:"whole"` // it is a whole workspace, so no editor has a button for it. See editor.CanOpen
}

// Missed is what nobody read, for one reason. It is the same as in package scan.
type Missed struct {
	Where string   `json:"where"`
	Count string   `json:"count"`
	Why   string   `json:"why"`
	Files []string `json:"files"`
	More  int      `json:"more"` // how many aren't in Files
}

const (
	// mostFirst is how many places of a problem the page shows at first, and mostPlaces how many come with each click.
	mostFirst  = 3
	mostPlaces = 50
	mostNames  = 20 // of files that nobody read
)

// Summary gives what every page shows.
func (c *Code) Summary() Summary {
	c.mu.Lock()
	defer c.mu.Unlock()
	return Summary{Asks: c.name(c.asks), Project: c.name(c.folder), Running: c.running != nil}
}

func (c *Code) name(folder string) string {
	if folder == "" {
		return ""
	}
	return c.o.Clean.Name(filepath.Base(folder))
}

// View gives what the page shows now, with this many problems at most.
func (c *Code) View(most int) View {
	c.mu.Lock()
	defer c.mu.Unlock()
	v := View{State: StateReady, Percent: -1, Findings: []Finding{}, Packages: []Package{}, Missed: []Missed{}, Left: []Missed{}, Editors: append([]string{}, c.o.Editors...)}
	switch {
	case c.running != nil:
		p := c.running.progress
		v.State, v.Title, v.Stopping = StateRunning, "Reading "+c.name(c.folder), c.running.stopping
		v.Text = "Looking for the files."
		if p.Total > 0 {
			v.File, v.Percent = c.text(p.File), min(100*p.Done/p.Total, 99)
		}
	case c.last != nil:
		c.doneView(&v, c.last, most)
	default:
		v.Title, v.Text = "Check your code", "Choose the folder of a project first."
	}
	return v
}

// doneView never says that the code is fine: Oopsdex only knows what is in its handbook.
func (c *Code) doneView(v *View, last *result, most int) {
	v.State = StateDone
	name, r := last.name, last.report
	if last.err != nil {
		v.Title, v.Text, v.Mark = "Oopsdex couldn't read "+name, c.line(why(last.err)), "ask"
		return
	}
	c.missed(v, r)
	v.Packages = c.packagesView(last.packages.strange)
	if n := len(last.packages.unread); n > 0 {
		m := Missed{Where: "npm packages", Count: counted(n, "file or folder", "files and folders"), Why: "Nobody knows what these packages run when somebody installs them.", Files: []string{}}
		for _, name := range last.packages.unread[:min(n, mostNames)] {
			m.Files = append(m.Files, c.text(name))
		}
		m.More = n - len(m.Files)
		v.Missed = append([]Missed{m}, v.Missed...)
	}
	for _, g := range last.groups[:min(len(last.groups), max(1, most))] {
		v.Findings = append(v.Findings, c.findingView(g))
	}
	v.More = len(last.groups) - len(v.Findings)

	places := 0
	for _, g := range last.groups {
		places += len(g.places)
	}
	files := r.Files + r.Others
	read := fmt.Sprintf("Oopsdex read %s of %s.", counted(files, "file", "files"), name)
	if r.Stopped {
		read = fmt.Sprintf("Oopsdex read %s of %s until then.", counted(files, "file", "files"), name)
	}
	switch found := counted(len(last.groups), "possible problem", "possible problems"); {
	case places > 0:
		v.Title = found + " in your code"
		v.Text = read
		if places > len(last.groups) {
			v.Text += fmt.Sprintf(" The problems are in %d places.", places)
		}
		v.Text += " Some of these lines can be fine, so look at each one."
		if len(v.Missed) > 0 && !r.Stopped {
			v.Text += " It couldn't read everything: what is missing is below the problems."
		}
		if r.Stopped {
			v.Title = "Stopped, with " + found
		}
	case r.Stopped:
		v.Title, v.Text, v.Mark = "The check was stopped", read, "ask"
	case r.Files == 0 && len(v.Missed) > 0:
		v.Title, v.Text, v.Mark = "Oopsdex couldn't read "+name, "It could open none of the files with code.", "ask"
	case r.Files == 0:
		v.Title, v.Mark = "Oopsdex found no code in "+name, "ask"
		v.Text = "It can read " + check.Languages(c.o.Checks) + "."
		if r.Others > 0 && len(r.Private) == 0 {
			v.Text += " It looked for passwords and keys in " + counted(r.Others, "other file", "other files") + ", and found none."
		}
	default:
		v.Title, v.Mark = "No known problem found", "ok"
		if len(v.Missed) > 0 {
			v.Title, v.Mark = "No known problem in what Oopsdex could read", "ask"
		}
		v.Text = read + " It only knows the problems in its handbook, so there can be others."
	}
	if last.packages.looked > 0 {
		v.Text += " It also looked at what " + counted(last.packages.looked, "npm package runs when somebody installs it.", "npm packages run when somebody installs them.")
	}
	if n := len(last.packages.strange); n > 0 { // this can be malware, so it comes before everything else
		strange := counted(n, "npm package to look at", "npm packages to look at")
		if v.Mark = ""; places > 0 {
			strange += ", and " + counted(len(last.groups), "possible problem", "possible problems") + " in your code"
		}
		v.Title = strange
	}
}

func (c *Code) findingView(g group) Finding {
	f := Finding{ID: g.id, Title: g.check.Title, Risk: joined(g.check.Risk), Places: c.places(g, 0, mostFirst), Count: len(g.places), Fix: blocksOf(g.check), Fine: fineOf(g.check), Links: []string{}}
	for _, link := range g.check.Links {
		if u, err := url.Parse(link); err == nil {
			f.Links = append(f.Links, strings.TrimPrefix(u.Host, "www."))
		}
	}
	return f
}

// Places gives more places of a problem, from this one on.
func (c *Code) Places(id, from int) ([]Place, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	g, err := c.find(id)
	if err != nil {
		return nil, err
	}
	return c.places(*g, max(0, from), mostPlaces), nil
}

func (c *Code) places(g group, from, most int) []Place {
	out := []Place{}
	for i := from; i < min(len(g.places), from+most); i++ {
		p := g.places[i]
		one := Place{ID: g.first + i, File: c.text(p.File), Line: p.Line, Text: c.text(p.Text), From: p.From, Whole: !editor.CanOpen(p.File)}
		if p.Fix != nil {
			one.Fixed = c.text(strings.TrimSpace(p.Fix.New))
		}
		out = append(out, one)
	}
	return out
}

// mostCode is how much of a line the page shows. Some lines of a fix are very long.
const mostCode = 200

// text is for a line of code, and for the name of a file. A tab isn't a hidden sign there.
func (c *Code) text(s string) string {
	return c.o.Clean.Cut(strings.ReplaceAll(s, "\t", "    "), mostCode)
}

func (c *Code) line(s string) string { return c.o.Clean.Text(joined(s)) }

// joined takes the ends of lines out of a text of the handbook.
func joined(s string) string { return strings.Join(strings.Fields(s), " ") }

// reasons are why Oopsdex left something out. open is for what it should have read.
var reasons = map[project.Why]struct {
	where, one, many, why string
	open                  bool
}{
	project.WhyBig:       {"Large files", "file", "files", "They have more than 1 MB. Mostly, a tool wrote such a file.", true},
	check.WhyNotText:     {"Not text", "file", "files", "They have the name of a file with code, but there is something else in them.", true},
	project.WhyPackages:  {"Packages and build results", "folder", "folders", "Other people or tools wrote what is in there. The folder of Git is one of them too.", false},
	project.WhyTests:     {"Tests", "file or folder", "files and folders", "Tests often have wrong code on purpose.", false},
	project.WhyGenerated: {"Generated code", "file", "files", "A tool wrote it.", false},
	project.WhyLink:      {"Links", "file", "files", "They lead to another place, or aren't normal files.", false},
	project.WhyOther:     {"Other files", "file", "files", "Oopsdex can't check files like these, for example pictures.", false},
	check.WhyBigOther:    {"Other large files", "file", "files", "They have more than 1 MB, and they aren't code that Oopsdex knows.", false},
}

func (c *Code) missed(v *View, r check.Report) {
	add := func(open bool, where, count, why string, names []string, n int) {
		m := Missed{Where: where, Count: count, Why: why, Files: []string{}}
		for _, name := range names[:min(len(names), mostNames)] {
			m.Files = append(m.Files, c.text(name))
		}
		if len(names) > 0 {
			m.More = n - len(m.Files)
		}
		if open {
			v.Missed = append(v.Missed, m)
		} else {
			v.Left = append(v.Left, m)
		}
	}
	files := func(n int) string { return counted(n, "file", "files") }
	switch {
	case r.Rest > 0:
		add(true, "Not read yet", files(r.Rest), "Somebody stopped the check before.", nil, r.Rest)
	case r.Stopped:
		add(true, "Not read yet", "all files", "Somebody stopped the check while Oopsdex was still looking for them.", nil, 0)
	}
	if n := len(r.Unread); n > 0 {
		add(true, "Closed for Oopsdex", counted(n, "file or folder", "files and folders"), "Your computer doesn't let Oopsdex read them.", r.Unread, n)
	}
	if n := len(r.Unclear); n > 0 {
		var names []string
		for _, u := range r.Unclear {
			names = append(names, u.File+": "+u.Reason)
		}
		add(true, "Settings that Oopsdex can't read", files(n), "In there, it only looked for simple things like passwords.", names, n)
	}
	for _, o := range r.Left {
		about, ok := reasons[o.Why]
		if !ok {
			about = reasons[project.WhyOther]
		}
		add(about.open, about.where, counted(o.Count, about.one, about.many), about.why, o.Names, o.Count)
	}
	if n := len(r.Private); n > 0 {
		add(false, "Passwords that only you have", files(n), "There are passwords or keys in them, but these files aren't in Git. Be careful if you share the folder in another way.", r.Private, n)
	}
	// What is easy to miss comes first.
	slices.SortStableFunc(v.Left, func(a, b Missed) int {
		last := func(m Missed) int {
			if m.Where == reasons[project.WhyOther].where {
				return 1
			}
			return 0
		}
		return last(a) - last(b)
	})
}

func counted(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}
