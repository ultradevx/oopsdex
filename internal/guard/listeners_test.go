package guard

import (
	"encoding/binary"
	"fmt"
	"net"
	"net/netip"
	"os"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestReadProcWaiting(t *testing.T) {
	line := func(at, state, inode string) string {
		return "   3: " + asLinuxWrites(at) + " 00000000:0000 " + state + " 00000000:00000000 00:00000000 00000000  1000        0 " + inode + " 1 0 20 4 32 25 -1\n"
	}
	list := "  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode\n" +
		line("0.0.0.0:5432", "0A", "6") + line("127.0.0.1:3000", "0A", "7") + line("[::]:8080", "0A", "8") +
		line("192.0.2.2:50000", "01", "9") + "  half a line\n"
	want := []socket{{"6", to("0.0.0.0:5432")}, {"7", to("127.0.0.1:3000")}, {"8", to("[::]:8080")}}
	if got := readProcWaiting([]byte(list)); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestReadLsofWaiting(t *testing.T) {
	const list = "p501\ncpostgres\nf7\nn127.0.0.1:5432\nf8\nn[::1]:5432\np777\ncnode\nf3\nn*:3000\nn192.0.2.2:3000->203.0.113.25:50000\nn*:*\n\n"
	want := []Listener{
		{Name: "postgres", PID: 501, At: to("127.0.0.1:5432")}, {Name: "postgres", PID: 501, At: to("[::1]:5432")},
		{Name: "node", PID: 777, At: to("0.0.0.0:3000")},
	}
	if got := readLsofWaiting([]byte(list)); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestReadTCPWaiting(t *testing.T) {
	number := binary.LittleEndian.AppendUint32
	port := func(b []byte, port uint16) []byte { return append(binary.BigEndian.AppendUint16(b, port), 0, 0) }
	row := func(b []byte, state uint32, at string, pid uint32) []byte {
		a := to(at)
		b = port(append(number(b, state), a.Addr().AsSlice()...), a.Port())
		return number(append(b, 0, 0, 0, 0, 0, 0, 0, 0), pid) // the other side is empty
	}
	table := row(row(number(nil, 2), 2, "0.0.0.0:27017", 4242), 5, "192.0.2.2:50000", 1)
	if got, want := readTCPWaiting(table, false), []Listener{{PID: 4242, At: to("0.0.0.0:27017")}}; !reflect.DeepEqual(got, want) {
		t.Errorf("IPv4: got %v, want %v", got, want)
	}
	if got := readTCPTable(table, false); got != nil {
		t.Errorf("a program that waits is no connection: %v", got)
	}

	b := port(number(append(number(nil, 1), to("[::1]:8443").Addr().AsSlice()...), 0), 8443)
	table = number(number(append(b, make([]byte, 24)...), 2), 77)
	if got, want := readTCPWaiting(table, true), []Listener{{PID: 77, At: to("[::1]:8443")}}; !reflect.DeepEqual(got, want) {
		t.Errorf("IPv6: got %v, want %v", got, want)
	}
}

func TestReadUDPWaiting(t *testing.T) {
	number := binary.LittleEndian.AppendUint32
	port := func(b []byte, port uint16) []byte { return append(binary.BigEndian.AppendUint16(b, port), 0, 0) }
	row := func(b []byte, at string, pid, flags uint32) []byte {
		a := to(at)
		b = number(port(append(b, a.Addr().AsSlice()...), a.Port()), pid)
		b = number(append(b, make([]byte, 4+8)...), flags) // then when it began
		return append(b, make([]byte, 4+128)...)           // and the module
	}
	table := number(nil, 4)
	table = append(number(table, 0), row(nil, "0.0.0.0:5353", 812, 1)...)
	table = append(table, row(nil, "127.0.0.1:61796", 44, 0)...) // Windows took any free port
	table = append(table, row(nil, "192.0.2.2:138", 4, 3)...)    // other flags don't matter
	table = append(table, row(nil, "0.0.0.0:0", 9, 1)...)
	table = append(table, row(nil, "0.0.0.0:7", 9, 1)...) // behind the end of the table
	want := []Listener{{PID: 812, At: to("0.0.0.0:5353"), UDP: true}, {PID: 4, At: to("192.0.2.2:138"), UDP: true}}
	if got := readUDPWaiting(append(table, make([]byte, 100)...), false); !reflect.DeepEqual(got, want) {
		t.Errorf("IPv4: got %v, want %v", got, want)
	}

	row6 := func(b []byte, at string, pid, flags uint32) []byte {
		a := to(at)
		b = port(number(append(b, a.Addr().AsSlice()...), 0), a.Port()) // with the zone of the address
		b = number(append(number(b, pid), make([]byte, 4+8)...), flags)
		return append(b, make([]byte, 4+128)...)
	}
	table = append(number(number(nil, 2), 0), row6(nil, "[::1]:47813", 77, 1)...)
	table = append(table, row6(nil, "[::]:53049", 77, 0)...)
	if got, want := readUDPWaiting(table, true), []Listener{{PID: 77, At: to("[::1]:47813"), UDP: true}}; !reflect.DeepEqual(got, want) {
		t.Errorf("IPv6: got %v, want %v", got, want)
	}
	for _, short := range [][]byte{nil, {1}, number(nil, 9), table[:100], table[:183]} {
		if got := readUDPWaiting(short, true); got != nil {
			t.Errorf("a table that is too short: got %v", got)
		}
	}
	if got := readTCPWaiting(table, true); len(got) > 0 {
		t.Errorf("UDP in the table of TCP: %v", got)
	}
}

func TestListenerService(t *testing.T) {
	for at, want := range map[string]struct {
		name       string
		here, risk bool
	}{
		"0.0.0.0:5432":     {"PostgreSQL", false, true},
		"[::1]:6379":       {"Redis", true, true},
		"[fe80::1%2]:2375": {"Docker, without a password", false, true},
		"127.0.0.1:22":     {"SSH, to work on this computer from another one", true, false},
		"[::]:3000":        {"", false, false},
	} {
		l := Listener{At: to(at)}
		s, ok := l.Service()
		if s.Name != want.name || ok != (want.name != "") || (s.Risk != "") != want.risk || l.OnlyHere() != want.here {
			t.Errorf("%s: got %+v, %v, only here: %v", at, s, ok, l.OnlyHere())
		}
		l.UDP = true
		if s, ok := l.Service(); ok || s != (Service{}) || l.OnlyHere() != want.here {
			t.Errorf("%s with UDP: got %+v, %v", at, s, ok)
		}
	}
}

// This computer finds the test itself.
func TestListeners(t *testing.T) {
	waits, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Skip(err)
	}
	defer waits.Close()
	at := netip.MustParseAddrPort(waits.Addr().String())
	list, unread := Listeners()
	n := slices.IndexFunc(list, func(l Listener) bool { return l.At == at })
	if n < 0 {
		t.Fatalf("the test isn't in %v, unread: %q", list, unread)
	}
	if l := list[n]; l.PID != os.Getpid() || !strings.HasPrefix(l.Name, "guard.test") || baseName(l.Program) != l.Name {
		t.Errorf("got %+v", l)
	}
	connections, _ := Connections()
	if slices.ContainsFunc(connections, func(c Connection) bool { return c.Remote == at }) {
		t.Error("it is also in the list of the open connections")
	}
	if udp, _ := UDPListeners(); slices.ContainsFunc(udp, func(l Listener) bool { return l.At == at }) {
		t.Error("it is also in the list of UDP")
	}
}

// The test waits at the same UDP port with IPv4 and IPv6, and at one that Windows chose.
func TestUDPListeners(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("UDP is only on Windows yet")
	}
	chosen, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Skip(err)
	}
	defer chosen.Close()
	var asked []net.PacketConn
	for range 10 { // another program can take the free port in the meantime
		free, err := net.ListenPacket("udp4", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		port := free.LocalAddr().(*net.UDPAddr).Port
		free.Close()
		four, err := net.ListenPacket("udp4", fmt.Sprintf("127.0.0.1:%d", port))
		if err != nil {
			continue
		}
		six, err := net.ListenPacket("udp6", fmt.Sprintf("[::1]:%d", port))
		if err != nil {
			four.Close()
			continue
		}
		asked = []net.PacketConn{four, six}
		break
	}
	if asked == nil {
		t.Fatal("no free port for IPv4 and IPv6")
	}
	list, unread := UDPListeners()
	for _, c := range asked {
		defer c.Close()
		at := netip.MustParseAddrPort(c.LocalAddr().String())
		n := slices.IndexFunc(list, func(l Listener) bool { return l.At == at })
		if n < 0 {
			t.Fatalf("%s isn't in %v, unread: %q", at, list, unread)
		}
		if l := list[n]; !l.UDP || l.PID != os.Getpid() || !strings.HasPrefix(l.Name, "guard.test") || baseName(l.Program) != l.Name {
			t.Errorf("got %+v", l)
		}
	}
	at := netip.MustParseAddrPort(chosen.LocalAddr().String())
	if slices.ContainsFunc(list, func(l Listener) bool { return l.At == at }) {
		t.Errorf("the port that Windows chose is in the list: %s", at)
	}
	if tcp, _ := Listeners(); slices.ContainsFunc(tcp, func(l Listener) bool { return l.UDP || l.PID == os.Getpid() }) {
		t.Errorf("UDP is in the list of TCP: %v", tcp)
	}
}
