package guard

import (
	"fmt"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

// Event is something that is new on the computer.
type Event struct {
	Start      *Start // a program that starts by itself. One of the two is set
	Connection *Connection
	Changed    bool      // the program started by itself before too, but with another command
	Findings   []Finding // why somebody should look at it. Empty if it is only new
}

// Watcher compares each look at the computer with the ones before, and says each thing once. It
// looks at nothing itself: it gets what Starts and Connections found.
type Watcher struct {
	signs  []handbook.Sign
	known  *Known
	looked bool // the first look at the programs that start by themselves is over
	unread []string
	seen   map[string]bool

	folders *Folders
	leftOut map[string]int // a trusted folder → how many programs it hid
}

// Trust leaves out connections of programs in these folders, if only their place or their missing
// signature would be the reason for a warning.
func (w *Watcher) Trust(folders *Folders) { w.folders = folders }

// LeftOut says how many programs were left out because of each trusted folder.
func (w *Watcher) LeftOut() map[string]int { return w.leftOut }

// NewWatcher makes a Watcher that leaves out what somebody already knows.
func NewWatcher(signs []handbook.Sign, known *Known) *Watcher {
	return &Watcher{signs: signs, known: known, seen: map[string]bool{}}
}

// LookAtStarts gets the result of Starts. The first time, it gives only programs with a finding: the
// others were there before. After that, it also gives each new program. One that disappears and comes
// back isn't new, because sometimes the system just can't answer.
func (w *Watcher) LookAtStarts(starts []Start, unread []string) []Event {
	var events []Event
	var names []string
	for _, s := range starts {
		fresh := w.first("start", s.id())
		name := withoutVersion(s.Name + "\x00" + s.From)
		names = append(names, name)
		e := Event{Start: &s, Changed: fresh && w.seen["name\x00"+name]}
		trusted := false
		for _, f := range s.Judge(w.signs) {
			why := f.Why
			if f.Sign != nil {
				why = f.Sign.ID
			}
			if !w.first("finding", s.Name, s.From, s.Command, versionOf(s.Program), versionOf(s.Script), why) {
				continue
			}
			if w.known.Has(f) {
				trusted = true
				continue
			}
			e.Findings = append(e.Findings, f)
		}
		if len(e.Findings) > 0 || fresh && w.looked && !trusted && !w.wasUnread(s.From, unread) {
			events = append(events, e)
		}
	}
	for _, name := range names { // only now: one program can have several commands
		w.seen["name\x00"+name] = true
	}
	if w.looked {
		w.unread = slices.DeleteFunc(w.unread, func(place string) bool { return !slices.Contains(unread, place) })
	} else {
		w.unread = slices.Clone(unread)
	}
	w.looked = true
	return events
}

// wasUnread says whether nobody could read a place until now, like the task scheduler while Windows
// still starts. What is there isn't new.
func (w *Watcher) wasUnread(from string, unread []string) bool {
	return slices.ContainsFunc(w.unread, func(place string) bool {
		return (from == place || strings.HasPrefix(from, place+":") || strings.HasPrefix(from, place+`\`)) && !slices.Contains(unread, place)
	})
}

// LookAtConnections gets the list of Connections, and gives each program once that is in an unusual
// place and has an open connection, also the first time.
func (w *Watcher) LookAtConnections(connections []Connection) []Event {
	var events []Event
	for _, c := range connections {
		if found := c.Judge(); len(found) > 0 && w.first("connection", c.id()) && !w.known.Has(found[0]) {
			if folder, ok := w.folders.Trusts(c.Program); ok {
				if w.leftOut == nil {
					w.leftOut = map[string]int{}
				}
				w.leftOut[folder]++
				continue
			}
			events = append(events, Event{Connection: &c, Findings: found})
		}
	}
	return events
}

// Forget lets a program with a finding be new once more, by the name of the finding. It is for
// somebody who doesn't want to leave it out any more.
func (w *Watcher) Forget(name string) {
	finding := "finding\x00" + name + "\x00"
	delete(w.seen, "connection\x00"+Connection{Program: name}.id())
	maps.DeleteFunc(w.seen, func(key string, _ bool) bool { return strings.HasPrefix(key, finding) })
}

// first says whether something is seen for the first time, and remembers it.
func (w *Watcher) first(parts ...string) bool {
	key := strings.Join(parts, "\x00")
	if w.seen[key] {
		return false
	}
	w.seen[key] = true
	return true
}

// id is the same after an update that only changes the version in the path of the program or in its
// name, as Chrome does.
func (s Start) id() string {
	command := s.Command
	if s.Program != "" {
		command = strings.Replace(command, s.Program, withoutVersion(s.Program), 1)
	}
	return withoutVersion(s.Name) + "\x00" + withoutVersion(s.From) + "\x00" + command
}

var version = regexp.MustCompile(`\d+(\.\d+)+|\{[0-9A-Fa-f-]{36}\}`)

func withoutVersion(text string) string { return version.ReplaceAllString(text, "#") }

// versionOf changes when somebody replaces the file. It doesn't read the content, because that takes
// long.
func versionOf(program string) string {
	if !filepath.IsAbs(program) {
		return "" // it would be another file in the folder of Oopsdex
	}
	info, err := stat(program)
	if err != nil {
		return ""
	}
	return fmt.Sprint(info.Size(), info.ModTime().UnixNano())
}
