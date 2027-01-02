package scan

import (
	"fmt"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/ultradevx/oopsdex/app/internal/watch"
	"github.com/ultradevx/oopsdex/internal/guard"
	"github.com/ultradevx/oopsdex/internal/handbook"
)

// Summary is what every page needs to know, as JSON. It has no list, because the page asks for it often.
type Summary struct {
	Downloads watch.Line `json:"downloads"` // the look at new downloads
	Disks     []DiskView `json:"disks"`     // new ones, with the question to scan them

	Running bool     `json:"running"`
	Now     string   `json:"now"`   // what the scan looks at, like "Looking at your downloads"
	Last    string   `json:"last"`  // about the last scan of this computer, in one or two sentences
	When    string   `json:"when"`  // the time of it, or ""
	Files   int      `json:"files"` // how many files there were
	Count   int      `json:"count"` // how many findings somebody should look at
	Tab     Tab      `json:"tab"`   // of the scan that runs
	First   *Finding `json:"first"` // the worst one of them
}

// View is what the page Scan shows, as JSON. Everything in it is plain text.
type View struct {
	State string       `json:"state"` // one of the words below
	Tabs  map[Tab]int  `json:"tabs"`  // how many findings of each tab somebody should look at
	Busy  string       `json:"busy"`  // what a scan of another tab does
	Title string       `json:"title"`
	Text  string       `json:"text"`
	Mark  guard.Result `json:"mark"` // the result of a scan that is over

	Percent  int    `json:"percent"` // -1 if nobody knows it yet
	File     string `json:"file"`    // the name of the file that the scan looks at
	Stopping bool   `json:"stopping"`

	When       string      `json:"when"` // the end of the scan
	Parts      []Part      `json:"parts"`
	Findings   []Finding   `json:"findings"`
	Extensions []Extension `json:"extensions"` // the ones that came from a file
	Missed     []Missed    `json:"missed"`     // where nobody knows whether there is malware
	Left       []Missed    `json:"left"`       // what isn't a problem, but nobody should have to guess it
	Known      string      `json:"known"`      // how many findings it left out
	Guide      string      `json:"guide"`      // how to get an antivirus program, if there was none
}

// The states of the page.
const (
	StateReady   = "ready" // since the app started, there was no scan
	StateRunning = "running"
	StateDone    = "done"
)

// Part is one line about a part of the scan.
type Part struct {
	Title string `json:"title"`
	Text  string `json:"text"`
	Mark  string `json:"mark"` // see mark in page.js
}

// Missed is what nobody looked at, for one reason.
type Missed struct {
	Where string   `json:"where"`
	Count string   `json:"count"`
	Why   string   `json:"why"`
	Files []string `json:"files"`
	More  int      `json:"more"` // how many aren't in Files
}

// Extension is an extension of an editor.
type Extension struct {
	Name   string `json:"name"`
	Editor string `json:"editor"`
}

// Finding is something that somebody should look at.
type Finding struct {
	ID      int          `json:"id"`
	Result  guard.Result `json:"result"`
	Current bool         `json:"current"` // from the last scan of its tab
	Weak    bool         `json:"weak"`    // the only reason is that nobody signed it
	Title   string       `json:"title"`
	Name    string       `json:"name"`
	Short   string       `json:"short"` // for a list
	Tab     Tab          `json:"tab"`
	Where   string       `json:"where"`
	Time    string       `json:"time"`
	About   string       `json:"about"` // what this malware does
	Calls   string       `json:"calls"` // how the antivirus program calls it
	Note    string       `json:"note"`

	Reasons []Reason `json:"reasons"`
	Steps   []Step   `json:"steps"`
	Facts   []Fact   `json:"facts"`

	Moved  bool `json:"moved"`
	Move   bool `json:"move"`   // it can go into the quarantine, and no step says so
	Know   bool `json:"know"`   // somebody can say that they know it
	Hide   bool `json:"hide"`   // somebody can be finished with it
	Again  bool `json:"again"`  // Oopsdex can look at it once more
	Folder bool `json:"folder"` // its folder can be opened
	Busy   bool `json:"busy"`
}

// Reason is why somebody should be careful.
type Reason struct {
	Title  string `json:"title"`
	Why    string `json:"why"`
	Code   string `json:"code"`   // the command or the line that it is about
	Script string `json:"script"` // what the program of the command runs, if that is something like Node.js
	From   string `json:"from"`   // what starts it
}

