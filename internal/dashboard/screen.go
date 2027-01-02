// Package dashboard shows a project's possible security problems and errors, and
// the requests to its app, in one terminal screen.
//
// Screen holds the state and draws it as text, without knowing about a
// terminal, so tests can press keys and read the result. Run connects it to a
// real terminal.
package dashboard

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/editor"
)

// Action is what the program must do after a key.
type Action int

const (
	Nothing Action = iota
	Quit
	Reload
	OpenFile // the file of the chosen item, in an editor
	CopyFix  // of the chosen item
	Act      // what somebody chose for an item of a live list, see liveView.pending
	Again    // look again at a live list
)

// Screen is the state of the dashboard.
type Screen struct {
	columns, rows int
	color         bool
	data          *Data // nil until the project was read once
	reading       bool
	requests      Tab
	tabs          [3]view
	active        int
	menu          bool      // the arrows choose in the menu on the left
	typing        bool      // the keys are text for the search
	editor        string    // the one that opens files, or ""
	copies        bool      // there is a way to copy a fix
	says          string    // what happened after a key, until the next one
	only          bool      // there is only one list, and no menu, see look.go
	leftOut       int       // how many somebody took out of it
	live          *liveView // only for a list that changes by itself, see live.go

	version  int    // changes when the data does
	laidOut  []line // the last answer, see answer
	answerOf answerOf
}

// view is what the user looks at in one tab. Each tab keeps its own.
type view struct {
	selected int
	top      int    // the first visible line of the list
	open     bool   // the keys scroll the answer. In a small window, it is open in place of the list
	openTop  int    // its first visible line
	place    int    // which place of the selected item the answer shows
	search   string // only items with these words are in the list
}

// NewScreen returns a dashboard that waits for its data.
func NewScreen(columns, rows int, color bool) *Screen {
	return &Screen{columns: columns, rows: rows, color: color, reading: true, requests: noApp}
}

// Resize changes the size of the window.
func (s *Screen) Resize(columns, rows int) {
	s.columns, s.rows = columns, rows
	s.menu = s.menu && s.shape() == wideWindow
	s.showSelected()
}

// Show replaces what is known about the project.
func (s *Screen) Show(data Data) {
	old := [...][]item{errorsPage: s.found(errorsPage), securityPage: s.found(securityPage)}
	s.data, s.reading = &data, false
	s.version++
	for i, items := range old {
		s.tabs[i].keep(items, s.found(i))
	}
	s.showSelected()
}

// ShowRequests replaces the list of requests.
func (s *Screen) ShowRequests(tab Tab) {
	old := s.found(requestsPage)
	s.requests = tab
	s.version++
	// At the top of the list, the newest request stays selected.
	if v := &s.tabs[requestsPage]; v.selected > 0 || v.open {
		v.keep(old, s.found(requestsPage))
	} else {
		v.keep(nil, s.found(requestsPage))
	}
	s.showSelected()
}

// Say shows what happened after a key, until the next one.
func (s *Screen) Say(text string) { s.says = text }

// keep stays with the same item in a new list. If the open one doesn't exist
// anymore, the list comes back.
func (v *view) keep(old, items []item) {
	if v.selected < len(old) {
		id := old[v.selected].id
		if n := slices.IndexFunc(items, func(it item) bool { return it.id == id }); n >= 0 {
			v.selected = n
			return
		}
	}
	v.open, v.openTop = false, 0
	v.selected = max(0, min(v.selected, len(items)-1))
}

const (
	errorsPage = iota
	securityPage
	requestsPage
)

// tab returns what a tab shows, or nil while the project is read for the first time.
func (s *Screen) tab(i int) *Tab {
	switch {
	case i == requestsPage:
		return &s.requests
	case s.data == nil:
		return nil
	case i == errorsPage:
		return &s.data.Errors
	}
	return &s.data.Security
}

