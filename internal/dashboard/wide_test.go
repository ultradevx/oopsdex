package dashboard

import (
	"encoding/base64"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ultradevx/oopsdex/internal/clipboard"
	"github.com/ultradevx/oopsdex/internal/requests"
)

// helped is a screen on a computer with an editor and a clipboard.
func helped(t *testing.T, columns, rows int) *Screen {
	s := open(t, columns, rows, shop)
	s.data.at = time.Date(2026, 5, 6, 14, 2, 0, 0, time.Local)
	s.editor, s.copies = "VS Code", true
	return s
}

func mustNotHave(t *testing.T, s *Screen, texts ...string) {
	t.Helper()
	got := text(t, s)
	for _, w := range texts {
		if strings.Contains(got, w) {
			t.Errorf("the screen has %q:\n%s", w, got)
		}
	}
}

// A wide window has the menu, the list and the answer, and nobody has to press a key for it.
func TestThreeShapes(t *testing.T) {
	s := helped(t, 120, 34)
	wantText(t, s, "│ Errors  the newest first", "▌Errors         3  │", " Security       2  │", "▌● ", "2 logs read", "at 14:02",
		"storage/logs/laravel.log:4", "Cause", "Fix", "on 1 line", "on 2 lines", "→ answer", "Enter open in VS Code", "c copy the fix", "/ search", "┬", "┴")
	mustNotHave(t, s, "1 Errors", "read at")

	// The same with the menu as one line above.
	s.Resize(80, 24)
	wantText(t, s, "Oopsdex  shop", "read at 14:02", "1 Errors (3)", "2 Security (2)", "▌● ", "Cause", "│", "┬", "↓ more", "q quit")
	mustNotHave(t, s, "Errors  the newest first")

	// Only the list, and Enter opens the answer.
	s.Resize(60, 20)
	wantText(t, s, "1 Errors (3)", "▌● ", "Enter open", "q quit")
	mustNotHave(t, s, "Cause", "│", "VS Code")
	if s.Press(KeyEnter) != Nothing {
		t.Error("in a small window, the first Enter shows the answer")
	}
	wantText(t, s, "Cause", "Esc back", "Enter open in VS Code")
	if s.Press(KeyEnter) != OpenFile {
		t.Error("in the answer, Enter opens the file")
	}
	s.Resize(40, 10)
	wantText(t, s, "●", "Esc back", "q quit")
	press(s, KeyBack)
	wantText(t, s, "▌● ")
}

func TestColumnsAndKeys(t *testing.T) {
	s := helped(t, 120, 24)
	press(s, KeyDown)
	wantText(t, s, "storage/logs/laravel.log:3  on 2 lines\n") // the last one of them
	press(s, KeyRight)
	wantText(t, s, "↑↓ scroll", "← back")
	before := text(t, s)
	press(s, KeyDown, KeyDown)
	if text(t, s) == before {
		t.Error("the answer doesn't scroll")
	}
	press(s, KeyLeft)
	wantText(t, s, "↑↓ choose", "→ answer")
	press(s, KeyDown, KeyUp)
	wantText(t, s, "storage/logs/laravel.log:3  on 2 lines\n") // another answer begins at its top

	press(s, KeyLeft)
	wantText(t, s, "→ to the list")
	press(s, KeyDown)
	wantText(t, s, "▌Security", "possible problems", "view.blade.php:1", "Risk")
	press(s, KeyDown)
	wantText(t, s, "▌Requests", "oopsdex dashboard --app 8000")
	press(s, KeyUp, KeyEnter, KeyDown)
	wantText(t, s, "▌● A variable is put", "app/a.php:2")

	// In a medium window there is no menu to go to, but the keys of today work.
	s.Resize(90, 24)
	press(s, KeyLeft, KeyFirstTab, KeyTab, KeyTabBack)
	wantText(t, s, "1 Errors (3)", "Cause")
}

