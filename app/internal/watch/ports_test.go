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
		{Name: "a?b", File: "/opt/a?b", Port: 80, At: "192.168.1.2", Open: true, Address: "http://192.168.1.2:80", Web: true},
		{Name: "node", File: "/usr/bin/node", Port: 3000, At: all, Open: true, Address: "http://localhost:3000", Web: true},
		{Name: "redis", File: "/opt/redis", Port: 6379, At: "127.0.0.1, ::1", Service: "Redis", Data: true}, // only here, so there is no risk
	}
	for i := range got.Ports {
		if got.Ports[i].Risk != "" {
			got.Ports[i].Risk = "risk"
		}
		got.Ports[i].Also, got.Ports[i].AlsoUDP = nil, nil
	}
	if !reflect.DeepEqual(got.Ports, want) {
		t.Errorf("got  %+v\nwant %+v", got.Ports, want)
	}
	if len(c.notices) > 0 {
		t.Errorf("it shows %q", c.notices)
	}
}

// UDP has lines of its own, also at the same number as TCP, and the lines of TCP stay exactly the same.
func TestPortsUDP(t *testing.T) {
	c := newComputer(t)
	waits := func(program string, pid int, at string, udp bool) guard.Listener {
		return guard.Listener{Program: program, Name: filepath.Base(program), PID: pid, At: netip.MustParseAddrPort(at), UDP: udp}
	}
	c.who = guard.StopsUser
	c.listeners = []guard.Listener{waits("/usr/sbin/dns", 5, "0.0.0.0:53", false), waits("/usr/bin/node", 6, "127.0.0.1:3000", false), waits("/usr/bin/node", 6, "127.0.0.1:3001", false)}
	tcp := c.watch.Ports().Ports
	c.udp = []guard.Listener{
		waits("/usr/sbin/dns", 5, "0.0.0.0:53", true), waits("/usr/sbin/dns", 5, "[::]:53", true), waits("/usr/sbin/dns", 5, "[::]:5353", true),
		waits("/opt/game", 7, "127.0.0.1:5432", true), waits("/opt/game", 7, "192.168.1.2:5432", true), // no PostgreSQL
	}
	c.udpNotSeen = []string{guard.PathOf + "svchost.exe", "the programs that wait for UDP messages: no"}
	got := c.watch.Ports()
	if got.Hidden != "Oopsdex couldn't see the programs that wait for UDP messages: no." {
		t.Errorf("hidden: %q", got.Hidden)
	}
	const all = "all addresses of this computer"
	dns := Port{Name: "dns", File: "/usr/sbin/dns", Port: 53, At: all, Open: true, PID: 5, Stops: "user", Also: []int{}}
	want := []Port{dns, dns, dns, {Name: "game", File: "/opt/game", Port: 5432, UDP: true, At: "127.0.0.1, 192.168.1.2", Open: true, PID: 7, Stops: "user", Also: []int{}, AlsoUDP: []int{}}}
	want[0].AlsoUDP = []int{53, 5353}
	want[1].UDP, want[1].Also, want[1].AlsoUDP = true, []int{53}, []int{5353}
	want[2].UDP, want[2].Port, want[2].Also, want[2].AlsoUDP = true, 5353, []int{53}, []int{53}
	if len(got.Ports) != 6 || len(tcp) != 3 || tcp[0].Port != 53 || len(tcp[0].AlsoUDP) != 0 {
		t.Fatalf("got %+v\nbefore %+v", got.Ports, tcp)
	}
	// node has no UDP, so its lines are exactly as before, with the same numbers for the buttons.
	if now := got.Ports[4:]; !reflect.DeepEqual(now, tcp[1:]) {
		t.Errorf("TCP is different: got %+v\nbefore %+v", now, tcp[1:])
	}
	if one := got.Ports[0].Stop; one == 0 || got.Ports[1].Stop != one || got.Ports[2].Stop != one || got.Ports[3].Stop == one || got.Ports[3].Stop == 0 {
		t.Errorf("the buttons: %+v", got.Ports)
	}
	for i := range got.Ports {
		got.Ports[i].Stop, got.Ports[i].Pause, got.Ports[i].Address, got.Ports[i].Runs = 0, false, "", ""
	}
	if !reflect.DeepEqual(got.Ports[:4], want) {
		t.Errorf("got  %+v\nwant %+v", got.Ports[:4], want)
	}
}
