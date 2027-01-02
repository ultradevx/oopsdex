package cli

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/ultradevx/oopsdex/internal/dashboard"
	"github.com/ultradevx/oopsdex/internal/guard"
)

// port is a program that waits at one port, with all the addresses where it waits.
type port struct {
	name, program string
	pid           int
	number        uint16
	everywhere    bool     // it waits at 0.0.0.0 or ::
	addresses     []string // the other addresses
	open          bool     // others in the network can try to reach it
	service       guard.Service
	known         bool // service is what normally waits at this port
}

// jsonPort is the --json format of guard --ports, one for each address. Other tools depend on it: add fields
// freely, but don't rename or remove any.
type jsonPort struct {
	Name     string `json:"name"` // "" if only an administrator can see the program
	Program  string `json:"program,omitempty"`
	PID      int    `json:"pid"`
	Address  string `json:"address"` // 0.0.0.0 or :: if it waits at all addresses
	Port     int    `json:"port"`
	OnlyHere bool   `json:"only_this_computer"`
	Service  string `json:"service,omitempty"` // what normally waits at this port
	Risk     string `json:"risk,omitempty"`    // why others shouldn't reach it. Only if they can
}

// printPorts shows the programs that wait for a connection, and who can reach them. It asks, and doesn't
// warn: many of them are open on purpose, and Oopsdex can't see the firewall.
func printPorts(w io.Writer, asJSON bool, c *Computer) error {
	var list []guard.Listener
	var unread []string
	if c.Listeners != nil {
		list, unread = c.Listeners()
	}
	if asJSON {
		return printPortsJSON(w, list, unread)
	}
	var open, here []port
	programs := map[string]bool{}
	for _, p := range portsOf(list) {
		if p.open {
			open = append(open, p)
			programs[p.key()] = true
		} else {
			here = append(here, p)
		}
	}
	none := "No program waits"
	if len(unread) > 0 { // there can be more that nobody sees
		none = "Oopsdex sees no program that waits"
	}
	switch n := len(programs); {
	case len(open) == 0 && len(here) == 0:
		dashboard.Title(w, dashboard.Calm, none+" for a connection right now.")
	case len(open) == 0:
		dashboard.Title(w, dashboard.Calm, none+" for a connection from your network.")
		dashboard.Quote(w, "  ", "Only this computer reaches "+fewPorts(here)+".")
	case n == 1:
		dashboard.Title(w, dashboard.Calm, "1 program waits for a connection, and others in your network can try to reach it.")
	default:
		dashboard.Title(w, dashboard.Calm, fmt.Sprintf("%d programs wait for a connection, and others in your network can try to reach them.", n))
	}
	for _, p := range open {
		dot := dashboard.Calm
		if p.question() {
			dot = dashboard.Careful
		}
		fmt.Fprintln(w)
		dashboard.Title(w, dot, fmt.Sprintf("%s, port %d, at %s", p.who(), p.number, p.at()))
		if p.name == "" { // Windows and macOS leave these out
			dashboard.Note(w, hiddenProgram("It belongs", "it is"))
		}
		switch {
		case p.question():
			fmt.Fprintln(w)
			dashboard.Part(w, "Why", fmt.Sprintf("This is the usual port of %s. %s So normally, only your own computer should reach it.", p.service.Name, p.service.Risk))
			dashboard.Part(w, "Do", fmt.Sprintf("If you use it only on this computer, let it wait at the address 127.0.0.1. You find this in its settings. With Docker, write the address in front of the port, like 127.0.0.1:%d:%d. Then start it again.", p.number, p.number))
		case p.known:
			dashboard.Note(w, "Normally for "+p.service.Name+".")
		}
	}
	if len(open) > 0 {
		fmt.Fprintln(w)
		if len(here) > 0 {
			dashboard.Quote(w, "", fmt.Sprintf("Only this computer reaches %d more: %s.", len(groupPorts(here)), fewPorts(here)))
		}
		dashboard.Dim(w, "Oopsdex can't see whether your firewall lets others in.")
	}
	if !slices.ContainsFunc(open, func(p port) bool { return p.name == "" }) { // otherwise, it is above already
		if slices.ContainsFunc(here, func(p port) bool { return p.name == "" }) {
			dashboard.Dim(w, hiddenProgram("A program without a name belongs", "it is"))
		}
	}
	printUnread(w, unread)
	if len(open)+len(here) == 0 {
		return nil
	}
	steps := []dashboard.Step{{Does: "Stop, pause or open one", Command: "oopsdex ports"}}
	if len(open) > 0 {
		steps = append(steps, dashboard.Step{Does: "See if your firewall is on", Command: "oopsdex guard --protection firewall"})
	}
	fmt.Fprintln(w)
	dashboard.Next(w, steps...)
	return nil
}

