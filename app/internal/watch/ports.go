package watch

import (
	"cmp"
	"fmt"
	"maps"
	"path/filepath"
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
	Paused  bool   `json:"paused"`  // it is frozen, by Oopsdex or by something else
	Pause   bool   `json:"pause"`   // there is a button to pause it, or to let it go on
	Runs    string `json:"runs"`    // since when, or ""
	Folder  string `json:"folder"`  // where it runs, mostly its project, or ""
	Address string `json:"address"` // for a browser, or "" if none can open it
	Web     bool   `json:"web"`     // it is probably a web app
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
	all := map[string][]guard.Listener{}
	folders := w.foldersOf(list)
	for _, l := range list {
		everywhere := l.At.Addr().IsUnspecified()
		at := l.At.Addr().String()
		if everywhere {
			at = "all addresses of this computer"
		}
		key := fmt.Sprint(l.Name, "\x00", l.Program, "\x00", l.PID, "\x00", l.At.Port(), "\x00", l.UDP)
		all[key] = append(all[key], l)
		n, ok := where[key] // mostly the same with IPv4 and IPv6
		if !ok {
			n = len(out.Ports)
			where[key] = n
			p := Port{Name: w.clean(l.Name, maxName), File: w.clean(l.Program, maxText), Port: int(l.At.Port()), UDP: l.UDP, PID: l.PID, Also: []int{}, AlsoUDP: []int{}}
			w.stopsOf(&p, l)
			if w.o.Computer.Activity != nil && l.PID > 0 {
				now, _ := w.o.Computer.Activity(l.PID)
				p.Runs, p.Paused = now.Runs(w.now()), now.Paused
			}
			p.Folder = w.clean(folders[l.PID], maxText)
			_, p.Web = l.WebApp()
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
		if p.Service == "" && !p.UDP { // a browser can't talk to a database
			p.Address = guard.WebAddress(all[key])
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

// foldersOf gives the folder of each program. A server of the system mostly runs in the top folder, which says nothing.
func (w *Watch) foldersOf(list []guard.Listener) map[int]string {
	if w.o.Computer.WorkFolders == nil {
		return nil
	}
	var pids []int
	for _, l := range list {
		if l.PID > 0 && !slices.Contains(pids, l.PID) {
			pids = append(pids, l.PID)
		}
	}
	if len(pids) == 0 {
		return nil
	}
	folders := w.o.Computer.WorkFolders(pids)
	maps.DeleteFunc(folders, func(_ int, folder string) bool { return filepath.Dir(folder) == folder })
	return folders
}

// portNow looks again who waits at a port with TCP, because the page can be older.
func (w *Watch) portNow(port, pid int) (out []guard.Listener, err error) {
	if w.o.Computer.Listeners != nil {
		list, _ := w.o.Computer.Listeners()
		for _, l := range list {
			if l.PID == pid && int(l.At.Port()) == port && !l.UDP {
				out = append(out, l)
			}
		}
	}
	if len(out) == 0 {
		return nil, errGone
	}
	return out, nil
}

// PortAddress is what the browser opens. If it doesn't look like a web app, somebody has to say yes first.
func (w *Watch) PortAddress(port, pid int, sure bool) (string, error) {
	list, err := w.portNow(port, pid)
	if err != nil {
		return "", err
	}
	if _, known := list[0].Service(); known {
		return "", &Problem{Says: "A browser can't open this port."}
	}
	if _, web := list[0].WebApp(); !web && !sure {
		return "", &Problem{Says: "Oopsdex needs a clear yes for this."}
	}
	return guard.WebAddress(list), nil
}

// PortCopy is the address for the clipboard.
func (w *Watch) PortCopy(port, pid int) (string, error) {
	list, err := w.portNow(port, pid)
	return guard.AddressToCopy(list), err
}

// PortFolder is where the program runs.
func (w *Watch) PortFolder(port, pid int) (string, error) {
	list, err := w.portNow(port, pid)
	if err != nil {
		return "", err
	}
	folder := w.foldersOf(list)[pid]
	if folder == "" {
		return "", errGone
	}
	return folder, nil
}
