package dashboard

import (
	"io"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

var terminalCodes = regexp.MustCompile("\x1b\\[[?0-9;]*[A-Za-z]")

func testStart() *Start {
	return &Start{Version: "v1.2.3", Folder: "shop", Menu: []MenuItem{
		{Title: "Check my code", About: "Finds problems", Args: []string{"check"}},
		{Title: "See all commands", About: "Everything", Args: []string{"help"}},
	}}
}

// ask types into the start screen, one string after the other, and returns the choice.
func ask(t *testing.T, s *Start, typed ...string) (Choice, *memory) {
	t.Helper()
	m := newMemory()
	type answer struct {
		choice Choice
		err    error
	}
	done := make(chan answer, 1)
	go func() {
		choice, err := s.ask(m.terminal, make(chan os.Signal), true)
		done <- answer{choice, err}
	}()
	go func() {
		for _, text := range typed {
			io.WriteString(m.keys, text)
		}
	}()
	select {
	case a := <-done:
		if a.err != nil {
			t.Fatal(a.err)
		}
		if m.restored.Load() != 1 {
			t.Errorf("the terminal was restored %d times", m.restored.Load())
		}
		return a.choice, m
	case <-time.After(5 * time.Second):
		t.Fatal("the start screen didn't close")
	}
	return Choice{}, nil
}

func TestStart(t *testing.T) {
	const down, up = "\x1b[B", "\x1b[A"
	for name, test := range map[string]struct {
		typed []string
		want  Choice
	}{
		"menu":                 {[]string{down, "\r"}, Choice{Args: []string{"check"}}},
		"last item":            {[]string{down, down, down, "\r"}, Choice{Args: []string{"help"}}},
		"Enter without text":   {[]string{"\r", "\r"}, Choice{Args: []string{"check"}}},
		"text":                 {[]string{"npm", " ERR!", "\r"}, Choice{Text: "npm ERR!"}},
		"text after the menu":  {[]string{down, "a", "\r"}, Choice{Text: "a"}},
		"back from the menu":   {[]string{"a", down, up, "b", "\r"}, Choice{Text: "ab"}},
		"erase":                {[]string{"abc", "\x7f", "\x1b[D", "\x7f", "\r"}, Choice{Text: "b"}},
		"erase a word":         {[]string{"one two ", "\x17", "\r"}, Choice{Text: "one"}},
		"pasted lines":         {[]string{"\x1b[200~first\r\nsecond\rthird\n\x1b[201~", "\r"}, Choice{Text: "first\nsecond\nthird"}},
		"paste in two parts":   {[]string{"\x1b[200~fir", "st\n2\x1b[2", "01~", "\r"}, Choice{Text: "first\n2"}},
		"paste without marks":  {[]string{"first\r\nsecond\r\n", "\r"}, Choice{Text: "first\nsecond"}},
		"codes in a paste":     {[]string{"\x1b[200~\x1b[31mred\x07\x1b[201~", "\r"}, Choice{Text: "[31mred"}},
		"Esc clears, then end": {[]string{"abc", "\x1b", "\x1b"}, Choice{}},
		"Ctrl+V":               {[]string{"a", "\x16", "\r"}, Choice{Text: "afirst\nsecond"}},
		"Ctrl+C":               {[]string{"abc", "\x03"}, Choice{}},
	} {
		t.Run(name, func(t *testing.T) {
			if strings.HasPrefix(name, "Esc") {
				// Two Esc in one read are two keys, but these are two moments.
				m := newMemory()
				done := make(chan Choice, 1)
				go func() {
					choice, _ := testStart().ask(m.terminal, make(chan os.Signal), true)
					done <- choice
				}()
				for _, text := range test.typed {
					io.WriteString(m.keys, text)
					time.Sleep(2 * escWait)
				}
				if got := <-done; !reflect.DeepEqual(got, test.want) {
					t.Errorf("got %+v", got)
				}
				return
			}
			if got, _ := ask(t, testStart(), test.typed...); !reflect.DeepEqual(got, test.want) {
				t.Errorf("got %+v, want %+v", got, test.want)
			}
		})
	}
}

// The name is only shown once, and what the user chose stays above the result.
func TestStartAgain(t *testing.T) {
	s := testStart()
	s.Uses = func() string { return "Laravel" }
	_, first := ask(t, s, "\x1b[B", "\r")
	text := terminalCodes.ReplaceAllString(first.String(), "")
	for _, want := range []string{"v1.2.3  shop", "Paste an error", "Finds problems", "› oopsdex check\r\n"} {
		if !strings.Contains(text, want) {
			t.Errorf("%q is missing", want)
		}
	}
	_, second := ask(t, s, "x\ty", "\r")
	if text := second.String(); strings.Contains(text, "v1.2.3") || strings.ContainsAny(text, "▀▄") {
		t.Error("the name was shown again")
	}
}

// After the dashboard and the start screen closed, nothing may read the keyboard anymore:
// else the next command loses what the user types first.
func TestKeysAfterClosing(t *testing.T) {
	check := func(name string, m *memory) {
		t.Helper()
		go io.WriteString(m.keys, "next")
		got := make(chan string, 1)
		go func() {
			buf := make([]byte, 10)
			n, _ := m.terminal.keys.Read(buf)
			got <- string(buf[:n])
		}()
		select {
		case text := <-got:
			if text != "next" {
				t.Errorf("%s: got %q", name, text)
			}
		case <-time.After(time.Second):
			t.Errorf("%s took the next key", name)
		}
	}
	_, m := ask(t, testStart(), "\x1b[B", "\r")
	check("the start screen", m)

	m = newMemory()
	go io.WriteString(m.keys, "q")
	if err := m.terminal.run(func() Data { return Data{} }, nil, make(chan os.Signal), true); err != nil {
		t.Fatal(err)
	}
	check("the dashboard", m)
}

func TestStartFits(t *testing.T) {
	for _, columns := range []int{20, 40, 48, 60, 77, 78, 80, 200} {
		for _, rows := range []int{5, 10, 12, 14, 16, 18, 20, 22, 24, 40} {
			s := testStart()
			s.uses = strings.Repeat("Laravel, ", 12)
			for _, menu := range []bool{false, true} {
				f := &form{Start: s, columns: columns, rows: rows, color: true, selected: -1}
				f.insert([]rune(strings.Repeat("データベース error\n", 20)))
				f.menu = menu
				var out strings.Builder
				if err := f.draw(&out); err != nil {
					t.Fatal(err)
				}
				drawn := strings.Split(terminalCodes.ReplaceAllString(out.String(), ""), "\r\n")
				if len(drawn) > max(rows, 7) {
					t.Errorf("%dx%d: %d rows", columns, rows, len(drawn))
				}
				for i, row := range drawn {
					if w := width(strings.Trim(row, "\r")); w > columns {
						t.Errorf("%dx%d: row %d is %d wide", columns, rows, i, w)
					}
				}
			}
		}
	}
}

func TestLogo(t *testing.T) {
	for _, color := range []bool{true, false} {
		for x := range 3 {
			for y := range 3 {
				for _, closed := range []bool{true, false} {
					rows := logo(gaze{x, y, closed}, color)
					if len(rows) != 5 {
						t.Fatalf("got %d rows", len(rows))
					}
					for _, row := range rows {
						if w := width(terminalCodes.ReplaceAllString(row, "")); w > logoWidth {
							t.Errorf("a row is %d wide", w)
						}
					}
				}
			}
		}
	}
	if slices.Equal(logo(gaze{x: 0}, true), logo(gaze{x: 2}, true)) {
		t.Error("the eyes don't move")
	}
}

// The gap that some terminals leave between two rows must have the color of the pixel next to it.
func TestPixels(t *testing.T) {
	red, white := pixel{"91", "101"}, pixel{"97", "107"}
	for _, tt := range []struct {
		top, bottom  pixel
		above, below string // what we want with the gap there
	}{
		{pixel{}, pixel{}, " ", " "},
		{red, red, "\x1b[91;7m \x1b[0m", "\x1b[91;7m \x1b[0m"},
		{red, white, "\x1b[97;101m▄\x1b[0m", "\x1b[91;107m▀\x1b[0m"},
		{red, pixel{}, "\x1b[91;7m▄\x1b[0m", "\x1b[91m▀\x1b[0m"},
		{pixel{}, red, "\x1b[91m▄\x1b[0m", "\x1b[91;7m▀\x1b[0m"},
	} {
		if got := pixels(tt.top, tt.bottom, true); got != tt.above {
			t.Errorf("gap above, %v on %v: got %q, want %q", tt.top, tt.bottom, got, tt.above)
		}
		if got := pixels(tt.top, tt.bottom, false); got != tt.below {
			t.Errorf("gap below, %v on %v: got %q, want %q", tt.top, tt.bottom, got, tt.below)
		}
	}
}

func TestPainter(t *testing.T) {
	const text = "❌ A title\n   (line 1)\n\n" +
		"✗ Code       3 problems\n             → oopsdex check\n! Logs  x\n– Packages\n   app/User.php:12\n     https://example.com/a\n" +
		"  oopsdex list   all\n     8  A problem\nFix them: oopsdex check --fix\n     high    bad\nno end"
	var out strings.Builder
	p := &painter{out: &out, columns: 60, color: true}
	for part := range slices.Chunk([]byte(text), 7) {
		if n, err := p.Write(part); n != len(part) || err != nil {
			t.Fatal(n, err)
		}
	}
	p.flush()
	if got := terminalCodes.ReplaceAllString(out.String(), ""); got != text {
		t.Errorf("the text changed: %q", got)
	}
	for _, want := range []string{
		"\x1b[1m❌ A title\x1b[0m\n", "\x1b[31m✗\x1b[0m Code", "\x1b[36moopsdex check\x1b[0m", "\x1b[33m!\x1b[0m", "\x1b[36mapp/User.php:12\x1b[0m",
		"\x1b[1m     8\x1b[0m  A", "them: \x1b[36moopsdex check --fix\x1b[0m", "\x1b[31mhigh\x1b[0m",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("%q is missing in %q", want, out.String())
		}
	}
	if out, done := Colors(io.Discard); out != io.Discard {
		t.Error("colors without a terminal")
	} else {
		done()
	}
}

