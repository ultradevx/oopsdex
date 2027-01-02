package watch

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/guard"
)

// Ports are the programs that wait for a connection, for the page Ports. Oopsdex only looks at them while somebody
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
	UDP     bool   `json:"udp"`     // it waits for messages with UDP, and not for connections with TCP
	At      string `json:"at"`      // the addresses where it waits
	Open    bool   `json:"open"`    // other computers can try to reach it
	Service string `json:"service"` // what normally waits at this port, or ""
	Risk    string `json:"risk"`    // why it should normally not be open, or ""

	Data    bool   `json:"data"` // normally a database
	PID     int    `json:"pid"`
	Stop    int    `json:"stop"`    // the number for the button that stops the program, or 0
	Stops   string `json:"stops"`   // "user" with a button, "docker" or "wsl" with an advice, or ""
	Also    []int  `json:"also"`    // the other ports that close with it
	AlsoUDP []int  `json:"alsoUDP"` // the same for UDP
	Stuck   bool   `json:"stuck"`   // somebody asked it to end, and it didn't
}

// waiting gives the programs that wait for a connection with TCP, and for messages with UDP.
func (w *Watch) waiting() (list []guard.Listener, unread []string) {
	list, unread = w.o.Computer.Listeners()
	if w.o.Computer.UDP != nil {
		udp, closed := w.o.Computer.UDP()
		list, unread = slices.Concat(list, udp), slices.Concat(unread, closed)
	}
	return list, unread
}

// Ports looks at the programs that wait for a connection right now.
func (w *Watch) Ports() Ports {
	out := Ports{Ports: []Port{}}
	if w.o.Computer.Listeners == nil {
		return out
	}
	list, unread := w.waiting()
	where := map[string]int{} // the program and its port → its place in the list
	for _, l := range list {
		everywhere := l.At.Addr().IsUnspecified()
		at := l.At.Addr().String()
		if everywhere {
			at = "all addresses of this computer"
		}
		key := fmt.Sprint(l.Name, "\x00", l.Program, "\x00", l.PID, "\x00", l.At.Port(), "\x00", l.UDP)
		n, ok := where[key] // mostly the same with IPv4 and IPv6
		if !ok {
			n = len(out.Ports)
			where[key] = n
			p := Port{Name: w.clean(l.Name, maxName), File: w.clean(l.Program, maxText), Port: int(l.At.Port()), UDP: l.UDP, PID: l.PID, Also: []int{}, AlsoUDP: []int{}}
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
			also := &p.Also
			if o.UDP {
				also = &p.AlsoUDP
			}
			if p.Stop != 0 && o.PID == p.PID && (o.Port != p.Port || o.UDP != p.UDP) && !slices.Contains(*also, o.Port) {
				*also = append(*also, o.Port)
			}
		}
		slices.Sort(p.Also)
		slices.Sort(p.AlsoUDP)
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
		udp := func(p Port) int { // after TCP with the same number
			if p.UDP {
				return 1
			}
			return 0
		}
		return cmp.Or(cmp.Compare(rank(a), rank(b)), strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), cmp.Compare(a.Port, b.Port), cmp.Compare(udp(a), udp(b)))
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
