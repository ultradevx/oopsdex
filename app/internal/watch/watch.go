// Package watch is what the app does without its window: it looks at the computer again and again,
// remembers what somebody should look at, and gives the pages what they show. It only reads.
package watch

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"reflect"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/ultradevx/oopsdex/app/internal/clean"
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

	// beatPause and maxBeats say when a look takes too long: after 2 minutes. This counts beats and
	// not the time, because the computer can sleep in between.
	beatPause = 10 * time.Second
	maxBeats  = 12
)

// Computer is what Oopsdex looks at. Tests have their own one.
type Computer struct {
	Starts      func() (starts []guard.Start, unread []string)
	Connections func() (list []guard.Connection, unread []string)
	Extensions  func() []guard.Extension
	Browsers    func() (list []guard.BrowserExtension, unread []string)
	Hosts       func() (found []guard.Finding, unread []string) // lines in the hosts file
	Names       func([]netip.Addr) map[netip.Addr][]string      // of addresses, without asking a server
	Listeners   func() (list []guard.Listener, unread []string) // programs that wait for a connection
	UDP         func() (list []guard.Listener, unread []string) // programs that wait for messages with UDP
	Network     func() (list []guard.NetworkSetting, unread []string)
	WhoStops    func(guard.Listener) (guard.Stops, guard.Running)
	Stop        func(r guard.Running, force bool) error
	Pause       func(guard.Running) error
	Resume      func(guard.Running) error
	Activity    func(pid int) (guard.Activity, bool)
	WorkFolders func(pids []int) map[int]string // where programs run, mostly the folder of their project

	WhoTurnsOff func(guard.Start) guard.TurnsOff
	TurnOff     func(s guard.Start, off bool) error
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
	Clean    *clean.Cleaner
	Known    string // the file with what somebody knows, the same as of "oopsdex guard"
	Settings *settings.Settings
	Startup  Startup
	Program  string // the file of Oopsdex itself
	Home     string // the folder of the user, which a saved file calls ~
	System   string // like runtime.GOOS. It decides how the lines of a saved file end

	Notify  func(...notice.Notice) // new events. They can come at any time
	Knows   func(name string)      // for the history: somebody knows a program now
	Changed func()                 // the pages show something old now
	Visible func() bool            // somebody has the window open
	Tray    func() bool            // the desktop shows an icon near the clock
}

// Watch looks at the computer. Its methods can be called at the same time.
type Watch struct {
	o     Options
	now   func() time.Time
	again chan struct{} // look now

	// work is for what reads files of other programs. That can take long, so the page never waits for
	// it. Who needs both locks takes this one first.
	work    sync.Mutex
	watcher *guard.Watcher
	known   *guard.Known

	naming       sync.Mutex // for addressNames. Nothing else waits for it
	addressNames map[netip.Addr][]string

	ports portStops // see stop.go

	mu             sync.Mutex
	names          []string  // what somebody knows
	knownTime      time.Time // when the file with that was changed
	problem        *Problem  // what doesn't work
	looked         bool      // the first look is over
	lookedAt       time.Time // the end of the last look
	beats          int       // since then
	late           bool      // it takes too long
	pausedAt       time.Time
	pause          time.Duration
	until          time.Time // no looks until then
	starts         []guard.Start
	changedAt      map[string]time.Time      // startKey → when the file of this program was changed
	turnsOff       map[string]guard.TurnsOff // startKey → who can turn it off
	signs          bool                      // one of them has a sign of malware
	unread         []string
	extensions     []guard.Extension
	browsers       []guard.BrowserExtension
	browsersUnread []string
	browsersSeen   map[string]bool // nil before the first look
	hosts          []host
	hostsUnread    []string
	hostsSeen      map[string]bool
	connections    []guard.Connection
	unseen         []string // connections without a visible program
	items          []*item
	answer         *answer
	news           []news
	nextID         int
	ids            map[string]int  // for the list of what somebody knows
	copies         map[string]int  // the texts of the buttons Copy, see copyOf
	copied         int             // the last number for a button Copy
	back           map[string]bool // names that somebody doesn't want to leave out any more
	seen           map[string]bool // extensions
	closing        bool            // the page says that Oopsdex stays when the window is closed
	trusted        bool            // see trustMyself
}

