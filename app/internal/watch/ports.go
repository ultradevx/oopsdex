package watch

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/guard"
)

// Ports are the programs that wait for a connection, for the page Connections. Oopsdex only looks at them while somebody
// has this page open, and remembers nothing.
type Ports struct {
	Ports  []Port `json:"ports"`
	Said   string `json:"said"`   // what the last click did, or ""
	Hidden string `json:"hidden"` // what nobody could see, in one sentence, or ""
}

// Port is a program that waits at one port.
type Port struct {
	Name    string `json:"name"` // "" if nobody knows the program
	File    string `json:"file"`
	Port    int    `json:"port"`
	At      string `json:"at"`      // the addresses where it waits
	Open    bool   `json:"open"`    // other computers can try to reach it
	Service string `json:"service"` // what normally waits at this port, or ""
	Risk    string `json:"risk"`    // why it should normally not be open, or ""

	Data  bool   `json:"data"` // normally a database
	PID   int    `json:"pid"`
	Stop  int    `json:"stop"`  // the number for the button that stops the program, or 0
	Stops string `json:"stops"` // "user" with a button, "docker" or "wsl" with an advice, or ""
	Also  []int  `json:"also"`  // the other ports that close with it
	Stuck bool   `json:"stuck"` // somebody asked it to end, and it didn't
}

// Ports looks at the programs that wait for a connection right now.
func (w *Watch) Ports() Ports {
	out := Ports{Ports: []Port{}}
	if w.o.Computer.Listeners == nil {
		return out
	}
	list, unread := w.o.Computer.Listeners()
	where := map[string]int{} // the program and its port → its place in the list
	for _, l := range list {
		everywhere := l.At.Addr().IsUnspecified()
		at := l.At.Addr().String()
		if everywhere {
			at = "all addresses of this computer"
		}
		key := fmt.Sprint(l.Name, "\x00", l.Program, "\x00", l.PID, "\x00", l.At.Port())
		n, ok := where[key] // mostly the same with IPv4 and IPv6
		if !ok {
			n = len(out.Ports)
			where[key] = n
			p := Port{Name: w.clean(l.Name, maxName), File: w.clean(l.Program, maxText), Port: int(l.At.Port()), PID: l.PID, Also: []int{}}
			w.stopsOf(&p, l)
			if s, ok := l.Service(); ok {
				p.Service, p.Risk, p.Data = s.Name, s.Risk, s.IsData()
			}
			out.Ports = append(out.Ports, p)
		}
		p := &out.Ports[n]
		p.Open = p.Open || !l.OnlyHere()
		if !slices.Contains(strings.Split(p.At, ", "), at) {
			p.At = strings.TrimPrefix(p.At+", "+at, ", ")
		}
	}
	for i := range out.Ports {
		p := &out.Ports[i]
		if !p.Open {
			p.Risk = ""
		}
		for _, o := range out.Ports {
			if p.Stop != 0 && o.PID == p.PID && o.Port != p.Port && !slices.Contains(p.Also, o.Port) {
				p.Also = append(p.Also, o.Port)
			}
		}
		slices.Sort(p.Also)
	}
	out.Said = w.ports.saidNow(w.now())
	slices.SortStableFunc(out.Ports, func(a, b Port) int {
		rank := func(p Port) int {
			switch {
			case p.Risk != "":
				return 0
			case p.Open:
				return 1
			}
			return 2
		}
		return cmp.Or(cmp.Compare(rank(a), rank(b)), strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), cmp.Compare(a.Port, b.Port))
	})
	var hidden []string
	for _, u := range unread {
		if !strings.HasPrefix(u, guard.PathOf) { // the program is in the list, only its folder isn't
			hidden = append(hidden, w.clean(u, maxText))
		}
	}
	if len(hidden) > 0 {
		out.Hidden = "Oopsdex couldn't see " + strings.Join(hidden, ", and ") + "."
	}
	return out
}
