// Package scan is what the page Scan does: it lets the engine in internal/guard look at files, keeps what it found, and
// moves a file into the quarantine or back. Each of these things needs its own click. A scan goes on when somebody opens
// another page or closes the window.
package scan

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/ultradevx/oopsdex/app/internal/clean"
	"github.com/ultradevx/oopsdex/app/internal/notice"
	"github.com/ultradevx/oopsdex/app/internal/watch"
	"github.com/ultradevx/oopsdex/internal/guard"
	"github.com/ultradevx/oopsdex/internal/handbook"
)

// Engine is what looks at files. Tests have their own one.
type Engine struct {
	Quick func(context.Context, guard.ScanOptions) guard.Report
	Place func(ctx context.Context, place string, o guard.ScanOptions) (guard.Report, error)

	Arrivals func() Arrivals // of the folder for downloads, or nil if nobody knows it
}

// Options is what a Scan needs.
type Options struct {
	Engine   Engine
	Families []handbook.Family
	Signs    []handbook.Sign
	Guides   []handbook.Guide
	Clean    *clean.Cleaner
	Home     string // the folder of the user
	Data     string // the folder with the quarantine and the history
	Known    string // the file with what somebody knows
	System   string // runtime.GOOS

	Skips   func(sha256 string) bool                                  // somebody knows this file
	Learn   func(name, sha256 string, findings []guard.Finding) error // somebody knows it from now on
	Say     func(*watch.Problem)                                      // on every page
	Notify  func(...notice.Notice)
	Changed func()      // the pages show something old now
	Visible func() bool // somebody has the window open

	Downloads  func() bool       // somebody wants a look at new downloads
	Paused     func() bool       // somebody stopped the looks for a while
	WeekIsOver func() bool       // it is time for the summary of the week
	SayWeek    func(text string) // shows it. "" if there is nothing to say
	ScanIsDue  func() bool       // it is time for the scan of the week
	ScanBegins func() error      // remembers that it begins

	Disks     func() []Disk // the disks that somebody can take out, or nil if nobody knows them
	AsksDisks func() bool   // somebody wants the question about a new one

	Antivirus func() (on, known bool) // whether there is an antivirus program that works
}

// Scan does one scan after the other. Its methods can be called at the same time.
type Scan struct {
	o   Options
	now func() time.Time

	pause   time.Duration // between two looks at the downloads
	battery func() bool   // this computer runs on its battery

	// files is for what changes files, like a move into the quarantine. That can take long, so nobody waits for it
	// who holds mu.
	files sync.Mutex

	mu      sync.Mutex
	ended   bool // the app is ending
	running *run
	latest  *run // the same, also after its end
	last    map[Tab]*result
	found   []*finding
	nextID  int
	said    string        // see say
	quick   *guard.Record // the last scan of this computer, also before the app started

	downloads downloadWatch
	disks     []newDisk // the questions about new disks
}

// kind says what somebody wants to look at.
type kind string

const (
	quick  kind = "quick"  // the usual places of this computer
	chosen kind = "chosen" // files or folders
	all    kind = "all"    // everything in the folder of the user
)

// Tab is a part of the page Scan. Each one has its own last scan.
type Tab string

const (
	TabComputer  Tab = "computer"
	TabFiles     Tab = "files" // that somebody chose
	TabDownloads Tab = "downloads"
)

func (k kind) tab() Tab {
	switch k {
	case chosen:
		return TabFiles
	case download:
		return TabDownloads
	}
	return TabComputer
}

// run is a scan while it works.
type run struct {
	kind     kind
	places   []string
	stop     context.CancelFunc
	stopping bool
	done     chan struct{}
	alone    bool // it began by itself

	before   []guard.Part // of the places that are finished
	progress guard.Progress
}

// result is what is left of a scan.
type result struct {
	kind   kind
	report guard.Report
}

// mostPlaces is how many files somebody can drop at once.
const mostPlaces = 20

// New makes a Scan. It looks at nothing before somebody wants it.
func New(o Options) *Scan {
	s := &Scan{o: o, now: time.Now, battery: onBattery, pause: lookPause, nextID: 1, last: map[Tab]*result{}}
	s.readLast()
	return s
}