// found returns the items in the list of a tab: all, or those that the user searches.
func (s *Screen) found(i int) []item {
	tab := s.tab(i)
	if tab == nil {
		return nil
	}
	words := strings.Fields(strings.ToLower(s.tabs[i].search))
	if len(words) == 0 {
		return tab.items
	}
	var out []item
	for _, it := range tab.items {
		text := it.title + " " + it.file + " " + strings.Join(it.facts, " ")
		for _, p := range it.places {
			text += " " + p.file
		}
		text = strings.ToLower(clean(text))
		if !slices.ContainsFunc(words, func(w string) bool { return !strings.Contains(text, w) }) {
			out = append(out, it)
		}
	}
	return out
}

// chosen returns the selected item, if there is one.
func (s *Screen) chosen() (item, bool) {
	items, n := s.found(s.active), s.tabs[s.active].selected
	if n >= len(items) {
		return item{}, false
	}
	it := items[n].atPlace(s.tabs[s.active].place)
	if s.only && len(it.places) > 1 {
		it.facts = []string{fmt.Sprintf("%s of %s", number(s.tabs[s.active].place+1), it.facts[0])}
	}
	return it, true
}

// opens says whether Enter can open the file of an item in an editor.
func (s *Screen) opens(it item) bool {
	return s.editor != "" && s.data != nil && s.data.root != "" && it.at.file != "" && editor.CanOpen(it.at.file)
}

// Typing reports whether the next keys are text.
func (s *Screen) Typing() bool { return s.typing }

// Type adds text to the search.
func (s *Screen) Type(text string) {
	const most = 100
	s.says = ""
	search := []rune(s.tabs[s.active].search + clean(strings.ReplaceAll(text, "\n", " ")))
	s.look(string(search[:min(len(search), most)]))
}

// look searches the list of this tab.
func (s *Screen) look(search string) {
	s.tabs[s.active] = view{search: search}
	s.showSelected()
}

// Press handles one key.
func (s *Screen) Press(key Key) Action {
	s.says = ""
	if s.typing && s.pressTyping(key) {
		return Nothing
	}
	if s.live != nil {
		if action, ok := s.pressLive(key); ok {
			return action
		}
	}
	v := &s.tabs[s.active]
	it, any := s.chosen()
	action := Nothing
	if s.only {
		switch key {
		case KeyReload, KeyTab, KeyTabBack, KeyFirstTab, KeySecondTab, KeyThirdTab:
			return Nothing
		case KeyBack:
			if !v.open && v.search == "" {
				return Quit
			}
		case KeyNextPlace:
			s.nextPlace(1)
		case KeyLastPlace:
			s.nextPlace(-1)
		case KeyLeaveOut:
			s.leaveOut()
		}
	}
	switch key {
	case KeyQuit:
		return Quit
	case KeyReload:
		if s.reading {
			return Nothing
		}
		s.reading = true
		return Reload
	case KeyTab:
		s.show((s.active + 1) % len(s.tabs))
	case KeyTabBack:
		s.show((s.active + len(s.tabs) - 1) % len(s.tabs))
	case KeyFirstTab:
		s.show(errorsPage)
	case KeySecondTab:
		s.show(securityPage)
	case KeyThirdTab:
		s.show(requestsPage)
	case KeyLeft:
		if v.open {
			v.open = false
		} else {
			s.menu = s.shape() == wideWindow
		}
	case KeyRight:
		if s.menu {
			s.menu = false
		} else {
			s.openAnswer()
		}
	case KeyBack:
		switch {
		case s.menu:
			s.menu = false
		case v.open:
			v.open = false
		case v.search != "":
			s.look("")
		}
	case KeySearch:
		if tab := s.tab(s.active); tab != nil && len(tab.items) > 0 {
			s.menu, s.typing, v.open = false, true, false
		}
	case KeyEnter:
		switch {
		case s.menu:
			s.menu = false
		case any && s.opens(it) && (v.open || s.shape() != smallWindow):
			action = OpenFile
		default:
			s.openAnswer()
		}
	case KeyCopy:
		if any && s.copies && it.fix != "" {
			action = CopyFix
		}
	default:
		if s.menu {
			s.moveMenu(key)
		} else {
			s.move(key)
		}
	}
	s.showSelected()
	return action
}

