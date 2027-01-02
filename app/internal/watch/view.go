package watch

import (
	"fmt"
	"net/netip"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/ultradevx/oopsdex/app/internal/clean"
	"github.com/ultradevx/oopsdex/app/internal/notice"
	"github.com/ultradevx/oopsdex/internal/guard"
)

// View is what the pages show, as JSON. Everything in it is plain text.
type View struct {
	Top   string `json:"top"`   // what is at the top: one of the words below
	Title string `json:"title"` // one sentence that says what is going on
	Text  string `json:"text"`
	Note  string `json:"note"` // with an item at the top: why Oopsdex doesn't look right now

	First   bool     `json:"first"`   // the first start isn't over
	Tea     bool     `json:"tea"`     // nobody has seen the question for a tea
	Closing bool     `json:"closing"` // the window is about to be closed for the first time
	Startup bool     `json:"startup"` // it starts with the computer
	Stopped bool     `json:"stopped"` // somebody stopped the looks
	Until   string   `json:"until"`   // until this time
	Tray    bool     `json:"tray"`    // the desktop shows an icon near the clock
	Problem *Problem `json:"problem,omitempty"`

	OnlyWarnings bool   `json:"onlyWarnings"` // no notices about new things that are normal
	Weekly       bool   `json:"weekly"`       // a notice with a summary, once a week
	ScanWeekly   bool   `json:"scanWeekly"`   // a scan once a week, by itself
	Downloads    bool   `json:"downloads"`    // a look at new downloads
	AsksDisks    bool   `json:"asksDisks"`    // the question about a new USB stick
	LooksCopied  string `json:"looksCopied"`  // at copied commands: "on", "off", or "" if nobody has read about it
	Look         string `json:"look"`         // the colors of the pages, see settings.Settings

	Items      []Item      `json:"items"`
	News       []News      `json:"news"`
	Extensions []Extension `json:"extensions"` // the ones that came from a file, and that nobody knows
	Programs   []Program   `json:"programs"`   // who talks to whom
	NoProgram  string      `json:"noProgram"`  // says it if Programs is empty
	Hidden     string      `json:"hidden"`     // what Oopsdex can't see of the connections, in one sentence
	Unseen     []string    `json:"unseen"`     // and in detail

	Looked         string    `json:"looked"`   // what Oopsdex looked at
	LookedAt       string    `json:"lookedAt"` // the time of the last look
	Starts         []Start   `json:"starts"`   // what starts by itself, one by one
	Editors        []Editor  `json:"editors"`  // every extension of an editor
	Browsers       []Browser `json:"browsers"` // extensions of browsers from outside of the store
	BrowsersLooked bool      `json:"browsersLooked"`
	Hosts          []Host    `json:"hosts"`          // strange lines in the hosts file
	HostsClosed    bool      `json:"hostsClosed"`    // nobody can read this file now
	BrowsersClosed bool      `json:"browsersClosed"` // nobody can read some files of the browsers
	Unread         []string  `json:"unread"`         // what it couldn't read
	Starting       Line      `json:"starting"`       // about the programs that start by themselves
	Known          []Known   `json:"known"`          // what somebody knows
}

// Line is one line about the computer. Its mark is a picture, see mark in page.js.
type Line struct {
	Mark string `json:"mark"`
	Text string `json:"text"`
}

// What can be at the top of the page Home.
const (
	TopText   = "text"   // only the title and the text
	TopItem   = "item"   // something that somebody should look at
	TopHosts  = "hosts"  // a strange line in the hosts file
	TopAnswer = "answer" // somebody just said that they know a program
)

// Start is a program that starts by itself.
type Start struct {
	Name    string `json:"name"`
	Command string `json:"command"`
	Script  string `json:"script"` // what its program runs, if that is something like Node.js
	From    string `json:"from"`
	Signed  string `json:"signed"`  // "yes", "no", or "" if the system doesn't say it
	Item    int    `json:"item"`    // the item about it, or 0
	New     string `json:"new"`     // since when, or "" if it was there before Oopsdex started
	Off     bool   `json:"off"`     // somebody turned it off in the system
	Changed string `json:"changed"` // when its file was changed, or ""
	Turn    int    `json:"turn"`    // the number for the button that turns it off or on, or 0
	Turns   string `json:"turns"`   // who can do that: "user", "admin" or ""
	Copy    int    `json:"copy"`    // the number for the button that copies the command, see copyOf
}