// Quick looks at the usual places of this computer.
func (s *Scan) Quick() error { return s.begin(&run{kind: quick}) }

// Look looks at files and folders. They come from the window of the system, and never from the page.
func (s *Scan) Look(places ...string) error {
	if len(places) == 0 {
		return nil
	}
	if len(places) > mostPlaces {
		return &watch.Problem{Says: fmt.Sprintf("These are more than %d files. Put them into a folder, and choose the folder.", mostPlaces)}
	}
	return s.begin(&run{kind: chosen, places: slices.Clone(places)})
}

// Everything looks at all files of the user. That can take hours.
func (s *Scan) Everything() error { return s.begin(&run{kind: all, places: []string{s.o.Home}}) }

func (s *Scan) begin(r *run) error {
	defer s.o.Changed()
	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case s.ended:
		return &watch.Problem{Says: "Oopsdex is ending."}
	case s.running != nil:
		return &watch.Problem{Says: "A scan is running already. Wait until it is finished, or stop it."}
	}
	ctx, stop := context.WithCancel(context.Background())
	r.stop, r.done = stop, make(chan struct{})
	s.running, s.latest = r, r
	go s.work(ctx, r)
	return nil
}

// Stop ends the scan. What it has found until then stays.
func (s *Scan) Stop() {
	s.mu.Lock()
	if s.running != nil {
		s.running.stopping = true
		s.running.stop()
	}
	s.mu.Unlock()
	s.o.Changed()
}

// Busy says whether a scan runs, or a file is on its way to the quarantine or back.
func (s *Scan) Busy() bool {
	s.mu.Lock()
	runs := s.running != nil
	s.mu.Unlock()
	if runs || !s.files.TryLock() {
		return true
	}
	s.files.Unlock()
	return false
}

// End is for the end of the app. It waits a moment, so that the antivirus program doesn't go on alone.
func (s *Scan) End() {
	s.mu.Lock()
	s.ended = true
	r, d := s.running, s.downloads
	s.mu.Unlock()
	if r != nil {
		r.stop()
	}
	if d.stop != nil {
		d.stop()
	}
	late := time.After(3 * time.Second)
	if r != nil {
		select {
		case <-r.done:
		case <-late:
			return
		}
	}
	if d.done != nil {
		select {
		case <-d.done:
		case <-late:
		}
	}
}

func (s *Scan) options(progress func(guard.Progress)) guard.ScanOptions {
	known, _ := guard.OpenKnown(s.o.Known) // without the list, it only finds more. Package watch says it
	return guard.ScanOptions{Families: s.o.Families, Signs: s.o.Signs, Known: known, Home: s.o.Home, Data: s.o.Data, Progress: progress}
}

func (s *Scan) work(ctx context.Context, r *run) {
	defer close(r.done)
	defer r.stop()
	o := s.options(func(p guard.Progress) {
		s.mu.Lock()
		defer s.mu.Unlock()
		r.progress = p
	})
	var reports []guard.Report
	if r.kind == quick {
		reports = append(reports, s.o.Engine.Quick(ctx, o))
	}
	for i, place := range r.places {
		if i > 0 && ctx.Err() != nil {
			break // the ones that nobody looked at aren't in the result. The title says that somebody stopped it
		}
		report := s.place(ctx, place, o)
		if name := nameOf(place); len(report.Parts) == 1 && (len(r.places) > 1 || name == place) {
			report.Parts[0].Title = name
		}
		reports = append(reports, report)
		s.mu.Lock()
		r.before, r.progress = append(r.before, report.Parts...), guard.Progress{}
		s.mu.Unlock()
	}
	for i := range reports {
		s.leaveOut(&reports[i])
	}
	report := guard.Join(reports...)
	if len(reports) < len(r.places) {
		report.Stopped = true
	}

	// The history can be slow, and somebody waits for the result.
	s.mu.Lock()
	ended := s.ended
	s.running, s.last[r.kind.tab()] = nil, &result{r.kind, report}
	s.keep(r, report)
	if r.kind == quick {
		record := report.Record()
		s.quick = &record
	}
	s.mu.Unlock()
	s.o.Changed()
	if !ended {
		s.tell(report, r.alone)
	}
	for _, one := range reports {
		s.remember(one.Record())
	}
	s.o.Changed()
}