// Step is one step of what to do.
type Step struct {
	Title string `json:"title"`
	Text  string `json:"text"`
	Done  bool   `json:"done"`
	Does  string `json:"does"`  // which buttons it has: one of the words below, or ""
	Guide string `json:"guide"` // for some of the buttons
}

// The buttons of a step.
const (
	DoesMove   = "move"
	DoesUndo   = "undo"
	DoesOpened = "opened" // "Yes, I did" opens the guide
	DoesGuide  = "guide"
	DoesPanel  = "panel" // opens the settings of the guide, where somebody can start the full scan
	DoesAll    = "all"   // looks at all files of the user
)

// Fact is one more thing about a file, for somebody who wants to know it.
type Fact struct {
	Name string `json:"name"`
	Text string `json:"text"`
}

// Summary gives what the page Home and the menu show.
func (s *Scan) Summary() Summary {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := Summary{Running: s.running != nil, Last: s.lastScan(), Downloads: s.downloadsView(), Disks: s.disksView()}
	if s.running != nil {
		out.Now, out.Tab = s.runningTitle(s.running), s.running.kind.tab()
	}
	if s.quick != nil {
		out.When, out.Files = s.when(s.quick.Time), s.quick.Total
	}
	for _, f := range s.sorted() {
		if !f.open() {
			continue
		}
		if out.Count++; out.First == nil {
			first := s.findingView(f)
			out.First = &first
		}
	}
	return out
}

// lastScan never says that everything is fine.
func (s *Scan) lastScan() string {
	r := s.quick
	if r == nil {
		return "The history has no scan of this computer yet."
	}
	when := s.when(r.Time)
	switch {
	case r.Stopped:
		return "Somebody stopped the last scan " + when + " before its end."
	case r.Result == guard.NothingFound:
		return "The last scan was " + when + ", and found nothing. New malware is often unknown for some days, so stay careful with files from strangers."
	case r.Findings > 0:
		return "The last scan was " + when + ", and found " + counted(r.Findings, "thing", "things") + " to look at."
	case r.Antivirus == "":
		return "At the last scan " + when + ", no antivirus program looked at your files. So nobody knows whether there is malware."
	case r.Result == guard.NotScanned && r.Open > 0:
		return "At the last scan " + when + ", nobody could look at " + counted(r.Open, "file", "files") + ". So nobody knows whether there is malware in there."
	case r.Result == guard.NotScanned:
		return "At the last scan " + when + ", nobody could look into some folders. So nobody knows whether there is malware in there."
	}
	return "At the last scan " + when + ", there was nothing to look at."
}

// when is a time for the middle of a sentence.
func (s *Scan) when(t time.Time) string {
	now := s.now()
	t = t.In(now.Location())
	switch day := now.AddDate(0, 0, -1); {
	case t.Year() == now.Year() && t.YearDay() == now.YearDay():
		return "today at " + t.Format("15:04")
	case t.Year() == day.Year() && t.YearDay() == day.YearDay():
		return "yesterday at " + t.Format("15:04")
	case t.Year() == now.Year():
		return "on " + t.Format("2 January")
	}
	return "on " + t.Format("2 January 2006")
}

// sorted gives the findings of the last scan first, and before that the worst ones. A finding that is in the
// quarantine comes after the open ones.
func (s *Scan) sorted() []*finding {
	list := slices.DeleteFunc(slices.Clone(s.found), func(f *finding) bool { return f.hidden })
	rank := func(f *finding) (n int) {
		if !f.current {
			n++
		}
		if f.kept != nil {
			n += 2
		}
		return n
	}
	slices.SortStableFunc(list, func(a, b *finding) int { return rank(a) - rank(b) })
	return list
}