// Editor is an extension of an editor.
type Editor struct {
	Name   string `json:"name"`
	Editor string `json:"editor"`
	Mark   string `json:"mark"` // see mark in page.js
	Says   string `json:"says"`
}

// Known is a program or an extension that somebody knows.
type Known struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Note string `json:"note"`
}

// Item is something that somebody should look at.
type Item struct {
	ID      int      `json:"id"`
	Name    string   `json:"name"`
	Says    string   `json:"says"`  // what it does, for the middle of a sentence after the name
	Short   string   `json:"short"` // the reason in a few words
	Why     string   `json:"why"`
	Do      string   `json:"do"`
	Also    []string `json:"also"` // more about the same program, in sentences
	Command string   `json:"command"`
	Script  string   `json:"script"` // as in Start
	From    string   `json:"from"`
	When    string   `json:"when,omitempty"`
	Folder  bool     `json:"folder"`  // its folder can be opened
	Gone    bool     `json:"gone"`    // it doesn't start by itself any more
	Off     bool     `json:"off"`     // as in Start
	Changed string   `json:"changed"` // as in Start
	Turn    int      `json:"turn"`    // as in Start
	Turns   string   `json:"turns"`   // as in Start
	Copy    int      `json:"copy"`    // as in Start, or 0 without a command
}

// News is a new program that starts by itself, or a new extension, without a sign of malware.
type News struct {
	Name    string `json:"name"`
	Says    string `json:"says"`
	Command string `json:"command"`
	From    string `json:"from"`
	At      string `json:"at"`
}

// Extension is an extension of an editor.
type Extension struct {
	Name   string `json:"name"`
	Editor string `json:"editor"`
}

// Program is a program with its open connections.
type Program struct {
	Name      string    `json:"name"`
	File      string    `json:"file"`
	Folder    string    `json:"folder"`
	Item      int       `json:"item"` // the item about it, or 0
	Short     string    `json:"short"`
	Addresses []Address `json:"addresses"`
}

// Address is one side that a program talks to.
type Address struct {
	Address string `json:"address"`
	Port    int    `json:"port"`
	Times   int    `json:"times"`
	Near    bool   `json:"near"` // in the same network, like a printer
	Copy    int    `json:"copy"` // the number for the button that copies the address
}