// place is a scan that has no error: if nobody could look at a place, the report says it.
func (s *Scan) place(ctx context.Context, place string, o guard.ScanOptions) guard.Report {
	began := s.now()
	report, err := s.o.Engine.Place(ctx, place, o)
	if err != nil {
		return s.failed(ctx, place, began, err)
	}
	return report
}

// failed is the report about a place that nobody could look at.
func (s *Scan) failed(ctx context.Context, place string, began time.Time, err error) guard.Report {
	reason := guard.ReasonUnreadable
	switch {
	case ctx.Err() != nil:
		reason = guard.ReasonStopped
	case errors.Is(err, fs.ErrPermission), errors.Is(err, guard.ErrMacPrivacy):
		reason = guard.ReasonPermission
	case errors.Is(err, fs.ErrNotExist):
		reason = guard.ReasonGone
	}
	return guard.Report{Place: place, Started: began, Ended: s.now(), Stopped: ctx.Err() != nil, Parts: []guard.Part{{
		ID: guard.PartChosen, Title: "What you chose", Folders: []string{place}, Total: 1, Done: 1, Ready: true,
		Missed: []guard.Missed{{Reason: reason, Text: sentence(err), Count: 1, Files: []string{place}}},
	}}}
}

// leaveOut takes the files out of a report that somebody knows. A file that the antivirus program warns about always
// stays.
func (s *Scan) leaveOut(r *guard.Report) {
	r.Findings = slices.DeleteFunc(r.Findings, func(f guard.Found) bool {
		if f.Result() != guard.Look || len(f.Reasons) > 0 || f.Program == nil || f.Program.SHA256 == "" || !s.o.Skips(f.Program.SHA256) {
			return false
		}
		for i := range r.Parts {
			if slices.Contains(f.Parts, r.Parts[i].ID) && r.Parts[i].Look > 0 {
				r.Parts[i].Look--
			}
		}
		r.Known++
		return true
	})
}

// tell gives one notice at the end of a scan: if nobody sees the window, or if it found something. A scan that began by
// itself only says something if it found something.
func (s *Scan) tell(r guard.Report, alone bool) {
	switch {
	case s.tellFound(r), s.o.Visible(), r.Stopped, alone:
	case r.Result() == guard.NothingFound:
		s.o.Notify(notice.Notice{Title: "The scan is finished", Text: "It found nothing. New malware is often unknown for some days."})
	case r.Result() == guard.NotScanned:
		s.o.Notify(notice.Notice{Title: "The scan is finished", Text: "Nobody looked at some of the files. Open Oopsdex to see why.", Look: true})
	default:
		s.o.Notify(notice.Notice{Title: "The scan is finished", Text: "Open Oopsdex to see the result."})
	}
}

// tellFound gives one notice if there is something to look at. The names are only in the title, see notice.Notice.
func (s *Scan) tellFound(r guard.Report) bool {
	open := slices.DeleteFunc(slices.Clone(r.Findings), func(f guard.Found) bool { return f.Weak || f.Result() == guard.TestFile })
	const see = "Open Oopsdex to see what to do."
	switch len(open) {
	case 0:
		return false
	case 1:
		s.o.Notify(notice.Notice{Title: s.title(open[0]), Text: see, Look: true})
	default:
		s.o.Notify(notice.Notice{Title: s.title(open[0]), Text: fmt.Sprintf("Oopsdex found %d things to look at. %s", len(open), see), Look: true})
	}
	return true
}

// remember writes a line into the history. The scan or the move was right, also if this fails.
func (s *Scan) remember(r guard.Record) {
	s.files.Lock()
	defer s.files.Unlock()
	if err := guard.OpenHistory(s.o.Data).Add(r); err != nil {
		s.o.Say(problemOf("Oopsdex couldn't write this into its history.", err))
	}
}

