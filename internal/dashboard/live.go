package dashboard

import (
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime/debug"
	"time"
)

// Live is a list that changes by itself, like the programs that wait for a connection. Somebody goes through it with the
// arrow keys, and can do something with the chosen one. Nothing happens without a key, and what matters asks first.
type Live struct {
	Every time.Duration           // how often it looks again
	Read  func(all bool) LiveList // in the background, one at a time
	More  string                  // what the key "a" also shows, like "UDP too", or "" without it
	Less  string                  // and what it does then
}

// LiveList is what one look found.
type LiveList struct {
	Head  string // above the list
	Items []LiveItem
	Notes string // below the list, or in place of it if nothing is there
	Empty string // the title if nothing is there
}

// LiveItem is one in the list.
type LiveItem struct {
	ID    string // stays the same while it is the same thing
	Title string
	Facts []string // the most important first
	Dot   Dot
	Print func(w io.Writer) // all about it, with the pieces of this package
	Acts  []LiveAct         // only what works for this one
}

// LiveAct is something that somebody can do with an item.
type LiveAct struct {
	Key  rune // one of the letters in liveKeys
	Does string
	Ask  func(w io.Writer) // says what happens, before anything does. nil = it asks nothing
	Yes  string            // what the key "y" does then
	Busy string            // what it says until Do is over
	Do   func() LiveResult // in the background
}

// LiveResult is what came of it.
type LiveResult struct {
	Says   string
	Copy   string   // a text for the clipboard. Then Says is what it is, like "address"
	Next   *LiveAct // another question, if the first way didn't work
	Failed bool     // it didn't do what somebody wanted
}

var liveKeys = map[Key]rune{KeyStop: 's', KeyLastPlace: 'p', KeyOpen: 'o', KeyCopy: 'c'}

// liveView is the part of a Screen that only a Live has.
type liveView struct {
	Live
	list    LiveList
	all     bool
	known   bool     // the first look is over
	ask     *LiveAct // the question that is open now
	about   string   // the ID of its item
	opened  bool     // the question opened the answer in a small window
	busy    string
	pending *LiveAct // what the program has to do after Press gave it Act
}

// ShowLive shows a list until somebody quits. It always puts the terminal back as it was.
func ShowLive(in io.Reader, out io.Writer, l Live) error {
	signals := outsideSignals()
	defer signal.Stop(signals)
	t, err := openTerminal(in, out)
	if err != nil {
		return err
	}
	t.help = helper{copy: newHelper().copy}
	return t.showLive(l, signals, useColor())
}

func (t *terminal) showLive(l Live, signals <-chan os.Signal, color bool) error {
	columns, rows := t.size()
	return t.show(newLive(columns, rows, color, l), nil, nil, signals)
}

func newLive(columns, rows int, color bool, l Live) *Screen {
	s := NewScreen(columns, rows, color)
	s.only, s.active, s.live = true, securityPage, &liveView{Live: l}
	return s
}

// liveRead is one look, or a crash in it.
type liveRead struct {
	list  LiveList
	crash string
}

func (v *liveView) read() <-chan liveRead {
	done, all := make(chan liveRead, 1), v.all
	go func() {
		defer func() {
			if p := recover(); p != nil {
				done <- liveRead{crash: fmt.Sprintf("%v\n\n%s", p, debug.Stack())}
			}
		}()
		done <- liveRead{list: v.Read(all)}
	}()
	return done
}

// liveDone is what an act ended with, or a crash in it.
type liveDone struct {
	LiveResult
	crash string
}

func (a LiveAct) start(done chan<- liveDone) {
	go func() {
		defer func() {
			if p := recover(); p != nil {
				done <- liveDone{crash: fmt.Sprintf("%v\n\n%s", p, debug.Stack())}
			}
		}()
		done <- liveDone{LiveResult: a.Do()}
	}()
}

// showList replaces the list, and stays with the chosen item.
func (s *Screen) showList(list LiveList) {
	v := s.live
	v.list, v.known = list, true
	tab := Tab{}
	for _, it := range list.Items {
		tab.items = append(tab.items, item{id: it.ID, title: it.Title, facts: it.Facts, dot: it.Dot.style(), acts: it.Acts, print: func(w io.Writer, _ int) { it.Print(w) }})
	}
	switch {
	case len(list.Items) == 0:
		tab.notes = []block{{heading, list.Empty}, {paragraphs, list.Notes}}
	case list.Notes != "":
		tab.notes = []block{{gap, ""}, {remark, list.Notes}}
	}
	s.Show(Data{Security: tab})
	if v.ask != nil {
		if it, ok := s.chosen(); !ok || it.id != v.about {
			s.closeAsk()
			s.Say("This one isn't there any more, so nothing changed.")
		}
	}
}

// pressLive handles the keys that only a live list has. ok is false for all others.
func (s *Screen) pressLive(key Key) (action Action, ok bool) {
	v := s.live
	if v.ask != nil {
		switch key {
		case KeyYes:
			act := *v.ask
			s.closeAsk()
			return s.begin(act), true
		case KeyQuit:
			return Quit, true
		case KeyBack, KeyNextPlace: // Esc and "n"
			s.closeAsk()
			s.Say("Nothing changed.")
		case KeyUp, KeyDown, KeyPageUp, KeyPageDown, KeyHome, KeyEnd:
			at := &s.tabs[s.active]
			at.openTop = clamp(scroll(key, at.openTop, s.answerRows()), len(s.answer())-s.answerRows())
		}
		return Nothing, true
	}
	switch key {
	case KeyNextPlace, KeyLeaveOut, KeyYes, KeyReload, KeyTab, KeyTabBack, KeyFirstTab, KeySecondTab, KeyThirdTab:
		return Nothing, true
	case KeyAll:
		if v.More != "" {
			v.all = !v.all
			return Again, true
		}
		return Nothing, true
	}
	letter, mine := liveKeys[key]
	if !mine {
		return Nothing, false
	}
	it, any := s.chosen()
	for _, act := range it.acts {
		if !any || act.Key != letter {
			continue
		}
		if v.busy != "" {
			s.Say(v.busy)
			return Nothing, true
		}
		if act.Ask == nil {
			return s.begin(act), true
		}
		s.openAsk(act, it.id)
	}
	return Nothing, true
}

func (s *Screen) openAsk(act LiveAct, about string) {
	v, at := s.live, &s.tabs[s.active]
	v.ask, v.about, s.typing = &act, about, false
	s.Say("") // the keys for the answer are there
	v.opened = s.shape() == smallWindow && !at.open
	at.open, at.openTop = at.open || v.opened, 0
	s.version++
}

func (s *Screen) closeAsk() {
	v, at := s.live, &s.tabs[s.active]
	if v.opened {
		at.open = false
	}
	v.ask, v.about, v.opened, at.openTop = nil, "", false, 0
	s.version++
}

func (s *Screen) begin(act LiveAct) Action {
	s.live.pending, s.live.busy = &act, act.Busy
	s.Say(act.Busy)
	return Act
}

// finished shows what came of an act, and asks the next question if there is one.
func (s *Screen) finished(r LiveResult, about string) {
	s.live.busy = ""
	s.Say(r.Says)
	if it, ok := s.chosen(); ok && r.Next != nil && it.id == about && s.live.ask == nil {
		s.openAsk(*r.Next, about)
	}
}

// liveHints are the keys of the chosen item.
func (s *Screen) liveHints(it item) []hint {
	var out []hint
	for _, act := range it.acts {
		out = append(out, hint{string(act.Key), act.Does})
	}
	return out
}