// isAdministrator is for tests. On Windows, Geteuid gives -1, and Windows always says which program it is.
var isAdministrator = func() bool { return os.Geteuid() == 0 }

// hiddenProgram says why a program has no name here, and how to see it.
func hiddenProgram(it, is string) string {
	if isAdministrator() {
		return it + " to the system or to a container, and Oopsdex can't see which program " + is + "."
	}
	return it + " to another user or to the system. Only an administrator can see which program " + is + ": sudo oopsdex guard --ports"
}

func printPortsJSON(w io.Writer, list []guard.Listener, unread []string) error {
	out := []jsonPort{}
	for _, l := range list {
		p := jsonPort{Name: l.Name, Program: l.Program, PID: l.PID, Address: l.At.Addr().String(), Port: int(l.At.Port()), OnlyHere: l.OnlyHere()}
		if s, ok := l.Service(); ok {
			p.Service = s.Name
			if !p.OnlyHere {
				p.Risk = s.Risk
			}
		}
		out = append(out, p)
	}
	slices.SortStableFunc(out, func(a, b jsonPort) int {
		return cmp.Or(strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), cmp.Compare(a.Port, b.Port), strings.Compare(a.Address, b.Address))
	})
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(struct {
		Ports  []jsonPort `json:"ports"`
		Unread []string   `json:"unread"`
	}{out, append([]string{}, unread...)})
}

// portsOf puts the addresses of each program and port together: mostly, one is for IPv4 and one for IPv6.
// What somebody should look at comes first, then what others can reach.
func portsOf(list []guard.Listener) []port {
	var out []port
	where := map[string]int{}
	for _, l := range list {
		key := fmt.Sprint(l.Name, "\x00", l.Program, "\x00", l.PID, "\x00", l.At.Port())
		n, ok := where[key]
		if !ok {
			n = len(out)
			where[key] = n
			p := port{name: l.Name, program: l.Program, pid: l.PID, number: l.At.Port()}
			p.service, p.known = l.Service()
			out = append(out, p)
		}
		p := &out[n]
		p.open = p.open || !l.OnlyHere()
		if l.At.Addr().IsUnspecified() {
			p.everywhere = true
		} else if a := l.At.Addr().String(); !slices.Contains(p.addresses, a) {
			p.addresses = append(p.addresses, a)
		}
	}
	slices.SortStableFunc(out, func(a, b port) int {
		return cmp.Or(cmp.Compare(a.rank(), b.rank()), strings.Compare(strings.ToLower(a.name), strings.ToLower(b.name)), cmp.Compare(a.number, b.number))
	})
	return out
}

// question says whether normally only this computer should reach it, and others can.
func (p port) question() bool { return p.open && p.known && p.service.Risk != "" }

func (p port) rank() int {
	switch {
	case p.question():
		return 0
	case p.open:
		return 1
	}
	return 2
}

// key is the same for all ports of one program. Nobody knows whether two programs without a name are the same.
func (p port) key() string {
	if p.name == "" {
		return fmt.Sprint("\x00", p.number)
	}
	return fmt.Sprint(p.name, "\x00", p.program, "\x00", p.pid)
}

func (p port) short() string {
	if p.name == "" {
		return "another program"
	}
	return printable(p.name)
}

func (p port) who() string {
	if p.pid == 0 {
		return p.short()
	}
	return fmt.Sprintf("%s (PID %d)", p.short(), p.pid)
}

func (p port) at() string {
	if p.everywhere {
		return "all addresses"
	}
	return strings.Join(p.addresses, ", ")
}

// groupPorts gives the ports of each program, in the order of the list.
func groupPorts(list []port) [][]port {
	var groups [][]port
	index := map[string]int{}
	for _, p := range list {
		n, ok := index[p.key()]
		if !ok {
			n = len(groups)
			index[p.key()] = n
			groups = append(groups, nil)
		}
		groups[n] = append(groups[n], p)
	}
	return groups
}

// fewPorts says who waits at these ports, like "redis at port 6379 and node at ports 3000 and 9229".
func fewPorts(list []port) string {
	const most = 5
	var parts []string
	for _, group := range groupPorts(list) {
		var numbers []string
		for _, p := range group {
			numbers = append(numbers, strconv.Itoa(int(p.number)))
		}
		word := "port"
		if len(numbers) > 1 {
			word = "ports"
		}
		parts = append(parts, group[0].short()+" at "+word+" "+listOf(numbers))
	}
	if len(parts) > most {
		return fmt.Sprintf("%s and %d others", strings.Join(parts[:most], ", "), len(parts)-most)
	}
	return listOf(parts)
}
