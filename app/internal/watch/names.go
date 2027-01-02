package watch

import "net/netip"

// Names has the names of addresses, as the computer still knows them. They say which websites somebody visited. So only
// the page Connections asks for them, while it is open. They aren't in the View, and never in the history or in a notice.
type Names struct {
	Names map[string][]string `json:"names"` // address → its names. Nobody knows which one a program asked for
}

// Names gives the names of the addresses that are open now. The page asks again when there is a new address. Windows needs
// a moment for an answer, so Oopsdex only asks about the new ones, and forgets the names of closed connections.
func (w *Watch) Names() Names {
	out := Names{Names: map[string][]string{}}
	if w.o.Computer.Names == nil {
		return out
	}
	w.naming.Lock() // two at the same time would ask twice
	defer w.naming.Unlock()
	w.mu.Lock()
	open := map[netip.Addr]bool{}
	for _, c := range w.connections {
		open[c.Remote.Addr()] = true
	}
	w.mu.Unlock()

	known := map[netip.Addr][]string{}
	var ask []netip.Addr
	for a := range open {
		if names, ok := w.addressNames[a]; ok {
			known[a] = names
		} else {
			ask = append(ask, a)
		}
	}
	if len(ask) > 0 {
		names := w.o.Computer.Names(ask)
		for _, a := range ask {
			known[a] = names[a] // also without a name: it was asked before the connection, so it doesn't come later
		}
	}
	w.addressNames = known
	for a, names := range known {
		for _, name := range names {
			out.Names[a.String()] = append(out.Names[a.String()], w.clean(name, maxName))
		}
	}
	return out
}
