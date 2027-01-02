package watch

import (
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/app/internal/notice"
	"github.com/ultradevx/oopsdex/internal/guard"
)

// Host is a line in the hosts file that leads somewhere strange. This file decides where a name leads, before anybody asks
// a server.
type Host struct {
	ID   int    `json:"id"` // 0 if somebody knows it
	Name string `json:"name"`
	Line int    `json:"line"`
	Text string `json:"text"`
	File string `json:"file"`
	Why  string `json:"why"`
	Do   string `json:"do"`
}

// host is such a line, as the watcher remembers it.
type host struct {
	guard.Finding
	known bool
}

const hostID = "host "

// hostKey is without the number of the line, because that changes when somebody writes something above it.
func hostKey(f guard.Finding) string { return hostID + f.Setting.File + "\x00" + f.Setting.Text }

// lookAtHosts needs w.work, like everything that asks what somebody knows.
func (w *Watch) lookAtHosts() (notices []notice.Notice) {
	if w.o.Computer.Hosts == nil {
		return nil
	}
	found, unread := w.o.Computer.Hosts()
	var hosts []host
	for _, f := range found {
		if f.Setting != nil {
			hosts = append(hosts, host{f, w.known.Has(f)})
		}
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	there := map[string]bool{}
	for _, h := range hosts {
		key := hostKey(h.Finding)
		there[key] = true
		if h.known || w.hostsSeen[key] {
			continue
		}
		notices = append(notices, notice.Notice{Title: w.clean(h.Setting.Name, maxName) + " leads somewhere else", Text: "A line in your hosts file does this. Open Oopsdex to see why you should look at it.", Look: true})
	}
	if w.hostsUnread = unread; len(unread) > 0 {
		return notices // nobody knows whether the lines are still there, so they stay
	}
	w.hosts, w.hostsSeen = hosts, there // a line that goes away and comes back is new again
	return notices
}

func (w *Watch) hostsView() []Host {
	out := []Host{}
	for _, h := range w.hosts {
		s := h.Setting
		v := Host{Name: w.clean(s.Name, maxName), Line: s.Line, Text: w.clean(s.Text, maxText), File: w.clean(s.File, maxText), Why: h.Why, Do: h.Do}
		if !h.known {
			v.ID = w.idOf(hostKey(h.Finding))
		}
		out = append(out, v)
	}
	return out
}

func (w *Watch) strangeHosts() (n int) {
	for _, h := range w.hosts {
		if !h.known {
			n++
		}
	}
	return n
}

// KnowHost remembers that somebody knows a line of the hosts file. "oopsdex guard" knows it then too. If the line
// changes, it is new again.
func (w *Watch) KnowHost(id int) error {
	defer w.o.Changed()
	w.work.Lock()
	defer w.work.Unlock()
	w.mu.Lock()
	n := slices.IndexFunc(w.hosts, func(h host) bool { return id != 0 && w.ids[hostKey(h.Finding)] == id })
	if n < 0 {
		w.mu.Unlock()
		return errGone
	}
	f := w.hosts[n].Finding
	w.mu.Unlock()
	if err := w.known.Add(f); err != nil {
		return ProblemOf(strings.Replace(notSaved, "the program", "this line", 1), err)
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.names, w.knownTime, w.problem = w.known.Names(), changedAt(w.o.Known), nil
	for i := range w.hosts {
		w.hosts[i].known = w.hosts[i].known || hostKey(w.hosts[i].Finding) == hostKey(f)
	}
	return nil
}