func TestParts(t *testing.T) {
	print := func(w io.Writer) {
		Heading(w, "Fix")
		Quote(w, "  ", "db.query(`SELECT 1`)")
		Rule(w)
	}
	var plainText, colored strings.Builder
	print(&plainText)
	if want := "   Fix:\n  db.query(`SELECT 1`)\n"; plainText.String() != want {
		t.Errorf("without a terminal: got %q", plainText.String())
	}
	if Markdown(&plainText, "text") {
		t.Error("Markdown was laid out without a terminal")
	}

	p := &painter{out: &colored, columns: 60, color: true}
	print(p)
	if !strings.HasPrefix(colored.String(), "   \x1b[1;32mFix\x1b[0m\n  db.query(`SELECT 1`)\n") {
		t.Errorf("somebody's code changed: %q", colored.String())
	}
	colored.Reset()
	Markdown(p, "1. Run `npm ci`, which\n   is quick.\n2. Try it again, and then wait until all of it is done and ready for you:\n   ```sh\n   echo `date`\n   ```\n")
	got := terminalCodes.ReplaceAllString(colored.String(), "")
	if want := "   1. Run npm ci, which is quick.\n\n   2. Try it again, and then wait until all of it is done\n      and ready for you:\n      echo `date`\n"; !strings.HasPrefix(got, want) {
		t.Errorf("got %q", got)
	}
	colored.Reset()
	Markdown(p, "1. Create the tables: `php artisan migrate`\n   Don't lose your data.")
	if got := terminalCodes.ReplaceAllString(colored.String(), ""); got != "   1. Create the tables: php artisan migrate\n      Don't lose your data.\n" {
		t.Errorf("a sentence after a command: got %q", got)
	}
	colored.Reset()
	Quote(p, "  ", strings.Repeat("word ", 20))
	Links(p, []string{"https://example.com/" + strings.Repeat("a", 70), "https://example.com/b"})
	rows := strings.Split(terminalCodes.ReplaceAllString(colored.String(), ""), "\n")
	if len(rows) != 5 || !strings.HasPrefix(rows[1], "  word") || rows[3] != "   https://example.com/b" {
		t.Errorf("got %q", rows)
	}
}