func TestActions(t *testing.T) {
	s := helped(t, 120, 30)
	press(s, KeySecondTab, KeyDown)
	if s.Press(KeyEnter) != OpenFile {
		t.Error("Enter opens the file")
	}
	it, _ := s.chosen()
	if it.at != (target{"app/a.php", 2}) {
		t.Errorf("got %+v", it.at)
	}
	if s.Press(KeyCopy) != CopyFix || !strings.Contains(it.fix, "1. ") || strings.Contains(it.fix, "Fixed it on") {
		t.Errorf("c copies the fix of the handbook, got %q", it.fix)
	}
	s.Say("Copied the\x1b[2J fix.")
	wantText(t, s, "Copied the?[2J fix.")
	press(s, KeyUp)
	mustNotHave(t, s, "Copied the")

	// Without an editor, Enter goes to the answer. Nobody sees a key that does nothing.
	s.editor, s.copies = "", false
	mustNotHave(t, s, "VS Code", "copy the fix")
	if s.Press(KeyCopy) != Nothing || s.Press(KeyEnter) != Nothing {
		t.Error("there is no editor and no clipboard")
	}
	wantText(t, s, "← back")

	// A workspace would open with the settings of its author. And a request has no file and no fix.
	s.editor, s.copies = "VS Code", true
	s.data.Security.items[0].at.file = "shop.code-workspace"
	s.version++
	press(s, KeyBack, KeyHome)
	mustNotHave(t, s, "VS Code")
	s.ShowRequests(Tab{items: []item{requestItem(login)}})
	press(s, KeyThirdTab)
	mustNotHave(t, s, "VS Code", "copy the fix", "read again")
	wantText(t, s, "▌Requests       1", "1 failed", "POST", "email = ali@example.com")
}

func TestSearch(t *testing.T) {
	for _, columns := range []int{120, 80, 60} {
		s := helped(t, columns, 24)
		press(s, KeySearch)
		s.Type("NPM pack")
		wantText(t, s, "/ NPM pack_", "1 of 3", "▌● npm packages", "Esc show all")
		mustNotHave(t, s, "A named route")
		press(s, KeyErase, KeyEraseWord)
		wantText(t, s, "/ NPM _")
		press(s, KeyEnter, KeyReload) // the letters are keys again, and the search stays
		s.Show(readProject(t, shop))
		wantText(t, s, "/ NPM", "1 of 3", "▌● npm packages")
		press(s, KeyTab)
		mustNotHave(t, s, "/ NPM")
		press(s, KeyTabBack, KeyBack)
		mustNotHave(t, s, "/ NPM", "1 of 3")
		press(s, KeySearch)
		s.Type("no such thing\x1b[2J")
		wantText(t, s, "0 of 3", "Nothing found")
		press(s, KeyDown, KeyEnter, KeyEnter, KeyCopy, KeyRight)
		wantText(t, s, "Nothing found", "Esc show all")
		press(s, KeyBack)
		wantText(t, s, "▌● ")
	}
	s := open(t, 120, 24, nil)
	press(s, KeySearch)
	if s.Typing() {
		t.Error("there is nothing to search")
	}
}

// Bold, faint and reverse aren't colors. And the marks say everything without them too.
func TestWideWithoutColors(t *testing.T) {
	s := helped(t, 120, 30)
	s.color = false
	for _, keys := range [][]Key{nil, {KeyLeft}, {KeyRight, KeyRight}} {
		press(s, keys...)
		got := encode(s.Draw(), false)
		for _, color := range []string{"31", "32", "33", "36"} {
			if strings.Contains(got, ";"+color+"m") || strings.Contains(got, "["+color+"m") {
				t.Errorf("a color was used: %q", got)
			}
		}
		if !strings.Contains(got, "\x1b[1;7m 3 ") {
			t.Errorf("the chosen list has no mark: %q", got)
		}
	}
}

func TestOutsideTextIsSafeInPanes(t *testing.T) {
	const evil = "a\x1b]0;title\a\x1b[2J\u009b31m\r\b\u202egnp.exe\x7f"
	blocks := []block{{heading, evil}, {paragraphs, evil}, {literal, evil}, {source, evil}, {place, evil}, {remark, evil}}
	s := NewScreen(120, 30, true)
	s.editor = "VS Code"
	s.Show(Data{Name: evil, Frameworks: []string{"PHP"}, root: "/x", Errors: Tab{items: []item{{id: "x", title: evil, facts: []string{evil}, file: evil, detail: blocks, at: target{evil, 3}}}, notes: blocks}})
	for _, keys := range [][]Key{nil, {KeyRight}, {KeyLeft}, {KeySearch}} {
		press(s, keys...)
		if s.Typing() {
			s.Type(evil)
		}
		for _, l := range s.Draw() {
			if l.String() != clean(l.String()) || strings.ContainsAny(l.encode(false), "\a\r\b\u009b\u202e\x7f\n") {
				t.Errorf("this reaches the terminal: %q", l)
			}
		}
	}
}

