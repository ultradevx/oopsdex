package dashboard

import (
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
)

// Problem is one in the list of LookThrough.
type Problem struct {
	Title  string
	Fix    string // to copy, as it is in the handbook
	Places []Spot // at least one
	// Print writes all about it, with the pieces of this package. The place is the one of Places that somebody looks at.
	Print func(w io.Writer, place int)
}

// Spot is a line of a file. The file is relative to the folder of the project.
type Spot struct {
	File string
	Line int
}

// IsTerminal says whether somebody can press keys and see a screen. Everything else is a pipe, a file or a simple window.
func IsTerminal(in io.Reader, out io.Writer) bool {
	_, _, ok := terminalFiles(in, out)
	return ok
}

// LookThrough shows problems next to each other: the list, and all about the chosen one. It is the dashboard with only
// this list, and it reads nothing. It always puts the terminal back as it was.
func LookThrough(in io.Reader, out io.Writer, folder string, problems []Problem) error {
	signals := outsideSignals()
	defer signal.Stop(signals)
	t, err := openTerminal(in, out)
	if err != nil {
		return err
	}
	t.help = newHelper()
	return t.lookThrough(folder, problems, signals, useColor())
}

func (t *terminal) lookThrough(folder string, problems []Problem, signals <-chan os.Signal, color bool) error {
	ready := false
	defer func() {
		if !ready { // a crash before the screen is there
			t.restore()
		}
	}()
	columns, rows := t.size()
	s := newLook(columns, rows, color, folder, problems)
	ready = true // from here, show does it
	return t.show(s, nil, nil, signals)
}

// outsideSignals are what ends a screen from outside. They are asked for before the terminal changes, so that a signal
// can't stop the program between that and being able to change it back.
func outsideSignals() chan os.Signal {
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT)
	return signals
}

// Question prints what somebody is asked, below everything else. Its keys are in `these`.
func Question(w io.Writer, text string) {
	if p, ok := w.(*painter); ok {
		l := inline(text, p.color)
		for i := range l {
			if l[i].text = strings.Trim(l[i].text, "`"); l[i].style == code || !p.color && i%2 == 1 {
				l[i].style = accent
			}
		}
		p.rows(margin, l.wrap(p.room(len(margin))))
	}
}

// AskForEnter waits for one key, and says whether it was Enter. With a limit, it stops to wait after that time. It is
// false too if nobody can press a key here.
func AskForEnter(in io.Reader, out io.Writer, limit time.Duration) bool {
	signals := outsideSignals()
	defer signal.Stop(signals)
	t, err := openTerminal(in, out)
	if err != nil {
		return false
	}
	return t.askForEnter(signals, limit)
}

func (t *terminal) askForEnter(signals <-chan os.Signal, limit time.Duration) bool {
	defer t.restore()
	keyboard := listen(t.keys)
	defer keyboard.stop()
	keyboard.next()
	var tooLate <-chan time.Time
	if limit > 0 {
		tooLate = time.After(limit)
	}
	select {
	case r := <-keyboard.reads:
		// More than one key at once is something that somebody typed before, or pasted.
		pressed := string(r.bytes)
		return r.err == nil && (pressed == "\r" || pressed == "\n" || pressed == "\r\n")
	case <-signals:
	case <-tooLate:
	}
	return false
}

// newLook is a screen with only one list, and without the menu and the tabs.
func newLook(columns, rows int, color bool, folder string, problems []Problem) *Screen {
	s := NewScreen(columns, rows, color)
	s.only, s.active = true, securityPage
	root, err := filepath.Abs(folder)
	if err != nil {
		root = "" // then no editor can open a file
	}
	tab := Tab{notes: []block{{gap, ""}, {remark, "Oopsdex reads most code line by line, so some of them can be fine. Look at each one."}}}
	for i, p := range problems {
		it := item{id: fmt.Sprint(i), title: p.Title, dot: red, fix: p.Fix, print: p.Print}
		for _, at := range p.Places {
			it.places = append(it.places, target{at.File, at.Line})
		}
		if len(it.places) > 1 {
			it.facts = []string{plural(len(it.places), "place")}
		}
		tab.items = append(tab.items, it.atPlace(0))
	}
	s.Show(Data{root: root, Security: tab})
	return s
}

// atPlace is the item at one of its places.
func (it item) atPlace(n int) item {
	if len(it.places) == 0 {
		return it
	}
	it.at = it.places[clamp(n, len(it.places)-1)]
	it.file = fmt.Sprintf("%s:%d", it.at.file, it.at.line)
	return it
}

// nextPlace goes to another place of the chosen problem. After the last one comes the first.
func (s *Screen) nextPlace(by int) {
	if it, ok := s.chosen(); ok && len(it.places) > 1 {
		v := &s.tabs[s.active]
		v.place, v.openTop = (v.place+by+len(it.places))%len(it.places), 0
	}
}

// leaveOut takes the chosen problem out of the list. It is only out of this list, and nothing is written.
func (s *Screen) leaveOut() {
	it, ok := s.chosen()
	if !ok {
		return
	}
	tab, v := &s.data.Security, &s.tabs[s.active]
	var rest []item
	for _, other := range tab.items {
		if other.id != it.id {
			rest = append(rest, other)
		}
	}
	tab.items = rest
	s.version++
	s.leftOut++
	v.selected = clamp(v.selected, len(s.found(s.active))-1)
	v.place, v.openTop, v.open = 0, 0, v.open && s.shape() != smallWindow && len(rest) > 0
	s.says = "Left out of this list only. For good: oopsdex:ignore in a comment of its line"
	if len(rest) == 0 {
		v.search = ""
		tab.notes = []block{{heading, "Nothing is left in this list"},
			{paragraphs, "Oopsdex changed no file, so the next check finds all of them again. To hide one for good, add a comment to its line: `oopsdex:ignore` and the reason."}}
	}
}

// printed is all about a problem, from its own Print. It starts at the left edge, and every line fits.
func (s *Screen) printed(it item, columns int) []line {
	p := &painter{out: io.Discard, columns: columns + 1, color: s.color, keep: &[]line{}}
	it.print(p, s.tabs[s.active].place)
	p.flush()
	var out []line
	for _, l := range *p.keep {
		out = append(out, foldEnd(l, columns)...)
	}
	return out
}

// foldEnd breaks the end of a line that is too long, and it goes on below its start. Only a link is that long: everywhere
// else it stays whole, but here the edge of the window would hide the rest.
func foldEnd(l line, columns int) []line {
	if l.width() <= columns || len(l) == 0 {
		return []line{l}
	}
	before, end := l[:len(l)-1], l[len(l)-1]
	if before.width() > columns/2 {
		return l.wrap(columns)
	}
	var out []line
	start := slices.Clip(before)
	for _, part := range (line{end}).wrap(columns - before.width()) {
		out = append(out, append(start, part...))
		start = line{{strings.Repeat(" ", before.width()), plain}}
	}
	return out
}
