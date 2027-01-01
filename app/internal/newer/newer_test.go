package newer

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ultradevx/oopsdex/app/internal/notice"
	"github.com/ultradevx/oopsdex/app/internal/remove"
	"github.com/ultradevx/oopsdex/app/internal/settings"
	"github.com/ultradevx/oopsdex/app/internal/watch"
)

const content = "the new installer"

// github is a server like GitHub, with one release.
type github struct {
	*httptest.Server
	asks   atomic.Int32 // for anything
	files  atomic.Int32 // for the large file
	newest string
	sums   string
}

func newGithub(t *testing.T, newest, file string) *github {
	g := &github{newest: newest, sums: fmt.Sprintf("%x  %s\n", sha256.Sum256([]byte(content)), file)}
	g.Server = httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		g.asks.Add(1)
		if r.URL.RawQuery != "" || r.Header.Get("Cookie") != "" || r.ContentLength > 0 || strings.Contains(fmt.Sprint(r.Header), "0.28") {
			t.Errorf("it says something about the computer: %v %v", r.URL, r.Header)
		}
		switch r.URL.Path {
		case "/releases/latest":
			http.Redirect(rw, r, "/releases/tag/"+g.newest, http.StatusFound)
		case "/releases/download/" + g.newest + "/checksums.txt":
			fmt.Fprint(rw, g.sums)
		case "/releases/download/" + g.newest + "/" + file:
			g.files.Add(1)
			fmt.Fprint(rw, content)
		default:
			http.NotFound(rw, r)
		}
	}))
	t.Cleanup(g.Close)
	return g
}

type memory struct {
	mu    sync.Mutex
	u     settings.Updates
	first bool // the first start isn't over
	full  bool // nothing can be saved
}

func (m *memory) Updates() (settings.Updates, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.u, !m.first
}

func (m *memory) SetUpdates(change func(*settings.Updates)) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	before := m.u
	if change(&m.u); m.full {
		m.u = before
		return errors.New("no space left")
	}
	return nil
}

type try struct {
	*Updater
	memory  *memory
	github  *github
	clock   time.Time
	visible bool
	busy    atomic.Bool
	notices []notice.Notice
	said    chan *watch.Problem
	quit    chan bool
	ran     chan string // the content of the file that the installer got
}

func newTry(t *testing.T, version, newest string) *try {
	g := newGithub(t, newest, setupFor(runtime.GOARCH))
	y := &try{memory: &memory{}, github: g, clock: time.Date(2027, 1, 4, 9, 0, 0, 0, time.Local), said: make(chan *watch.Problem, 9), quit: make(chan bool, 9), ran: make(chan string, 9)}
	y.Updater = NewUpdater(Options{
		Version: version, Releases: g.URL + "/releases/latest", Program: remove.Program{Kind: remove.Installer}, Folder: filepath.Join(t.TempDir(), "update"), Memory: y.memory,
		Notify: func(n ...notice.Notice) { y.notices = append(y.notices, n...) }, Changed: func() {}, Visible: func() bool { return y.visible },
		Busy: y.busy.Load, Say: func(p *watch.Problem) { y.said <- p }, Quit: func() { y.quit <- true },
	})
	y.now = func() time.Time { return y.clock }
	y.pause = time.Millisecond
	y.possible = func(remove.Program) error { return nil }
	y.run = func(_ context.Context, _ Options, file, version string) error {
		data, err := os.ReadFile(file)
		y.ran <- version + " " + string(data)
		return err
	}
	return y
}

// tick is what Run does each ten minutes.
func (y *try) tick(t *testing.T) {
	if y.due() {
		y.Look(t.Context())
	}
}