func TestHelper(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a b.js"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	var opened string
	var line int
	h := helper{editor: "VS Code", open: func(file string, l int) error { opened, line = file, l; return nil }}
	if says := h.openFile(root, target{"a b.js", 7}); says != "" || opened != filepath.Join(root, "a b.js") || line != 7 {
		t.Errorf("got %q, %q, %d", says, opened, line)
	}
	opened = ""
	if says := h.openFile(root, target{"gone.js", 7}); !strings.Contains(says, "isn't there any more") || opened != "" {
		t.Errorf("got %q, %q", says, opened)
	}
	h.open = func(string, int) error { return errors.New("exit status 3") }
	if says := h.openFile(root, target{"a b.js", 0}); !strings.Contains(says, "Couldn't open VS Code: exit status 3") {
		t.Errorf("got %q", says)
	}

	// It only says "Copied" if that is certain.
	var copied string
	h.copy = func(text string) error { copied = text; return nil }
	if says, ask := h.copyText("fix", "1. Größer"); says != "Copied the fix." || ask != "" || copied != "1. Größer" {
		t.Errorf("got %q, %q, %q", says, ask, copied)
	}
	h.copy = func(string) error { return errors.New("busy") }
	if says, ask := h.copyText("fix", "x"); !strings.Contains(says, "Couldn't copy the fix: busy") || ask != "" {
		t.Errorf("got %q, %q", says, ask)
	}
	h.copy = func(string) error { return clipboard.ErrNoTool }
	says, ask := h.copyText("fix", "1. Größer\x1b\a")
	if want := "\x1b]52;c;" + base64.StdEncoding.EncodeToString([]byte("1. Größer\x1b\a")) + "\a"; ask != want || strings.Contains(says, "Copied") {
		t.Errorf("got %q, %q", says, ask)
	}

	for _, tt := range []struct {
		system, env string
		want        bool
	}{{"darwin", "", true}, {"darwin", "SSH_TTY", false}, {"windows", "", true}, {"windows", "SSH_CONNECTION", false}, {"linux", "", false}, {"linux", "DISPLAY", true}, {"linux", "WAYLAND_DISPLAY", true}} {
		if got := hasWindows(tt.system, func(name string) string { return map[string]string{tt.env: "x"}[name] }); got != tt.want {
			t.Errorf("%s with %q: got %v", tt.system, tt.env, got)
		}
	}
}

// The keys arrive in pieces that have nothing to do with their meaning.
func TestRunSearchesOpensAndCopies(t *testing.T) {
	m := newMemory()
	m.columns.Store(120)
	opened := make(chan string, 1)
	m.help = helper{editor: "VS Code", copy: func(string) error { return clipboard.ErrNoTool },
		open: func(file string, line int) error { opened <- file; return errors.New("exit status 3") }}
	data := readProject(t, shop)
	done := make(chan error)
	go func() { done <- m.run(func() Data { return data }, nil, nil, true) }()
	m.waitFor(t, "npm packages")
	io.WriteString(m.keys, "/npm q\x7f\x7f\r\r") // here, q is text
	if file := <-opened; file != filepath.Join(data.root, "npm-debug.log") {
		t.Errorf("opened %q", file)
	}
	m.waitFor(t, "Couldn't open VS Code")
	io.WriteString(m.keys, "c")
	m.waitFor(t, "\x1b]52;c;")
	m.waitFor(t, "Asked your terminal")
	io.WriteString(m.keys, "\x1b")
	time.Sleep(2 * escWait)
	io.WriteString(m.keys, "q")
	if err := <-done; err != nil {
		t.Error(err)
	}
	m.checkRestored(t)
}

// A long answer is laid out for every picture, so that must be quick.
func BenchmarkLongAnswer(b *testing.B) {
	e := login
	e.Response = requests.Message{Body: strings.Repeat("  \"name\": \"value of something\",\n", 4000)}
	s := NewScreen(120, 34, true)
	s.ShowRequests(Tab{items: []item{requestItem(e)}})
	s.Press(KeyThirdTab)
	for b.Loop() {
		s.Draw()
	}
}

func TestSplitKeepsItsWidth(t *testing.T) {
	rows := split(3, pane{width: 5, lines: []line{{{"支付网关", plain}}, {{"ab", plain}}}}, pane{width: 4, lines: []line{nil, {{"12345", plain}}}, top: 1, note: " long note "})
	want := []string{" 支付… │ 123… ", " ab    │      ", "       │      "}
	for i, r := range rows {
		if r.String() != want[i] || r.width() != 14 {
			t.Errorf("row %d: got %q, %d columns", i, r, r.width())
		}
	}
	if got := splitRule("┴", true, pane{width: 9, note: " end "}, pane{width: 2, note: " ↓ more "}).String(); got != "──── end ──┴────" {
		t.Errorf("got %q", got)
	}
}
