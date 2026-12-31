// Package watch is what the app does without its window: it looks at the computer again and again,
// remembers what somebody should look at, and gives the pages what they show. It only reads.
package watch

import (
	"context"
	"errors"
	"os"
	"reflect"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/ultradevx/oopsdex/app/internal/notice"
	"github.com/ultradevx/oopsdex/app/internal/settings"
	"github.com/ultradevx/oopsdex/internal/guard"
	"github.com/ultradevx/oopsdex/internal/handbook"
)

const (
	// ConnectionPause is how often Oopsdex looks at the open connections.
	ConnectionPause = 5 * time.Second
	// looksPerStart is how many of these looks come for one look at the programs that start by
	// themselves, every 30 seconds. It is the same as in "oopsdex guard --watch".
	looksPerStart = 6
	// maxNews is how many new programs without a sign of malware the page shows.
	maxNews = 20
)

// Computer is what Oopsdex looks at. Tests have their own one.
type Computer struct {
	Starts      func() (starts []guard.Start, unread []string)
	Connections func() (list []guard.Connection, unread []string)
	Extensions  func() []guard.Extension
}

// Startup lets the system start Oopsdex with the computer.
type Startup interface {
	On() bool
	Set(on bool) error
	Mine(guard.Start) bool
}

// Options is what a Watch needs.
type Options struct {
	Computer Computer
	Signs    []handbook.Sign
	Checks   []handbook.Check // for hiding secrets
	Known    string           // the file with what somebody knows, the same as of "oopsdex guard"
	Settings *settings.Settings
	Startup  Startup
	Program  string // the file of Oopsdex itself

	Notify  func(...notice.Notice) // new events. They can come at any time
	Changed func()                 // the pages show something old now
	Visible func() bool            // somebody has the window open
	Tray    func() bool            // the desktop shows an icon near the clock
}

// Watch looks at the computer. Its methods can be called at the same time.
type Watch struct {
	o     Options
	now   func() time.Time
	again chan struct{} // look now

	mu          sync.Mutex
	watcher     *guard.Watcher
	known       *guard.Known
	knownTime   time.Time // when the file with what somebody knows was changed
	problem     string    // what doesn't work
	since       time.Time // the first look
	looked      bool      // the first look is over
	until       time.Time // no looks until then
	counted     int       // programs that start by themselves
	signs       bool      // one of them has a sign of malware
	unread      []string
	extensions  []guard.Extension
	connections []guard.Connection
	unseen      []string // connections without a visible program
	items       []*item
	news        []news
	nextID      int
	closing     bool // the page says that Oopsdex stays when the window is closed
	trusted     bool // see trustMyself
}

// item is something that somebody should look at.
type item struct {
	id    int
	at    time.Time
	fresh bool // it is new, and wasn't there at the first look
	gone  bool // it doesn't start by itself any more
	guard.Event
}

// news is a new program that starts by itself, without a sign of malware.
type news struct {
	at time.Time
	guard.Event
}

// New makes a Watch. Run starts it.
func New(o Options) *Watch {
	w := &Watch{o: o, now: time.Now, again: make(chan struct{}, 1), nextID: 1}
	known, err := guard.OpenKnown(o.Known)
	if err != nil {
		w.problem = err.Error()
	}
	w.known, w.knownTime = known, changedAt(o.Known)
	w.watcher = guard.NewWatcher(o.Signs, known)
	return w
}

// Run looks at the computer until ctx ends.
func (w *Watch) Run(ctx context.Context) {
	w.mu.Lock()
	w.since = w.now()
	w.mu.Unlock()
	extensions := w.o.Computer.Extensions()
	w.mu.Lock()
	w.extensions = extensions
	w.mu.Unlock()
	w.lookAtStarts()
	w.lookAtConnections()

	tick := time.NewTicker(ConnectionPause)
	defer tick.Stop()
	for look := 1; ; look++ {
		select {
		case <-ctx.Done():
			return
		case <-w.again:
			look = 0 // the programs that start by themselves, too
		case <-tick.C:
		}
		w.tick(look)
	}
}

// tick is one look, unless somebody stopped them.
func (w *Watch) tick(look int) {
	if !w.watching() {
		return
	}
	if look%looksPerStart == 0 {
		w.lookAtStarts()
	}
	w.lookAtConnections()
}

