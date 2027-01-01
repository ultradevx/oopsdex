package watch

import (
	"errors"
	"net/netip"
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
