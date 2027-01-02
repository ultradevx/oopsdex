// Package lookup is the page Errors. It looks an error up in the handbook, like "oopsdex explain" in the terminal. All of it
// stays on this computer, and only in the memory.
package lookup

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/ultradevx/oopsdex/app/internal/blocks"
	"github.com/ultradevx/oopsdex/app/internal/clean"
	"github.com/ultradevx/oopsdex/app/internal/watch"
	"github.com/ultradevx/oopsdex/internal/explain"
	"github.com/ultradevx/oopsdex/internal/guard"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/logs"
)

// Options is what a Lookup needs.
type Options struct {
	Load    func() ([]handbook.Entry, error) // the errors of the handbook. It is called once, at the first question
	Clean   *clean.Cleaner
	Changed func() // the page shows something old now
}

// Lookup explains one text after the other. Its methods can be called at the same time.
type Lookup struct {
	o    Options
	load func() ([]handbook.Entry, error)

	mu    sync.Mutex
	stop  context.CancelFunc // of the log that it reads now, or nil
	run   int                // the number of the last question
	last  View
	links map[int][]string // the number of an error → its pages
	next  int
}

// New makes a Lookup. It reads nothing before somebody asks.
func New(o Options) *Lookup {
	return &Lookup{o: o, load: sync.OnceValues(o.Load), last: View{State: StateReady, Findings: []Finding{}, Others: []Line{}, Similar: []Finding{}}, links: map[int][]string{}}
}

// View is what the page shows, as JSON. Everything in it is plain text.
type View struct {
	State    string    `json:"state"`
	Title    string    `json:"title"`
	Text     string    `json:"text"`
	Findings []Finding `json:"findings"`
	Others   []Line    `json:"others"`  // lines that look like errors too, and that nobody knows
	Similar  []Finding `json:"similar"` // a guess, if there are no findings
}

// The states of the page.
const (
	StateReady   = "ready"
	StateRunning = "running"
	StateDone    = "done"
)

// Finding is an error that the handbook knows.
type Finding struct {
	ID    int            `json:"id"`
	Title string         `json:"title"`
	Text  string         `json:"text"` // as it is in the log, without secrets. "" for a guess
	Line  int            `json:"line"`
	Count int            `json:"count"` // how many lines have it
	Cause []blocks.Block `json:"cause"`
	Fix   []blocks.Block `json:"fix"`
	Links []string       `json:"links"` // only the names of the websites
}

// Line is a line of the log.
type Line struct {
	Text string `json:"text"`
	Line int    `json:"line"`
}

const (
	// MostText is how long a text from the page can be. A longer one comes as a file.
	MostText = 1 << 20
	mostLine = 300
)

// Look explains a text that somebody pasted.
func (l *Lookup) Look(text string) (View, error) {
	if strings.TrimSpace(text) == "" {
		return View{}, &watch.Problem{Says: "Paste an error first."}
	}
	entries, err := l.load()
	if err != nil {
		return View{}, err
	}
	report, err := explain.Text(text, entries)
	if err != nil {
		return View{}, watch.ProblemOf("Oopsdex couldn't read this text.", err)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.stop != nil {
		l.stop() // somebody wants to know something else now
	}
	l.run++
	l.stop = nil
	l.last = l.view(report, "", strings.Count(strings.TrimSpace(text), "\n") > 0)
	return l.last, nil
}

// Knows gives the title of the first error in a text that the handbook knows for certain, or "". The page Errors stays as it is.
func (l *Lookup) Knows(text string) string {
	entries, err := l.load()
	if err != nil || strings.TrimSpace(text) == "" {
		return ""
	}
	report, err := explain.Text(text, entries)
	if err != nil || len(report.Findings) == 0 {
		return ""
	}
	return report.Findings[0].Entry.Title
}

// Read explains a log. It comes from the window of the system, and never from the page. It doesn't wait.
func (l *Lookup) Read(file string) error {
	if !guard.OnThisComputer(file) {
		return &watch.Problem{Says: "Oopsdex can only read a normal file on this computer."}
	}
	f, err := os.Open(file)
	if err != nil {
		return watch.ProblemOf("Oopsdex couldn't read this log.", err)
	}
	ctx, stop := context.WithCancel(context.Background())
	name := l.o.Clean.Name(filepath.Base(file))
	l.mu.Lock()
	if l.stop != nil {
		l.stop()
	}
	l.run++
	run := l.run
	l.stop = stop
	l.last = View{State: StateRunning, Title: "Reading " + name, Findings: []Finding{}, Others: []Line{}, Similar: []Finding{}}
	l.mu.Unlock()
	l.o.Changed()
	go func() {
		defer stop()
		defer f.Close()
		entries, err := l.load()
		var report explain.Report
		if err == nil {
			report, err = explain.Log(untilStopped{ctx, f}, entries)
		}
		l.mu.Lock()
		if l.run == run {
			l.stop = nil
			switch {
			case errors.Is(err, context.Canceled):
				l.last = View{State: StateDone, Title: "Stopped", Text: "Oopsdex didn't read all of " + name + ", so nobody knows what is in it.", Findings: []Finding{}, Others: []Line{}, Similar: []Finding{}}
			case errors.Is(err, logs.ErrDamaged):
				l.last = l.view(report, name, true)
				l.last.Text += " But " + clean.Sentence(err.Error()) + " So something can be missing."
			case err != nil:
				l.last = View{State: StateDone, Title: "Oopsdex couldn't read " + name, Text: l.o.Clean.Text(clean.Sentence(err.Error())), Findings: []Finding{}, Others: []Line{}, Similar: []Finding{}}
			default:
				l.last = l.view(report, name, true)
			}
		}
		l.mu.Unlock()
		l.o.Changed()
	}()
	return nil
}

// Stop ends the log that it reads now.
func (l *Lookup) Stop() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.stop != nil {
		l.stop()
	}
}