func TestLook(t *testing.T) {
	y := newTry(t, "0.28.0", "v0.29.0")
	y.tick(t)
	if v := y.View(); v.State != New || v.Version != "0.29.0" || v.How != "install" || !strings.Contains(v.Says, "You have 0.28.0.") {
		t.Errorf("got %+v", v)
	}
	if len(y.notices) != 1 || y.notices[0].Title != "Oopsdex 0.29.0 is here" || !strings.Contains(y.notices[0].Text, "Update") {
		t.Errorf("notices: %+v", y.notices)
	}
	asks := y.github.asks.Load()
	y.clock = y.clock.Add(23 * time.Hour)
	if y.tick(t); y.github.asks.Load() != asks {
		t.Error("it asked twice on one day")
	}
	y.clock = y.clock.Add(time.Hour)
	if y.tick(t); y.github.asks.Load() == asks {
		t.Error("it didn't ask on the next day")
	}
	if len(y.notices) != 1 {
		t.Error("a second notice for the same version")
	}
	y.clock = y.clock.Add(-72 * time.Hour) // somebody has set the clock back
	asks = y.github.asks.Load()
	if y.tick(t); y.github.asks.Load() == asks {
		t.Error("with the clock set back, it never asks again")
	}
	if y.github.files.Load() != 0 {
		t.Error("it downloaded the new version, but nobody clicked")
	}
}

func TestNothingNew(t *testing.T) {
	for _, newest := range []string{"v0.28.0", "v0.27.9"} {
		y := newTry(t, "0.28.0", newest)
		y.tick(t)
		if v := y.View(); v.State != "" || v.Version != "" || !v.Looked || v.Says != "You have the newest version, 0.28.0. The last look was today at 09:00." || len(y.notices) != 0 {
			t.Errorf("%s: got %+v, notices %v", newest, v, y.notices)
		}
	}
}

// Nobody asks GitHub if somebody doesn't want that, before they could read about it, or for a copy without a version.
// TestTestVersion checks that a test version never "updates" to the older release.
func TestTestVersion(t *testing.T) {
	for newest, want := range map[string]string{"v0.30.0": "", "v0.31.0": "0.31.0"} {
		try := newTry(t, "0.0.171", newest)
		try.Updater.o.After = "0.30.0"
		try.Look(t.Context())
		v := try.View()
		if v.Version != want || want == "" && (v.State != "" || !strings.Contains(v.Says, "test version 0.0.171")) {
			t.Errorf("%s: got %+v", newest, v)
		}
	}
}

func TestNoConnection(t *testing.T) {
	for name, change := range map[string]func(*try){
		"off":         func(y *try) { y.Turn(false) },
		"first start": func(y *try) { y.memory.first = true },
		"dev":         func(y *try) { y.o.Version = "dev" },
	} {
		y := newTry(t, "0.28.0", "v0.29.0")
		change(y)
		for range 5 {
			y.tick(t)
			y.clock = y.clock.Add(25 * time.Hour)
		}
		if n := y.github.asks.Load(); n != 0 {
			t.Errorf("%s: %d connections", name, n)
		}
	}
	y := newTry(t, "dev", "v0.29.0")
	if y.Look(t.Context()); y.github.asks.Load() != 0 || y.View().Release || y.View().Version != "" {
		t.Errorf("a copy from the code: %+v", y.View())
	}
	if err := y.Install(t.Context()); err == nil {
		t.Error("a copy from the code can update itself")
	}
}

func TestTurnOff(t *testing.T) {
	y := newTry(t, "0.28.0", "v0.29.0")
	y.tick(t)
	y.Turn(false)
	if v := y.View(); v.On || v.Version != "" || v.State != "" {
		t.Errorf("the button is still there: %+v", v)
	}
	y.Turn(true)
	if y.tick(t); y.View().State != New {
		t.Errorf("after turning it on, it didn't ask at once: %+v", y.View())
	}
}

func TestVisible(t *testing.T) {
	y := newTry(t, "0.28.0", "v0.29.0")
	y.visible = true
	y.tick(t)
	y.visible = false
	y.clock = y.clock.Add(25 * time.Hour)
	y.tick(t)
	if len(y.notices) != 0 {
		t.Error("a notice about something that somebody saw in the window")
	}
}

func TestNoAnswer(t *testing.T) {
	y := newTry(t, "0.28.0", "v0.29.0")
	url := y.o.Releases
	y.o.Releases = "http://127.0.0.1:1/releases/latest"
	y.tick(t)
	if v := y.View(); !v.Failed || v.State != "" || v.Says != "GitHub didn't answer. Are you online?" {
		t.Errorf("got %+v", v)
	}
	y.o.Releases = url
	y.clock = y.clock.Add(time.Hour)
	if y.tick(t); y.github.asks.Load() != 0 {
		t.Error("it asked again too early")
	}
	y.clock = y.clock.Add(time.Hour)
	if y.tick(t); y.View().State != New {
		t.Errorf("it didn't try again: %+v", y.View())
	}
}

