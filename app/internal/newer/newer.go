// Package newer finds out whether there is a new version of the app, and installs it when somebody clicks on Update.
//
// Once a day, it asks GitHub for the newest version, like a browser that opens the page of the releases. It says nothing
// about the user or the computer. Somebody can turn that off, and then the app has no connection to the internet at all.
package newer

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/ultradevx/oopsdex/app/internal/notice"
	"github.com/ultradevx/oopsdex/app/internal/remove"
	"github.com/ultradevx/oopsdex/app/internal/settings"
	"github.com/ultradevx/oopsdex/app/internal/watch"
	"github.com/ultradevx/oopsdex/internal/update"
)

const (
	day       = 24 * time.Hour
	again     = 2 * time.Hour // after GitHub didn't answer
	timeLimit = 30 * time.Minute
)

// Memory is what the settings know about updates. ready says that the first start is over.
type Memory interface {
	Updates() (m settings.Updates, ready bool)
	SetUpdates(change func(*settings.Updates)) error
}

// Options is what an Updater needs.
type Options struct {
	Version  string // like 0.28.0, or something else if somebody built it from the code
	After    string // for a test version like 0.0.171: the last release before it, like 0.30.0
	Releases string // the address that leads to the newest release
	Program  remove.Program
	Folder   string // for the download. Nobody else uses it
	Memory   Memory

	Notify  func(...notice.Notice)
	Changed func()
	Visible func() bool
	Busy    func() bool // the app can't end now, because a scan runs or a file is on its way
	Say     func(*watch.Problem)
	Quit    func() // ends the app after the update
}

// Updater knows the newest version.
type Updater struct {
	o    Options
	file string // what this copy needs of a release, or "" if somebody has to install it with the system
	now  func() time.Time

	possible func(remove.Program) error                                       // the app may replace itself, see install.go
	run      func(ctx context.Context, o Options, file, version string) error // installs the file, and opens the new app when this one has ended
	pause    time.Duration                                                    // between two looks at Busy

	mu      sync.Mutex
	doing   string // Loading, Waiting or Installing
	percent int
	looking bool
	asked   time.Time // since the start of the app
	failed  bool      // GitHub didn't answer then
}

// What it does right now.
const (
	New        = "new"
	Loading    = "loading"
	Waiting    = "waiting" // until the scan is over
	Installing = "installing"
)

// NewUpdater makes an Updater.
func NewUpdater(o Options) *Updater {
	u := &Updater{o: o, now: time.Now, possible: possible, run: install, pause: time.Second}
	switch o.Program.Kind {
	case remove.Installer:
		u.file = setupFor(runtime.GOARCH)
	case remove.App:
		u.file = "Oopsdex.dmg"
	case remove.AppImage:
		u.file = "Oopsdex.AppImage"
	}
	return u
}

// setupFor is the installer for Windows with programs for this chip. Each Oopsdex stays what it is: one for Intel also
// runs on a computer with an ARM chip, and gets the next one for Intel.
func setupFor(arch string) string {
	if arch == "arm64" {
		return "Oopsdex-setup-arm64.exe"
	}
	return "Oopsdex-setup.exe"
}

// release says whether this copy is a release. Only then there can be a newer one.
func (u *Updater) release() bool {
	_, ok := update.Compare("v"+u.o.Version, "v0.0.0")
	return ok
}

// since is the version that a release must be newer than. A test version has a small number, but it is newer than the last
// release.
func (u *Updater) since() string {
	if u.o.After != "" {
		return "v" + u.o.After
	}
	return "v" + u.o.Version
}

// newest gives the newer version, or "" if there is none.
func (u *Updater) newest(m settings.Updates) string {
	if order, ok := update.Compare(u.since(), m.Newest); ok && order < 0 {
		return strings.TrimPrefix(m.Newest, "v")
	}
	return ""
}

// View is what the page shows.
type View struct {
	Release bool   `json:"release"` // this copy can look for updates
	On      bool   `json:"on"`      // somebody wants that it looks once a day
	Looked  bool   `json:"looked"`  // it has an answer
	Failed  bool   `json:"failed"`  // GitHub didn't answer the last time
	State   string `json:"state"`   // New, Loading, Installing, or "" if there is nothing to install
	Version string `json:"version"` // the newer one, or ""
	How     string `json:"how"`     // "install", or "page" if somebody has to download it
	Percent int    `json:"percent"`
	Says    string `json:"says"`
}

