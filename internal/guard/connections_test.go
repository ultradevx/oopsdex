package guard

import (
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func to(address string) netip.AddrPort { return netip.MustParseAddrPort(address) }

// asLinuxWrites turns an address into the text of /proc/net/tcp, which is different on each kind of
// processor.
func asLinuxWrites(address string) string {
	addr := to(address)
	text := ""
	for four := range slices.Chunk(addr.Addr().AsSlice(), 4) {
		text += fmt.Sprintf("%08X", binary.NativeEndian.Uint32(four))
	}
	return text + fmt.Sprintf(":%04X", addr.Port())
}

func TestReadProcNet(t *testing.T) {
	line := func(remote, state, inode string) string {
		return "   3: 020200C0:D7FE " + asLinuxWrites(remote) + " " + state + " 00000000:00000000 00:00000000 00000000  1000        0 " + inode + " 1 0000000057d911f5 20 4 32 25 -1\n"
	}
	list := "  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode\n" +
		line("203.0.113.24:443", "01", "78648") +
		line("127.0.0.1:5432", "01", "5") + // this computer
		line("0.0.0.0:0", "0A", "6") + // waits for connections
		line("203.0.113.25:443", "06", "0") + // over
		line("203.0.113.26:443", "01", "0") + // nobody has accepted it
		line("[2001:db8::24]:8443", "01", "7") +
		line("[::1]:80", "01", "8") +
		line("[::ffff:203.0.113.27]:22", "01", "9") + // IPv4 in a list of IPv6
		line("[::ffff:127.0.0.1]:22", "01", "10") +
		"  half a line\n   3: 020200C0:D7FE XX:01BB 01 a b c d e 11 f\n"
	want := []socket{{"78648", to("203.0.113.24:443")}, {"7", to("[2001:db8::24]:8443")}, {"9", to("203.0.113.27:22")}}
	if got := readProcNet([]byte(list)); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if binary.NativeEndian.Uint16([]byte{1, 0}) == 1 { // a real line, from a computer with x86
		const real = "   3: 020200C0:D7FE 187100CB:01BB 01 00000000:00000000 00:00000000 00000000     0        0 78648 1 0000000057d911f5 20 4 32 25 -1\n"
		if got := readProcNet([]byte(real)); !reflect.DeepEqual(got, want[:1]) {
			t.Errorf("got %v, want %v", got, want[:1])
		}
	}
}

func TestInAppImage(t *testing.T) {
	const mounts = "/dev/vda / ext4 rw 0 0\nEditor.AppImage /tmp/.mount_EditorAbCdEf fuse.Editor.AppImage ro,nosuid 0 0\ntmpfs /tmp/.mount_other tmpfs rw 0 0\n"
	for program, want := range map[string]bool{
		"/tmp/.mount_EditorAbCdEf/usr/bin/editor": true,
		"/tmp/.mount_EditorAbCdEfg/run":           false, // a folder that only has nearly the name
		"/tmp/.mount_other/run":                   false,
		"/tmp/run":                                false,
	} {
		if got := inAppImage(program, []byte(mounts)); got != want {
			t.Errorf("%s: got %v", program, got)
		}
	}
}

func TestReadLsof(t *testing.T) {
	const list = "p501\ncGoogle Chrome Helper\nf23\nn192.0.2.2:51586->203.0.113.24:443\nf24\nn[2001:db8::2]:51587->[2001:db8::24]:443\nf25\nn127.0.0.1:51588->127.0.0.1:3000\n" +
		"p777\ncnode\nf3\nn192.0.2.2:3000->203.0.113.25:50000\nf4\nn*:3000\n\n"
	want := []Connection{
		{Name: "Google Chrome Helper", PID: 501, Remote: to("203.0.113.24:443")},
		{Name: "Google Chrome Helper", PID: 501, Remote: to("[2001:db8::24]:443")},
		{Name: "node", PID: 777, Remote: to("203.0.113.25:50000")},
	}
	if got := readLsof([]byte(list)); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	const programs = "p501\nftxt\nn/Applications/Google Chrome.app/Contents/MacOS/Google Chrome\nftxt\nn/usr/lib/dyld\np777\nftxt\nn/Users/sara/.nvm/bin/node\n"
	if got := readLsofPrograms([]byte(programs)); !reflect.DeepEqual(got, map[int]string{501: "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome", 777: "/Users/sara/.nvm/bin/node"}) {
		t.Errorf("got %v", got)
	}
}

func TestReadTCPTable(t *testing.T) {
	number := binary.LittleEndian.AppendUint32
	port := func(b []byte, port uint16) []byte { return append(binary.BigEndian.AppendUint16(b, port), 0, 0) }
	row := func(b []byte, state uint32, remote string, pid uint32) []byte {
		r := to(remote)
		b = append(number(b, state), 192, 0, 2, 2)
		b = append(port(b, 51586), r.Addr().AsSlice()...)
		return number(port(b, r.Port()), pid)
	}
	table := number(nil, 3)
	table = row(table, 5, "203.0.113.24:443", 4242)
	table = row(table, 11, "203.0.113.25:443", 0) // over
	table = row(table, 5, "127.0.0.1:5432", 4242)
	table = row(table, 5, "203.0.113.99:1", 1) // behind the end of the table
	want := []Connection{{PID: 4242, Remote: to("203.0.113.24:443")}}
	if got := readTCPTable(append(table, make([]byte, 100)...), false); !reflect.DeepEqual(got, want) {
		t.Errorf("IPv4: got %v, want %v", got, want)
	}

	row6 := func(b []byte, state uint32, remote string, pid uint32) []byte {
		r := to(remote)
		b = append(b, make([]byte, 16)...)
		b = port(number(b, 0), 51586)
		b = append(b, r.Addr().AsSlice()...)
		b = port(number(b, 0), r.Port())
		return number(number(b, state), pid)
	}
	table = row6(number(nil, 2), 5, "[2001:db8::24]:8443", 77)
	table = row6(table, 5, "[::1]:80", 77)
	want = []Connection{{PID: 77, Remote: to("[2001:db8::24]:8443")}}
	if got := readTCPTable(table, true); !reflect.DeepEqual(got, want) {
		t.Errorf("IPv6: got %v, want %v", got, want)
	}
	for _, short := range [][]byte{nil, {1}, number(nil, 9), table[:30]} {
		if got := readTCPTable(short, true); got != nil {
			t.Errorf("a table that is too short: got %v", got)
		}
	}
}

func TestJudgeConnection(t *testing.T) {
	for _, c := range []struct {
		program string
		signed  Signed
		want    string // a part of the reason, or "" for a program without a finding
	}{
		{"/tmp/.x/run", Unknown, "temporary files"},
		{`C:\Users\Sara\AppData\Local\Temp\setup.exe`, Valid, "temporary files"},
		{`C:\Users\Sara\Downloads\game.exe`, Valid, "downloads"},
		{"/private/var/folders/ab/cd/T/AppTranslocation/12/d/Game.app/Contents/MacOS/Game", Valid, "downloads"},
		{`C:\Users\Sara\AppData\Roaming\a.exe`, Unsigned, "Nobody signed it"},
		{`C:\Users\Sara\AppData\Local\Discord\Discord.exe`, Valid, ""},
		{"/home/sara/.local/bin/tool", Unknown, ""}, // Linux has no signatures
		{"/usr/bin/curl", Unknown, ""},
		{"", Unknown, ""},
	} {
		got := Connection{Program: c.program, Signed: c.signed}.Judge()
		if c.want == "" && len(got) != 0 || c.want != "" && (len(got) != 1 || !strings.Contains(got[0].Why, c.want) || got[0].Name() != c.program) {
			t.Errorf("%s: got %+v, want %q", c.program, got, c.want)
		}
	}
}

func TestSignedOnce(t *testing.T) {
	file := filepath.Join(t.TempDir(), "run")
	asked := 0
	ask := func(string) Signed { asked++; return Valid }
	if got := signedOnce(file, ask); got != Unknown || asked != 0 {
		t.Errorf("a missing file: got %v, asked %d times", got, asked)
	}
	os.WriteFile(file, []byte("one"), 0o755)
	for range 3 {
		if got := signedOnce(file, ask); got != Valid || asked != 1 {
			t.Errorf("got %v, asked %d times", got, asked)
		}
	}
	os.WriteFile(file, []byte("another one"), 0o755)
	if signedOnce(file, ask); asked != 2 {
		t.Errorf("the file changed, and it was asked %d times", asked)
	}
}

// TestConnections opens a real connection from this test to itself, over an address that isn't
// loopback. GitHub runs it on Windows and macOS too.
func TestConnections(t *testing.T) {
	if runtime.GOOS == "windows" && os.Getenv("CI") == "" {
		t.Skip("the firewall of Windows would ask whether this test may listen")
	}
	address := ""
	all, _ := net.InterfaceAddrs()
	for _, a := range all {
		if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && !n.IP.IsLoopback() && !n.IP.IsLinkLocalUnicast() {
			address = n.IP.String()
			break
		}
	}
	if address == "" {
		t.Skip("this computer has no address besides loopback")
	}
	listener, err := net.Listen("tcp", net.JoinHostPort(address, "0"))
	if err != nil {
		t.Skip(err)
	}
	defer listener.Close()
	client, err := net.DialTimeout("tcp", listener.Addr().String(), 5*time.Second)
	if err != nil {
		t.Skip(err)
	}
	defer client.Close()
	server, err := listener.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()

	list, unread := Connections()
	t.Logf("%d connections, unread: %q", len(list), unread)
	i := slices.IndexFunc(list, func(c Connection) bool { return c.Remote.String() == listener.Addr().String() })
	if i < 0 {
		t.Fatalf("the connection to %s is missing in %+v", listener.Addr(), list)
	}
	c := list[i]
	mine, _ := os.Executable()
	want, err1 := os.Stat(mine)
	got, err2 := os.Stat(c.Program)
	if err := errors.Join(err1, err2); err != nil || !os.SameFile(want, got) || c.PID != os.Getpid() || c.Name != baseName(c.Program) {
		t.Errorf("got %+v, want %s with PID %d, %v", c, mine, os.Getpid(), err)
	}
	// "go test" puts this program into the temporary folder.
	if placeOf(mine) == placeTemporary && len(c.Judge()) != 1 {
		t.Errorf("%s has no finding", c.Program)
	}
	for _, c := range list {
		if c.Remote.Addr().IsLoopback() || c.PID == 0 || c.Name == "" {
			t.Errorf("got %+v", c)
		}
	}
	server.Close()
	client.Close()
	list, _ = Connections()
	if slices.ContainsFunc(list, func(c Connection) bool { return c.Remote.String() == listener.Addr().String() }) {
		t.Error("a closed connection is still there")
	}
}

// TestRealLsof reads what the lsof of this computer prints. macOS uses it, and Linux often has it too.
func TestRealLsof(t *testing.T) {
	if _, err := exec.LookPath("lsof"); err != nil {
		t.Skip("there is no lsof")
	}
	pid := os.Getpid()
	out, _ := exec.Command("lsof", "-a", "-nP", "-p", strconv.Itoa(pid), "-d", "txt", "-F", "pfn").Output()
	mine, _ := os.Executable()
	want, err1 := os.Stat(mine)
	got, err2 := os.Stat(readLsofPrograms(out)[pid])
	if err := errors.Join(err1, err2); err != nil || !os.SameFile(want, got) {
		t.Errorf("want %s, %v, in:\n%s", mine, err, out)
	}
}
