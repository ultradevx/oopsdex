package dashboard

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"
	"time"
	"unicode"
)

// MenuItem is one thing to choose on the start screen.
type MenuItem struct {
	Title string
	About string   // one line about it, shown when it is selected
	Args  []string // the command of Oopsdex that it runs
}

// Start is the screen that people see when they only type "oopsdex": the name, a line to
// paste an error in, and a menu. It stays in the normal screen of the terminal, so what it
// prints and the results of the commands can be read again later.
type Start struct {
	Version string
	Folder  string        // the name of the folder it was started in
	Uses    func() string // what the project uses, like "Laravel, PHP". It can take a while. nil = unknown
	Menu    []MenuItem

	asked bool   // the name was shown before
	uses  string // the answer of Uses
}

// Choice is what the user wants. If both are empty, they are done.
type Choice struct {
	Args []string // a command from the menu
	Text string   // what they typed or pasted
}

const (
	startMargin = "  "
	maxStart    = 78 // the start screen isn't wider than this
	prompt      = "› "
)

// eyesOpen is how the eyes wake up: what they do, and for how long.
var eyesOpen = []struct {
	gaze
	time.Duration
}{
	{gaze{closed: true}, 180 * time.Millisecond},
	{gaze{x: 2, y: 0}, 420 * time.Millisecond},
	{gaze{closed: true}, 90 * time.Millisecond},
}

// Ask shows the screen until the user chose something. The terminal is as it was before
// when it returns. The error is ErrNoTerminal if there is no window to draw in.
func (s *Start) Ask(in io.Reader, out io.Writer) (Choice, error) {
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT)
	defer signal.Stop(signals)
	t, err := openTerminal(in, out)
	if err != nil {
		return Choice{}, err
	}
	return s.ask(t, signals, useColor())
}

func (s *Start) ask(t *terminal, signals <-chan os.Signal, color bool) (Choice, error) {
	columns, rows := t.size()
	f := &form{Start: s, columns: columns, rows: rows, color: color, selected: -1, small: s.asked, look: gaze{x: 2, y: 2}}
	defer func() {
		io.WriteString(t.screen, pasteOff+"\x1b[?7h\x1b[?25h\x1b[0m")
		t.restore()
	}()
	if _, err := io.WriteString(t.screen, pasteOn+"\x1b[?7l"); err != nil {
		return Choice{}, err
	}

	var uses chan string
	if s.Uses != nil && !s.asked {
		uses = make(chan string, 1)
		go func() { uses <- s.Uses() }()
	}
	frame := 0
	wake := time.NewTimer(0)
	defer wake.Stop()
	if f.small || !f.showsLogo() {
		wake.Stop()
		frame = len(eyesOpen)
	}
	s.asked = true

	keyboard := listen(t.keys)
	defer keyboard.stop()
	keyboard.next()

	sizes := time.NewTicker(sizeCheck)
	defer sizes.Stop()
	escTimer := time.NewTimer(time.Hour)
	defer escTimer.Stop()
	var keys typing
	for {
		if err := f.draw(t.screen); err != nil {
			return Choice{}, fmt.Errorf("can't draw the start screen: %w", err)
		}
		var strokes []stroke
		reading := true
		select {
		case <-wake.C:
			if frame < len(eyesOpen) {
				f.look = eyesOpen[frame].gaze
				wake.Reset(eyesOpen[frame].Duration)
			} else {
				f.look = f.gaze()
			}
			frame++
			continue
		case s.uses = <-uses:
			continue
		case <-sizes.C:
			if c, r := t.size(); c != f.columns || r != f.rows {
				f.resize(c, r)
			}
			continue
		case <-escTimer.C:
			for _, key := range keys.giveUp() {
				strokes, reading = append(strokes, stroke{key: key}), false
			}
		case r := <-keyboard.reads:
			if r.err != nil {
				if errors.Is(r.err, io.EOF) {
					return Choice{}, f.leave(t.screen, "")
				}
				return Choice{}, fmt.Errorf("can't read the keyboard: %w", r.err)
			}
			strokes = keys.read(r.bytes)
			if keys.waiting() {
				escTimer.Reset(escWait)
			}
		case <-signals:
			return Choice{}, f.leave(t.screen, "")
		}

		for _, st := range strokes {
			if st.key == KeyPaste {
				st = stroke{text: pastedText([]byte(t.copied()))}
			}
			if choice, done := f.press(st); done {
				return choice, f.leave(t.screen, choice.title())
			}
		}
		if frame > len(eyesOpen) || len(strokes) > 0 {
			frame = len(eyesOpen) + 1
			f.look = f.gaze()
		}
		if reading {
			keyboard.next()
		}
	}
}

