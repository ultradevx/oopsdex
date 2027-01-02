package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ultradevx/oopsdex/internal/dashboard"
	"github.com/ultradevx/oopsdex/internal/guard"
	"github.com/ultradevx/oopsdex/internal/redact"
)

const (
	// connectionPause is how often guard --watch looks at the open connections.
	connectionPause = 5 * time.Second
	// looksPerStart is how many of these looks come for one look at the programs that start by
	// themselves, every 30 seconds. That look takes longer, and these change rarely.
	looksPerStart = 6
)

// watchComputer shows what is new on the computer until somebody ends it.
func watchComputer(c *Computer, watcher *guard.Watcher, hide *redact.Redactor, wait func() bool, stdout, stderr io.Writer) int {
	if wait == nil {
		var done func()
		wait, done = untilStopped(connectionPause)
		defer done()
	}
	show := func(events []guard.Event) {
		for _, e := range events {
			printEvent(stdout, hide, time.Now(), e)
		}
	}
	connections, unread := c.Connections()
	show(watcher.LookAtConnections(connections))
	if len(unread) > 0 {
		fmt.Fprintln(stderr)
		say(stderr, "It can't see the program behind every connection. This lists the others: oopsdex guard --connections")
	}
	fmt.Fprintln(stderr)
	say(stderr, "Now it shows only what is new. Ctrl+C ends it.")
	for look := 1; wait(); look++ {
		if look%looksPerStart == 0 {
			show(watcher.LookAtStarts(c.Starts()))
		}
		connections, _ := c.Connections()
		show(watcher.LookAtConnections(connections))
	}
	printLeftOut(stdout, watcher.LeftOut())
	return exitOK
}

// printEvent prints one new thing, with the time in front.
func printEvent(w io.Writer, hide *redact.Redactor, now time.Time, e guard.Event) {
	at := now.Format("15:04") + "  "
	fmt.Fprintln(w)
	if len(e.Findings) > 0 {
		printFinding(w, hide, at, e.Findings[0], e.Findings[1:]...)
		return
	}
	s, what := e.Start, e.Start.Title()+" now"
	if e.Changed {
		what = "starts with another command now"
	}
	dashboard.Title(w, dashboard.Calm, at+printable(s.Name+" "+what))
	dashboard.Quote(w, "  ", printable(shortened(hide.Line(s.Command))))
	if s.Script != "" {
		dashboard.Quote(w, "  ", "Runs "+printable(hide.Line(s.Script)))
	}
	for line := range strings.SplitSeq(startedBy(*s, hide), "\n") {
		dashboard.Quote(w, "  ", line)
	}
	dashboard.Note(w, "It has no known sign of malware. If you just installed or updated something, this is normal.")
}

// talker is a program with all its open connections.
type talker struct {
	Name        string       `json:"name"`
	Program     string       `json:"program,omitempty"` // its file
	Connections []jsonRemote `json:"connections"`
	// TrustedFolder is set if a warning is left out because the program is in this folder.
	TrustedFolder string `json:"left_out_by_trusted_folder,omitempty"`
}

type jsonRemote struct {
	PID     int    `json:"pid"`
	Address string `json:"address"`
	Port    int    `json:"port"`
	// Names are the names that the computer knows for the address. Another program can have asked for them.
	Names []string `json:"names,omitempty"`
	// UDP is set for UDP, which only Linux shows yet. It has no real connection: the program chose the other side.
	UDP bool `json:"udp,omitempty"`
}

// talkers puts the connections of each program together.
func talkers(list []guard.Connection) []talker {
	out := []talker{}
	list = slices.Clone(list)
	slices.SortStableFunc(list, func(a, b guard.Connection) int {
		if n := strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); n != 0 {
			return n
		}
		if n := strings.Compare(a.Program, b.Program); n != 0 {
			return n
		}
		if n := a.Remote.Compare(b.Remote); n != 0 {
			return n
		}
		if a.UDP != b.UDP {
			if a.UDP {
				return 1
			}
			return -1
		}
		return a.PID - b.PID
	})
	for _, c := range list {
		if n := len(out); n == 0 || out[n-1].Name != c.Name || out[n-1].Program != c.Program {
			out = append(out, talker{Name: c.Name, Program: c.Program})
		}
		t := &out[len(out)-1]
		t.Connections = append(t.Connections, jsonRemote{PID: c.PID, Address: c.Remote.Addr().String(), Port: int(c.Remote.Port()), UDP: c.UDP})
	}
	return out
}

