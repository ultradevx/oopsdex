package dashboard

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func testProblems() []Problem {
	problem := func(title, fix string, places ...Spot) Problem {
		return Problem{Title: title, Fix: fix, Places: places, Print: func(w io.Writer, place int) {
			Title(w, Bad, title)
			Note(w, "Possible problem")
			fmt.Fprintln(w)
			at := places[place]
			Place(w, fmt.Sprintf("%s:%d", at.File, at.Line))
			Code(w, []CodeLine{{Number: at.Line, Text: "query(" + fix + ")", Main: true}})
			Quote(w, "  ", "Fix it: fine()")
			fmt.Fprintln(w)
			Part(w, "Risk", strings.Repeat("They can read it. ", 12))
			LinkPart(w, "More", []string{"https://example.com/" + strings.Repeat("long", 20)})
		}}
	}
	return []Problem{
		problem("A variable is in a query", "1. Use a placeholder", Spot{"src/a.js", 5}, Spot{"src/b.js", 9}, Spot{"lib/c.js", 1}),
		problem("The certificate isn't checked", "1. Check it", Spot{"src/pay.js", 2}),
		problem("A password is in the code", "", Spot{"src/db.js", 3}),
	}
}

func look(t *testing.T, columns, rows int) *Screen {
	t.Helper()
	s := newLook(columns, rows, true, t.TempDir(), testProblems())
	s.editor, s.copies = "VS Code", true
	return s
}

func TestLookShapes(t *testing.T) {
	s := look(t, 120, 30)
	wantText(t, s, "3 possible problems", "▌● A variable is in a query", "1 of 3 places · src/a.js:5", "● The certificate", "src/pay.js:2", "│ ● A variable is in a query",
		"► 5 │ query(1. Use a placeholder)", "Fix it: fine()", "Risk   They", "More   https://example.com/", "Enter open in VS Code", "c copy the fix", "n p next place", "h leave out", "/ search", "q quit", "┬", "┴")
	mustNotHave(t, s, "Oopsdex  ", "1 Errors", "Requests", "Tab switch", "read again", "Reading")
	s.Resize(80, 24)
	wantText(t, s, "3 possible problems", "│ ● A variable", "│   Risk\n", "q quit")
	s.Resize(50, 20)
	wantText(t, s, "3 possible problems", "Enter open", "q quit")
	mustNotHave(t, s, "Risk", "│")
	press(s, KeyEnter)
	wantText(t, s, "  Risk", "Esc back")
	if s.Press(KeyEnter) != OpenFile {
		t.Error("the second Enter opens the file")
	}
}

// Nothing is wider or longer than the window, and the link goes on below its start.
func TestLookEverySize(t *testing.T) {
	for columns := 30; columns <= 140; columns += 5 {
		for rows := 6; rows <= 40; rows += 3 {
			s := look(t, columns, rows)
			for _, key := range []Key{KeyNone, KeyNextPlace, KeyRight, KeyPageDown, KeyEnd, KeyLeft, KeyBack, KeyLeaveOut, KeyLeaveOut, KeyLeaveOut} {
				if s.Press(key) == Quit { // Esc in the list
					t.Fatalf("%dx%d: it ended", columns, rows)
				}
				lines := s.Draw()
				if len(lines) > rows {
					t.Fatalf("%dx%d: %d rows", columns, rows, len(lines))
				}
				for _, l := range lines {
					if columns >= minColumns && l.width() > columns {
						t.Fatalf("%dx%d: %q is too wide", columns, rows, l)
					}
				}
				if key == KeyLeft {
					s.Press(KeyRight) // so that Esc goes back from the answer
				}
			}
		}
	}
	s := look(t, 100, 24)
	wantText(t, s, "More   https://example.com/long", "│          ")
}