// title is what stays on the screen above the result.
func (c Choice) title() string {
	if len(c.Args) > 0 {
		return "oopsdex " + strings.Join(c.Args, " ")
	}
	return strings.Join(strings.Fields(c.Text), " ")
}

// form is what the start screen looks like right now.
type form struct {
	*Start
	columns, rows int
	color, small  bool // small = without the name, because it's already there
	look          gaze

	text     []rune
	cursor   int // before which character of the text
	selected int // which item of the menu, or -1 for the text
	menu     bool

	drawn     []int // how wide the rows are that are on the screen
	cursorRow int   // in which of them the cursor is
}

func (f *form) press(st stroke) (Choice, bool) {
	if st.text != "" {
		f.insert([]rune(st.text))
		return Choice{}, false
	}
	switch st.key {
	case KeyQuit:
		return Choice{}, true
	case KeyBack:
		switch {
		case f.selected >= 0:
			f.selected, f.menu = -1, false
		case len(f.text) > 0:
			f.text, f.cursor = nil, 0
		default:
			return Choice{}, true
		}
	case KeyEnter:
		if f.selected >= 0 {
			return Choice{Args: f.Menu[f.selected].Args}, true
		}
		if text := strings.TrimSpace(string(f.text)); text != "" {
			return Choice{Text: text}, true
		}
		f.move(1)
	case KeyDown, KeyTab:
		f.move(1)
	case KeyUp, KeyTabBack:
		f.move(-1)
	case KeyLeft:
		f.cursor = max(0, f.cursor-1)
	case KeyRight:
		f.cursor = min(len(f.text), f.cursor+1)
	case KeyHome:
		f.cursor = 0
	case KeyEnd:
		f.cursor = len(f.text)
	case KeyErase:
		f.erase(max(0, f.cursor-1), f.cursor)
	case KeyEraseNext:
		f.erase(f.cursor, min(len(f.text), f.cursor+1))
	case KeyEraseAll:
		f.erase(0, f.cursor)
	case KeyEraseWord:
		start := f.cursor
		for start > 0 && unicode.IsSpace(f.text[start-1]) {
			start--
		}
		for start > 0 && !unicode.IsSpace(f.text[start-1]) {
			start--
		}
		f.erase(start, f.cursor)
	}
	return Choice{}, false
}

func (f *form) insert(text []rune) {
	if len(f.text)+len(text) > maxPaste {
		return
	}
	f.selected = -1
	f.text = slices.Insert(f.text, f.cursor, text...)
	f.cursor += len(text)
}

func (f *form) erase(from, to int) {
	f.selected = -1
	f.text, f.cursor = slices.Delete(f.text, from, to), from
}

func (f *form) move(by int) {
	f.menu = true
	f.selected = max(-1, min(len(f.Menu)-1, f.selected+by))
}

// gaze makes the eyes follow what the user does.
func (f *form) gaze() gaze {
	if f.selected >= 0 {
		return gaze{x: 1, y: 2}
	}
	_, column := f.input()
	return gaze{x: min(2, column/13), y: 2}
}

// menuRows are the rows of the menu and the empty one below it.
func (f *form) menuRows() int { return len(f.Menu) + 1 }

// inputRows are the line for the text, the rules around it, the hint and the empty first row.
const inputRows = 5

// logoRows are the name, the line about the project and the empty ones around that.
func (f *form) logoRows() int { return len(letters)/2 + 3 }

// showsLogo reports whether there is room for the big name. The menu is more important, if
// the user opened it.
func (f *form) showsLogo() bool {
	needed := inputRows + f.logoRows()
	if f.menu {
		needed += f.menuRows()
	}
	return f.columns > logoWidth && f.rows > needed
}

func (f *form) showsMenu() bool {
	needed := inputRows + f.menuRows() + 2
	if f.small {
		return f.menu && f.rows >= needed-2
	}
	if !f.menu && f.columns > logoWidth && f.rows > inputRows+f.logoRows() {
		needed = inputRows + f.logoRows() + f.menuRows() + 1
	}
	return f.rows >= needed
}

// input returns the text as it fits in one row, and the column of the cursor in it.
func (f *form) input() (string, int) {
	room := f.width() - width(prompt) - 1
	show := func(r rune) string {
		if r == '\n' {
			return "¶ "
		}
		return clean(string(r))
	}
	first, column := f.cursor, 0 // start at the cursor, and go left as far as there is room
	for first > 0 && column+width(show(f.text[first-1])) <= room {
		first--
		column += width(show(f.text[first]))
	}
	var b strings.Builder
	used := 0
	for _, r := range f.text[first:] {
		part := show(r)
		if used += width(part); used > room {
			break
		}
		b.WriteString(part)
	}
	return b.String(), column
}

func (f *form) width() int { return max(10, min(maxStart, f.columns-2*len(startMargin))) }