// item is something that somebody should look at.
type item struct {
	id     int
	at     time.Time
	fresh  bool      // it is new, and wasn't there at the first look
	back   bool      // somebody knew it, and doesn't want to leave it out any more
	gone   time.Time // since then, it doesn't start by itself any more. Zero if it does
	hidden bool      // somebody has read that it is gone
	folder bool      // its file is on this computer
	guard.Event
}

// answer is the last program that somebody knows, so that they can take it back.
type answer struct {
	name     string
	findings []guard.Finding
	items    []*item
}

// news is something new without a sign of malware: a program that starts by itself, or an extension of an editor or a
// browser.
type news struct {
	at time.Time
	guard.Event
	extension *guard.Extension
	browser   *guard.BrowserExtension
}

// Problem is something that doesn't work: a sentence for everybody, and what the system says.
type Problem struct {
	Says   string `json:"says"`
	Detail string `json:"detail,omitempty"`
}

func (p *Problem) Error() string { return strings.TrimSpace(p.Says + " " + p.Detail) }

// ProblemOf makes a Problem of any error. says is what doesn't work now, if the error doesn't have a
// sentence for the user itself.
func ProblemOf(says string, err error) *Problem {
	var problem *Problem
	var advice interface{ Advice() string }
	switch {
	case errors.As(err, &problem):
		return problem
	case errors.As(err, &advice):
		return &Problem{Says: advice.Advice()}
	}
	return &Problem{Says: says, Detail: err.Error()}
}

const notRead = "Oopsdex couldn't read the list of programs that you know, so it can show some of them again."

// New makes a Watch. Run starts it.
func New(o Options) *Watch {
	w := &Watch{o: o, now: time.Now, again: make(chan struct{}, 1), nextID: 1, ids: map[string]int{}, copies: map[string]int{}, back: map[string]bool{}, seen: map[string]bool{}}
	known, err := guard.OpenKnown(o.Known)
	if err != nil {
		w.problem = ProblemOf(notRead, err)
	}
	w.known, w.names, w.knownTime = known, known.Names(), changedAt(o.Known)
	w.watcher = guard.NewWatcher(o.Signs, known)
	return w
}

// Run looks at the computer until ctx ends.
func (w *Watch) Run(ctx context.Context) {
	go w.mind(ctx)
	w.lookAtStarts()
	w.lookAtConnections()
	w.lookAtBrowsers()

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
	if look%looksPerBrowser == 0 {
		w.lookAtBrowsers()
	}
}

// mind notices when the looks don't end any more, for example because a disk doesn't answer. The page
// would otherwise say that Oopsdex is watching.
func (w *Watch) mind(ctx context.Context) {
	tick := time.NewTicker(beatPause)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			w.beat()
		}
	}
}

func (w *Watch) beat() {
	w.mu.Lock()
	w.beats++
	if !w.until.IsZero() {
		w.beats = 0
	}
	was := w.late
	w.late = w.beats >= maxBeats
	late := w.late
	w.mu.Unlock()
	if late && !was {
		// Not with Notify: without its looks, Oopsdex doesn't see what it should warn about.
		w.o.Notify(notice.Notice{Title: "Oopsdex can't look at your computer", Text: "Something on it doesn't answer. Open Oopsdex to see more."})
	}
	if late != was {
		w.o.Changed()
	}
}

func (w *Watch) lookAtStarts() {
	starts, unread := w.o.Computer.Starts()
	extensions := w.o.Computer.Extensions()

	w.work.Lock()
	w.readKnown()
	w.trustMyself(starts)
	starts = slices.DeleteFunc(slices.Clone(starts), w.o.Startup.Mine)
	changedAt, turnsOff := w.timesOf(starts), w.whoOf(starts)
	signs := slices.ContainsFunc(starts, func(s guard.Start) bool { return len(s.Judge(w.o.Signs)) > 0 })
	items, others := itemsOf(w.watcher.LookAtStarts(starts, unread))

	strange := w.lookAtHosts()

	w.mu.Lock()
	first := !w.looked
	w.starts, w.unread, w.looked, w.signs, w.changedAt, w.turnsOff = starts, unread, true, signs, changedAt, turnsOff
	notices := w.remember(items, others, !first)
	notices = append(notices, w.lookForGone(starts, unread)...)
	notices = append(notices, w.lookAtExtensions(extensions, first)...)
	notices = append(notices, strange...)
	w.mu.Unlock()
	w.work.Unlock()

	// At the first look, the window shows it if it is open.
	if !first || !w.o.Visible() {
		w.Notify(notices...)
	}
	w.o.Changed()
}

