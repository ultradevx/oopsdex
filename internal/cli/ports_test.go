package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ultradevx/oopsdex/internal/dashboard"
	"github.com/ultradevx/oopsdex/internal/guard"
)

// waits is a computer with programs that wait for a connection. did gets everything that happens to them.
type waits struct {
	list    []guard.Listener
	who     map[int]guard.Stops // the others are of this person
	paused  map[int]bool
	stuck   map[int]bool
	folders map[int]string
	back    bool // something starts a program again
	err     error
	did     []string
	opened  string
}

func (w *waits) computer() *Computer {
	return &Computer{
		Listeners: func() ([]guard.Listener, []string) { return slices.Clone(w.list), nil },
		WhoStops: func(l guard.Listener) (guard.Stops, guard.Running) {
			if who, ok := w.who[l.PID]; ok || l.PID == 0 {
				return who, guard.Running{}
			}
			return guard.StopsUser, guard.Running{PID: l.PID, Program: l.Program, Started: 1}
		},
		Activity: func(pid int) (guard.Activity, bool) {
			return guard.Activity{Since: time.Now().Add(-3*time.Hour - time.Minute), Paused: w.paused[pid]}, true
		},
		WorkFolders: func(pids []int) map[int]string { return w.folders },
		Stop: func(r guard.Running, force bool) error {
			w.did = append(w.did, fmt.Sprintf("stop %d %v", r.PID, force))
			if w.err != nil {
				return w.err
			}
			if w.stuck[r.PID] && !force {
				return guard.ErrStuck
			}
			if !w.back {
				w.list = slices.DeleteFunc(slices.Clone(w.list), func(l guard.Listener) bool { return l.PID == r.PID })
			}
			return nil
		},
		Pause:  func(r guard.Running) error { w.did = append(w.did, fmt.Sprint("pause ", r.PID)); return w.err },
		Resume: func(r guard.Running) error { w.did = append(w.did, fmt.Sprint("resume ", r.PID)); return w.err },
	}
}

func (w *waits) ports(args ...string) (code int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	app := App{Handbook: os.DirFS("nowhere"), Stdin: strings.NewReader("y\ny\n"), Stdout: &out, Stderr: &errOut, Computer: w.computer(),
		Browse: func(address string) error { w.opened = address; return nil }}
	code = app.Run(append([]string{"ports"}, args...))
	return code, out.String(), errOut.String()
}

// Numbers that no real program has, because Oopsdex asks the system whether it runs in one of them.
const pidNode, pidNext, pidDocker, pidData = 1<<29 + 1, 1<<29 + 2, 1<<29 + 3, 1<<29 + 4

func someWaits(t *testing.T) *waits {
	before, admin := backAfter, isAdministrator
	t.Cleanup(func() { backAfter, isAdministrator = before, admin })
	backAfter, isAdministrator = 0, func() bool { return false }
	return &waits{
		list: []guard.Listener{listens("", 0, "0.0.0.0:22"), listens("docker-proxy", pidDocker, "0.0.0.0:6379"), listens("postgres", pidData, "0.0.0.0:5432"),
			listens("node", pidNode, "127.0.0.1:3000"), listens("node", pidNode, "127.0.0.1:9229")},
		who: map[int]guard.Stops{pidDocker: guard.StopsDocker}, paused: map[int]bool{}, stuck: map[int]bool{},
		folders: map[int]string{pidNode: filepath.Join(t.TempDir(), "sh\x1b[31mop"), pidData: filepath.VolumeName(t.TempDir()) + string(filepath.Separator)},
	}
}