func (w *Watch) lookAtStarts() {
	starts, unread := w.o.Computer.Starts()
	w.mu.Lock()
	w.readKnown()
	w.trustMyself(starts)
	starts = slices.DeleteFunc(slices.Clone(starts), w.o.Startup.Mine)
	first := !w.looked
	w.counted, w.unread, w.looked = len(starts), unread, true
	w.signs = slices.ContainsFunc(starts, func(s guard.Start) bool { return len(s.Judge(w.o.Signs)) > 0 })
	events := w.watcher.LookAtStarts(starts, unread)
	w.forgetGone(starts, unread)
	notices := w.remember(events, !first)
	w.mu.Unlock()

	// At the first look, the window shows it if it is open.
	if !first || !w.o.Visible() {
		w.o.Notify(notices...)
	}
	w.o.Changed()
}

func (w *Watch) lookAtConnections() {
	connections, unseen := w.o.Computer.Connections()
	w.mu.Lock()
	if !w.until.IsZero() { // somebody stopped it in the meantime
		w.mu.Unlock()
		return
	}
	changed := !reflect.DeepEqual(connections, w.connections) || !slices.Equal(unseen, w.unseen)
	w.connections, w.unseen = connections, unseen
	notices := w.remember(w.watcher.LookAtConnections(connections), true)
	w.mu.Unlock()

	w.o.Notify(notices...)
	if changed || len(notices) > 0 {
		w.o.Changed()
	}
}

// remember keeps new events for the page, and gives their notifications.
func (w *Watch) remember(events []guard.Event, fresh bool) (notices []notice.Notice) {
	for _, e := range events {
		if len(e.Findings) == 0 {
			w.news = append([]news{{w.now(), e}}, w.news[:min(len(w.news), maxNews-1)]...)
		} else {
			w.items = slices.DeleteFunc(w.items, func(i *item) bool { return i.Start != nil && e.Start != nil && sameStart(*i.Start, *e.Start) })
			w.items = append(w.items, &item{id: w.nextID, at: w.now(), fresh: fresh, Event: e})
			w.nextID++
		}
		notices = append(notices, w.noticeOf(e))
	}
	return notices
}

// forgetGone hides what doesn't start by itself any more, for example because somebody removed it. It
// comes back if the system only couldn't answer.
func (w *Watch) forgetGone(starts []guard.Start, unread []string) {
	for _, i := range w.items {
		if i.Start == nil {
			continue
		}
		i.gone = !slices.ContainsFunc(starts, func(s guard.Start) bool { return sameStart(s, *i.Start) }) && !slices.ContainsFunc(unread, func(place string) bool { return strings.HasPrefix(i.Start.From, place) })
	}
}

func sameStart(a, b guard.Start) bool {
	return a.Name == b.Name && a.From == b.From && a.Command == b.Command
}

// trustMyself says to "oopsdex guard" that somebody knows this app, once they let it start with the
// computer. On Windows, that would show it otherwise: it is in a folder of the user, and isn't signed.
func (w *Watch) trustMyself(starts []guard.Start) {
	for _, s := range starts {
		if w.trusted || !w.o.Startup.Mine(s) {
			continue
		}
		w.trusted = true
		for _, f := range s.Judge(w.o.Signs) {
			if !w.known.Has(f) {
				w.known.Add(f) // if this fails, only the other program shows it
			}
		}
	}
}

// readKnown looks whether "oopsdex guard --trust" added something in the meantime.
func (w *Watch) readKnown() {
	changed := changedAt(w.o.Known)
	if changed.Equal(w.knownTime) {
		return
	}
	w.knownTime, w.problem = changed, ""
	if err := w.known.Reload(); err != nil {
		w.problem = err.Error()
		return
	}
	w.items = slices.DeleteFunc(w.items, func(i *item) bool {
		return !slices.ContainsFunc(i.Findings, func(f guard.Finding) bool { return !w.known.Has(f) })
	})
}

func changedAt(file string) time.Time {
	info, err := os.Stat(file)
	if err != nil {
		return time.Time{}
	}
	return info.ModTime()
}

// Know remembers that somebody knows the program of an item, with everything that is there about the
// same file.
func (w *Watch) Know(id int) error {
	defer w.o.Changed()
	w.mu.Lock()
	defer w.mu.Unlock()
	one := w.find(id)
	if one == nil {
		return errGone
	}
	var findings []guard.Finding
	same := func(i *item) bool { return i == one || i.sameFile(one) }
	for _, i := range w.items {
		if same(i) {
			findings = append(findings, i.Findings...)
		}
	}
	if err := w.known.Add(findings...); err != nil {
		return err
	}
	w.knownTime, w.problem = changedAt(w.o.Known), ""
	w.items = slices.DeleteFunc(w.items, same)
	return nil
}

