package guard

import (
	"bufio"
	"errors"
	"io"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestHelperWaits is no test. The tests below start it as another program that waits for a connection.
func TestHelperWaits(t *testing.T) {
	how := os.Getenv("OOPSDEX_TEST_WAITS")
	if how == "" {
		t.Skip("only for the tests below")
	}
	waits, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	if how == "stubborn" {
		ignoreTheQuestion()
	}
	os.Stdout.WriteString("at " + waits.Addr().String() + "\n")
	io.Copy(io.Discard, os.Stdin) // until the test is over
}

// waiting starts a copy of this test as another program, because nobody can stop Oopsdex itself with this.
func waiting(t *testing.T, how string) (Listener, *exec.Cmd) {
	t.Helper()
	own, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(own)
	if err != nil {
		t.Fatal(err)
	}
	folder, err := filepath.EvalSymlinks(t.TempDir()) // macOS has its temporary files behind a link
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(folder, "waits.exe")
	if err := os.WriteFile(file, data, 0o700); err != nil {
		t.Fatal(err)
	}
	c := exec.Command(file, "-test.run=^TestHelperWaits$")
	c.Env = append(os.Environ(), "OOPSDEX_TEST_WAITS="+how)
	in, _ := c.StdinPipe()
	out, _ := c.StdoutPipe()
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	ended := make(chan struct{})
	t.Cleanup(func() {
		in.Close()
		c.Process.Kill()
		<-ended
	})
	lines := bufio.NewScanner(out)
	address := ""
	for address == "" && lines.Scan() {
		address, _ = strings.CutPrefix(lines.Text(), "at ")
		if !strings.Contains(address, ":") {
			address = ""
		}
	}
	go func() { io.Copy(io.Discard, out); c.Wait(); close(ended) }()
	at, err := netip.ParseAddrPort(address)
	if err != nil {
		t.Fatalf("it doesn't wait: %v", err)
	}
	list, unread := Listeners()
	n := slices.IndexFunc(list, func(l Listener) bool { return l.At == at })
	if n < 0 {
		t.Fatalf("it isn't in the list, unread: %q", unread)
	}
	return list[n], c
}

// notAsRoot leaves out what only works for a normal user. GitHub runs these.
func notAsRoot(t *testing.T) {
	if runtime.GOOS != "windows" && os.Getuid() == 0 {
		t.Skip("an administrator owns every program, so Oopsdex stops none for them")
	}
}

func TestStop(t *testing.T) {
	notAsRoot(t)
	l, _ := waiting(t, "normal")
	who, running := WhoStops(l)
	if who != StopsUser || running.PID != l.PID || running.Started == 0 {
		t.Fatalf("got %v and %+v for %+v", who, running, l)
	}
	// Another program with the same number stays.
	other := running
	other.Started++
	if err := other.Stop(true); !errors.Is(err, ErrOther) {
		t.Errorf("another start: got %v", err)
	}
	other = running
	other.Program += "x"
	if err := other.Stop(true); !errors.Is(err, ErrOther) {
		t.Errorf("another file: got %v", err)
	}
	if now, _ := runningOf(l.PID); now != running {
		t.Fatal("it is gone already")
	}
	if err := running.Stop(false); err != nil {
		t.Fatal(err)
	}
	// The system closes the port right after the program is gone, and a busy computer needs a moment for it.
	open := func() bool {
		list, _ := Listeners()
		return slices.ContainsFunc(list, func(o Listener) bool { return o.At == l.At })
	}
	for until := time.Now().Add(3 * time.Second); open() && time.Now().Before(until); {
		time.Sleep(20 * time.Millisecond)
	}
	if open() {
		t.Error("its port is still open")
	}
	if err := running.Stop(false); !errors.Is(err, ErrOther) {
		t.Errorf("twice: got %v", err)
	}
}

func TestStopByForce(t *testing.T) {
	notAsRoot(t)
	if runtime.GOOS == "windows" {
		t.Skip("there, it always ends at once")
	}
	before := stopWait
	stopWait = 300 * time.Millisecond
	defer func() { stopWait = before }()
	l, _ := waiting(t, "stubborn")
	_, running := WhoStops(l)
	if err := running.Stop(false); !errors.Is(err, ErrStuck) {
		t.Fatalf("got %v", err)
	}
	stopWait = 5 * time.Second
	if err := running.Stop(true); err != nil {
		t.Errorf("got %v", err)
	}
}

func TestWhoStopsNobody(t *testing.T) {
	own, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for name, l := range map[string]Listener{
		"Oopsdex itself": {PID: os.Getpid(), Program: own, Name: baseName(own)}, "its parent with the same file": {PID: os.Getppid(), Program: own, Name: "x"},
		"nobody knows it": {PID: os.Getppid(), Name: "x"}, "Windows itself": {PID: 4, Name: "System"},
		"the desktop": {PID: os.Getppid(), Program: "/usr/bin/gnome-shell", Name: "gnome-shell"},
	} {
		if who, running := WhoStops(l); who != StopsNobody || running != (Running{}) {
			t.Errorf("%s: got %v, %+v", name, who, running)
		}
	}
	for name, want := range map[string]Stops{"com.docker.backend.exe": StopsDocker, "docker-proxy": StopsDocker, "wslrelay.exe": StopsWSL} {
		if who, _ := WhoStops(Listener{PID: 99, Name: name, Program: "/x"}); who != want {
			t.Errorf("%s: got %v", name, who)
		}
	}
	for _, r := range []Running{{}, {PID: 1, Started: 1}, {PID: os.Getpid(), Started: 1}, {PID: os.Getppid()}} {
		if err := r.Stop(true); !errors.Is(err, ErrOther) {
			t.Errorf("%+v: got %v", r, err)
		}
	}
}

func TestPartOfSystem(t *testing.T) {
	for _, one := range []struct {
		program, system string
		want            bool
	}{
		{`C:\Windows\System32\svchost.exe`, "windows", true}, {`c:\WINDOWS\explorer.exe`, "windows", true}, {`C:\WindowsApps\x.exe`, "windows", false},
		{`C:\ProgramData\Microsoft\Windows Defender\Platform\4\MsMpEng.exe`, "windows", true}, {`C:\Program Files\nodejs\node.exe`, "windows", false},
		{"/System/Library/CoreServices/ControlCenter.app/Contents/MacOS/ControlCenter", "darwin", true}, {"/usr/libexec/rapportd", "darwin", true}, {"/opt/homebrew/bin/node", "darwin", false},
		{"/usr/lib/systemd/systemd-resolved", "linux", true}, {"/usr/bin/node", "linux", false}, {"/home/sara/.nvm/node", "linux", false},
	} {
		if got := partOfSystem(one.program, one.system, `C:\Windows\`); got != one.want {
			t.Errorf("%s: got %v", one.program, got)
		}
	}
	if !partOfSystem(`C:\x.exe`, "windows", "") {
		t.Error("without the folder of Windows, nobody knows what is a part of it")
	}
}