func TestPortsPrints(t *testing.T) {
	w := someWaits(t)
	code, out, errOut := w.ports()
	want := []string{"● 4 programs wait for a connection\n", "● 3000  node\n  ", " · 3 h\n", "● 5432  postgres\n  your network too · normally PostgreSQL · 3 h\n", "● 22  another program\n", "  Next:  All about one, and how to stop it: oopsdex ports 3000\n"}
	for _, text := range want {
		if code != exitOK || !strings.Contains(out, text) || errOut != "" {
			t.Errorf("exit code %d, %q is missing in:\n%s%s", code, text, out, errOut)
		}
	}
	if strings.Contains(out, "\x1b") || strings.Contains(out, "--look") || strings.Index(out, "9229") > strings.Index(out, "22  another") {
		t.Errorf("got:\n%s", out)
	}

	code, out, _ = w.ports(":3000")
	for _, text := range []string{"Port 3000: node", "Program     /usr/bin/node", fmt.Sprint("PID         ", pidNode), "op\n", ", for 3 hours", "Address     http://localhost:3000", "Reached by  only programs on this computer", "Also has    port 9229", "Stop it: oopsdex ports --stop 3000"} {
		if code != exitOK || !strings.Contains(out, text) {
			t.Errorf("exit code %d, %q is missing in:\n%s", code, text, out)
		}
	}
	if strings.Contains(out, "\x1b") || strings.Contains(out, "--pause") != guard.PauseWorks() {
		t.Errorf("got:\n%s", out)
	}
	// Nothing here stops these, and the answer says what does.
	for port, text := range map[string]string{"6379": "docker stop $(docker ps -q --filter publish=6379)", "22": "sudo oopsdex ports 22", "5432": "  Risk:  This is the usual port of PostgreSQL."} {
		if _, out, _ := w.ports(port); !strings.Contains(out, text) || strings.Contains(out, "--stop") != (port == "5432") {
			t.Errorf("%s: got:\n%s", port, out)
		}
	}
	if code, out, _ := w.ports("4000"); code != exitNothing || out != "● Port 4000 is free. No program waits there.\n" {
		t.Errorf("exit code %d, got %q", code, out)
	}
	w.list = nil
	if code, out, _ := w.ports(); code != exitOK || out != "● No program waits for a connection right now\n" {
		t.Errorf("exit code %d, got %q", code, out)
	}
	if len(w.did) > 0 {
		t.Errorf("it only looks, but did %q", w.did)
	}
}