// timesOf asks here when the files were changed, and not when the page wants to show it: a disk can take long to answer.
func (w *Watch) timesOf(starts []guard.Start) map[string]time.Time {
	out := map[string]time.Time{}
	for _, s := range starts {
		file := s.Program
		if guard.OnThisComputer(s.Script) { // it decides what happens, and not node or python
			file = s.Script
		}
		out[startKey(s)] = guard.ChangedAt(file)
	}
	return out
}

func startKey(s guard.Start) string { return s.Name + "\x00" + s.From + "\x00" + s.Command }

// Notify shows notices, except for the ones that somebody turned off.
func (w *Watch) Notify(notices ...notice.Notice) {
	w.mu.Lock()
	only := w.o.Settings.OnlyWarnings
	w.mu.Unlock()
	if only {
		notices = slices.DeleteFunc(slices.Clone(notices), func(n notice.Notice) bool { return !n.Look })
	}
	w.o.Notify(notices...)
}

func (w *Watch) lookAtConnections() {
	connections, unseen := w.o.Computer.Connections()

	w.work.Lock()
	items, _ := itemsOf(w.watcher.LookAtConnections(connections))
	w.mu.Lock()
	notices := w.remember(items, nil, true)
	changed := len(items) > 0 || w.late
	if w.until.IsZero() { // otherwise, somebody stopped it in the meantime
		changed = changed || !reflect.DeepEqual(connections, w.connections) || !slices.Equal(unseen, w.unseen)
		w.connections, w.unseen = connections, unseen
		w.lookedAt, w.beats, w.late = w.now(), 0, false
		clear(w.back) // it isn't there now. Later, it would be new
	}
	w.mu.Unlock()
	w.work.Unlock()

	w.Notify(notices...)
	if changed {
		w.o.Changed()
	}
}

// itemsOf makes items of the events that have a finding. others are the rest.
func itemsOf(events []guard.Event) (items []*item, others []guard.Event) {
	for _, e := range events {
		if len(e.Findings) == 0 {
			others = append(others, e)
			continue
		}
		i := &item{Event: e}
		i.folder = guard.OnThisComputer(i.program())
		items = append(items, i)
	}
	return items, others
}

// remember keeps new events for the page, and gives their notifications.
func (w *Watch) remember(items []*item, others []guard.Event, fresh bool) (notices []notice.Notice) {
	for _, e := range others {
		w.addNews(news{at: w.now(), Event: e})
		notices = append(notices, w.noticeOf(e))
	}
	for _, i := range items {
		name := i.Findings[0].Name()
		i.id, i.at, i.fresh, i.back = w.nextID, w.now(), fresh && !w.back[name], w.back[name]
		w.nextID++
		w.items = append(slices.DeleteFunc(w.items, func(o *item) bool { return o.sameAs(i) }), i)
		w.answer = nil // this is more important now
		if i.back {
			delete(w.back, name) // they are looking at it right now
		} else {
			notices = append(notices, w.noticeOf(i.Event))
		}
	}
	return notices
}

func (w *Watch) addNews(n news) {
	w.news = append([]news{n}, w.news[:min(len(w.news), maxNews-1)]...)
}

// sameAs says whether two items are about the same entry or the same connection.
func (i *item) sameAs(o *item) bool {
	if i.Start != nil && o.Start != nil {
		return sameStart(*i.Start, *o.Start)
	}
	return i.Connection != nil && o.Connection != nil && i.Connection.Program == o.Connection.Program
}

func sameStart(a, b guard.Start) bool {
	return a.Name == b.Name && a.From == b.From && a.Command == b.Command
}