func TestLookKeys(t *testing.T) {
	s := look(t, 120, 30)
	at := func(file string, line int) {
		t.Helper()
		if it, _ := s.chosen(); it.at != (target{file, line}) {
			t.Errorf("got %+v, want %s:%d", it.at, file, line)
		}
	}
	press(s, KeyNextPlace)
	at("src/b.js", 9)
	wantText(t, s, "2 of 3 places · src/b.js:9", "│   src/b.js:9", "► 9 │")
	press(s, KeyNextPlace, KeyNextPlace)
	at("src/a.js", 5)
	press(s, KeyLastPlace)
	at("lib/c.js", 1)
	if s.Press(KeyEnter) != OpenFile || s.Press(KeyCopy) != CopyFix {
		t.Error("Enter opens this place, and c copies the fix")
	}
	press(s, KeyDown)
	at("src/pay.js", 2)
	mustNotHave(t, s, "next place")
	press(s, KeyNextPlace, KeyUp)
	at("src/a.js", 5) // another problem starts at its first place again
	press(s, KeyEnd)
	mustNotHave(t, s, "copy the fix") // this one has none
	if s.Press(KeyCopy) != Nothing {
		t.Error("there is no fix to copy")
	}
	for _, key := range []Key{KeyReload, KeyTab, KeyTabBack, KeyFirstTab, KeyThirdTab} {
		if s.Press(key) != Nothing || s.active != securityPage {
			t.Errorf("the key %d belongs to the dashboard", key)
		}
	}

	// Another place of a problem is found too.
	press(s, KeySearch)
	s.Type("lib/c")
	wantText(t, s, "/ lib/c_", "1 of 3", "▌● A variable")
	press(s, KeyEnter, KeyBack)
	mustNotHave(t, s, "1 of 3\n")
	if s.Press(KeyBack) != Quit {
		t.Error("Esc ends it")
	}
	if s.Press(KeyQuit) != Quit {
		t.Error("q ends it")
	}

	// Without an editor, nobody sees the key, and Enter goes to the answer.
	s = look(t, 120, 30)
	s.editor, s.copies = "", false
	mustNotHave(t, s, "VS Code", "copy the fix")
	if s.Press(KeyEnter) != Nothing {
		t.Error("there is no editor")
	}
	wantText(t, s, "← back", "▌ A variable")
}

func TestLookLeaveOut(t *testing.T) {
	s := look(t, 120, 30)
	press(s, KeyDown, KeyLeaveOut)
	wantText(t, s, "2 possible problems  1 left out", "▌● A password is in", "Left out of this list only. For good: oopsdex:ignore in a comment of its line")
	mustNotHave(t, s, "The certificate")
	press(s, KeyDown)
	mustNotHave(t, s, "Left out of")
	press(s, KeySearch)
	s.Type("variable")
	press(s, KeyEnter, KeyLeaveOut)
	wantText(t, s, "Nothing found")
	press(s, KeyBack)
	wantText(t, s, "▌● A password")
	press(s, KeyRight, KeyLeaveOut)
	wantText(t, s, "Nothing is left in this list", "Oopsdex changed no file", "oopsdex:ignore")
	press(s, KeyLeaveOut, KeyEnter, KeyCopy, KeyNextPlace, KeyDown, KeySearch)
	if s.Press(KeyBack) != Quit {
		t.Error("Esc ends it")
	}

	// In a narrow window, all of it is on two rows.
	s = look(t, 50, 20)
	press(s, KeyLeaveOut)
	wantText(t, s, "Left out of this list only. For good:", "oopsdex:ignore in a comment of its line")
}

func TestLookWithoutColors(t *testing.T) {
	s := newLook(120, 30, false, ".", testProblems())
	got := encode(s.Draw(), false)
	for _, color := range []string{"31", "32", "33", "36"} {
		if strings.Contains(got, ";"+color+"m") || strings.Contains(got, "["+color+"m") {
			t.Errorf("a color was used: %q", got)
		}
	}
	if !strings.Contains(got, "►") || !strings.Contains(got, "▌") {
		t.Errorf("the signs are missing: %q", got)
	}
}

// A file name comes from a project of a stranger.
func TestLookIsSafe(t *testing.T) {
	const evil = "a\x1b]0;title\a\x1b[2J\u202egnp.exe\n"
	list := []Problem{{Title: evil, Places: []Spot{{evil, 1}, {evil, 2}}, Print: func(w io.Writer, place int) {
		Title(w, Bad, evil)
		Place(w, evil)
		Code(w, []CodeLine{{Number: 1, Text: evil, Main: true}})
		io.WriteString(w, evil+evil)
		Quote(w, "", evil)
	}}}
	for _, columns := range []int{120, 50} {
		s := newLook(columns, 30, true, ".", list)
		press(s, KeyEnter)
		for _, l := range s.Draw() {
			if strings.ContainsAny(l.encode(false), "\a\u202e\n\r") || strings.Contains(l.encode(false), "\x1b]") || strings.Contains(l.encode(false), "\x1b[2J") {
				t.Errorf("this reaches the terminal: %q", l.encode(false))
			}
		}
	}
}