// readLast finds the last scan of this computer in the history.
func (s *Scan) readLast() {
	records, _ := guard.OpenHistory(s.o.Data).List() // if nobody can read it, the page History says why
	s.mu.Lock()
	defer s.mu.Unlock()
	s.quick = nil
	for _, r := range records {
		if r.What == guard.WhatScan && r.Place == "" {
			s.quick = &r
			return
		}
	}
}

// ---- What a scan found ----

// finding is something that somebody should look at.
type finding struct {
	id      int
	from    kind // of the scan that found it
	at      time.Time
	current bool // from the last scan of its tab, and not from one before
	guard.Found

	kept   *guard.Kept // it is in the quarantine
	note   string      // what isn't the same after it came back
	opened string      // the answer to "Did you open it?": yes, no or ""
	hidden bool        // somebody is finished with it
	busy   bool        // it is on the way
}

// file is the whole path, or "" if nobody could look at the file.
func (f *finding) file() string {
	if f.Program == nil {
		return ""
	}
	return f.Program.File
}

// open says whether somebody should still look at it.
func (f *finding) open() bool {
	return !f.hidden && f.kept == nil && !f.Weak && f.Result() != guard.TestFile
}

// keep puts the findings of a scan into the list. An older one stays if this scan didn't look at the same place.
func (s *Scan) keep(r *run, report guard.Report) {
	var list []*finding
	for _, f := range report.Findings {
		list = append(list, &finding{id: s.nextID, from: r.kind, at: report.Ended, current: true, Found: f})
		s.nextID++
	}
	again := func(old *finding) bool {
		return slices.ContainsFunc(list, func(f *finding) bool { return f.file() == old.file() && f.Name() == old.Name() })
	}
	covered := func(old *finding) bool {
		if report.Stopped {
			return false
		}
		return r.kind == quick && (old.from == quick || old.from == download) || slices.ContainsFunc(r.places, func(place string) bool { return within(place, old.file()) })
	}
	for _, old := range s.found {
		here := old.from.tab() == r.kind.tab()
		old.current = old.current && !here
		switch {
		case old.hidden:
		case old.kept != nil, !again(old) && !covered(old) && !(old.Weak && here) && there(old.file()):
			list = append(list, old)
		}
	}
	s.found = list
}

