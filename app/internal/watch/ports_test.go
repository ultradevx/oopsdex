package watch

import (
	"net/netip"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/ultradevx/oopsdex/internal/guard"
)

func TestNetwork(t *testing.T) {
	c := newComputer(t)
	if got := c.watch.Network(); !got.NoProxy || len(got.Settings) != 0 || got.Hidden != "" {
		t.Errorf("without a setting: got %+v", got)
	}
	c.network = []guard.NetworkSetting{{Kind: guard.NetworkDNS, Address: "1.1.1.1", For: "Wi-Fi\u202e"}}
	want := NetworkSetting{Kind: "dns", Address: "1.1.1.1", For: "Wi-Fi?", Maker: "Cloudflare"}
	if got := c.watch.Network(); !got.NoProxy || len(got.Settings) != 1 || got.Settings[0] != want {
		t.Errorf("got %+v", got)
	}
	c.netClosed = []string{"the proxy in http_proxy", "/etc/resolv.conf"}
	if got := c.watch.Network(); got.NoProxy || got.Hidden != "Oopsdex couldn't read the proxy in http_proxy, and /etc/resolv.conf." {
		t.Errorf("nobody knows whether there is a proxy: got %+v", got)
	}
	c.netClosed = nil
	c.network = append(c.network, guard.NetworkSetting{Kind: guard.NetworkProxy, Address: "127.0.0.1:8888", ByHand: true, Program: guard.Listener{Name: "proxy", Program: filepath.Join(os.TempDir(), "proxy")}})
	if got := c.watch.Network(); got.NoProxy || !got.Settings[1].Strange || !got.Settings[1].Here || got.Settings[1].Near || !got.Settings[1].Hand {
		t.Errorf("got %+v", got)
	}
	if len(c.notices) > 0 {
		t.Errorf("it shows %q", c.notices)
	}
}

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
		{Port: 5432, At: all, Open: true, Service: "PostgreSQL", Risk: "risk", Data: true},
		{Name: "a?b", File: "/opt/a?b", Port: 80, At: "192.168.1.2", Open: true},
		{Name: "node", File: "/usr/bin/node", Port: 3000, At: all, Open: true},
		{Name: "redis", File: "/opt/redis", Port: 6379, At: "127.0.0.1, ::1", Service: "Redis", Data: true}, // only here, so there is no risk
	}
	for i := range got.Ports {
		if got.Ports[i].Risk != "" {
			got.Ports[i].Risk = "risk"
		}
		got.Ports[i].Also = nil
	}
	if !reflect.DeepEqual(got.Ports, want) {
		t.Errorf("got  %+v\nwant %+v", got.Ports, want)
	}
	if len(c.notices) > 0 {
		t.Errorf("it shows %q", c.notices)
	}
}