// View gives what the pages show now.
func (w *Watch) View() View {
	startup := w.o.Startup.On()
	tray := w.o.Tray()
	w.mu.Lock()
	defer w.mu.Unlock()
	v := View{
		First: !w.o.Settings.Asked, Tea: !w.o.Settings.Tea, Closing: w.closing, Startup: startup, Stopped: !w.until.IsZero(), Tray: tray,
		OnlyWarnings: w.o.Settings.OnlyWarnings, Weekly: w.o.Settings.Weekly, ScanWeekly: w.o.Settings.ScanWeekly, Downloads: !w.o.Settings.NoDownloads, AsksDisks: !w.o.Settings.NoDisks, LooksCopied: w.o.Settings.Copied, Look: w.o.Settings.Look,
		Items: []Item{}, News: []News{}, Extensions: []Extension{}, Unseen: []string{}, Unread: []string{}, Starts: []Start{}, Editors: []Editor{}, Known: []Known{},
		Programs: w.programs(),
	}
	if p := w.problem; p != nil {
		v.Problem = &Problem{Says: p.Says, Detail: w.clean(p.Detail, maxText)}
	}
	if v.Stopped {
		v.Until = w.clock(w.until)
	}
	for _, group := range w.groups() {
		v.Items = append(v.Items, w.itemView(group))
	}
	for _, n := range w.news {
		if e := n.browser; e != nil {
			says := "is an extension of " + e.Browser + " that didn't come from the store"
			if e.How == guard.ByPolicy {
				says = "is an extension of " + e.Browser + " that a policy installed"
			}
			v.News = append(v.News, News{Name: w.clean(e.Name, maxName), Says: says, At: w.clock(n.at)})
			continue
		}
		if e := n.extension; e != nil {
			v.News = append(v.News, News{Name: w.clean(e.ID, maxName), Says: "is an extension of " + e.Editor + " that came from a file", At: w.clock(n.at)})
			continue
		}
		v.News = append(v.News, News{Name: w.name(n.Event), Says: says(n.Event), Command: w.clean(n.Start.Command, maxText), From: w.clean(n.Start.From, maxText), At: w.clock(n.at)})
	}
	for _, e := range w.unknownExtensions() {
		v.Extensions = append(v.Extensions, Extension{w.clean(e.ID+" "+e.Version, maxName), e.Editor})
	}
	for _, s := range w.starts {
		v.Starts = append(v.Starts, w.startView(s))
	}
	for _, e := range w.extensions {
		one := Editor{Name: w.clean(e.ID+" "+e.Version, maxName), Editor: e.Editor, Mark: "ok", Says: "From the store"}
		if e.FromFile {
			one.Mark, one.Says = "ask", "Came from a file"
			if slices.Contains(w.o.Settings.Extensions, extensionKey(e)) {
				one.Mark, one.Says = "ok", "Came from a file, and you know it"
			}
		}
		v.Editors = append(v.Editors, one)
	}
	for _, u := range w.unseen {
		v.Unseen = append(v.Unseen, w.clean(u, maxText))
	}
	for _, u := range slices.Concat(w.unread, w.hostsUnread, w.browsersUnread) {
		v.Unread = append(v.Unread, w.clean(u, maxText))
	}
	v.Hosts = w.hostsView()
	v.HostsClosed, v.BrowsersClosed = len(w.hostsUnread) > 0, len(w.browsersUnread) > 0
	v.Browsers, v.BrowsersLooked = w.browsersView(), w.browsersSeen != nil
	v.Known = append(v.Known, w.knownView()...)
	v.NoProgram, v.Hidden = w.onlineView()
	v.Looked = w.lookedView(v)
	if !w.lookedAt.IsZero() {
		v.LookedAt = w.clock(w.lookedAt)
	}
	v.Starting = w.startingView()
	v.Top, v.Title, v.Text = w.headline(v)
	switch {
	case v.Top != TopItem:
	case w.late:
		v.Note = "Oopsdex can't look at your computer right now. " + w.lastLook()
	case v.Stopped:
		v.Note = "Paused until " + v.Until
	}
	return v
}

func (w *Watch) startView(s guard.Start) Start {
	out := Start{Name: w.clean(s.Name, maxName), Command: w.clean(s.Command, maxText), Script: w.clean(s.Script, maxText), From: w.clean(s.From, maxText), Off: s.Off, Changed: w.day(w.changedAt[startKey(s)])}
	out.Turn, out.Turns = w.turns(s)
	out.Copy = w.copyOf(out.Command)
	switch s.Signed {
	case guard.Valid:
		out.Signed = "yes"
	case guard.Unsigned:
		out.Signed = "no"
	}
	same := func(o *guard.Start) bool { return o != nil && o.Name == s.Name && o.From == s.From }
	for _, group := range w.groups() {
		if slices.ContainsFunc(group, func(i *item) bool { return same(i.Start) && i.gone.IsZero() }) {
			out.Item = group[0].id
		}
	}
	for _, n := range w.news {
		if same(n.Start) {
			out.New = w.clock(n.at)
		}
	}
	return out
}

