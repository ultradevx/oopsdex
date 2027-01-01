package guard

import (
	"encoding/binary"
	"net"
	"net/netip"
	"os"
	"reflect"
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
}
