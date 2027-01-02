package cli

import (
	"encoding/json"
	"fmt"
	"net/netip"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/guard"
)

func listens(name string, pid int, at string) guard.Listener {
	l := guard.Listener{Name: name, PID: pid, At: netip.MustParseAddrPort(at)}
	if name != "" {
		l.Program = "/usr/bin/" + name
	}
	return l
}

// It asks, and doesn't warn: many programs wait on purpose, and Oopsdex can't see the firewall.
func TestGuardPorts(t *testing.T) {
	before := isAdministrator
	t.Cleanup(func() { isAdministrator = before })
	isAdministrator = func() bool { return false }
	w := &watched{settings: t.TempDir(), unseen: []string{"the programs of other users"}, listeners: []guard.Listener{
		listens("node", 4242, "0.0.0.0:3000"),
		listens("postgres", 812, "0.0.0.0:5432"),
		listens("postgres", 812, "[::]:5432"),
		listens("redis", 90, "127.0.0.1:6379"),
		listens("redis", 90, "[::1]:6379"),
		listens("sshd", 700, "0.0.0.0:22"),
		listens("", 0, "[::]:9000"), // a program of another user, on Linux
		listens("node", 4242, "127.0.0.1:9229"),
	}}
	code, out, _ := w.guard(".", []string{"--ports"})
	want := `● 4 programs wait for a connection, and others in your network can try to reach them.

● postgres (PID 812), port 5432, at all addresses

  Why:   This is the usual port of PostgreSQL. Whoever reaches it can try to read or change the data in it. Many people run it without a good password on their own computer. So normally, only your own computer should reach it.
  Do:    If you use it only on this computer, let it wait at the address 127.0.0.1. You find this in its settings. With Docker, write the address in front of the port, like 127.0.0.1:5432:5432. Then start it again.

● another program, port 9000, at all addresses
  It belongs to another user or to the system. Only an administrator can see which program it is: sudo oopsdex guard --ports

● node (PID 4242), port 3000, at all addresses

● sshd (PID 700), port 22, at all addresses
  Normally for SSH, to work on this computer from another one.

Only this computer reaches 2 more: node at port 9229 and redis at port 6379.
Oopsdex can't see whether your firewall lets others in.

● It couldn't read these. Mostly, they need an administrator:
  the programs of other users

  Next:  Stop, pause or open one: oopsdex ports
         See if your firewall is on: oopsdex guard --protection firewall
`
	if code != exitOK || out != want || w.looks != 0 {
		t.Errorf("exit code %d, got:\n%s\nwant:\n%s", code, out, want)
	}

	_, out, _ = w.guard(".", []string{"--ports", "--json"})
	var got struct {
		Ports  []jsonPort
		Unread []string
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil || len(got.Ports) != len(w.listeners) || len(got.Unread) != 1 {
		t.Fatalf("--json: %v\n%s", err, out)
	}
	if p := got.Ports[0]; p != (jsonPort{Address: "::", Port: 9000}) {
		t.Errorf("the program of another user: %+v", p)
	}
	if p := got.Ports[3]; p.Name != "postgres" || p.Program != "/usr/bin/postgres" || p.PID != 812 || p.Address != "0.0.0.0" || p.Port != 5432 || p.OnlyHere || p.Service != "PostgreSQL" || p.Risk == "" {
		t.Errorf("postgres: %+v", p)
	}
	if p := got.Ports[5]; p.Name != "redis" || p.Address != "127.0.0.1" || !p.OnlyHere || p.Service != "Redis" || p.Risk != "" {
		t.Errorf("only this computer reaches redis: %+v", p)
	}

	for _, c := range []struct {
		listeners []guard.Listener
		want      string
	}{
		{nil, "● No program waits for a connection right now.\n"},
		{[]guard.Listener{listens("redis", 90, "127.0.0.1:6379")}, "● No program waits for a connection from your network.\n  Only this computer reaches redis at port 6379.\n\n  Next:  Stop, pause or open one: oopsdex ports\n"},
		{[]guard.Listener{listens("node", 7, "127.0.0.1:9229"), listens("node", 7, "[::1]:3000"), listens("node", 7, "127.0.0.1:3000")},
			"● No program waits for a connection from your network.\n  Only this computer reaches node at ports 3000 and 9229.\n\n  Next:  Stop, pause or open one: oopsdex ports\n"},
		{[]guard.Listener{listens("vite", 8, "127.0.0.1:5173"), listens("vite", 8, "192.168.1.5:5173")},
			"● 1 program waits for a connection, and others in your network can try to reach it.\n\n● vite (PID 8), port 5173, at 127.0.0.1, 192.168.1.5\n\nOopsdex can't see whether your firewall lets others in.\n" +
				"\n  Next:  Stop, pause or open one: oopsdex ports\n         See if your firewall is on: oopsdex guard --protection firewall\n"},
	} {
		w.listeners, w.unseen = c.listeners, nil
		if code, out, _ := w.guard(".", []string{"--ports"}); code != exitOK || out != c.want {
			t.Errorf("%v: exit code %d, got:\n%s\nwant:\n%s", c.listeners, code, out, c.want)
		}
	}
	w.listeners = nil
	for n := range 7 {
		w.listeners = append(w.listeners, listens(string(rune('a'+n)), n+1, fmt.Sprintf("127.0.0.1:%d", n+1)))
	}
	if _, out, _ := w.guard(".", []string{"--ports"}); !strings.HasSuffix(out, "a at port 1, b at port 2, c at port 3, d at port 4, e at port 5 and 2 others.\n\n  Next:  Stop, pause or open one: oopsdex ports\n") {
		t.Errorf("many: %s", out)
	}
	w.listeners = nil
	if _, out, _ = w.guard(".", []string{"--ports", "--json"}); strings.Join(strings.Fields(out), "") != `{"ports":[],"unread":[]}` {
		t.Errorf("nothing: got %s", out)
	}

	for _, wrong := range [][]string{{"--ports", "--connections"}, {"--ports", "--watch"}, {"--trust", "x", "--ports"}, {"--ports", "--trusted-folders"}} {
		if code, out, errOut := w.guard(".", wrong); code != exitFailure || out != "" || !strings.HasPrefix(errOut, "Error: ") {
			t.Errorf("%q: exit code %d, %q, %q", wrong, code, out, errOut)
		}
	}
}

// It never says that there is nothing if it couldn't look, and it says how to see more.
func TestGuardPortsUnseen(t *testing.T) {
	before := isAdministrator
	t.Cleanup(func() { isAdministrator = before })
	for _, test := range []struct {
		admin     bool
		unseen    []string
		listeners []guard.Listener
		want, not string
	}{
		{want: "No program waits for a connection right now.\n", not: "sees"},
		{unseen: []string{"/proc/net/tcp"}, want: "Oopsdex sees no program that waits for a connection right now.\n", not: "No program"},
		{listeners: []guard.Listener{listens("", 0, "127.0.0.1:5432")}, want: "Only an administrator can see which program it is: sudo oopsdex guard --ports\n"},
		{unseen: []string{"the programs of other users"}, listeners: []guard.Listener{listens("node", 5, "127.0.0.1:3000")}, want: "Oopsdex sees no program that waits for a connection from your network.\n  Only this computer reaches node at port 3000.\n", not: "sudo"},
		{admin: true, listeners: []guard.Listener{listens("", 0, "0.0.0.0:2049")}, want: "Oopsdex can't see which program it is.\n", not: "sudo"},
	} {
		isAdministrator = func() bool { return test.admin }
		w := &watched{settings: t.TempDir(), unseen: test.unseen, listeners: test.listeners}
		if _, out, _ := w.guard(".", []string{"--ports"}); !strings.Contains(out, test.want) || test.not != "" && strings.Contains(out, test.not) {
			t.Errorf("want %q and not %q, got:\n%s", test.want, test.not, out)
		}
	}
}
