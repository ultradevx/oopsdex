package watch

import (
	"fmt"
	"path"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/ultradevx/oopsdex/app/internal/notice"
	"github.com/ultradevx/oopsdex/internal/guard"
	"github.com/ultradevx/oopsdex/internal/redact"
)

// View is what the pages show, as JSON. Everything in it is plain text.
type View struct {
	Title string `json:"title"` // one sentence that says what is going on
	Text  string `json:"text"`

	Ask     bool   `json:"ask"`     // the first start: may Oopsdex start with the computer?
	Closing bool   `json:"closing"` // the window is about to be closed for the first time
	Startup bool   `json:"startup"` // it starts with the computer
	Stopped bool   `json:"stopped"` // somebody stopped the looks
	Until   string `json:"until"`   // until this time
	Tray    bool   `json:"tray"`    // the desktop shows an icon near the clock
	Problem string `json:"problem,omitempty"`

	Items      []Item      `json:"items"`
	News       []News      `json:"news"`
	Extensions []Extension `json:"extensions"` // the ones that came from a file
	Programs   []Program   `json:"programs"`   // who talks to whom
	Unseen     []string    `json:"unseen"`     // connections without a visible program
	Looked     string      `json:"looked"`     // what Oopsdex looked at
	Unread     []string    `json:"unread"`     // what it couldn't read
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
	From    string   `json:"from"`
	When    string   `json:"when,omitempty"`
	Folder  bool     `json:"folder"` // its folder can be opened
}

// News is a new program that starts by itself, without a sign of malware.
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
}

// View gives what the pages show now.
func (w *Watch) View() View {
	startup := w.o.Startup.On()
	w.mu.Lock()
	defer w.mu.Unlock()
	v := View{
		Ask: !w.o.Settings.Asked && !startup, Closing: w.closing, Startup: startup, Stopped: !w.until.IsZero(), Tray: w.o.Tray(), Problem: w.clean(w.problem, maxText),
		Items: []Item{}, News: []News{}, Extensions: []Extension{}, Unseen: []string{}, Unread: []string{},
		Programs: w.programs(),
	}
	if v.Stopped {
		v.Until = w.clock(w.until)
	}
	for _, group := range w.groups() {
		v.Items = append(v.Items, w.itemView(group))
	}
	for _, n := range w.news {
		v.News = append(v.News, News{Name: w.name(n.Event), Says: says(n.Event), Command: w.clean(n.Start.Command, maxText), From: w.clean(n.Start.From, maxText), At: w.clock(n.at)})
	}
	for _, e := range w.extensions {
		if e.FromFile {
			v.Extensions = append(v.Extensions, Extension{w.clean(e.ID+" "+e.Version, maxName), e.Editor})
		}
	}
	for _, u := range w.unseen {
		v.Unseen = append(v.Unseen, w.clean(u, maxText))
	}
	for _, u := range w.unread {
		v.Unread = append(v.Unread, w.clean(u, maxText))
	}
	v.Looked = counted(w.counted, "program that starts by itself", "programs that start by themselves") + " and " +
		counted(len(w.extensions), "editor extension", "editor extensions")
	v.Title, v.Text = w.headline(v)
	return v
}

// headline says in one sentence what is going on. It never says that everything is fine: Oopsdex only
// knows a few signs.
func (w *Watch) headline(v View) (title, text string) {
	switch {
	case !w.looked:
		return "Oopsdex is looking at your computer", "This takes a few seconds."
	case len(v.Items) > 1:
		return fmt.Sprintf("Look at these %d programs", len(v.Items)), ""
	case len(v.Items) == 1 && v.Items[0].From == "":
		return "One program in an unusual place is online", ""
	case len(v.Items) == 1:
		return "One program wants to stay on your computer", ""
	case v.Stopped:
		return "Oopsdex doesn't look until " + v.Until, "What is new until then, you see when it looks again."
	}
	found := "no sign of malware"
	if w.signs || slices.ContainsFunc(w.connections, func(c guard.Connection) bool { return len(c.Judge()) > 0 }) {
		found += ", except for programs that you know" // otherwise, there would be an item
	}
	return "Oopsdex is watching", "It looked at the programs that start by themselves and at the open connections, and found " + found + ". That doesn't mean that there is none: keep your antivirus program on."
}

// groups puts the items about the same file together, the newest first.
func (w *Watch) groups() [][]*item {
	var groups [][]*item
	for _, i := range slices.Backward(w.items) {
		if i.gone {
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
	return groups
}

func (w *Watch) itemView(group []*item) Item {
	i := group[0]
	f := i.Findings[0]
	out := Item{ID: i.id, Name: w.name(i.Event), Says: w.saysWhen(i), Why: f.Why, Do: f.Do, Short: short(f), Also: []string{}, Folder: onThisComputer(i.program())}
	if i.Start != nil {
		out.Command, out.From = w.clean(i.Start.Command, maxText), w.clean(i.Start.From, maxText)
		if !i.fresh {
			out.When = "It was already there when Oopsdex started."
		}
	} else {
		out.Command = w.clean(i.Connection.Program, maxText)
	}
	for _, o := range i.Findings[1:] {
		out.Also = append(out.Also, "Another sign: "+short(o)+".")
	}
	for _, o := range group[1:] {
		out.Also = append(out.Also, "It also "+w.saysWhen(o)+".")
	}
	return out
}

func (w *Watch) saysWhen(i *item) string {
	switch {
	case i.Connection != nil:
		return says(i.Event) + " at " + w.clock(i.at)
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
		return "talked to " + e.Connection.Remote.String()
	case e.Changed:
		return "starts by itself with the computer, and has another command"
	}
	return "starts by itself with the computer"
}

// short is the reason in a few words.
func short(f guard.Finding) string {
	switch {
	case f.Sign != nil:
		return strings.ToLower(f.Sign.Title[:1]) + f.Sign.Title[1:]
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
		return notice.Notice{Title: "Look at " + name, Text: "This program starts by itself with the computer. Open Oopsdex to see why you should look at it.", Look: true}
	case e.Changed:
		return notice.Notice{Title: name + " has another command now", Text: "This program starts by itself with the computer. After an update, this is normal."}
	}
	return notice.Notice{Title: name + " starts by itself now", Text: "If you just installed something, this is normal."}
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
			if n := strings.Compare(a.Address, b.Address); n != 0 {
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
	maxName = 60
	maxText = 2000
)

// clean makes text from outside ready for the page: without secrets, without signs that change the
// order of the letters, and not too long.
func (w *Watch) clean(text string, most int) string {
	hide := redact.New(w.o.Checks)
	hide.Keep = redact.Keep{IPs: true, Emails: true, Users: true} // it's their own computer
	letters := []rune(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) {
			return '?'
		}
		return r
	}, hide.Line(text)))
	if len(letters) > most {
		return string(letters[:most-1]) + "…"
	}
	return string(letters)
}

// clock is a time for the page, with the day if it isn't today.
func (w *Watch) clock(t time.Time) string {
	if now := w.now(); t.Year() == now.Year() && t.YearDay() == now.YearDay() {
		return t.Format("15:04")
	}
	return t.Format("2 January, 15:04")
}

func counted(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}