// lookForGone finds the items that don't start by themselves any more. They stay in the list until
// somebody answers: malware can be there for a short time only, and some entries of Windows disappear
// by themselves after they ran once.
func (w *Watch) lookForGone(starts []guard.Start, unread []string) (notices []notice.Notice) {
	there := func(i *item) bool {
		return slices.ContainsFunc(starts, func(s guard.Start) bool { return sameStart(s, *i.Start) })
	}
	all := slices.Clone(w.items)
	w.items = slices.DeleteFunc(w.items, func(i *item) bool {
		if i.Start == nil {
			return false
		}
		switch {
		case there(i):
			if i.hidden { // it is back
				i.at, i.fresh, i.hidden = w.now(), true, false
				notices = append(notices, w.noticeOf(i.Event))
			}
			i.gone = time.Time{}
		case slices.ContainsFunc(unread, func(place string) bool { return strings.HasPrefix(i.Start.From, place) }):
			// Nobody removed it, only the system can't answer.
		case i.gone.IsZero():
			i.gone = w.now()
		}
		// The same entry with another command took its place.
		return !i.gone.IsZero() && slices.ContainsFunc(all, func(o *item) bool {
			return o.Start != nil && o.id > i.id && o.Start.Name == i.Start.Name && o.Start.From == i.Start.From && there(o)
		})
	})
	return notices
}

// lookAtExtensions finds new extensions that came from a file.
func (w *Watch) lookAtExtensions(list []guard.Extension, first bool) (notices []notice.Notice) {
	w.extensions = list
	for _, e := range list {
		key := extensionKey(e)
		if !e.FromFile || w.seen[key] {
			continue
		}
		w.seen[key] = true
		if first || slices.Contains(w.o.Settings.Extensions, key) {
			continue
		}
		w.addNews(news{at: w.now(), extension: &e})
		notices = append(notices, notice.Notice{Title: w.clean(e.ID, maxName) + " is new in " + e.Editor, Text: "This extension came from a file, and not from the store of the editor. If you just installed it, this is normal."})
	}
	return notices
}

// extensionKey is how the settings remember an extension, like "Cursor: maker.name 1.2".
func extensionKey(e guard.Extension) string { return e.Editor + ": " + e.ID + " " + e.Version }

// trustMyself says to "oopsdex guard" that somebody knows this app, once they let it start with the
// computer. On Windows, that would show it otherwise: it is in a folder of the user, and isn't signed.
func (w *Watch) trustMyself(starts []guard.Start) {
	for _, s := range starts {
		if !w.o.Startup.Mine(s) {
			continue
		}
		w.mu.Lock()
		before := w.trusted
		w.trusted = true
		w.mu.Unlock()
		if before {
			return
		}
		for _, f := range s.Judge(w.o.Signs) {
			if !w.known.Has(f) {
				w.known.Add(f) // if this fails, only the other program shows it
			}
		}
		w.mu.Lock()
		w.names = w.known.Names()
		w.mu.Unlock()
	}
}