// View gives what the page shows.
func (u *Updater) View() View {
	m, _ := u.o.Memory.Updates()
	u.mu.Lock()
	defer u.mu.Unlock()
	v := View{Release: u.release(), On: !m.Off, Looked: !m.Looked.IsZero(), Failed: u.failed, How: "install", Percent: u.percent}
	if u.file == "" {
		v.How = "page"
	}
	if v.Release {
		v.Version = u.newest(m)
	}
	v.State = u.doing
	if v.State == "" && v.Version != "" {
		v.State = New
	}
	switch {
	case v.State == Loading:
		v.Says = fmt.Sprintf("Downloading Oopsdex %s: %d%%", v.Version, v.Percent)
	case v.State == Waiting:
		v.Says = "Oopsdex " + v.Version + " is ready. It installs when the scan is over"
	case v.State == Installing:
		v.Says = "Installing Oopsdex " + v.Version + ". The window closes and comes back"
	case v.State == New && v.How == "install":
		v.Says = "You have " + u.o.Version + ". The update takes about a minute. Your settings, the history and the quarantine stay."
	case v.State == New:
		v.Says = "You have " + u.o.Version + ". Download the new package and install it over the old one. Your settings stay."
	case !v.Release:
		v.Says = "This copy was built from the code, so Oopsdex can't update it."
	case u.looking:
		v.Says = "Oopsdex is asking GitHub."
	case v.Failed:
		v.Says = "GitHub didn't answer. Are you online?"
	case !v.Looked && m.Off:
		v.Says = "You have " + u.o.Version + ". Oopsdex doesn't know if there is a newer one."
	case !v.Looked:
		v.Says = "You have " + u.o.Version + ". Oopsdex asks in a moment if there is a newer one."
	case u.o.After != "":
		v.Says = "You have the test version " + u.o.Version + ". It is newer than the last release, " + u.o.After + "."
	default:
		v.Says = "You have the newest version, " + u.o.Version + ". The last look was " + when(m.Looked, u.now()) + "."
	}
	return v
}

func when(t, now time.Time) string {
	t = t.Local()
	if y, m, d := t.Date(); y == now.Year() && m == now.Month() && d == now.Day() {
		return "today at " + t.Format("15:04")
	}
	return "on " + t.Format("2 January")
}

// Run looks once a day until the context ends. The first look comes a little after the start, when the computer has less
// to do.
func (u *Updater) Run(ctx context.Context) {
	wait := time.NewTimer(time.Minute)
	defer wait.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-wait.C:
		}
		u.clean()
		if u.due() {
			u.Look(ctx)
		}
		wait.Reset(10 * time.Minute)
	}
}