// View gives what a tab of the page Scan shows now.
func (s *Scan) View(tab Tab) View {
	if tab != TabFiles && tab != TabDownloads {
		tab = TabComputer
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	v := View{State: StateReady, Percent: -1, Tabs: map[Tab]int{}, Parts: []Part{}, Findings: []Finding{}, Extensions: []Extension{}, Missed: []Missed{}, Left: []Missed{}}
	for _, f := range s.sorted() {
		if f.open() {
			v.Tabs[f.from.tab()]++
		}
		if f.from.tab() == tab {
			v.Findings = append(v.Findings, s.findingView(f))
		}
	}
	if s.running != nil && s.running.kind.tab() != tab {
		v.Busy = s.runningTitle(s.running)
	}
	switch {
	case s.running != nil && v.Busy == "":
		s.runningView(&v, s.running)
	case s.last[tab] != nil:
		s.doneView(&v, s.last[tab])
	case tab == TabFiles:
		v.Title = "Check a file or a folder"
		v.Text = "Choose it, or drop it on this window. This only reads, and sends nothing."
	case tab == TabDownloads:
		line := s.downloadsView()
		v.Title, v.Text = "New downloads", line.Text+"."
	default:
		v.Title = "Scan this computer"
		v.Text = "Oopsdex looks at what starts by itself, at the programs that run, at your downloads and your desktop. Your antivirus program looks at the files too, if there is one. This only reads, and sends nothing."
	}
	return v
}

// ---- While it runs ----

var nowTitles = map[guard.PartID]string{
	guard.PartStarts:     "Looking at what starts by itself",
	guard.PartRunning:    "Looking at the programs that run",
	guard.PartDownloads:  "Looking at your downloads",
	guard.PartDesktop:    "Looking at your desktop",
	guard.PartExtensions: "Looking at your editor extensions",
}

// nameOf is the last part of a path. A whole disk like E:\ or / has none, so it is the path itself.
func nameOf(place string) string {
	if name := filepath.Base(place); name != string(filepath.Separator) {
		return name
	}
	return place
}

func (s *Scan) runningTitle(r *run) string {
	switch p := r.progress; {
	case r.stopping:
		return "Stopping the scan"
	case r.kind == all:
		return "Looking at all your files"
	case r.kind == chosen:
		place := r.places[min(len(r.before), len(r.places)-1)]
		return "Looking at " + s.o.Clean.Name(nameOf(place))
	case p.Now < len(p.Parts) && nowTitles[p.Parts[p.Now].ID] != "":
		return nowTitles[p.Parts[p.Now].ID]
	}
	return "Looking at your computer"
}

func (s *Scan) runningView(v *View, r *run) {
	p := r.progress
	v.State, v.Title, v.Stopping = StateRunning, s.runningTitle(r), r.stopping
	switch {
	case p.File != "":
		v.File = s.o.Clean.Name(filepath.Base(p.File))
	case p.Waiting != "":
		v.Text = "Waiting for " + s.o.Clean.Name(p.Waiting) + ". This can take some minutes."
	default:
		v.Text = "Looking for files."
	}
	v.Text = strings.TrimSpace(v.Text)
	done, total := 0, 0
	add := func(parts []guard.Part, now int) {
		for i, part := range parts {
			done, total = done+part.Done, total+part.Total
			line := Part{Title: s.o.Clean.Name(part.Title), Text: part.Text(), Mark: "wait"}
			switch {
			case part.Ready:
				line.Mark = markOf(part)
			case i == now:
				line.Mark = "now"
			}
			v.Parts = append(v.Parts, line)
		}
	}
	add(r.before, -1)
	add(p.Parts, p.Now)
	if len(r.places) > 1 {
		at := len(v.Parts)
		if at > len(r.before) {
			v.Parts[at-1].Title = s.o.Clean.Name(nameOf(r.places[len(r.before)]))
		}
		for _, place := range r.places[min(at, len(r.places)):] {
			v.Parts = append(v.Parts, Part{Title: s.o.Clean.Name(nameOf(place)), Mark: "wait"})
			total++
		}
	}
	if total > 0 && done > 0 {
		v.Percent = min(100*done/total, 99)
	}
}

// markOf says how a finished part went. "Nobody looked" is never the same as "nothing found".
func markOf(p guard.Part) string {
	switch {
	case p.Malware > 0 || p.Mild > 0 || p.Look > 0 && p.ID != guard.PartExtensions:
		return "bad"
	case p.ID == guard.PartExtensions:
		if p.Look > 0 {
			return "ask"
		}
		return "ok"
	case p.Open() > 0 || p.OpenFolders() > 0 || len(p.Unread) > 0:
		return "ask"
	case p.Scanned > 0:
		return "ok"
	}
	return "wait" // there was nothing to look at
}

// ---- When it is over ----

func (s *Scan) doneView(v *View, last *result) {
	r := last.report
	v.State, v.Mark, v.When = StateDone, r.Result(), s.when(r.Ended)
	v.Text = s.line(r.About())
	v.Title = s.doneTitle(last)
	if open := s.openIn(last.kind.tab()); open > 0 && !r.Stopped {
		v.Title = counted(open, "thing", "things") + " to look at"
	}
	if g := r.AntivirusGuide(s.o.Guides); g != nil {
		v.Guide = g.ID
	}
	for _, p := range r.Parts {
		line := Part{Title: s.o.Clean.Name(p.Title), Text: p.Text(), Mark: markOf(p)}
		if !p.Ready {
			line.Mark = "ask"
			if p.Total == 0 {
				line.Text = "stopped before"
			}
		}
		v.Parts = append(v.Parts, line)
		s.missed(v, p, r.NoAntivirus)
	}
	if r.NoAntivirus {
		s.nobody(v, r)
	}
	for _, e := range r.Extensions {
		v.Extensions = append(v.Extensions, Extension{s.o.Clean.Name(e.ID + " " + e.Version), s.o.Clean.Name(e.Editor)})
	}
	if r.Known > 0 {
		v.Known = "It left out " + counted(r.Known, "finding", "findings") + " that you know."
	}
}

// openIn counts what somebody should still look at in a tab.
func (s *Scan) openIn(tab Tab) (n int) {
	for _, f := range s.found {
		if f.open() && f.from.tab() == tab {
			n++
		}
	}
	return n
}

// doneTitle says how the scan went, if nothing is left to look at.
func (s *Scan) doneTitle(last *result) string {
	r := last.report
	weak := 0
	for _, f := range s.found {
		if f.current && !f.hidden && f.Weak && f.from.tab() == last.kind.tab() {
			weak++
		}
	}
	strong := slices.ContainsFunc(r.Findings, func(f guard.Found) bool { return !f.Weak })
	switch result := r.Result(); {
	case r.Stopped:
		return "The scan was stopped"
	case strong:
		return "You looked at everything that it found"
	case weak > 0:
		return "Nobody signed " + counted(weak, "file", "files")
	case len(r.Findings) > 0:
		return "You looked at everything that it found"
	case result == guard.NothingFound:
		return "Nothing found"
	case result == guard.NothingToScan:
		return "There was nothing to scan"
	case r.Scanned() > 0:
		return "Nobody looked at some of the files"
	case last.kind == chosen:
		return "Nobody looked at what you chose"
	}
	return "Nobody looked at your files"
}

// mostNames is how many names of files are in the list of what nobody looked at.
const mostNames = 20

// nobody is for a computer without an antivirus program. That is the same reason for every file, so it is there once.
func (s *Scan) nobody(v *View, r guard.Report) {
	line := Missed{Where: "All files", Files: []string{}}
	count := 0
	for _, p := range r.Parts {
		for _, m := range p.Missed {
			if m.Reason != guard.ReasonAntivirus {
				continue
			}
			count += m.Count
			line.Why = s.line(m.Text)
			for _, file := range m.Files[:min(len(m.Files), mostNames-len(line.Files))] {
				line.Files = append(line.Files, s.o.Clean.Text(file))
			}
		}
	}
	if count > 0 {
		line.Count, line.More = counted(count, "file", "files"), count-len(line.Files)
		v.Missed = append([]Missed{line}, v.Missed...)
	}
}

func (s *Scan) missed(v *View, p guard.Part, noAntivirus bool) {
	for _, m := range p.Missed {
		if noAntivirus && m.Reason == guard.ReasonAntivirus {
			continue
		}
		line := Missed{Where: s.o.Clean.Name(p.Title), Count: filesAndFolders(m.Count-m.Folders, m.Folders), Why: s.line(m.Text), Files: []string{}}
		for _, file := range m.Files[:min(len(m.Files), mostNames)] {
			line.Files = append(line.Files, s.o.Clean.Text(file))
		}
		line.More = m.Count - len(line.Files)
		if m.Reason.Open() {
			v.Missed = append(v.Missed, line)
		} else {
			v.Left = append(v.Left, line)
		}
	}
	if len(p.Unread) == 0 {
		return
	}
	line := Missed{Where: s.o.Clean.Name(p.Title), Count: counted(len(p.Unread), "place", "places"), Why: "Only an administrator can read this.", Files: []string{}}
	for _, place := range p.Unread[:min(len(p.Unread), mostNames)] {
		line.Files = append(line.Files, s.o.Clean.Text(place))
	}
	line.More = len(p.Unread) - len(line.Files)
	v.Missed = append(v.Missed, line)
}

func filesAndFolders(files, folders int) string {
	switch {
	case folders == 0:
		return counted(files, "file", "files")
	case files == 0:
		return counted(folders, "folder", "folders")
	}
	return counted(files, "file", "files") + " and " + counted(folders, "folder", "folders")
}

func counted(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// ---- One finding ----

// line makes a text of the engine ready: it can have ends of lines, and names from outside.
func (s *Scan) line(text string) string {
	return s.o.Clean.Text(strings.Join(strings.Fields(text), " "))
}

// mostTitle is how long a title can get. It has the name of a file in it.
const mostTitle = 110

func (s *Scan) title(f guard.Found) string { return s.o.Clean.Cut(f.Title(), mostTitle) }

func (s *Scan) findingView(f *finding) Finding {
	p := f.Program
	v := Finding{
		ID: f.id, Result: f.Result(), Current: f.current, Weak: f.Weak, Title: s.title(f.Found), Name: s.o.Clean.Name(f.Name()), Note: s.line(f.note),
		Reasons: []Reason{}, Steps: []Step{}, Facts: []Fact{}, Moved: f.kept != nil, Know: f.mayKnow(), Hide: f.mayHide(), Folder: f.hasFolder(), Busy: f.busy,
	}
	v.Short, v.Tab, v.Where, v.Time = s.short(f), f.from.tab(), s.where(f), s.clock(f.at)
	if f.kept != nil {
		v.Title = v.Name + " is in the quarantine"
	}
	for _, r := range f.Reasons {
		line := Reason{Title: "It has an unusual start", Why: s.line(r.Why)}
		if r.Sign != nil {
			line.Title = r.Sign.Title
		}
		if r.Start != nil {
			if r.Sign == nil {
				line.Title = s.line("It " + r.Start.Strange())
			}
			line.Code, line.Script, line.From = s.o.Clean.Text(r.Start.Command), s.o.Clean.Text(r.Start.Script), s.o.Clean.Text(r.Start.From)
			if r.Hidden != nil {
				line.Why += " The command is hard to read. " + r.Hidden.Says() + " " + s.line(r.Hidden.Text)
			}
		}
		v.Reasons = append(v.Reasons, line)
	}
	if p != nil {
		v.About, v.Calls = s.about(p), s.calls(p)
		for _, w := range p.Warnings {
			v.Reasons = append(v.Reasons, Reason{Title: s.line(w.Title), Why: s.line(w.Why), Code: s.o.Clean.Text(w.Code)})
		}
		v.Again = f.kept == nil && p.Scan.Found && f.hasFolder()
		v.Move = f.kept == nil && f.Result() == guard.Look && p.CanMove() == nil
		v.Facts = s.facts(p)
	}
	v.Steps = s.steps(f)
	return v
}

// where names the part of the computer in one or two words.
func (s *Scan) where(f *finding) string {
	names := map[guard.PartID]string{
		guard.PartStarts: "Starts by itself", guard.PartRunning: "Running now", guard.PartDownloads: "Downloads", guard.PartDesktop: "Desktop", guard.PartExtensions: "Editor extensions",
	}
	for _, p := range f.Parts {
		if names[p] != "" {
			return names[p]
		}
	}
	return s.o.Clean.Name(base(path.Dir(strings.ReplaceAll(f.file(), `\`, "/"))))
}

// clock is a time for a table: only the day if it isn't today.
func (s *Scan) clock(t time.Time) string {
	now := s.now()
	switch t = t.In(now.Location()); {
	case t.IsZero():
		return ""
	case t.Year() == now.Year() && t.YearDay() == now.YearDay():
		return t.Format("15:04")
	}
	return t.Format("2 Jan")
}

// about says what the malware does, or what else the antivirus program says about it.
func (s *Scan) about(p *guard.Program) string {
	for _, t := range p.Scan.Threats {
		if t.Family != nil {
			return s.line(t.Family.About)
		}
	}
	if p.Scan.Found {
		return s.line(p.About())
	}
	return ""
}

func (s *Scan) calls(p *guard.Program) string {
	var names []string
	for _, t := range p.Scan.Threats {
		names = append(names, s.o.Clean.Name(t.Name))
	}
	if len(names) == 0 {
		return ""
	}
	return s.o.Clean.Name(p.Scan.By) + " calls it " + strings.Join(names[:min(len(names), 3)], " and ") + "."
}

// short is the reason in a few words.
func (s *Scan) short(f *finding) string {
	switch result := f.Result(); {
	case f.kept != nil:
		return "in the quarantine"
	case result == guard.Malware:
		return "malware"
	case result == guard.Unwanted:
		return "an unwanted program"
	case result == guard.TestFile:
		return "a harmless test file"
	case f.Weak:
		return "nobody signed it"
	case len(f.Reasons) > 0 && f.Reasons[0].Sign == nil:
		return s.line(f.Reasons[0].Start.Strange())
	case len(f.Reasons) > 0:
		return small(f.Reasons[0].Sign.Title)
	}
	return small(s.line(f.Program.Warnings[0].Title))
}

func small(title string) string {
	if title == "" {
		return ""
	}
	return strings.ToLower(title[:1]) + title[1:]
}

// cameFrom is the fact with the address of a download. It is only on the page, see Text.
const cameFrom = "Came from"

func (s *Scan) facts(p *guard.Program) (facts []Fact) {
	add := func(name, text string) {
		if text != "" {
			facts = append(facts, Fact{name, text})
		}
	}
	add("Place", s.o.Clean.Text(p.File))
	add("What it is", s.line(p.What()))
	add("Made by", s.line(p.Maker()))
	add(cameFrom, s.line(p.From()))
	add("SHA-256", p.SHA256)
	return facts
}

// commands are in the texts of the engine for people who use the terminal. In the app, there is a button for each.
var commands = strings.NewReplacer(": `oopsdex guard --scan ~`", "", "`oopsdex guard --protection antivirus` shows how to get one.", "Oopsdex shows you how to get one.")

func (s *Scan) steps(f *finding) []Step {
	steps := []Step{}
	var from []guard.Step
	var guide *handbook.Guide
	if f.kept != nil {
		steps = append(steps, Step{Title: "Move the file away.", Text: "It's in the quarantine now, where it can't start. You can bring it back.", Done: true, Does: DoesUndo})
		from, guide = f.kept.Steps(), f.kept.OpenedGuide(s.o.Families, s.o.Guides)
	} else {
		from = f.Found.Steps(s.o.Families)
		if f.Program != nil {
			guide = f.Program.OpenedGuide(s.o.Families, s.o.Guides)
		}
	}
	for _, one := range from {
		title, text := split(s.line(commands.Replace(one.Text)))
		step := Step{Title: title, Text: text}
		switch one.About {
		case guard.StepMove:
			step.Does = DoesMove
		case guard.StepOpened:
			if guide == nil {
				break
			}
			step.Does, step.Guide = DoesOpened, guide.ID
			switch f.opened {
			case "no":
				step.Title, step.Text, step.Done = "You didn't open it.", "Then it could do nothing yet.", true
			case "yes":
				step.Title, step.Text, step.Does = "You opened it.", "Then it isn't enough that the file is gone. Follow these steps, they are more important than the file.", DoesGuide
			}
		case guard.StepFollow:
			if guide != nil {
				step.Does, step.Guide = DoesGuide, guide.ID
			}
		case guard.StepScanAll:
			step = s.scanAll(step, f)
		}
		steps = append(steps, step)
	}
	return steps
}

// scanAll is the step where an antivirus program looks at the whole computer.
func (s *Scan) scanAll(step Step, f *finding) Step {
	guide := guard.AntivirusGuide(s.o.Guides)
	switch {
	case s.o.System == "windows":
		step.Does, step.Guide = DoesPanel, "guides/windows/antivirus"
	case f.Program != nil && f.Program.Scan.Looked && f.Program.Scan.By != "":
		step.Title = "Let " + s.o.Clean.Name(f.Program.Scan.By) + " look at all your files."
		step.Text = "This can take some hours, and you can keep working. If it finds more, it shows you each file."
		step.Does = DoesAll
	case guide != nil:
		step.Does, step.Guide = DoesGuide, guide.ID
	}
	return step
}

// split takes the first sentence of a step, for its title.
func split(text string) (title, rest string) {
	at := len(text)
	for _, end := range []string{". ", "? ", ": "} {
		if i := strings.Index(text, end); i > 0 && i < at {
			at = i
		}
	}
	if at == len(text) {
		return text, ""
	}
	title, rest = text[:at+1], text[at+2:]
	if text[at] == ':' {
		title = text[:at] + "."
	}
	return title, strings.ToUpper(rest[:1]) + rest[1:]
}
