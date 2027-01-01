package watch

import (
	"net/netip"
	"reflect"
	"testing"

	"github.com/ultradevx/oopsdex/internal/guard"
)

func TestPorts(t *testing.T) {
	c := newComputer(t)
	waits := func(program, name, at string) {
		c.listeners = append(c.listeners, guard.Listener{Program: program, Name: name, At: netip.MustParseAddrPort(at)})
	}
	waits("/usr/bin/node", "node", "[::]:3000")
	waits("/opt/redis", "redis", "127.0.0.1:6379")
	waits("/opt/redis", "redis", "[::1]:6379")
	waits("", "", "0.0.0.0:5432")
	waits("", "", "[::]:5432")
	waits("/opt/a\u202eb", "a\u202eb", "192.168.1.2:80")
	c.notSeen = []string{guard.PathOf + "lsass.exe", "/proc/net/tcp6"}
	got := c.watch.Ports()
	if got.Hidden != "Oopsdex couldn't see /proc/net/tcp6." {
		t.Errorf("hidden: %q", got.Hidden)
	}
	const all = "all addresses of this computer"
	want := []Port{
		{Port: 5432, At: all, Open: true, Service: "PostgreSQL", Risk: "risk"},
		{Name: "a?b", File: "/opt/a?b", Port: 80, At: "192.168.1.2", Open: true},
		{Name: "node", File: "/usr/bin/node", Port: 3000, At: all, Open: true},
		{Name: "redis", File: "/opt/redis", Port: 6379, At: "127.0.0.1, ::1", Service: "Redis"}, // only here, so there is no risk
	}
	for i := range got.Ports {
		if got.Ports[i].Risk != "" {
			got.Ports[i].Risk = "risk"
		}
	}
	if !reflect.DeepEqual(got.Ports, want) {
		t.Errorf("got  %+v\nwant %+v", got.Ports, want)
	}
	if len(c.notices) > 0 {
		t.Errorf("it shows %q", c.notices)
	}
}
