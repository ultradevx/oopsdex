package guard

import (
	"net/netip"
	"slices"
)

// Listener is a program that waits for a connection with TCP, like a database or the server of a website. Or it waits for
// messages with UDP, like a game.
type Listener struct {
	Program string         // its file, or "" if the system doesn't say it
	Name    string         // like "postgres", or "" if nobody knows it
	PID     int            // the number of the running program, or 0
	At      netip.AddrPort // where it waits. Its address is 0.0.0.0 or :: if it waits everywhere
	UDP     bool           // it waits for messages with UDP, and not for connections with TCP
}

// OnlyHere says whether only programs on this computer reach it. All others are open for the network, if no firewall
// stops them. Nobody can see that from here.
func (l Listener) OnlyHere() bool { return l.At.Addr().IsLoopback() }

// Service is what normally waits at a port. A port is no proof: every program can take every one.
type Service struct {
	Name string // like "PostgreSQL"
	Risk string // what somebody can do who reaches it, as a whole sentence. "" if it is made for the network
}

// IsData says whether it normally has data that somebody can lose, like a database.
func (s Service) IsData() bool { return s.Risk == riskData }

const (
	riskData    = "Whoever reaches it can try to read or change the data in it. Many people run it without a good password on their own computer."
	riskControl = "Whoever reaches it can control this computer with it, and it asks for no password."
)

// services are the ones that should normally be open only for this computer, and the ones that let somebody in on purpose.
var services = []struct {
	ports []uint16
	Service
}{
	{[]uint16{5432}, Service{"PostgreSQL", riskData}},
	{[]uint16{3306, 33060}, Service{"MySQL or MariaDB", riskData}},
	{[]uint16{1433}, Service{"Microsoft SQL Server", riskData}},
	{[]uint16{27017}, Service{"MongoDB", riskData}},
	{[]uint16{6379}, Service{"Redis", riskData}},
	{[]uint16{9200, 9300}, Service{"Elasticsearch", riskData}},
	{[]uint16{5984}, Service{"CouchDB", riskData}},
	{[]uint16{11211}, Service{"Memcached", riskData}},
	{[]uint16{2375}, Service{"Docker, without a password", riskControl}},
	{[]uint16{9229}, Service{"the debugger of Node.js", riskControl}},
	{[]uint16{9222}, Service{"the debugger of Chrome", "Whoever reaches it can read every page that is open in this browser, and use the websites where you are signed in."}},
	{[]uint16{22}, Service{"SSH, to work on this computer from another one", ""}},
	{[]uint16{3389}, Service{"Remote Desktop", ""}},
	{[]uint16{5900}, Service{"sharing the screen", ""}},
	{[]uint16{139, 445}, Service{"sharing files and printers with Windows", ""}},
	{[]uint16{135}, Service{"Windows itself", ""}},
	{[]uint16{631}, Service{"printers", ""}},
}

// Service gives what normally waits at this port. ok is false for all others, and for UDP: the list is for TCP, and a UDP
// port with the same number is mostly for something else.
func (l Listener) Service() (s Service, ok bool) {
	if l.UDP {
		return Service{}, false
	}
	for _, one := range services {
		if slices.Contains(one.ports, l.At.Port()) {
			return one.Service, true
		}
	}
	return Service{}, false
}