// A release can be without the file for this computer.
func TestNoFile(t *testing.T) {
	y := newTry(t, "0.28.0", "v0.29.0")
	y.github.sums = strings.ReplaceAll(y.github.sums, setupFor(runtime.GOARCH), "Oopsdex.dmg")
	y.tick(t)
	if v := y.View(); v.State == New || len(y.notices) != 0 {
		t.Errorf("it shows an update that nobody can install: %+v", v)
	}
}

// If the disk is full, it can't remember that it asked.
func TestFullDisk(t *testing.T) {
	y := newTry(t, "0.28.0", "v0.29.0")
	y.memory.full = true
	for range 6 {
		y.tick(t)
		y.clock = y.clock.Add(10 * time.Minute)
	}
	if n := y.github.asks.Load(); n > 3 || len(y.notices) != 0 {
		t.Errorf("%d connections in one hour, notices %v", n, y.notices)
	}
}

func TestInstall(t *testing.T) {
	y := newTry(t, "0.28.0", "v0.29.0")
	y.tick(t)
	y.busy.Store(true)
	for range 3 { // somebody clicks three times
		if err := y.Install(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	wait(t, "the end of the scan", func() bool { return y.View().State == Waiting })
	if v := y.View(); v.Percent != 100 || !strings.Contains(v.Says, "when the scan is over") {
		t.Errorf("got %+v", v)
	}
	select {
	case <-y.ran:
		t.Fatal("it installs during a scan")
	default:
	}
	y.busy.Store(false)
	if got := <-y.ran; got != "0.29.0 "+content {
		t.Errorf("the installer got %q", got)
	}
	<-y.quit
	if y.View().State != Installing {
		t.Errorf("got %+v", y.View())
	}
	if n := y.github.files.Load(); n != 1 {
		t.Errorf("%d downloads", n)
	}
}

func TestBadDownload(t *testing.T) {
	for name, change := range map[string]func(*try){
		"another checksum": func(y *try) { y.github.sums = strings.Repeat("0", 64) + "  " + setupFor(runtime.GOARCH) + "\n" },
		"no file":          func(y *try) { y.github.sums = "" },
		"no internet":      func(y *try) { y.github.Close() },
	} {
		y := newTry(t, "0.28.0", "v0.29.0")
		y.tick(t)
		change(y)
		if err := y.Install(t.Context()); err != nil {
			t.Fatal(err)
		}
		if p := <-y.said; !strings.HasPrefix(p.Says, "Oopsdex couldn't install the update. The old version is still there.") {
			t.Errorf("%s: it says %v", name, p)
		}
		if len(y.ran) != 0 || len(y.quit) != 0 {
			t.Errorf("%s: it installed it", name)
		}
		if left, _ := os.ReadDir(y.o.Folder); len(left) != 0 {
			t.Errorf("%s: %v is still there", name, left)
		}
		if y.View().State != New {
			t.Errorf("%s: nobody can try it again: %+v", name, y.View())
		}
	}
}

func TestNoRights(t *testing.T) {
	y := newTry(t, "0.28.0", "v0.29.0")
	y.tick(t)
	y.possible = func(remove.Program) error {
		return &os.PathError{Op: "open", Path: "/Applications", Err: os.ErrPermission}
	}
	y.Install(t.Context())
	if p := <-y.said; !strings.Contains(p.Says, Page) || y.github.files.Load() != 0 {
		t.Errorf("it says %v after %d downloads", p, y.github.files.Load())
	}
}

func TestByHand(t *testing.T) {
	for kind, hand := range map[remove.Kind]bool{remove.Package: true, remove.File: true, remove.Installer: false, remove.App: false, remove.AppImage: false} {
		if u := NewUpdater(Options{Program: remove.Program{Kind: kind}, Memory: &memory{}}); u.ByHand() != hand {
			t.Errorf("%s: by hand is %v", kind, u.ByHand())
		}
	}
	y := newTry(t, "0.28.0", "v0.29.0")
	y.file = ""
	y.tick(t)
	if v := y.View(); v.How != "page" || v.State != New || !strings.Contains(y.notices[0].Text, "download") {
		t.Errorf("got %+v %v", v, y.notices)
	}
	if err := y.Install(t.Context()); err == nil || y.github.files.Load() != 0 {
		t.Error("it downloads a package")
	}
}

func TestClean(t *testing.T) {
	y := newTry(t, "0.28.0", "v0.29.0")
	os.MkdirAll(y.o.Folder, 0o700)
	os.WriteFile(filepath.Join(y.o.Folder, setupFor(runtime.GOARCH)), []byte("old"), 0o600)
	y.clean()
	if _, err := os.Stat(y.o.Folder); err == nil {
		t.Error("the download is still there")
	}
}

func TestSwap(t *testing.T) {
	folder := t.TempDir()
	place, fresh := filepath.Join(folder, "Oopsdex"), filepath.Join(folder, "new")
	write := func(file, text string) { os.WriteFile(file, []byte(text), 0o700) }
	write(place, "old")
	if err := swap(fresh, place); err == nil {
		t.Error("it swapped a file that isn't there")
	}
	if got, _ := os.ReadFile(place); string(got) != "old" {
		t.Errorf("the old program is %q now", got)
	}
	write(fresh, "new")
	if err := swap(fresh, place); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(place); string(got) != "new" {
		t.Errorf("got %q", got)
	}
	if left, _ := os.ReadDir(folder); len(left) != 1 {
		t.Errorf("left: %v", left)
	}
}

func wait(t *testing.T, what string, is func() bool) {
	t.Helper()
	for range 500 {
		if is() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("it takes too long: " + what)
}

// The names are also in scripts/app-files.sh. If they are different, nobody gets an update any more.
func TestSetupFor(t *testing.T) {
	files, err := os.ReadFile(filepath.FromSlash("../../../scripts/app-files.sh"))
	if err != nil {
		t.Fatal(err)
	}
	for arch, want := range map[string]string{"amd64": "Oopsdex-setup.exe", "arm64": "Oopsdex-setup-arm64.exe"} {
		if got := setupFor(arch); got != want || !slices.Contains(strings.Fields(string(files)), want) {
			t.Errorf("%s: got %s", arch, got)
		}
	}
}

// TestReal replaces a real program on a computer that nobody needs. app.yml gives it the files of a build: REAL_FILE is
// the installer, REAL_PLACE is the program or the app, and REAL_VERSION is its version. The file comes from a server on
// the same computer, so this doesn't need a way to give a released program another address.
func TestReal(t *testing.T) {
	file, place, version := os.Getenv("REAL_FILE"), os.Getenv("REAL_PLACE"), os.Getenv("REAL_VERSION")
	if file == "" {
		t.Skip("only on a computer that nobody needs")
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		switch filepath.Base(r.URL.Path) {
		case "latest":
			http.Redirect(rw, r, "/releases/tag/v"+version, http.StatusFound)
		case "checksums.txt":
			fmt.Fprintf(rw, "%x  Oopsdex-setup.exe\n%[1]x  Oopsdex-setup-arm64.exe\n%[1]x  Oopsdex.dmg\n%[1]x  Oopsdex.AppImage\n", sha256.Sum256(data))
		default:
			rw.Write(data)
		}
	}))
	defer server.Close()
	said, quit := make(chan *watch.Problem, 1), make(chan bool, 1)
	u := NewUpdater(Options{
		Version: "0.0.0", Releases: server.URL + "/releases/latest", Program: remove.Program{Kind: remove.Kind(os.Getenv("REAL_KIND")), Place: place},
		Folder: filepath.Join(os.TempDir(), "try-update"), Memory: &memory{}, // Windows still uses it at the end
		Notify: func(...notice.Notice) {}, Changed: func() {}, Visible: func() bool { return true }, Busy: func() bool { return false },
		Say: func(p *watch.Problem) { said <- p }, Quit: func() { quit <- true },
	})
	u.Look(t.Context())
	if v := u.View(); v.State != New {
		t.Fatalf("no update: %+v", v)
	}
	if err := u.Install(context.Background()); err != nil {
		t.Fatal(err)
	}
	select {
	case p := <-said:
		t.Fatal(p)
	case <-quit:
	case <-time.After(5 * time.Minute):
		t.Fatalf("it takes too long: %+v", u.View())
	}
}