// readKnown looks whether "oopsdex guard --trust" added something in the meantime.
func (w *Watch) readKnown() {
	changed := changedAt(w.o.Known)
	w.mu.Lock()
	same := changed.Equal(w.knownTime)
	items := slices.Clone(w.items)
	w.mu.Unlock()
	if same {
		return
	}
	var problem *Problem
	if err := w.known.Reload(); err != nil {
		problem = ProblemOf(notRead, err)
	}
	known := map[*item]bool{}
	for _, i := range items {
		known[i] = problem == nil && !slices.ContainsFunc(i.Findings, func(f guard.Finding) bool { return !w.known.Has(f) })
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.knownTime, w.problem, w.names = changed, problem, w.known.Names()
	w.items = slices.DeleteFunc(w.items, func(i *item) bool { return known[i] })
}

func changedAt(file string) time.Time {
	info, err := os.Stat(file)
	if err != nil {
		return time.Time{}
	}
	return info.ModTime()
}

const notSaved = "Oopsdex couldn't save this, so it will show the program again."

// Know remembers that somebody knows the program of an item, with everything that is there about the
// same file.
func (w *Watch) Know(id int) error {
	defer w.o.Changed()
	name, err := w.know(id)
	if err == nil && w.o.Knows != nil {
		w.o.Knows(name)
	}
	return err
}

func (w *Watch) know(id int) (name string, err error) {
	w.work.Lock()
	defer w.work.Unlock()
	w.mu.Lock()
	one := w.find(id)
	if one == nil {
		w.mu.Unlock()
		return "", errGone
	}
	a := &answer{name: w.name(one.Event)}
	for _, i := range w.items {
		if i == one || i.sameFile(one) {
			a.items = append(a.items, i)
			a.findings = append(a.findings, i.Findings...)
		}
	}
	w.mu.Unlock()
	if err := w.known.Add(a.findings...); err != nil {
		return "", ProblemOf(notSaved, err)
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.names, w.knownTime, w.problem = w.known.Names(), changedAt(w.o.Known), nil
	w.items = slices.DeleteFunc(w.items, func(i *item) bool { return slices.Contains(a.items, i) })
	w.answer = a
	return a.name, nil
}

// Learn remembers that somebody knows what a scan found: these findings, and this file. The hash can be "".
func (w *Watch) Learn(name, sha256 string, findings []guard.Finding) error {
	if len(findings) > 0 {
		w.work.Lock()
		err := w.known.Add(findings...)
		if err == nil {
			w.mu.Lock()
			w.names = w.known.Names() // the next look sees that the file has changed, and takes out what is on the page
			w.mu.Unlock()
		}
		w.work.Unlock()
		if err != nil {
			return ProblemOf(notSaved, err)
		}
		w.lookNow()
	}
	if sha256 == "" || w.Knows(sha256) {
		w.o.Changed()
		return nil
	}
	return w.set(func(s *settings.Settings) {
		s.Files = append(slices.Clone(s.Files), settings.File{SHA256: sha256, Name: name})
	})
}

// Knows says whether somebody knows a file.
func (w *Watch) Knows(sha256 string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return slices.ContainsFunc(w.o.Settings.Files, func(f settings.File) bool { return f.SHA256 == sha256 })
}

// Undo takes the last answer of Know back.
func (w *Watch) Undo() error {
	defer w.o.Changed()
	w.work.Lock()
	defer w.work.Unlock()
	w.mu.Lock()
	a := w.answer
	w.mu.Unlock()
	if a == nil {
		return errGone
	}
	if err := w.known.Remove(a.findings...); err != nil {
		return ProblemOf("Oopsdex couldn't save this, so you still know the program.", err)
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.names, w.knownTime, w.answer = w.known.Names(), changedAt(w.o.Known), nil
	w.items = append(w.items, a.items...)
	slices.SortStableFunc(w.items, func(a, b *item) int { return a.id - b.id })
	return nil
}

// Next is for somebody who has read that Oopsdex leaves out what they know.
func (w *Watch) Next() {
	w.mu.Lock()
	w.answer = nil
	w.mu.Unlock()
	w.o.Changed()
}

// KnowExtensions remembers that somebody knows the extensions that came from a file.
func (w *Watch) KnowExtensions() error {
	defer w.o.Changed()
	w.mu.Lock()
	defer w.mu.Unlock()
	s := w.o.Settings
	before := s.Extensions
	list := slices.Clone(before)
	for _, e := range w.unknownExtensions() {
		list = append(list, extensionKey(e))
	}
	s.Extensions = list
	if err := s.Save(); err != nil {
		s.Extensions = before
		return ProblemOf("Oopsdex couldn't save this, so it will ask you again.", err)
	}
	return nil
}

func (w *Watch) unknownExtensions() []guard.Extension {
	return slices.DeleteFunc(slices.Clone(w.extensions), func(e guard.Extension) bool {
		return !e.FromFile || slices.Contains(w.o.Settings.Extensions, extensionKey(e))
	})
}

// TakeBack is for something in the list of what somebody knows. After that, Oopsdex shows it again.
func (w *Watch) TakeBack(id int) error {
	defer w.o.Changed()
	w.work.Lock()
	defer w.work.Unlock()
	w.mu.Lock()
	key := ""
	for k, i := range w.ids {
		if i == id {
			key = k
		}
	}
	w.mu.Unlock()
	const failed = "Oopsdex couldn't save this, so you still know it."
	if extension, ok := strings.CutPrefix(key, extensionID); ok {
		w.mu.Lock()
		defer w.mu.Unlock()
		s := w.o.Settings
		before := s.Extensions
		s.Extensions = slices.DeleteFunc(slices.Clone(before), func(e string) bool { return e == extension })
		if err := s.Save(); err != nil {
			s.Extensions = before
			return ProblemOf(failed, err)
		}
		return nil
	}
	if sha256, ok := strings.CutPrefix(key, fileID); ok {
		w.mu.Lock()
		defer w.mu.Unlock()
		s := w.o.Settings
		before := s.Files
		s.Files = slices.DeleteFunc(slices.Clone(before), func(f settings.File) bool { return f.SHA256 == sha256 })
		if err := s.Save(); err != nil {
			s.Files = before
			return ProblemOf(failed, err)
		}
		return nil
	}
	if strings.HasPrefix(key, browserID) {
		return w.takeBackBrowser(key, failed)
	}
	name, ok := strings.CutPrefix(key, programID)
	if !ok {
		return errGone
	}
	if err := w.known.RemoveName(name); err != nil {
		return ProblemOf(failed, err)
	}
	w.watcher.Forget(name)
	w.mu.Lock()
	w.names, w.knownTime, w.back[name] = w.known.Names(), changedAt(w.o.Known), true
	w.mu.Unlock()
	w.lookNow()
	return nil
}

// Hide is for an item that doesn't start by itself any more. If it comes back, Oopsdex shows it again.
func (w *Watch) Hide(id int) error {
	defer w.o.Changed()
	w.mu.Lock()
	defer w.mu.Unlock()
	i := w.find(id)
	if i == nil || i.gone.IsZero() {
		return errGone
	}
	i.hidden = true
	return nil
}

var errGone = &Problem{Says: "This isn't in the list any more."}

func (w *Watch) find(id int) *item {
	for _, i := range w.items {
		if i.id == id && !i.hidden {
			return i
		}
	}
	return nil
}

func hasSign(i *item) bool {
	return slices.ContainsFunc(i.Findings, func(f guard.Finding) bool { return f.Sign != nil })
}

// sameFile says whether two items are about the same file, like one that starts by itself and is
// online. An item with a sign is about its command: another command of the same program, like of
// powershell, is something else. So is another script of the same program, like of node. And so is a program that takes
// the place of another one: who knows cmd.exe in one of these places doesn't know it in all of them.
func (i *item) sameFile(other *item) bool {
	return i.program() != "" && i.program() == other.program() && i.script() == other.script() && i.place() == other.place() && !hasSign(i) && !hasSign(other)
}

// place is the program whose place it takes, with the way it does that. "" for most programs.
func (i *item) place() string {
	if s := i.Start; s != nil && s.Way != guard.WayItself && s.Way != guard.WayService {
		return fmt.Sprint(s.Way, " ", s.Of)
	}
	return ""
}

// script is what the program of an item runs. "" also for a connection, which doesn't say it.
func (i *item) script() string {
	if i.Start != nil {
		return i.Start.Script
	}
	return ""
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
	i := w.find(id)
	w.mu.Unlock()
	if i == nil {
		return "", errGone
	}
	program := i.program()
	if !guard.OnThisComputer(program) {
		return "", &Problem{Says: "Its file isn't there any more."}
	}
	return program, nil
}

// Health says if the looks work, for package checkup.
type Health struct {
	Stopped bool // somebody stopped them
	Late    bool // they don't end, because something doesn't answer
}

// Health says if the looks work.
func (w *Watch) Health() Health {
	w.mu.Lock()
	defer w.mu.Unlock()
	return Health{Stopped: !w.until.IsZero(), Late: w.late}
}

// Stop ends the looks for some time.
func (w *Watch) Stop(d time.Duration) {
	w.mu.Lock()
	w.pausedAt, w.pause = w.now(), d
	// Without the part of the time that stands still while the computer sleeps.
	w.until = w.pausedAt.Round(0).Add(d)
	w.connections, w.unseen = nil, nil
	w.beats, w.late = 0, false
	w.mu.Unlock()
	w.o.Changed()
}

// Start looks again, and right now. What came in the meantime is new.
func (w *Watch) Start() {
	w.mu.Lock()
	w.until = time.Time{}
	w.mu.Unlock()
	w.lookNow()
	w.o.Changed()
}

func (w *Watch) lookNow() {
	select {
	case w.again <- struct{}{}:
	default: // it already will
	}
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
	until, from, pause := w.until, w.pausedAt, w.pause
	w.mu.Unlock()
	if until.IsZero() {
		return true
	}
	now := w.now()
	// Somebody can set the clock back. Then the pause ends too, at the latest after the same time of a
	// clock that nobody can change: Sub uses that one.
	clock := now.Round(0)
	if clock.Before(until) && !clock.Before(from.Round(0)) && now.Sub(from) < pause {
		return false
	}
	w.Start() // it looks right after this
	return false
}

// SetStartup turns the start with the computer on or off.
func (w *Watch) SetStartup(on bool) error {
	defer w.o.Changed()
	w.mu.Lock()
	defer w.mu.Unlock()
	if err := w.o.Startup.Set(on); err != nil {
		return ProblemOf("Oopsdex couldn't change this. It is the same as before.", err)
	}
	w.trusted, w.problem = false, nil
	s := w.o.Settings
	s.Startup = ""
	if on {
		s.Startup = w.o.Program
	}
	if err := s.Save(); err != nil {
		return ProblemOf("Oopsdex changed this, but couldn't save it in its settings.", err)
	}
	return nil
}

// EndFirstStart is for somebody who finished or skipped the steps of the first start. They never come back by themselves.
// copied says that they have read that Oopsdex looks at copied commands. Without that, it never does.
func (w *Watch) EndFirstStart(copied bool) error {
	return w.set(func(s *settings.Settings) {
		s.Asked = true
		if copied && s.Copied == "" {
			s.Copied = settings.On
		}
	})
}

// TeaShown is for the moment before the page asks for a tea. So it asks only once, also if the app ends right after it.
func (w *Watch) TeaShown() error {
	return w.set(func(s *settings.Settings) { s.Tea = true })
}

// SetOnlyWarnings turns the notices about new things that are normal off or on.
func (w *Watch) SetOnlyWarnings(only bool) error {
	return w.set(func(s *settings.Settings) { s.OnlyWarnings = only })
}

// week is the shortest time between two summaries.
const week = 7 * 24 * time.Hour

// SetWeekly turns the notice with the summary on or off. The first one comes a week later.
func (w *Watch) SetWeekly(on bool) error {
	return w.set(func(s *settings.Settings) {
		if on && !s.Weekly {
			s.WeekFrom = w.now().Round(0)
		}
		s.Weekly = on
	})
}

// SetScanWeekly turns the scan that starts by itself on or off. The first one comes a week later.
func (w *Watch) SetScanWeekly(on bool) error {
	return w.set(func(s *settings.Settings) {
		if on && !s.ScanWeekly {
			s.ScanFrom = w.now().Round(0)
		}
		s.ScanWeekly = on
	})
}

// ScanIsDue says whether it is time for this scan. If the computer was off then, it comes later, and only once.
func (w *Watch) ScanIsDue() bool {
	w.mu.Lock()
	s, now := *w.o.Settings, w.now().Round(0) // the other clock of Go stands still while the computer sleeps
	stopped := !w.until.IsZero()
	w.mu.Unlock()
	if !s.ScanWeekly || !s.Asked || stopped {
		return false
	}
	if now.Before(s.ScanFrom) { // somebody has set the clock back
		w.ScanBegins()
		return false
	}
	return now.Sub(s.ScanFrom) >= week
}

// ScanBegins remembers that this scan begins now.
func (w *Watch) ScanBegins() error {
	return w.set(func(s *settings.Settings) { s.ScanFrom = w.now().Round(0) })
}

// WeekIsOver says whether it is time for the summary. It never is in the first start, or while somebody stopped the
// looks.
func (w *Watch) WeekIsOver() bool {
	w.mu.Lock()
	s, now := *w.o.Settings, w.now().Round(0) // the other clock of Go stands still while the computer sleeps
	stopped := !w.until.IsZero()
	w.mu.Unlock()
	if !s.Weekly || !s.Asked || stopped {
		return false
	}
	if now.Before(s.WeekFrom) { // somebody has set the clock back
		w.set(func(s *settings.Settings) { s.WeekFrom = now })
		return false
	}
	return now.Sub(s.WeekFrom) >= week
}

// SayWeek shows the summary, also if somebody only wants warnings: it has its own switch. Without a text, nothing
// happened, and there is no notice. In both cases, the next one comes a week later.
func (w *Watch) SayWeek(text string) {
	// First, it remembers the time. If it can't, the same notice would come again and again.
	if err := w.set(func(s *settings.Settings) { s.WeekFrom = w.now().Round(0) }); err != nil || text == "" {
		return
	}
	w.o.Notify(notice.Notice{Title: "Weekly summary", Text: text, Alone: true})
}

// SetDownloads turns the look at new downloads off or on.
func (w *Watch) SetDownloads(on bool) error {
	return w.set(func(s *settings.Settings) { s.NoDownloads = !on })
}

// Downloads says whether somebody wants a look at new downloads.
func (w *Watch) Downloads() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return !w.o.Settings.NoDownloads
}

// SetDisks turns the question about a new USB stick off or on.
func (w *Watch) SetDisks(on bool) error {
	return w.set(func(s *settings.Settings) { s.NoDisks = !on })
}

// AsksDisks says whether somebody wants this question.
func (w *Watch) AsksDisks() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return !w.o.Settings.NoDisks && w.o.Settings.Asked
}

// SetCopied turns the look at copied commands off or on.
func (w *Watch) SetCopied(on bool) error {
	return w.set(func(s *settings.Settings) {
		s.Copied = settings.Off
		if on {
			s.Copied = settings.On
		}
	})
}

// LooksAtCopied says whether Oopsdex may look at what somebody copies, right now.
func (w *Watch) LooksAtCopied() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.o.Settings.Copied == settings.On && w.until.IsZero()
}

