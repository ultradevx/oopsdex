package web

import (
	"fmt"
	"strings"
	"time"

	"github.com/ultradevx/oopsdex/app/internal/watch"
	"github.com/ultradevx/oopsdex/internal/peek"
)

// AI says whether the AI tools on this computer see the requests, and if one looked.
type AI struct {
	On   bool   `json:"on"`
	Says string `json:"says"` // who looked, or "" while it is off
}

// shared is the open door for the AI tools, and who came through it. It is off until somebody turns it on, for one app.
type shared struct {
	door *peek.Door

	last   time.Time    // when an AI tool looked, or zero
	seen   map[int]bool // the requests that it saw, at least in the list
	opened map[int]bool // the ones with everything in them
}

// Share lets the AI tools on this computer see the requests, or ends that. Stop ends it too.
func (w *Web) Share(on bool) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !on {
		w.unshare()
		return nil
	}
	switch {
	case w.recorder == nil:
		return errStopped
	case w.shared.door != nil:
		return nil // the second half of a double click
	}
	door, err := peek.Open(w.o.Data, source{w, w.session})
	if err != nil {
		return watch.ProblemOf("Oopsdex couldn't open the way for the AI tools.", err)
	}
	w.shared = shared{door: door, seen: map[int]bool{}, opened: map[int]bool{}}
	return nil
}

// unshare closes the door. The caller holds mu.
func (w *Web) unshare() {
	if w.shared.door != nil {
		w.shared.door.Close()
	}
	w.shared = shared{}
}

// ai is for the page. The caller holds mu.
func (w *Web) ai() AI {
	s := w.shared
	switch {
	case s.door == nil:
		return AI{}
	case s.last.IsZero():
		return AI{On: true, Says: "No AI tool has looked yet."}
	}
	says := "An AI tool looked at " + s.last.Format("15:04:05") + ". It saw "
	switch {
	case len(s.seen) == 0:
		says += "no request."
	case len(s.opened) == 0:
		says += many(len(s.seen), "request") + " in the list."
	default:
		says += fmt.Sprintf("%s, %d of them with everything.", many(len(s.seen), "request"), len(s.opened))
	}
	return AI{On: true, Says: says}
}

func many(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return fmt.Sprintf("%d %ss", n, word)
}

// source is what an AI tool sees. It is the same as the page shows with everything hidden: a value that somebody looks at
// there never comes here, and the AI doesn't even hear that there is a button for it.
type source struct {
	w *Web
	s *session // only the requests to this app
}

// saw remembers that an AI tool looked. ok is false if somebody turned it off in the meantime.
func (o source) saw(change func(s *shared)) (ok bool) {
	o.w.mu.Lock()
	defer o.w.mu.Unlock()
	if o.w.session != o.s || o.w.shared.door == nil {
		return false
	}
	o.w.shared.last = time.Now()
	change(&o.w.shared)
	return true
}

func (o source) List(q peek.Question) peek.List {
	v := o.w.View("")
	l := peek.List{App: line(v.Name), Port: v.Port, Total: len(v.Rows)}
	for _, r := range v.Rows {
		if len(l.Rows) < q.Most && (r.Failed || !q.Failed) {
			l.Rows = append(l.Rows, peekRow(r))
		}
	}
	if !o.saw(func(s *shared) {
		for _, r := range l.Rows {
			s.seen[r.ID] = true
		}
	}) {
		return peek.List{}
	}
	return l
}

func peekRow(r Row) peek.Row {
	return peek.Row{ID: r.ID, Method: r.Method, Path: r.URL, Status: r.Status, Means: r.Means, Time: r.Time, Took: r.Took, Failed: r.Failed, Slow: r.Slow}
}

func (o source) Request(id int) (peek.Request, bool) {
	d, err := o.w.Details(id)
	if err != nil {
		o.saw(func(*shared) {})
		return peek.Request{}, false
	}
	side := func(m Message) peek.Message {
		out := peek.Message{Body: m.Body, Note: strings.TrimSpace(m.Note)}
		for _, h := range m.Headers {
			out.Headers = append(out.Headers, h.Name+": "+h.Value)
		}
		return out
	}
	r := peek.Request{Row: peekRow(d.Row), About: strings.TrimSpace(d.Title + " " + d.Text), Known: d.Known, Sent: side(d.Sent), Came: side(d.Came)}
	r.LogNotes = strings.TrimSpace(d.Log.Says + " " + strings.Join(d.Log.Notes, " "))
	for _, f := range d.Log.Files {
		r.Log = append(r.Log, peek.LogLines{Name: f.Name, Lines: f.Text, Known: f.Known})
	}
	return r, o.saw(func(s *shared) { s.seen[id], s.opened[id] = true, true })
}