// View gives the last answer.
func (l *Lookup) View() View {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.last
}

// Link gives the address of a page about an error. n counts from 0.
func (l *Lookup) Link(id, n int) (string, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if links := l.links[id]; n >= 0 && n < len(links) {
		return links[n], nil
	}
	return "", &watch.Problem{Says: "This isn't in the list any more."}
}

// view makes the page. lines says whether the numbers of the lines say anything. The caller holds mu.
func (l *Lookup) view(r explain.Report, file string, lines bool) View {
	clear(l.links)
	v := View{State: StateDone, Findings: []Finding{}, Others: []Line{}, Similar: []Finding{}}
	finding := func(e *handbook.Entry) Finding {
		l.next++ // never used again, so an old page opens no link of another error
		l.links[l.next] = e.Links
		f := Finding{ID: l.next, Title: e.Title, Cause: blocks.Of(e.Cause), Fix: blocks.Of(handbook.WithLabels(e.Fix, e.Tests)), Links: []string{}}
		for _, link := range e.Links {
			if u, err := url.Parse(link); err == nil {
				f.Links = append(f.Links, strings.TrimPrefix(u.Host, "www."))
			}
		}
		return f
	}
	number := func(n int) int {
		if !lines {
			return 0
		}
		return n
	}
	for _, one := range r.Findings {
		f := finding(one.Entry)
		f.Text, f.Line, f.Count = l.o.Clean.Cut(one.Text, mostLine), number(one.FirstLine), one.Count
		v.Findings = append(v.Findings, f)
	}
	unknown := r.Others
	if len(r.Findings) == 0 {
		unknown = r.Unknown
	}
	for _, u := range unknown {
		v.Others = append(v.Others, Line{l.o.Clean.Cut(u.Text, mostLine), number(u.Line)})
	}
	for _, e := range r.Similar {
		v.Similar = append(v.Similar, finding(e))
	}

	in := ""
	if file != "" {
		in = " in " + file
	}
	switch n := len(v.Findings); {
	case n == 1:
		v.Title, v.Text = "Oopsdex knows this error", "The cause and the fix are below."
		if file != "" {
			v.Title = "Oopsdex knows one error" + in
		}
	case n > 1:
		v.Title, v.Text = fmt.Sprintf("Oopsdex knows %d errors%s", n, in), "The first one is often the reason for the others."
	case len(v.Similar) > 0:
		v.Title, v.Text = "Oopsdex doesn't know this error"+in, "These look similar, but it can be something else."
	case len(v.Others) > 0:
		v.Title, v.Text = "Oopsdex doesn't know this error"+in, "It isn't in the handbook yet."
	default:
		v.Title, v.Text = "Oopsdex found no error"+in, "It looks for lines that look like one. So something can still be wrong. Paste more lines of it, or open the whole log."
	}
	if n := r.OtherCount; n > 0 {
		word := "lines look like errors"
		if n == 1 {
			word = "line looks like an error"
		}
		v.Text += fmt.Sprintf(" %d more %s, and nobody knows them yet.", n, word)
	}
	return v
}

// untilStopped ends a long log when nobody waits for it any more.
type untilStopped struct {
	ctx context.Context
	r   io.Reader
}

func (u untilStopped) Read(b []byte) (int, error) {
	if err := u.ctx.Err(); err != nil {
		return 0, err
	}
	return u.r.Read(b)
}

// Known looks an error up for the chat with Oopsie. It changes nothing on the page Errors. If nobody knows it, the title is empty.
func (l *Lookup) Known(text string) (title string, cause, fix []blocks.Block) {
	entries, err := l.load()
	if err != nil {
		return "", nil, nil
	}
	report, err := explain.Text(text, entries)
	if err != nil || len(report.Findings) == 0 {
		return "", nil, nil
	}
	e := report.Findings[0].Entry
	return e.Title, blocks.Of(e.Cause), blocks.Of(e.Fix)
}