// pressTyping handles the keys that mean something else while the user types. It returns false for all others.
func (s *Screen) pressTyping(key Key) bool {
	search := []rune(s.tabs[s.active].search)
	switch key {
	case KeyEnter:
		s.typing = false
	case KeyBack:
		s.typing = false
		s.look("")
	case KeyErase:
		if len(search) > 0 {
			s.look(string(search[:len(search)-1]))
		}
	case KeyEraseWord:
		words := strings.TrimRight(string(search), " ")
		s.look(words[:strings.LastIndex(words, " ")+1])
	case KeyEraseAll:
		s.look("")
	case KeyTab, KeyTabBack, KeyQuit:
		s.typing = false
		return false
	case KeyUp, KeyDown, KeyPageUp, KeyPageDown:
		s.move(key)
		s.showSelected()
	}
	return true
}

// show changes the tab.
func (s *Screen) show(tab int) {
	s.active, s.menu = tab, false
}

func (s *Screen) openAnswer() {
	if v := &s.tabs[s.active]; !v.open && len(s.found(s.active)) > 0 {
		v.open = true
		if s.shape() == smallWindow {
			v.openTop = 0
		}
	}
}

func (s *Screen) moveMenu(key Key) {
	s.active = clamp(scroll(key, s.active, len(s.tabs)), len(s.tabs)-1)
}

// move selects another item, or scrolls if there is nothing to select.
func (s *Screen) move(key Key) {
	v := &s.tabs[s.active]
	if v.open {
		rows := s.answerRows()
		v.openTop = clamp(scroll(key, v.openTop, rows), len(s.answer())-rows)
		return
	}
	p, rows := s.list(), s.listRows()
	if len(p.items) == 0 {
		v.top = clamp(scroll(key, v.top, rows), len(p.lines)-rows)
		return
	}

	before := v.selected
	last, first := len(p.items)-1, p.items[v.selected].first
	switch {
	case (key == KeyDown || key == KeyPageDown) && v.selected == last:
		v.top = clamp(scroll(key, v.top, rows), len(p.lines)-rows) // the notes below the list
	case (key == KeyUp || key == KeyPageUp) && first < v.top:
		v.top = max(first, scroll(key, v.top, rows)) // back from the notes
	default:
		perPage := max(1, rows/(p.items[0].last-p.items[0].first+1))
		v.selected = clamp(scroll(key, v.selected, perPage), last)
	}
	if key == KeyEnd {
		v.top = clamp(len(p.lines), len(p.lines)-rows)
	}
	if key == KeyHome {
		v.top = 0
	}
	if v.selected != before {
		v.openTop, v.place = 0, 0
	}
}

// scroll returns the new position in a list or a text. It can be out of range.
func scroll(key Key, position, page int) int {
	switch key {
	case KeyUp:
		return position - 1
	case KeyDown:
		return position + 1
	case KeyPageUp:
		return position - max(1, page-1)
	case KeyPageDown:
		return position + max(1, page-1)
	case KeyHome:
		return 0
	case KeyEnd:
		return 1 << 30
	}
	return position
}

func clamp(n, last int) int { return max(0, min(n, last)) }

// showSelected scrolls the list until the selected item is visible. Only the
// last one can be above the window, while the user reads the notes below it.
func (s *Screen) showSelected() {
	v := &s.tabs[s.active]
	if v.open || s.shape() != smallWindow {
		v.openTop = clamp(v.openTop, len(s.answer())-s.answerRows())
	}
	p, rows := s.list(), s.listRows()
	v.top = clamp(v.top, len(p.lines)-rows)
	if v.selected < len(p.items) {
		it := p.items[v.selected]
		if it.first < v.top && v.selected < len(p.items)-1 {
			v.top = it.first
		}
		if it.last >= v.top+rows {
			v.top = min(it.first, it.last-rows+1)
		}
	}
}