func TestPortsJSON(t *testing.T) {
	w := someWaits(t)
	w.paused[pidNode] = true
	code, out, _ := w.ports("--json")
	var got struct {
		Ports []struct {
			jsonPort
			Folder, Since, Stops, URL string
			Paused                    bool
		}
		Unread []string
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil || code != exitOK || len(got.Ports) != 5 || got.Unread == nil {
		t.Fatalf("exit code %d, %v\n%s", code, err, out)
	}
	p := got.Ports[0]
	if p.jsonPort != (jsonPort{Name: "node", Program: "/usr/bin/node", PID: pidNode, Address: "127.0.0.1", Port: 3000, OnlyHere: true}) || p.Folder == "" || !p.Paused || p.Stops != "user" || p.URL != "http://localhost:3000" {
		t.Errorf("got %+v", p)
	}
	if _, err := time.Parse(time.RFC3339, p.Since); err != nil {
		t.Error(err)
	}
	if p := got.Ports[1]; p.Port != 5432 || p.Risk == "" || p.Service != "PostgreSQL" || p.Folder != "" || p.Paused {
		t.Errorf("got %+v", p)
	}
	// Everything that guard --ports has is there, with the same names.
	var old, now struct{ Ports []map[string]any }
	app := App{Handbook: os.DirFS("../.."), Stdin: strings.NewReader(""), Stderr: io.Discard, Computer: w.computer()}
	app.Computer.Known = filepath.Join(t.TempDir(), "guard.json")
	var b bytes.Buffer
	app.Stdout = &b
	app.Run([]string{"guard", "--ports", "--json"})
	json.Unmarshal(b.Bytes(), &old)
	json.Unmarshal([]byte(out), &now)
	for _, p := range old.Ports {
		if !slices.ContainsFunc(now.Ports, func(n map[string]any) bool {
			for key, value := range p {
				if n[key] != value {
					return false
				}
			}
			return true
		}) {
			t.Errorf("guard --ports has %v, and ports doesn't", p)
		}
	}
	if code, out, _ := w.ports("4000", "--json"); code != exitNothing || strings.Join(strings.Fields(out), "") != `{"ports":[],"unread":[]}` {
		t.Errorf("exit code %d, got %q", code, out)
	}
}

func TestPortsStop(t *testing.T) {
	w := someWaits(t)
	// A program that runs Oopsdex can't answer a question, and a "y" in a pipe is no answer.
	for _, option := range []string{"--stop", "--pause", "--resume"} {
		if code, out, errOut := w.ports(option, "3000"); code != exitFailure || !strings.Contains(errOut, "--yes") || out != "" || len(w.did) > 0 {
			t.Errorf("%s: exit code %d, did %q, got %q", option, code, w.did, errOut)
		}
	}
	code, out, _ := w.ports("--stop", "3000", "--yes")
	if code != exitOK || out != "● node is stopped. Its ports are free now.\n" || !slices.Equal(w.did, []string{fmt.Sprintf("stop %d false", pidNode)}) {
		t.Errorf("exit code %d, did %q, got %q", code, w.did, out)
	}

	// By force only after the question, and only with --force.
	w = someWaits(t)
	w.stuck[pidNode] = true
	code, out, _ = w.ports("--stop=3000", "--yes")
	if code != exitNo || !strings.Contains(out, fmt.Sprintf("oopsdex ports --stop 3000 --pid %d --force", pidNode)) || len(w.did) != 1 {
		t.Errorf("exit code %d, did %q, got %q", code, w.did, out)
	}
	w.did = nil
	code, out, _ = w.ports("--stop", "3000", "--yes", "--force")
	if want := []string{fmt.Sprintf("stop %d false", pidNode), fmt.Sprintf("stop %d true", pidNode)}; code != exitOK || !slices.Equal(w.did, want) {
		t.Errorf("exit code %d, did %q, got %q", code, w.did, out)
	}

	for name, test := range map[string]struct {
		change func(*waits)
		want   string
	}{
		"it is there again": {func(w *waits) { w.back = true }, "node ended, but it is there again."},
		"another program":   {func(w *waits) { w.err = guard.ErrOther }, "node isn't running any more, so Oopsdex stopped nothing."},
		"the system":        {func(w *waits) { w.err = errors.New("no\x1b way") }, "Your computer didn't let Oopsdex stop node: no"},
		"docker":            {func(w *waits) { w.who[pidNode] = guard.StopsDocker }, "docker stop"},
	} {
		w := someWaits(t)
		test.change(w)
		if code, out, _ := w.ports("--stop", "3000", "--yes"); code != exitNo || !strings.Contains(out, test.want) || strings.Contains(out, "\x1b") || name == "docker" && len(w.did) > 0 {
			t.Errorf("%s: exit code %d, did %q, got %q", name, code, w.did, out)
		}
	}
	if code, out, _ := w.ports("--stop", "4000", "--yes"); code != exitNothing || !strings.Contains(out, "Port 4000 is free.") {
		t.Errorf("exit code %d, got %q", code, out)
	}
}

// Two programs can wait at one port, each at another address. Oopsdex never guesses.
func TestPortsTwoPrograms(t *testing.T) {
	w := someWaits(t)
	w.list = append(w.list, listens("next-server", pidNext, "[::1]:3000"))
	code, out, _ := w.ports("--stop", "3000", "--yes")
	if code != exitNo || len(w.did) > 0 || !strings.Contains(out, "2 programs wait at port 3000") || !strings.Contains(out, "next-server") || !strings.Contains(out, fmt.Sprintf("--pid %d", pidNode)) {
		t.Errorf("exit code %d, did %q, got:\n%s", code, w.did, out)
	}
	code, out, _ = w.ports("--stop", "3000", "--pid", fmt.Sprint(pidNext), "--yes")
	if code != exitOK || !slices.Equal(w.did, []string{fmt.Sprintf("stop %d false", pidNext)}) || out != "● next-server is stopped. Another program still waits at port 3000.\n" {
		t.Errorf("exit code %d, did %q, got:\n%s", code, w.did, out)
	}
	if code, out, _ := w.ports("--stop", "3000", "--pid", "77", "--yes"); code != exitNothing || !strings.Contains(out, "No program with the PID 77 waits at port 3000. Nothing changed.") {
		t.Errorf("exit code %d, got %q", code, out)
	}

	list := []waiter{{port: port{name: "a"}}, {port: port{name: "b"}}}
	for answer, want := range map[string]string{"2\ny\n": "b", "\n": "", "3\n": "", "y\n": "", "": ""} {
		in := strings.NewReader(answer)
		got, ok := (&portsTask{stdin: in, stdout: io.Discard, stderr: io.Discard}).choose(list)
		if got.name != want || ok != (want != "") || want != "" && in.Len() != 2 {
			t.Errorf("%q: got %q, %v, and %d letters are left", answer, got.name, ok, in.Len())
		}
	}
}

func TestPortsPause(t *testing.T) {
	w := someWaits(t)
	code, out, _ := w.ports("--pause", "3000", "--yes")
	if !guard.PauseWorks() {
		if code != exitNo || !strings.Contains(out, "can't pause programs on this system") || len(w.did) > 0 {
			t.Errorf("exit code %d, got %q", code, out)
		}
		return
	}
	if code != exitOK || out != "● node is paused. To let it go on: oopsdex ports --resume 3000\n" || !slices.Equal(w.did, []string{fmt.Sprint("pause ", pidNode)}) {
		t.Errorf("exit code %d, did %q, got %q", code, w.did, out)
	}
	w.did = nil
	if code, out, _ := w.ports("--resume", "3000", "--yes"); code != exitOK || !strings.Contains(out, "isn't paused") || len(w.did) > 0 {
		t.Errorf("exit code %d, did %q, got %q", code, w.did, out)
	}
	w.paused[pidNode] = true
	if code, out, _ := w.ports("--pause", "3000", "--yes"); code != exitOK || !strings.Contains(out, "paused already") || len(w.did) > 0 {
		t.Errorf("exit code %d, did %q, got %q", code, w.did, out)
	}
	if _, out, _ := w.ports("3000"); !strings.Contains(out, "It is paused.") || !strings.Contains(out, "--resume 3000") {
		t.Errorf("got:\n%s", out)
	}
	if code, out, _ := w.ports("--resume", "3000", "--yes"); code != exitOK || out != "● node goes on.\n" || !slices.Equal(w.did, []string{fmt.Sprint("resume ", pidNode)}) {
		t.Errorf("exit code %d, did %q, got %q", code, w.did, out)
	}
	// The terminal where Oopsdex runs stays awake.
	w = someWaits(t)
	w.list = []guard.Listener{listens("code", os.Getppid(), "127.0.0.1:3000")}
	if code, out, _ := w.ports("--pause", "3000", "--yes"); os.Getppid() > 1 && (code != exitNo || !strings.Contains(out, "Oopsdex runs in code.") || len(w.did) > 0) {
		t.Errorf("exit code %d, did %q, got %q", code, w.did, out)
	}
}

func TestPortsWrong(t *testing.T) {
	for _, args := range [][]string{{"x"}, {"0"}, {"65536"}, {"1", "2"}, {"--stop"}, {"--stop", "x"}, {"--stop", "1", "--pause", "1"}, {"--stop", "1", "--json"}, {"--yes"}, {"--pause", "1", "--force"}, {"--pid", "5"}, {"--stop", "1", "--pid", "-5"}, {"--what"}, {"--look", "--json"}, {"--look", "3000"}, {"--look"}} {
		w := someWaits(t)
		if code, out, errOut := w.ports(args...); code != exitFailure || errOut == "" || out != "" || len(w.did) > 0 {
			t.Errorf("%q: exit code %d, got %q and %q", args, code, out, errOut)
		}
	}
}

// What the list offers for each program, and what each key does.
func TestPortsList(t *testing.T) {
	w := someWaits(t)
	w.list = append(w.list, listens("shop", pidNext, "127.0.0.1:41000"))
	task := portsTask{c: w.computer(), browse: func(address string) error { w.opened = address; return nil }}
	keys := func(it dashboard.LiveItem) (out string) {
		for _, a := range it.Acts {
			out += string(a.Key)
		}
		return out
	}
	list := task.live().Read(false)
	pause := ""
	if guard.PauseWorks() {
		pause = "p"
	}
	want := []string{"s" + pause + "oc", "s" + pause + "c", "s" + pause + "c", "s" + pause + "oc", "c", "c"}
	for i, it := range list.Items {
		if got := keys(it); got != want[i] {
			t.Errorf("%s: got the keys %q, want %q", it.Title, got, want[i])
		}
	}
	act := func(it dashboard.LiveItem, key rune) dashboard.LiveAct {
		return it.Acts[slices.IndexFunc(it.Acts, func(a dashboard.LiveAct) bool { return a.Key == key })]
	}
	said := func(a dashboard.LiveAct) string {
		var b bytes.Buffer
		a.Ask(&b)
		return b.String()
	}
	node := list.Items[0]
	if open := act(node, 'o'); open.Ask != nil || open.Do().Failed || w.opened != "http://localhost:3000" {
		t.Errorf("opened %q", w.opened)
	}
	if open := act(list.Items[3], 'o'); open.Ask == nil || !strings.Contains(said(open), "doesn't look like a web app") {
		t.Error("nobody knows what it is, so it asks first")
	}
	if r := act(node, 'c').Do(); r.Copy != "http://localhost:3000" {
		t.Errorf("copied %q", r.Copy)
	}
	if r := act(list.Items[1], 'c').Do(); r.Copy != "localhost:5432" {
		t.Errorf("copied %q", r.Copy)
	}
	for _, text := range []string{"Stop node?", "/usr/bin/node", fmt.Sprint(pidNode), "port 3000 and port 9229", "What you didn't save in it is lost", "Undo:  To have it back"} {
		if got := said(act(node, 's')); !strings.Contains(got, text) {
			t.Errorf("%q is missing in:\n%s", text, got)
		}
	}
	if got := said(act(list.Items[1], 's')); !strings.Contains(got, "its own command to stop it is better") {
		t.Errorf("a database: got:\n%s", got)
	}
	if guard.PauseWorks() {
		got := said(act(node, 'p'))
		for _, text := range []string{"keeps its port", "waits until it goes on", "also after Oopsdex ends", "oopsdex ports --resume 3000"} {
			if !strings.Contains(got, text) {
				t.Errorf("%q is missing in:\n%s", text, got)
			}
		}
		w.paused[pidNode] = true
		if now := task.live().Read(false).Items[0]; keys(now) != "spc" || act(now, 'p').Does != "go on" || !slices.Contains(now.Facts, "paused") || now.ID != node.ID {
			t.Errorf("paused: got %q and %q", keys(now), now.Facts)
		}
		w.paused[pidNode] = false
	}
	w.stuck[pidNode] = true
	r := act(node, 's').Do()
	if r.Next == nil || !strings.Contains(said(*r.Next), "can be damaged") {
		t.Fatalf("got %+v", r)
	}
	if r := r.Next.Do(); r.Failed || r.Says != "node is stopped. Its ports are free now." {
		t.Errorf("got %+v", r)
	}
	// macOS needs a moment for each folder, so the same program isn't asked about twice.
	asked := 0
	task.c.WorkFolders = func(pids []int) map[int]string { asked++; return nil }
	w.list = []guard.Listener{listens("new", pidNext, "127.0.0.1:1")}
	task.live().Read(false)
	task.live().Read(false)
	if asked != 1 {
		t.Errorf("asked for the folders %d times", asked)
	}
}
