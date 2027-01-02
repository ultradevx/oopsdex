package guard

import (
	"errors"
	"net/netip"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestReadFolders(t *testing.T) {
	got := readFolders("p12\nfcwd\nn/Users/sara/My Shop\np13\nfcwd\nn(denied)\n")
	if len(got) != 1 || got[12] != "/Users/sara/My Shop" {
		t.Errorf("got %v", got)
	}
}

func TestWebApp(t *testing.T) {
	at := func(name, where string) Listener { return Listener{Name: name, At: netip.MustParseAddrPort(where)} }
	for _, tt := range []struct {
		l    Listener
		rank int
		ok   bool
	}{
		{at("node", "127.0.0.1:3000"), 0, true}, {at("node", "127.0.0.1:41000"), 1, true}, {at("shop", "127.0.0.1:8080"), 2, true}, {at("shop", "127.0.0.1:41000"), 0, false},
		{at("postgres", "127.0.0.1:5432"), 0, false}, {at("ControlCenter", "0.0.0.0:5000"), 0, false}, {at("oopsdex", "127.0.0.1:8000"), 0, false},
		{Listener{Name: "node", At: netip.MustParseAddrPort("127.0.0.1:3000"), UDP: true}, 0, false},
	} {
		if rank, ok := tt.l.WebApp(); rank != tt.rank || ok != tt.ok {
			t.Errorf("%+v: got %d, %v", tt.l, rank, ok)
		}
	}
}

func TestActivity(t *testing.T) {
	a, ok := ActivityOf(os.Getpid())
	if runtime.GOOS != "windows" && (!ok || a.Paused) || ok && (time.Since(a.Since) < -2*time.Second || time.Since(a.Since) > time.Hour) {
		t.Errorf("got %+v, %v", a, ok)
	}
	if a, ok := ActivityOf(1 << 30); ok {
		t.Errorf("nobody has this number: %+v", a)
	}
}

func TestPause(t *testing.T) {
	notAsRoot(t)
	l, _ := waiting(t, "normal")
	_, running := WhoStops(l)
	if !PauseWorks() {
		if running.MayPause() || !errors.Is(running.Pause(), ErrNoPause) || !errors.Is(running.Resume(), ErrNoPause) {
			t.Error("it says that it can pause programs here")
		}
		return
	}
	paused := func() bool { a, _ := ActivityOf(l.PID); return a.Paused }
	if !running.MayPause() || paused() {
		t.Fatalf("got %+v", running)
	}
	// Another program with the same number stays awake.
	for _, other := range []Running{{l.PID, running.Program, running.Started + 1}, {l.PID, running.Program + "x", running.Started}, {PID: l.PID, Program: running.Program}} {
		if err := other.Pause(); !errors.Is(err, ErrOther) || paused() {
			t.Errorf("%+v: got %v", other, err)
		}
	}
	for range 2 { // a second time is fine
		if err := running.Pause(); err != nil || !paused() {
			t.Fatalf("got %v", err)
		}
	}
	list, _ := Listeners()
	if !slices.ContainsFunc(list, func(o Listener) bool { return o.At == l.At && o.PID == l.PID }) {
		t.Error("a paused program keeps its port")
	}
	if err := running.Resume(); err != nil || paused() {
		t.Fatalf("got %v", err)
	}
	// A paused one still ends when somebody asks it.
	if err := running.Pause(); err != nil {
		t.Fatal(err)
	}
	if err := running.Stop(false); err != nil {
		t.Errorf("got %v", err)
	}
	if err := running.Resume(); !errors.Is(err, ErrOther) {
		t.Errorf("it is gone: got %v", err)
	}
}

// The terminal where Oopsdex runs must never freeze. Here, the program that waits starts a copy, and that one tries it.
func TestPauseNotOurself(t *testing.T) {
	if !PauseWorks() {
		t.Skip("there is no pause here")
	}
	if os.Getenv("OOPSDEX_TEST_PAUSES") != "" {
		r, _ := runningOf(os.Getppid())
		up, _ := runningOf(parentOf(os.Getppid()))
		for _, r := range []Running{r, up} {
			if err := r.Pause(); r.MayPause() || !errors.Is(err, ErrHoldsUs) && !errors.Is(err, ErrOther) {
				t.Errorf("%+v: got %v", r, err)
			}
		}
		if err := r.Pause(); !errors.Is(err, ErrHoldsUs) {
			t.Errorf("got %v", err)
		}
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestPauseNotOurself$")
	cmd.Env = append(os.Environ(), "OOPSDEX_TEST_PAUSES=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Errorf("%v\n%s", err, out)
	}
	for _, r := range []Running{{}, {PID: 1, Started: 1}, {PID: os.Getpid(), Started: 1}} {
		if err := r.Pause(); !errors.Is(err, ErrOther) {
			t.Errorf("%+v: got %v", r, err)
		}
	}
}

func TestEnding(t *testing.T) {
	at := func(pid int, program, where string, udp bool) Listener {
		return Listener{PID: pid, Program: program, At: netip.MustParseAddrPort(where), UDP: udp}
	}
	r := Running{PID: 5, Program: "/node", Started: 1}
	before := []Listener{at(5, "/node", "0.0.0.0:3000", false), at(5, "/node", "[::]:3000", false), at(6, "/other", "127.0.0.1:3000", false), at(7, "/node", "127.0.0.1:4000", false)}
	e := BeforeStop(r, before)
	if got := e.Ports(); len(got) != 1 || got[0].String() != "port 3000" {
		t.Errorf("got %v", got)
	}
	if says, done := e.Says("node", before[3:]); says != "node is stopped. Port 3000 is free now." || !done {
		t.Errorf("got %q", says)
	}
	if says, done := e.Says("node", before[2:]); says != "node is stopped. Another program still waits at port 3000." || !done {
		t.Errorf("got %q", says)
	}
	if says, done := e.Says("node", []Listener{at(9, "/node", "127.0.0.1:3000", false)}); done || says == "" {
		t.Errorf("got %q", says)
	}
}

func TestActivityRuns(t *testing.T) {
	now := time.Date(2026, 5, 4, 15, 0, 0, 0, time.Local)
	for from, want := range map[time.Time]string{
		{}:                           "",
		now.Add(-20 * time.Second):   "since 14:59, for less than a minute",
		now.Add(-5 * time.Minute):    "since 14:55, for 5 minutes",
		now.Add(-3 * time.Hour):      "since 12:00, for 3 hours",
		now.Add(-72 * time.Hour):     "since 1 May, 15:00, for 3 days",
		now.Add(-15*time.Hour - 1e9): "since 3 May, 23:59, for 15 hours",
	} {
		if got := (Activity{Since: from}).Runs(now); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

func TestWebAddress(t *testing.T) {
	for _, test := range []struct{ name, at, more, web, copied string }{
		{"node", "127.0.0.1:3000", "", "http://localhost:3000", "http://localhost:3000"},
		{"node", "0.0.0.0:3000", "[::]:3000", "http://localhost:3000", "http://localhost:3000"},
		{"shop", "192.168.1.5:8443", "", "https://192.168.1.5:8443", "192.168.1.5:8443"},
		{"shop", "192.168.1.5:41000", "127.0.0.1:41000", "http://localhost:41000", "localhost:41000"},
		{"shop", "[fe80::1%en0]:41000", "", "http://[fe80::1]:41000", "[fe80::1]:41000"},
		{"postgres", "[::1]:5432", "", "http://localhost:5432", "localhost:5432"},
	} {
		list := []Listener{{Name: test.name, At: netip.MustParseAddrPort(test.at)}}
		if test.more != "" {
			list = append(list, Listener{Name: test.name, At: netip.MustParseAddrPort(test.more)})
		}
		if web, copied := WebAddress(list), AddressToCopy(list); web != test.web || copied != test.copied {
			t.Errorf("%s: got %q and %q", test.at, web, copied)
		}
	}
	if WebAddress(nil) != "" || AddressToCopy(nil) != "" {
		t.Error("nobody waits")
	}
}