// due says whether it is time to ask.
func (u *Updater) due() bool {
	m, ready := u.o.Memory.Updates()
	if m.Off || !ready || !u.release() {
		return false
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	now := u.now()
	if u.doing != "" || now.Sub(u.asked).Abs() < again { // also if the settings couldn't remember the last answer
		return false
	}
	return now.Sub(m.Looked).Abs() >= day // also after somebody has set the clock back
}

// Look asks GitHub now.
func (u *Updater) Look(ctx context.Context) {
	u.mu.Lock()
	if u.looking || u.doing != "" || !u.release() {
		u.mu.Unlock()
		return
	}
	u.looking = true
	u.mu.Unlock()
	u.o.Changed()

	version, err := update.Newest(u.o.Releases)
	if order, ok := update.Compare(u.since(), version); err == nil && ok && order < 0 && u.file != "" {
		// The files come a little later than the release, and somebody could click on Update before that.
		_, err = update.Sum(ctx, u.o.Releases, version, u.file)
	}
	u.mu.Lock()
	u.looking, u.asked, u.failed = false, u.now(), err != nil
	u.mu.Unlock()
	if err == nil {
		tell := false
		saved := u.o.Memory.SetUpdates(func(m *settings.Updates) {
			m.Looked, m.Newest = u.now(), version
			tell = u.newest(*m) != "" && m.Told != version
			m.Told = version
		})
		if tell && saved == nil && !u.o.Visible() { // the window shows it by itself
			text := "Open Oopsdex and click on Update."
			if u.file == "" {
				text = "Open Oopsdex to download it."
			}
			u.o.Notify(notice.Notice{Title: "Oopsdex " + strings.TrimPrefix(version, "v") + " is here", Text: text, Alone: true})
		}
	}
	u.o.Changed()
}

// Answers asks GitHub now. asked is false if somebody doesn't want that, or if this copy can't be updated.
func (u *Updater) Answers(ctx context.Context) (asked, answered bool) {
	if m, _ := u.o.Memory.Updates(); m.Off || !u.release() {
		return false, false
	}
	u.Look(ctx)
	u.mu.Lock()
	defer u.mu.Unlock()
	return true, !u.failed
}

// Turn turns the daily look on or off. Off also forgets the answer, so the button goes away.
func (u *Updater) Turn(on bool) error {
	u.mu.Lock()
	u.asked, u.failed = time.Time{}, false
	u.mu.Unlock()
	return u.o.Memory.SetUpdates(func(m *settings.Updates) {
		if m.Off = !on; m.Off {
			*m = settings.Updates{Off: true}
		}
	})
}

// ByHand says whether somebody has to download the new version in the browser.
func (u *Updater) ByHand() bool { return u.file == "" }

// Install downloads the new version, checks it, and installs it. It doesn't wait for that. The app ends, and the new one
// opens.
func (u *Updater) Install(ctx context.Context) error {
	m, _ := u.o.Memory.Updates()
	version := u.newest(m)
	if version == "" || u.file == "" {
		return &watch.Problem{Says: "There is no update to install."}
	}
	u.mu.Lock()
	twice := u.doing != ""
	if !twice {
		u.doing, u.percent = Loading, 0
	}
	u.mu.Unlock()
	if twice {
		return nil
	}
	u.o.Changed()
	go func() {
		err := u.install(ctx, version)
		if err == nil {
			u.o.Quit() // the page says "Installing" until then
			return
		}
		u.set("", 0)
		if errors.Is(err, os.ErrPermission) {
			u.o.Say(&watch.Problem{Says: "Oopsdex isn't allowed to replace itself here. The old version is still there. You find the new one on our website: " + Page, Detail: err.Error()})
			return
		}
		u.o.Say(watch.ProblemOf("Oopsdex couldn't install the update. The old version is still there.", err))
	}()
	return nil
}

// Page is where somebody gets Oopsdex.
const Page = "https://oopsdex.com/install/"

func (u *Updater) install(ctx context.Context, version string) error {
	if err := u.possible(u.o.Program); err != nil {
		return err // before the download
	}
	if err := os.MkdirAll(u.o.Folder, 0o700); err != nil {
		return err
	}
	place := filepath.Join(u.o.Folder, u.file)
	os.Remove(place) // of an update that didn't work
	if err := u.download(ctx, place, version); err != nil {
		os.Remove(place)
		return err
	}
	for u.o.Busy() {
		u.set(Waiting, 100)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(u.pause):
		}
	}
	u.set(Installing, 100)
	return u.run(ctx, u.o, place, version)
}

func (u *Updater) download(ctx context.Context, place, version string) error {
	ctx, end := context.WithTimeout(ctx, timeLimit)
	defer end()
	file, err := os.OpenFile(place, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o700)
	if err != nil {
		return err
	}
	err = update.Fetch(ctx, u.o.Releases, "v"+version, u.file, file, func(done, total int64) {
		if total > 0 {
			u.set(Loading, int(done*100/total))
		}
	})
	return errors.Join(err, file.Sync(), file.Close())
}

func (u *Updater) set(doing string, percent int) {
	u.mu.Lock()
	same := u.doing == doing && u.percent == percent
	u.doing, u.percent = doing, percent
	u.mu.Unlock()
	if !same {
		u.o.Changed()
	}
}

// clean deletes the download of the last update. Right after the update, the installer can still use it.
func (u *Updater) clean() {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.doing == "" {
		os.RemoveAll(u.o.Folder)
	}
}