// headline says in one sentence what is going on. It never says that everything is fine: Oopsdex only
// knows a few signs.
func (w *Watch) headline(v View) (top, title, text string) {
	switch {
	case len(v.Items) == 0 && w.late:
		return TopText, "Oopsdex can't look at your computer right now", w.lastLook() + " Something on this computer doesn't answer, for example a disk or another program. Quit Oopsdex, and start it again. If this stays, restart the computer."
	case w.answer != nil:
		return TopAnswer, "Oopsdex won't show " + w.answer.name + " again", "It only comes back if its command or its file changes. You find it on the page History, under “What you know”."
	case !w.looked:
		return TopText, "Oopsdex is looking at your computer", "This takes a few seconds."
	case len(v.Items) > 1:
		return TopItem, fmt.Sprintf("Look at these %d programs", len(v.Items)), ""
	case len(v.Items) == 1 && v.Items[0].From == "":
		if w.online(v.Items[0].ID) {
			return TopItem, "One program in an unusual place is online", ""
		}
		return TopItem, "One program in an unusual place was online", ""
	case len(v.Items) == 1 && v.Items[0].Gone:
		return TopItem, "One program wanted to stay on your computer", ""
	case len(v.Items) == 1:
		return TopItem, "One program wants to stay on your computer", ""
	case w.strangeHosts() == 1:
		return TopHosts, "A name on the internet leads somewhere else", "One line in your hosts file does this. It can be your own line, or malware that wants to stop your updates or show you a wrong page."
	case w.strangeHosts() > 1:
		return TopHosts, "Names on the internet lead somewhere else", fmt.Sprintf("%d lines in your hosts file do this. They can be your own lines, or malware that wants to stop your updates or show you a wrong page.", w.strangeHosts())
	case v.Stopped:
		return TopText, "Paused until " + v.Until, "After that, Oopsdex shows new programs that start by themselves. It doesn't see who was online in the meantime."
	}
	found := "no sign of malware"
	if w.signs || slices.ContainsFunc(w.connections, func(c guard.Connection) bool { return len(c.Judge()) > 0 }) {
		found += ", except for programs that you know" // otherwise, there would be an item
	}
	text = "Oopsdex looked at the programs that start by themselves and at the open connections, and found " + found + ". That doesn't mean that there is none."
	if n := w.behind(); n > 0 && n == len(w.unseen) {
		text += " " + v.Hidden
	}
	return TopText, "Oopsdex is watching", text
}

// lastLook is for the case that the looks don't end any more.
func (w *Watch) lastLook() string {
	if w.lookedAt.IsZero() {
		return "Its first look doesn't end."
	}
	return "Its last look was at " + w.clock(w.lookedAt) + "."
}

// online says whether the program of an item has an open connection right now.
func (w *Watch) online(id int) bool {
	i := w.find(id)
	return i != nil && slices.ContainsFunc(w.connections, func(c guard.Connection) bool { return c.Program == i.program() })
}

// behind counts the addresses that a program talks to that Oopsdex can't see.
func (w *Watch) behind() (n int) {
	for _, u := range w.unseen {
		if strings.HasPrefix(u, guard.Behind) {
			n++
		}
	}
	return n
}

// onlineView says what isn't in the list of the programs with a connection.
func (w *Watch) onlineView() (noProgram, hidden string) {
	n, also := w.behind(), ""
	if len(w.connections) > 0 {
		also = "also "
	}
	switch {
	case !w.looked:
		return "Oopsdex is looking.", ""
	case !w.until.IsZero():
		return "Paused until " + w.clock(w.until) + ".", ""
	case len(w.unseen) == 0:
		noProgram = "No program has an open connection."
	case n == 1 && len(w.unseen) == 1: // the two sentences about addresses also say that there is no program
		hidden = "Your computer " + also + "talks to 1 address, but Oopsdex can't see which program does that."
	case n == len(w.unseen):
		hidden = fmt.Sprintf("Your computer %stalks to %d addresses, but Oopsdex can't see which programs do that.", also, n)
	case len(w.connections) > 0:
		hidden = "Oopsdex can't see all connections."
	default:
		noProgram = "Oopsdex sees no program with an open connection. But it can't see all of them."
	}
	if len(w.connections) > 0 {
		noProgram = ""
	}
	return noProgram, hidden
}

// lookedView says what Oopsdex looked at.
func (w *Watch) lookedView(v View) string {
	list := []string{
		counted(len(w.starts), "program that starts by itself", "programs that start by themselves"),
		counted(len(w.extensions), "editor extension", "editor extensions"),
	}
	if !v.Stopped {
		list = append(list, counted(len(w.connections)+w.behind(), "open connection", "open connections"))
	}
	return strings.Join(list[:len(list)-1], ", ") + " and " + list[len(list)-1]
}

