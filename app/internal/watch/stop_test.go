package watch

import (
	"errors"
	"net/netip"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ultradevx/oopsdex/internal/guard"
)

func TestStopProgram(t *testing.T) {
	before := backAfter
	backAfter = 0
	defer func() { backAfter = before }()
	c := newComputer(t)
	node := func(pid int, at string) guard.Listener {
		return guard.Listener{Program: "/usr/bin/node", Name: "node", PID: pid, At: netip.MustParseAddrPort(at)}
	}
	gone := func(bool) error {
		c.listeners = slices.DeleteFunc(c.listeners, func(l guard.Listener) bool { return l.PID == 5 })
		return nil
	}
	c.who, c.listeners, c.stopping = guard.StopsUser, []guard.Listener{node(5, "0.0.0.0:3000"), node(5, "[::]:3000"), node(5, "127.0.0.1:3001"), node(6, "127.0.0.1:4000")}, gone
	ports := c.watch.Ports().Ports
	if len(ports) != 3 || ports[0].Stop == 0 || ports[0].Stop != ports[1].Stop || ports[0].Stop == ports[2].Stop || !slices.Equal(ports[0].Also, []int{3001}) || len(ports[2].Also) > 0 || ports[0].Stops != "user" {
		t.Fatalf("got %+v", ports)
	}
	id := ports[0].Stop

	// Nothing happens without a clear yes, or for a number that nobody gave.
	if c.watch.StopProgram(id, false, false) == nil || c.watch.StopProgram(99, false, true) == nil || c.watch.StopProgram(0, false, true) == nil || len(c.stopped) > 0 {
		t.Errorf("it stopped %q", c.stopped)
	}
	// By force only after the question to the program.
	c.stopping = func(force bool) error { return guard.ErrStuck }
	err := c.watch.StopProgram(id, true, true)
	if err == nil || !strings.Contains(err.Error(), "still running") || !slices.Equal(c.stopped, []string{"5 /usr/bin/node false"}) || !c.watch.Ports().Ports[0].Stuck {
		t.Errorf("got %v and %q", err, c.stopped)
	}
	c.stopping = gone
	if err := c.watch.StopProgram(id, true, true); err != nil || c.stopped[1] != "5 /usr/bin/node true" {
		t.Errorf("got %v and %q", err, c.stopped)
	}
	got := c.watch.Ports()
	if got.Said != "node is stopped. Its ports are free now." || len(got.Ports) != 1 || got.Ports[0].PID != 6 {
		t.Errorf("got %+v", got)
	}
	if c.watch.StopProgram(id, false, true) == nil {
		t.Error("the number is used twice")
	}
	c.now = c.now.Add(time.Minute)
	if got := c.watch.Ports().Said; got != "" {
		t.Errorf("it still says %q", got)
	}
}