func within(folder, file string) bool {
	rel, err := filepath.Rel(folder, file)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// there says whether the file still is where a scan saw it. Some findings are only a command, without a file.
func there(file string) bool {
	_, err := os.Lstat(file)
	return file == "" || err == nil
}

var errGone = &watch.Problem{Says: "This isn't in the list any more."}

// find gives a finding that nobody is working on. The caller holds mu.
func (s *Scan) find(id int) (*finding, error) {
	for _, f := range s.found {
		if f.id != id || f.hidden {
			continue
		}
		if f.busy {
			return nil, &watch.Problem{Says: "Oopsdex is still moving this file."}
		}
		return f, nil
	}
	return nil, errGone
}

// change does something with a finding that can take long.
func (s *Scan) change(id int, may func(*finding) bool, does func(*finding) error) error {
	s.mu.Lock()
	f, err := s.find(id)
	if err == nil && !may(f) {
		err = errGone
	}
	if err != nil {
		s.mu.Unlock()
		return err
	}
	f.busy = true
	s.mu.Unlock()
	s.o.Changed()
	defer s.o.Changed()
	defer func() {
		s.mu.Lock()
		f.busy = false
		s.mu.Unlock()
	}()
	return does(f)
}

// Move takes the file of a finding into the quarantine.
func (s *Scan) Move(id int) error {
	return s.change(id, func(f *finding) bool { return f.kept == nil && f.Program != nil }, func(f *finding) error {
		s.files.Lock()
		q, err := guard.OpenQuarantine(s.o.Data)
		var kept guard.Kept
		if err == nil {
			kept, err = q.Move(context.Background(), *f.Program)
		}
		s.files.Unlock()
		if err != nil {
			return problemOf("The file stays where it is.", err)
		}
		s.mu.Lock()
		f.kept, f.note = &kept, ""
		s.mu.Unlock()
		s.remember(kept.Record(guard.WhatMoved))
		return nil
	})
}

// Undo brings the file of a finding back. It is for the moment after Move.
func (s *Scan) Undo(id int) error {
	return s.change(id, func(f *finding) bool { return f.kept != nil }, func(f *finding) error {
		_, err := s.restore(f.kept.ID)
		return err
	})
}

// restore brings a file of the quarantine back to its place.
func (s *Scan) restore(id string) (guard.Kept, error) {
	s.files.Lock()
	q, err := guard.OpenQuarantine(s.o.Data)
	var kept guard.Kept
	if err == nil {
		kept, err = q.Restore(context.Background(), id)
	}
	s.files.Unlock()
	if err != nil {
		return kept, problemOf("The file is still in the quarantine.", err)
	}
	s.mu.Lock()
	for _, f := range s.found {
		if f.kept != nil && f.kept.ID == id {
			f.kept, f.note = nil, kept.Note
		}
	}
	s.mu.Unlock()
	s.remember(kept.Record(guard.WhatRestored))
	return kept, nil
}

// Answer is for the question "Did you open it?".
func (s *Scan) Answer(id int, opened bool) error {
	return s.with(id, func(f *finding) error {
		f.opened = "no"
		if opened {
			f.opened = "yes"
		}
		return nil
	})
}

// Hide is for somebody who is finished with a finding. Malware only goes out of the list when it is in the quarantine, or
// when Oopsdex can't move it.
func (s *Scan) Hide(id int) error {
	return s.with(id, func(f *finding) error {
		if !f.mayHide() {
			return errGone
		}
		f.hidden = true
		return nil
	})
}

func (f *finding) mayHide() bool {
	return f.kept != nil || !f.Result().Warned() || f.Result() == guard.TestFile || f.Program.CanMove() != nil
}

func (s *Scan) with(id int, does func(*finding) error) error {
	defer s.o.Changed()
	s.mu.Lock()
	defer s.mu.Unlock()
	f, err := s.find(id)
	if err != nil {
		return err
	}
	return does(f)
}

// mayKnow says whether somebody can say that they know it. An antivirus program that warns is more important than that.
func (f *finding) mayKnow() bool {
	return f.kept == nil && f.Result() == guard.Look && (len(f.Reasons) > 0 || f.Program != nil && f.Program.SHA256 != "")
}

// Know remembers that somebody knows the program of a finding, so that no scan shows it again.
func (s *Scan) Know(id int) error {
	return s.change(id, (*finding).mayKnow, func(f *finding) error {
		sha256 := ""
		if f.Program != nil {
			sha256 = f.Program.SHA256
		}
		if err := s.o.Learn(f.Name(), sha256, f.Reasons); err != nil {
			return err
		}
		s.mu.Lock()
		f.hidden = true
		s.mu.Unlock()
		s.Knows(f.Name())
		return nil
	})
}

// Again looks at the file of a finding once more.
func (s *Scan) Again(id int) error {
	file, err := s.File(id)
	if err != nil {
		return err
	}
	return s.begin(&run{kind: chosen, places: []string{file}})
}

// File gives the file of a finding, to show its folder.
func (s *Scan) File(id int) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f, err := s.find(id)
	switch {
	case err != nil:
		return "", err
	case !f.hasFolder():
		return "", &watch.Problem{Says: "Its file isn't there any more."}
	}
	return f.file(), nil
}

// Sum gives the SHA-256 of the file of a finding, as the page shows it, for the button Copy.
func (s *Scan) Sum(id int) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f, err := s.find(id)
	switch {
	case err != nil:
		return "", err
	case f.Program == nil || f.Program.SHA256 == "":
		return "", &watch.Problem{Says: "Oopsdex doesn't know the SHA-256 of this file."}
	}
	return f.Program.SHA256, nil
}

func (f *finding) hasFolder() bool {
	return f.kept == nil && f.Program != nil && !f.Program.Contained && !f.Program.Deleted && guard.OnThisComputer(f.file())
}

// sentence makes a sentence of an error: the ones of the engine are written for the user, but begin small.
func sentence(err error) string { return clean.Sentence(err.Error()) }

func problemOf(says string, err error) *watch.Problem {
	return watch.ProblemOf(says, errors.New(sentence(err)))
}