func TestLookThroughEnds(t *testing.T) {
	folder := t.TempDir()
	if err := os.MkdirAll(filepath.Join(folder, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "src", "b.js"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for name, tt := range map[string]struct {
		end  func(m *memory, signals chan os.Signal)
		want string
	}{
		"q":         {func(m *memory, _ chan os.Signal) { io.WriteString(m.keys, "q") }, ""},
		"Esc":       {func(m *memory, _ chan os.Signal) { io.WriteString(m.keys, "\x1b") }, ""},
		"Ctrl+C":    {func(m *memory, _ chan os.Signal) { io.WriteString(m.keys, "\x03") }, ""},
		"interrupt": {func(_ *memory, s chan os.Signal) { s <- os.Interrupt }, ""},
		"SIGTERM":   {func(_ *memory, s chan os.Signal) { s <- syscall.SIGTERM }, "stopped from outside"},
		"closed":    {func(m *memory, _ chan os.Signal) { m.keys.Close() }, ""},
	} {
		t.Run(name, func(t *testing.T) {
			m, signals := newMemory(), make(chan os.Signal, 1)
			opened := make(chan string, 1)
			m.help = helper{editor: "VS Code", open: func(file string, line int) error {
				opened <- fmt.Sprint(file, ":", line)
				return nil
			}}
			done := make(chan error, 1)
			go func() { done <- m.lookThrough(folder, testProblems(), signals, true) }()
			m.waitFor(t, "3 possible problems")
			io.WriteString(m.keys, "n\r")
			if got, want := <-opened, filepath.Join(folder, "src", "b.js")+":9"; got != want {
				t.Errorf("it opened %s, want %s", got, want)
			}
			tt.end(m, signals)
			if err := <-done; tt.want == "" && err != nil || tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want)) {
				t.Errorf("got %v, want %q", err, tt.want)
			}
			m.checkRestored(t)
		})
	}
}

func TestLookThroughPanic(t *testing.T) {
	for _, when := range []string{"at the start", "later"} {
		m := newMemory()
		func() {
			defer func() {
				if recover() == nil {
					t.Error("the panic is gone")
				}
			}()
			if when == "later" {
				go io.WriteString(m.keys, "n")
			}
			m.lookThrough(".", []Problem{{Title: "x", Places: []Spot{{"a", 1}, {"a", 2}}, Print: func(_ io.Writer, place int) {
				if when == "at the start" || place == 1 {
					panic("broken")
				}
			}}}, nil, true)
		}()
		if m.restored.Load() != 1 || when == "later" && !strings.HasSuffix(m.String(), leaveScreen) {
			t.Errorf("%s: the terminal wasn't restored (%d times)", when, m.restored.Load())
		}
	}
}

func TestAskForEnter(t *testing.T) {
	for typed, want := range map[string]bool{"\r": true, "\n": true, "q": false, " ": false, "\x1b": false, "\x03": false, "git status\r": false, "\r\r": false} {
		m := newMemory()
		go io.WriteString(m.keys, typed)
		if got := m.askForEnter(nil, 0); got != want || m.restored.Load() != 1 {
			t.Errorf("%q: got %v, restored %d times", typed, got, m.restored.Load())
		}
	}
	m, signals := newMemory(), make(chan os.Signal, 1)
	signals <- os.Interrupt
	if m.askForEnter(signals, 0) || m.restored.Load() != 1 {
		t.Error("a signal ends the question")
	}
	m = newMemory()
	if m.askForEnter(nil, time.Millisecond) || m.restored.Load() != 1 {
		t.Error("the question stays longer than its limit")
	}
	m = newMemory()
	m.keys.CloseWithError(errors.New("no keyboard"))
	if m.askForEnter(nil, 0) {
		t.Error("nobody pressed Enter")
	}
	if AskForEnter(strings.NewReader("\r"), io.Discard, 0) || IsTerminal(strings.NewReader(""), io.Discard) {
		t.Error("this isn't a terminal")
	}
	if err := LookThrough(strings.NewReader("q"), io.Discard, ".", testProblems()); !errors.Is(err, ErrNoTerminal) {
		t.Errorf("got %v", err)
	}
}