// Hacked is where somebody is in the steps after something bad happened.
func (w *Watch) Hacked() settings.Hacked {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.o.Settings.Hacked
}

// SetHacked changes that.
func (w *Watch) SetHacked(change func(*settings.Hacked)) error {
	return w.set(func(s *settings.Settings) { change(&s.Hacked) })
}

// LogFolder gives the project that somebody chose for the web app at a port, or "".
func (w *Watch) LogFolder(port int, app string) string {
	w.mu.Lock()
	defer w.mu.Unlock()
	for _, l := range w.o.Settings.Logs {
		if l.Port == port && l.App == app {
			return l.Folder
		}
	}
	return ""
}

// SetLogFolder remembers it, or forgets it with "".
func (w *Watch) SetLogFolder(port int, app, folder string) error {
	const most = 30
	return w.set(func(s *settings.Settings) {
		logs := slices.DeleteFunc(slices.Clone(s.Logs), func(l settings.LogFolder) bool { return l.Port == port && l.App == app })
		if folder != "" {
			logs = append(logs, settings.LogFolder{Port: port, App: app, Folder: folder})
		}
		s.Logs = logs[max(0, len(logs)-most):]
	})
}

// Updates is what is known about new versions of the app. ready says that the first start is over, where somebody can
// read that Oopsdex asks for them.
func (w *Watch) Updates() (u settings.Updates, ready bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.o.Settings.Updates, w.o.Settings.Asked
}