// top are the rows that stay when the user chose something.
func (f *form) top() (rows []string, widths []int) {
	add := func(row string, width int) { rows, widths = append(rows, row), append(widths, width) }
	add("", 0)
	if f.small {
		return rows, widths
	}
	about := line{{startMargin, plain}}
	if f.showsLogo() {
		for _, row := range logo(f.look, f.color) {
			add(row, logoWidth)
		}
		add("", 0)
	} else {
		about = append(about, span{"Oopsdex ", strong})
	}
	version, _, _ := strings.Cut(f.Version, "-") // without the details of a version between two releases
	about = append(about, span{version + "  ", faint}, span{f.Folder, strong})
	if f.uses != "" {
		about = append(about, span{"  " + f.uses, faint})
	}
	about = about.cut(f.columns - 1)
	add(about.encode(f.color), about.width())
	add("", 0)
	return rows, widths
}

// draw puts the screen where the last one was.
func (f *form) draw(w io.Writer) error {
	rows, widths := f.top()
	add := func(l line) {
		l = append(line{{startMargin, plain}}, l...).cut(f.columns - 1)
		rows, widths = append(rows, l.encode(f.color)), append(widths, l.width())
	}
	rule := line{{strings.Repeat("─", f.width()), faint}}
	text, column := f.input()
	add(rule)
	inputRow := len(rows)
	if len(f.text) == 0 {
		add(line{{prompt, accent}, {"Paste an error, or search with a few words", faint}})
	} else {
		add(line{{prompt, accent}, {text, plain}})
	}
	add(rule)
	if f.showsMenu() {
		longest := 0
		for _, item := range f.Menu {
			longest = max(longest, width(item.Title))
		}
		for i, item := range f.Menu {
			st, command := plain, faint
			if i == f.selected {
				st, command = accent, code
			}
			add(line{{mark(i == f.selected) + " ", accent}, {item.Title + strings.Repeat(" ", longest-width(item.Title)+3), st},
				{"oopsdex " + strings.Join(item.Args, " "), command}})
		}
		add(nil)
	}
	add(line{{f.hint(), faint}})

	var b strings.Builder
	b.WriteString("\x1b[?25l" + f.back())
	for i, row := range rows {
		if i > 0 {
			b.WriteString("\r\n")
		}
		b.WriteString(row + "\x1b[K")
	}
	b.WriteString("\x1b[J")
	if up := len(rows) - 1 - inputRow; up > 0 {
		fmt.Fprintf(&b, "\x1b[%dA", up)
	}
	fmt.Fprintf(&b, "\r\x1b[%dC", len(startMargin)+width(prompt)+column)
	if f.selected < 0 {
		b.WriteString("\x1b[?25h")
	}
	f.drawn, f.cursorRow = widths, inputRow
	_, err := io.WriteString(w, b.String())
	return err
}

// back moves the cursor to the first row that was drawn.
func (f *form) back() string {
	if up := f.cursorRow; up > 0 {
		return fmt.Sprintf("\x1b[%dA\r", up)
	}
	return "\r"
}

// resize is called when the window has another size. Most terminals then continue a row
// that is too long on the next one, so there are more rows to go back.
func (f *form) resize(columns, rows int) {
	f.columns, f.rows = columns, rows
	more := 0
	for _, w := range f.drawn[:min(f.cursorRow, len(f.drawn))] {
		more += max(0, w-1) / max(1, columns)
	}
	f.cursorRow += more
}

// hint says what the keys do right now.
func (f *form) hint() string {
	switch lines := strings.Count(strings.TrimSpace(string(f.text)), "\n") + 1; {
	case f.selected >= 0 && f.showsMenu():
		return f.Menu[f.selected].About
	case f.selected >= 0:
		return "oopsdex " + strings.Join(f.Menu[f.selected].Args, " ") + ": " + f.Menu[f.selected].About
	case lines > 1:
		return fmt.Sprintf("Enter explains these %d lines, Esc clears them", lines)
	case len(f.text) > 0:
		return "Enter explains it, Esc clears it"
	}
	return "↓ for the menu, Esc to leave"
}

// leave takes the input away, so only the name and what the user chose stay.
func (f *form) leave(w io.Writer, title string) error {
	f.look = gaze{x: 1, y: 2}
	rows, _ := f.top()
	var b strings.Builder
	b.WriteString(f.back())
	for _, row := range rows {
		b.WriteString(row + "\x1b[K\r\n")
	}
	b.WriteString("\x1b[J")
	if title != "" {
		l := line{{startMargin, plain}, {prompt, accent}, {title, strong}}
		b.WriteString(l.cut(f.columns-1).encode(f.color) + "\r\n\r\n")
	}
	_, err := io.WriteString(w, b.String())
	return err
}