// NO_COLOR turns off the colors, and not the layout.
func TestLayoutWithoutColors(t *testing.T) {
	print := func(color bool) string {
		var out strings.Builder
		p := &painter{out: &out, columns: 60, color: color}
		io.WriteString(p, "❌ A title\n✗ Code       3 problems\n             → oopsdex check\n   app/User.php:12\n     high    bad\n")
		for _, name := range []string{"Cause", "Risk", "Fix", "More"} {
			Heading(p, name)
		}
		Markdown(p, "1. Try `npm ci` again, and then wait until all of it is done and ready for you.")
		Command(p, "npm ci")
		Links(p, []string{"https://example.com/a"})
		Quote(p, "  ", strings.Repeat("word ", 20))
		Rule(p)
		p.flush()
		return out.String()
	}
	colored, plain := print(true), print(false)
	// Without a color, code keeps its `backticks`.
	if a, b := terminalCodes.ReplaceAllString(colored, ""), terminalCodes.ReplaceAllString(plain, ""); a != strings.ReplaceAll(b, "`", "") {
		t.Errorf("the layout should be the same:\n%q\n%q", a, b)
	}
	if !strings.Contains(terminalCodes.ReplaceAllString(plain, ""), "\n      ") {
		t.Errorf("a long line should go on below its start: %q", plain)
	}
	if color := regexp.MustCompile("\x1b\\[[0-9;]*[34][0-9]").FindString(plain); color != "" || !strings.Contains(plain, "\x1b[1mFix\x1b[0m") {
		t.Errorf("only bold and faint text is left without colors, got %q in %q", color, plain)
	}
}