// SetUpdates changes that.
func (w *Watch) SetUpdates(change func(*settings.Updates)) error {
	return w.set(func(s *settings.Settings) { change(&s.Updates) })
}

// SetLook changes the colors of the pages. "" is the same as the computer.
func (w *Watch) SetLook(look string) error {
	if !slices.Contains([]string{"", settings.Light, settings.Dark}, look) {
		return &Problem{Says: "Oopsdex doesn't have this look."}
	}
	return w.set(func(s *settings.Settings) { s.Look = look })
}

// set changes the settings, or nothing at all if it can't save them.
func (w *Watch) set(change func(*settings.Settings)) error {
	defer w.o.Changed()
	w.mu.Lock()
	defer w.mu.Unlock()
	before := *w.o.Settings
	change(w.o.Settings)
	if err := w.o.Settings.Save(); err != nil {
		*w.o.Settings = before
		return ProblemOf("Oopsdex couldn't save this. It is the same as before.", err)
	}
	return nil
}

// Look is what somebody chose for the colors of the pages.
func (w *Watch) Look() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.o.Settings.Look
}

// Say shows a problem on the page.
func (w *Watch) Say(problem *Problem) {
	w.mu.Lock()
	w.problem = problem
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
	if may {
		w.answer = nil
	}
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

// Zoom is how large somebody wants the text. 1 is the normal size.
func (w *Watch) Zoom() float64 {
	w.mu.Lock()
	defer w.mu.Unlock()
	return max(1, w.o.Settings.Zoom)
}

// SetZoom remembers how large somebody wants the text.
func (w *Watch) SetZoom(zoom float64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if zoom = max(1, zoom); zoom != max(1, w.o.Settings.Zoom) {
		w.o.Settings.Zoom = zoom
		w.o.Settings.Save() // if this fails, the text is only large until the window is closed
	}
}