// With UDP, the answer is about the ports with TCP, and only for a program without them about its UDP ports. Many programs
// can share a UDP port, so a copy that was there already doesn't count as back.
func TestStopSaysUDP(t *testing.T) {
	before := backAfter
	backAfter = 0
	defer func() { backAfter = before }()
	at := func(name string, pid int, port string, udp bool) guard.Listener {
		return guard.Listener{Program: `C:\` + name + ".exe", Name: name + ".exe", PID: pid, At: netip.MustParseAddrPort("0.0.0.0:" + port), UDP: udp}
	}
	game, mdns, shared, copied := at("game", 5, "27015", true), at("game", 5, "5353", true), at("svchost", 9, "5353", true), at("game", 6, "27015", true)
	const back = "game.exe ended, but it is there again. Something starts it each time, like a service or a tool that watches your code. Stop that one instead."
	for _, one := range []struct {
		tcp, udp, udpAfter []guard.Listener
		want               string
	}{
		{udp: []guard.Listener{game}, want: "game.exe is stopped. UDP port 27015 is free now."},
		{udp: []guard.Listener{game, mdns, shared}, udpAfter: []guard.Listener{shared}, want: "game.exe is stopped. Another program still waits at UDP port 5353."},
		{udp: []guard.Listener{game, mdns}, want: "game.exe is stopped. Its ports are free now."},
		{udp: []guard.Listener{game}, udpAfter: []guard.Listener{copied}, want: back},
		{udp: []guard.Listener{game, copied}, udpAfter: []guard.Listener{copied}, want: "game.exe is stopped. Another program still waits at UDP port 27015."},
		{tcp: []guard.Listener{at("game", 5, "3000", false)}, udp: []guard.Listener{mdns, shared}, udpAfter: []guard.Listener{shared}, want: "game.exe is stopped. Port 3000 is free now."},
		{tcp: []guard.Listener{at("game", 5, "3000", false)}, udp: []guard.Listener{game}, udpAfter: []guard.Listener{at("game", 7, "27015", true)}, want: back},
	} {
		c := newComputer(t)
		c.who, c.listeners, c.udp = guard.StopsUser, one.tcp, one.udp
		c.stopping = func(bool) error { c.listeners, c.udp = nil, one.udpAfter; return nil }
		id := 0
		for _, p := range c.watch.Ports().Ports {
			if p.PID == 5 {
				id = p.Stop
			}
		}
		if err := c.watch.StopProgram(id, false, true); err != nil || c.watch.Ports().Said != one.want {
			t.Errorf("got %v and %q, want %q", err, c.watch.Ports().Said, one.want)
		}
	}
}

func TestStopSays(t *testing.T) {
	before := backAfter
	backAfter = 0
	defer func() { backAfter = before }()
	one := guard.Listener{Program: `C:\node\node.exe`, Name: "node.exe", PID: 5, At: netip.MustParseAddrPort("0.0.0.0:3000")}
	again, other := one, one
	again.PID, other.PID, other.Program = 7, 8, `C:\other.exe`
	for want, next := range map[string][]guard.Listener{
		"node.exe is stopped. Port 3000 is free now.": nil, "node.exe is stopped. Another program still waits at port 3000.": {other},
		"node.exe ended, but it is there again. Something starts it each time, like a service or a tool that watches your code. Stop that one instead.": {again},
	} {
		c := newComputer(t)
		c.who, c.listeners = guard.StopsUser, []guard.Listener{one}
		c.stopping = func(bool) error { c.listeners = next; return nil }
		if err := c.watch.StopProgram(c.watch.Ports().Ports[0].Stop, false, true); err != nil || c.watch.Ports().Said != want {
			t.Errorf("got %v and %q, want %q", err, c.watch.Ports().Said, want)
		}
	}
	for what, want := range map[error]string{guard.ErrOther: "node.exe isn't running any more, so Oopsdex stopped nothing.", errors.New("no"): "Your computer didn't let Oopsdex stop node.exe. It is still running. no"} {
		c := newComputer(t)
		c.who, c.listeners = guard.StopsUser, []guard.Listener{one}
		c.stopping = func(bool) error { return what }
		if err := c.watch.StopProgram(c.watch.Ports().Ports[0].Stop, false, true); err == nil || err.Error() != want {
			t.Errorf("got %v, want %q", err, want)
		}
	}
	for who, want := range map[guard.Stops]string{guard.StopsDocker: "docker", guard.StopsWSL: "wsl", guard.StopsNobody: ""} {
		c := newComputer(t)
		c.who, c.listeners = who, []guard.Listener{one}
		if p := c.watch.Ports().Ports[0]; p.Stops != want || p.Stop != 0 {
			t.Errorf("got %+v", p)
		}
	}
}

func TestPauseProgram(t *testing.T) {
	c := newComputer(t)
	c.who, c.listeners = guard.StopsUser, []guard.Listener{{Program: "/usr/bin/node", Name: "node", PID: 5, At: netip.MustParseAddrPort("127.0.0.1:3000")}}
	one := func() Port { return c.watch.Ports().Ports[0] }
	id := one().Stop
	if one().Pause != guard.PauseWorks() || one().Paused || !strings.Contains(one().Runs, ", for 3 hours") {
		t.Errorf("got %+v", one())
	}
	if c.watch.PauseProgram(id, true, false) == nil || c.watch.PauseProgram(99, true, true) == nil || c.watch.PauseProgram(0, true, true) == nil || len(c.stopped) > 0 {
		t.Errorf("it did %q", c.stopped)
	}
	if err := c.watch.PauseProgram(id, true, true); err != nil || !one().Paused || one().Stop != id || !strings.HasPrefix(c.watch.Ports().Said, "node is paused. ") {
		t.Errorf("got %v and %+v", err, c.watch.Ports())
	}
	if err := c.watch.PauseProgram(id, false, true); err != nil || one().Paused || c.watch.Ports().Said != "node goes on." || !slices.Equal(c.stopped, []string{"5 paused true", "5 paused false"}) {
		t.Errorf("got %v, %q and %+v", err, c.stopped, c.watch.Ports())
	}
	for why, want := range map[error]string{guard.ErrOther: "isn't running any more", guard.ErrHoldsUs: "Oopsdex runs in node.", errors.New("no"): "didn't let Oopsdex change node"} {
		c.pausing = why
		if err := c.watch.PauseProgram(id, true, true); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("got %v, want %q", err, want)
		}
	}
}

// What a button does is about the program that waits there now, and not about the one that an old page shows.
func TestPortButtons(t *testing.T) {
	c := newComputer(t)
	top, shop := filepath.VolumeName(t.TempDir())+string(filepath.Separator), filepath.Join(t.TempDir(), "sh\u202eop")
	at := func(name string, pid int, where string) guard.Listener {
		return guard.Listener{Program: "/bin/" + name, Name: name, PID: pid, At: netip.MustParseAddrPort(where)}
	}
	c.listeners = []guard.Listener{at("node", 5, "127.0.0.1:3000"), at("shop", 6, "127.0.0.1:41000"), at("redis", 7, "127.0.0.1:6379")}
	c.folders = map[int]string{5: shop, 6: top}
	ports := map[int]Port{}
	for _, p := range c.watch.Ports().Ports {
		ports[p.Port] = p
	}
	if p := ports[3000]; p.Address != "http://localhost:3000" || !p.Web || strings.Contains(p.Folder, "\u202e") || !strings.HasSuffix(p.Folder, "op") {
		t.Errorf("got %+v", p)
	}
	if ports[41000].Web || ports[41000].Address == "" || ports[41000].Folder != "" || ports[6379].Address != "" {
		t.Errorf("got %+v", ports)
	}
	if got, err := c.watch.PortAddress(3000, 5, false); err != nil || got != "http://localhost:3000" {
		t.Errorf("got %q, %v", got, err)
	}
	if got, err := c.watch.PortFolder(3000, 5); err != nil || got != shop {
		t.Errorf("got %q, %v", got, err)
	}
	if got, err := c.watch.PortCopy(6379, 7); err != nil || got != "localhost:6379" {
		t.Errorf("got %q, %v", got, err)
	}
	if got, err := c.watch.PortAddress(41000, 6, true); err != nil || got != "http://localhost:41000" {
		t.Errorf("got %q, %v", got, err)
	}
	for name, try := range map[string]func() (string, error){
		"without a yes":   func() (string, error) { return c.watch.PortAddress(41000, 6, false) },
		"a database":      func() (string, error) { return c.watch.PortAddress(6379, 7, true) },
		"another program": func() (string, error) { return c.watch.PortAddress(3000, 6, true) },
		"nobody waits":    func() (string, error) { return c.watch.PortCopy(3001, 5) },
		"the top folder":  func() (string, error) { return c.watch.PortFolder(41000, 6) },
		"no such port":    func() (string, error) { return c.watch.PortFolder(0, 0) },
	} {
		if got, err := try(); err == nil || got != "" {
			t.Errorf("%s: got %q", name, got)
		}
	}
}