// startingView says in one line what starts by itself. Only if Oopsdex really looks for new programs, it says that there
// are none.
func (w *Watch) startingView() Line {
	if !w.looked {
		return Line{"now", "Oopsdex is looking"}
	}
	off := 0
	for _, s := range w.starts {
		if s.Off {
			off++
		}
	}
	text := counted(len(w.starts)-off, "program starts by itself", "programs start by themselves")
	if off > 0 {
		text += ", " + counted(off, "is turned off", "are turned off")
	}
	look, fresh := 0, 0
	for _, i := range w.items {
		if i.Start != nil && !i.hidden {
			look++
		}
	}
	for _, n := range w.news {
		if n.Start != nil {
			fresh++
		}
	}
	switch {
	case look > 0:
		return Line{"bad", text + ", " + fmt.Sprint(look) + " to look at"}
	case w.late:
		return Line{"ask", text + ". Oopsdex can't look for new ones right now"}
	case !w.until.IsZero():
		return Line{"ask", text + ". Until " + w.clock(w.until) + ", Oopsdex doesn't look for new ones"}
	case fresh > 0:
		return Line{"ok", text + ", " + fmt.Sprint(fresh) + " new since Oopsdex started"}
	}
	return Line{"ok", text + ", nothing new"}
}

// The kinds of things in the list of what somebody knows. See Watch.ids.
const (
	programID   = "program "
	extensionID = "extension "
	fileID      = "file "
)

// maxCopies is how many texts keep their number for a button Copy. Then they all get new numbers, and a button of an
// older page copies nothing any more. It never copies another text, because a number is never given twice.
const maxCopies = 10000

// copyOf gives the number of a text that the page shows, for its button Copy. The page only sends the number back, and
// CopyText gives exactly this text. So a secret that the page hides stays hidden. The caller holds mu.
func (w *Watch) copyOf(text string) int {
	if text == "" {
		return 0
	}
	if n, ok := w.copies[text]; ok {
		return n
	}
	if len(w.copies) >= maxCopies {
		clear(w.copies)
	}
	w.copied++
	w.copies[text] = w.copied
	return w.copied
}

// CopyText gives the text of a button Copy, as the page shows it.
func (w *Watch) CopyText(n int) (string, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	for text, i := range w.copies {
		if i == n {
			return text, nil
		}
	}
	return "", errGone
}

// idOf gives a number to the page. It never gets a path or a name to send back.
func (w *Watch) idOf(key string) int {
	if w.ids[key] == 0 {
		w.ids[key] = len(w.ids) + 1
	}
	return w.ids[key]
}