var errGone = errors.New("this isn't in the list any more")

func (w *Watch) find(id int) *item {
	for _, i := range w.items {
		if i.id == id {
			return i
		}
	}
	return nil
}

// sameFile says whether two items are about the same file, like one that starts by itself and is
// online. An item with a sign is about its command: another command of the same program, like of
// powershell, is something else.
func (i *item) sameFile(other *item) bool {
	hasSign := func(f guard.Finding) bool { return f.Sign != nil }
	return i.program() != "" && i.program() == other.program() && !slices.ContainsFunc(i.Findings, hasSign) && !slices.ContainsFunc(other.Findings, hasSign)
}

func (i *item) program() string {
	if i.Start != nil {
		return i.Start.Program
	}
	return i.Connection.Program
}

// Program gives the file of an item, to show its folder.
func (w *Watch) Program(id int) (string, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	i := w.find(id)
	if i == nil {
		return "", errGone
	}
	program := i.program()
	if !onThisComputer(program) {
		return "", errors.New("there is no file for this")
	}
	return program, nil
}

// onThisComputer says whether a program is a file with a full path on this computer. Windows would
// send the name of the user to the other side of a path like \\203.0.113.24\share.
func onThisComputer(program string) bool {
	if strings.HasPrefix(program, `\\`) || strings.HasPrefix(program, "//") {
		return false
	}
	if !strings.HasPrefix(program, "/") && (len(program) < 3 || program[1] != ':' || program[2] != '\\' && program[2] != '/') {
		return false
	}
	info, err := os.Stat(program)
	return err == nil && info.Mode().IsRegular()
}

// Stop ends the looks for some time.
func (w *Watch) Stop(d time.Duration) {
	w.mu.Lock()
	// Without the part of the time that stands still while the computer sleeps.
	w.until = w.now().Round(0).Add(d)
	w.connections, w.unseen = nil, nil
	w.mu.Unlock()
	w.o.Changed()
}

// Start looks again, and right now. What came in the meantime is new.
func (w *Watch) Start() {
	w.mu.Lock()
	w.until = time.Time{}
	w.mu.Unlock()
	select {
	case w.again <- struct{}{}:
	default: // it already will
	}
	w.o.Changed()
}

// Stopped says whether somebody stopped the looks.
func (w *Watch) Stopped() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return !w.until.IsZero()
}

// watching says whether to look now. It starts again when the time is over.
func (w *Watch) watching() bool {
	w.mu.Lock()
	until := w.until
	w.mu.Unlock()
	if until.IsZero() {
		return true
	}
	if w.now().Round(0).Before(until) {
		return false
	}
	w.Start() // it looks right after this
	return false
}

// SetStartup turns the start with the computer on or off. It is also the answer to the question at
// the first start.
func (w *Watch) SetStartup(on bool) error {
	defer w.o.Changed()
	w.mu.Lock()
	defer w.mu.Unlock()
	if err := w.o.Startup.Set(on); err != nil {
		return err
	}
	w.trusted, w.problem = false, ""
	s := w.o.Settings
	s.Asked, s.Startup = true, ""
	if on {
		s.Startup = w.o.Program
	}
	return s.Save()
}

// Say shows a problem on the page.
func (w *Watch) Say(problem error) {
	w.mu.Lock()
	w.problem = problem.Error()
	w.mu.Unlock()
	w.o.Changed()
}

// StartsWithComputer says whether the system starts Oopsdex.
func (w *Watch) StartsWithComputer() bool { return w.o.Startup.On() }

// MayClose says whether the window can close. The first time, the page says before that Oopsdex stays.
func (w *Watch) MayClose() bool {
	w.mu.Lock()
	may := w.o.Settings.Told || w.closing
	w.closing = !may
	w.mu.Unlock()
	if !may {
		w.o.Changed()
		return false
	}
	w.Told()
	return true
}

// Stay is the other answer: the window stays open.
func (w *Watch) Stay() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.closing = false
}

// Told remembers that somebody has read that Oopsdex stays when the window is closed.
func (w *Watch) Told() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.closing = false
	if !w.o.Settings.Told {
		w.o.Settings.Told = true
		w.o.Settings.Save() // if this fails, it says so again next time
	}
}