// printConnections shows which program talks to which addresses right now.
func printConnections(w io.Writer, asJSON bool, c *Computer, folders *guard.Folders) error {
	list, unread := c.Connections()
	leftOut := trustedPrograms(list, folders)
	programs := talkers(list)
	why := addNames(programs, c)
	if asJSON {
		for i := range programs {
			programs[i].TrustedFolder = leftOut[programs[i].Program]
		}
		// Other tools depend on it: add fields freely, but don't rename or remove any.
		enc := json.NewEncoder(w)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		return enc.Encode(struct {
			Programs []talker `json:"programs"`
			Unread   []string `json:"unread"`
			Names    string   `json:"names_missing,omitempty"`
		}{programs, append([]string{}, unread...), why})
	}
	if len(programs) == 0 {
		dashboard.Title(w, dashboard.Calm, "Oopsdex sees no program with an open connection right now.")
	} else {
		dashboard.Title(w, dashboard.Calm, count(len(programs), "program has an open connection", "programs have open connections")+" right now")
	}
	for _, t := range programs {
		var pids []int
		var addresses []string
		times := map[string]int{}
		names := map[string][]string{}
		for _, r := range t.Connections {
			pids = append(pids, r.PID)
			address := net.JoinHostPort(r.Address, strconv.Itoa(r.Port))
			if r.UDP {
				address += " (UDP)"
			}
			if times[address]++; times[address] == 1 {
				addresses = append(addresses, address)
				names[address] = r.Names
			}
		}
		slices.Sort(pids)
		fmt.Fprintln(w)
		dashboard.Title(w, dashboard.Calm, fmt.Sprintf("%s (PID %s)", printable(t.Name), strings.Trim(strings.ReplaceAll(fmt.Sprint(slices.Compact(pids)), " ", ", "), "[]")))
		if t.Program != "" {
			dashboard.Quote(w, "  ", printable(t.Program))
		}
		if folder := leftOut[t.Program]; folder != "" {
			dashboard.Quote(w, "  ", "No warning, because it is in "+printable(folder)+", a folder that you trust.")
		}
		for _, a := range addresses {
			line := a
			if times[a] > 1 {
				line = fmt.Sprintf("%s  (%d connections)", a, times[a])
			}
			if n := names[a]; len(n) > 0 {
				line += "  probably " + fewNames(n)
			}
			dashboard.Quote(w, "  ", "→ "+line)
		}
	}
	printUnread(w, unread)
	if why != "" && len(programs) > 0 {
		fmt.Fprintln(w)
		dashboard.Dim(w, why)
	}
	if len(programs) == 0 {
		return nil
	}
	fmt.Fprintln(w)
	dashboard.Next(w, dashboard.Step{Does: "See which programs others in your network can try to reach", Command: "oopsdex guard --ports"})
	return nil
}

// addNames puts the names into the connections that the computer knows for their addresses. why says
// what is missing, or is "".
func addNames(programs []talker, c *Computer) (why string) {
	if c.Names == nil || len(programs) == 0 {
		return ""
	}
	var ask []netip.Addr
	for _, t := range programs {
		for _, r := range t.Connections {
			if a, err := netip.ParseAddr(r.Address); err == nil && !slices.Contains(ask, a) {
				ask = append(ask, a)
			}
		}
	}
	names, why := c.Names(ask)
	for _, t := range programs {
		for i := range t.Connections {
			a, _ := netip.ParseAddr(t.Connections[i].Address)
			t.Connections[i].Names = names[a]
		}
	}
	return why
}

// fewNames shows the first names of an address. Thousands of websites can be behind one address.
func fewNames(names []string) string {
	const most = 3
	if len(names) <= most {
		return strings.Join(names, ", ")
	}
	return fmt.Sprintf("%s and %d more", strings.Join(names[:most], ", "), len(names)-most)
}