func (w *Watch) knownView() (list []Known) {
	id := w.idOf
	for _, name := range w.names {
		k := Known{ID: id(programID + name), Name: w.clean(name, maxName)}
		if strings.HasPrefix(name, "/") || len(name) > 2 && name[1] == ':' { // a program with a connection has its path as name
			folder := folderOf(name)
			k.Name, k.Note = w.clean(strings.TrimLeft(name[len(folder):], `/\`), maxName), w.clean(name, maxText)
		}
		list = append(list, k)
	}
	for _, e := range w.o.Settings.Extensions {
		editor, name, _ := strings.Cut(e, ": ")
		list = append(list, Known{ID: id(extensionID + e), Name: w.clean(name, maxName), Note: "Extension of " + w.clean(editor, maxName)})
	}
	for _, b := range w.o.Settings.Browsers {
		list = append(list, Known{ID: id(browserKey(b)), Name: w.clean(strings.TrimSpace(b.Name+" "+b.Version), maxName), Note: "Extension of " + w.clean(b.Browser, maxName)})
	}
	for _, f := range w.o.Settings.Files {
		list = append(list, Known{ID: id(fileID + f.SHA256), Name: w.clean(f.Name, maxName), Note: "A file that a scan found. Its content is the same"})
	}
	slices.SortStableFunc(list, func(a, b Known) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return list
}

// groups puts the items about the same file together. The ones with a sign from the handbook come
// first, and then the newest.
func (w *Watch) groups() [][]*item {
	var groups [][]*item
	for _, i := range slices.Backward(w.items) {
		if i.hidden {
			continue
		}
		n := slices.IndexFunc(groups, func(g []*item) bool { return g[0].sameFile(i) })
		switch {
		case n < 0:
			groups = append(groups, []*item{i})
		case i.Start != nil && groups[n][0].Start == nil: // that it stays says more than that it is online
			groups[n] = append([]*item{i}, groups[n]...)
		default:
			groups[n] = append(groups[n], i)
		}
	}
	slices.SortStableFunc(groups, func(a, b []*item) int {
		switch {
		case hasSign(a[0]) == hasSign(b[0]):
			return 0
		case hasSign(a[0]):
			return -1
		}
		return 1
	})
	return groups
}

func (w *Watch) itemView(group []*item) Item {
	i := group[0]
	f := i.Findings[0]
	out := Item{ID: i.id, Name: w.name(i.Event), Says: w.saysWhen(i), Why: f.Why, Do: f.Do, Short: short(f), Also: []string{}, Folder: i.folder, Gone: !i.gone.IsZero()}
	if i.Start != nil {
		out.Command, out.Script, out.From = w.clean(i.Start.Command, maxText), w.clean(i.Start.Script, maxText), w.clean(i.Start.From, maxText)
		out.Off, out.Changed = w.isOff(*i.Start), w.day(w.changedAt[startKey(*i.Start)])
		if i.gone.IsZero() {
			out.Turn, out.Turns = w.turns(*i.Start)
		}
		if !i.fresh && !i.back {
			out.When = "It was already there when Oopsdex started."
		}
	} else {
		out.Command = w.clean(i.Connection.Program, maxText)
	}
	out.Copy = w.copyOf(out.Command)
	if f.Hidden != nil {
		out.Also = append(out.Also, f.Hidden.Says()+" "+w.clean(f.Hidden.Text, maxText))
	}
	for _, o := range i.Findings[1:] {
		out.Also = append(out.Also, "Another sign: "+short(o)+".")
	}
	for _, o := range group[1:] {
		out.Also = append(out.Also, "It also "+w.saysWhen(o)+".")
	}
	return out
}

// isOff says whether somebody turned a program off in Windows. They can do that after Oopsdex made the item.
func (w *Watch) isOff(s guard.Start) bool {
	return slices.ContainsFunc(w.starts, func(o guard.Start) bool { return o.Off && sameStart(o, s) })
}

func (w *Watch) saysWhen(i *item) string {
	switch {
	case i.Connection != nil:
		return says(i.Event) + " at " + w.clock(i.at)
	case !i.gone.IsZero() && i.Start.Way != guard.WayItself:
		text := says(i.Event) + ". This entry was there "
		if i.fresh {
			text += "from " + w.clock(i.at) + " to "
		} else {
			text += "until "
		}
		return text + w.clock(i.gone) + ", and isn't there any more"
	case !i.gone.IsZero() && i.fresh:
		return "started by itself with the computer. It was there from " + w.clock(i.at) + " to " + w.clock(i.gone) + ", and isn't there any more"
	case !i.gone.IsZero():
		return "started by itself with the computer. It was there until " + w.clock(i.gone) + ", and isn't there any more"
	case !i.fresh:
		return says(i.Event)
	case i.Changed:
		return says(i.Event) + " since " + w.clock(i.at)
	}
	return says(i.Event) + ", and is new since " + w.clock(i.at)
}

// name is short enough for a title.
func (w *Watch) name(e guard.Event) string {
	if e.Start != nil {
		return w.clean(e.Start.Name, maxName)
	}
	return w.clean(e.Connection.Name, maxName)
}

func says(e guard.Event) string {
	switch {
	case e.Connection != nil:
		to := e.Connection.Remote
		if to.Port() == 443 { // the normal one
			return "talked to " + to.Addr().String()
		}
		return fmt.Sprintf("talked to %s (port %d)", to.Addr(), to.Port())
	case e.Changed:
		return startsHow(*e.Start) + ", and has another command"
	}
	return startsHow(*e.Start)
}

func startsHow(s guard.Start) string {
	if s.Way == guard.WayItself {
		return "starts by itself with the computer"
	}
	return s.Title()
}

// short is the reason in a few words.
func short(f guard.Finding) string {
	switch {
	case f.Sign != nil:
		return strings.ToLower(f.Sign.Title[:1]) + f.Sign.Title[1:]
	case f.Short != "":
		return f.Short
	case f.Start != nil && f.Start.Signed == guard.Unsigned, f.Connection != nil && f.Connection.Signed == guard.Unsigned:
		return "nobody signed it"
	}
	return "in an unusual folder"
}

func (w *Watch) noticeOf(e guard.Event) notice.Notice {
	name := w.name(e)
	switch {
	case e.Connection != nil:
		return notice.Notice{Title: name + " is online", Text: "This program is in an unusual place. Open Oopsdex to see why you should look at it.", Look: true}
	case len(e.Findings) > 0:
		return notice.Notice{Title: "Look at " + name, Text: "This program " + startsHow(*e.Start) + ". Open Oopsdex to see why you should look at it.", Look: true}
	case e.Changed:
		return notice.Notice{Title: name + " has another command now", Text: "This program " + startsHow(*e.Start) + ". After an update, this is normal."}
	}
	return notice.Notice{Title: name + " " + e.Start.Title() + " now", Text: "If you just installed something, this is normal."}
}

// programs puts the connections of each program together. What somebody should look at comes first.
func (w *Watch) programs() []Program {
	out := []Program{}
	where := map[string]int{} // the program → its place in the list
	groups := w.groups()
	for _, c := range w.connections {
		key := c.Name + "\x00" + c.Program
		n, ok := where[key]
		if !ok {
			n = len(out)
			where[key] = n
			p := Program{Name: w.clean(c.Name, maxName), File: w.clean(c.Program, maxText), Folder: w.clean(folderOf(c.Program), maxText)}
			for _, group := range groups {
				if group[0].sameFile(&item{Event: guard.Event{Connection: &c}}) {
					p.Item, p.Short = group[0].id, short(group[0].Findings[0])
				}
			}
			out = append(out, p)
		}
		a := Address{Address: c.Remote.Addr().String(), Port: int(c.Remote.Port()), Times: 1, Near: c.Remote.Addr().IsPrivate() || c.Remote.Addr().IsLinkLocalUnicast()}
		list := &out[n].Addresses
		if same := slices.IndexFunc(*list, func(b Address) bool { return b.Address == a.Address && b.Port == a.Port }); same >= 0 {
			(*list)[same].Times++
		} else {
			a.Copy = w.copyOf(a.Address)
			*list = append(*list, a)
		}
	}
	slices.SortStableFunc(out, func(a, b Program) int {
		if (a.Item != 0) != (b.Item != 0) {
			if a.Item != 0 {
				return -1
			}
			return 1
		}
		if n := strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); n != 0 {
			return n
		}
		return strings.Compare(a.File, b.File)
	})
	for i := range out {
		slices.SortFunc(out[i].Addresses, func(a, b Address) int {
			if n := netip.MustParseAddr(a.Address).Compare(netip.MustParseAddr(b.Address)); n != 0 {
				return n
			}
			return a.Port - b.Port
		})
	}
	return out
}

// folderOf is the folder of a program, for a path from any system.
func folderOf(program string) string {
	if program == "" {
		return ""
	}
	if strings.Contains(program, `\`) {
		return program[:strings.LastIndex(program, `\`)]
	}
	return path.Dir(program)
}

const (
	maxName = clean.MostName
	maxText = clean.MostText
)

// clean makes text from outside ready for the page.
func (w *Watch) clean(text string, most int) string { return w.o.Clean.Cut(text, most) }

// clock is a time for the page, with the day if it isn't today.
func (w *Watch) clock(t time.Time) string {
	if now := w.now(); t.Year() == now.Year() && t.YearDay() == now.YearDay() {
		return t.Format("15:04")
	}
	return t.Format("2 January, 15:04")
}

// day is a time of a file for the page. It can be old, so the year is always there.
func (w *Watch) day(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2 January 2006, 15:04")
}

func counted(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}
