package dashboard

import (
	"io"
	"regexp"
	"strings"
	"testing"
)

// onScreen gives what fn prints into a window, without the colors.
func onScreen(columns int, color bool, fn func(w io.Writer)) (text, codes string) {
	var out strings.Builder
	p := &painter{out: &out, columns: columns, color: color}
	fn(p)
	p.flush()
	return terminalCodes.ReplaceAllString(out.String(), ""), out.String()
}

// allPieces is a result with every piece.
func allPieces(w io.Writer) {
	Title(w, Bad, "A variable is put into an SQL query")
	Note(w, "Possible problem 1 of 2")
	Place(w, "src/a.js:9")
	Code(w, []CodeLine{{Number: 9, Text: "\tquery(a + b)", Main: true, Start: 7, End: 12}, {Number: 10, Text: "\tend()"}})
	Part(w, "Risk", "Somebody can read all of it, and they can change it too.")
	Part(w, "Fix", "1. Run `npm ci`.\n   Then wait.\n2. Ask.")
	LinkPart(w, "More", []string{"https://example.com/a", "https://example.com/b"})
	Hints(w, Hint{"Enter", "look through them"}, Hint{"Q", "close"})
}

func TestPieces(t *testing.T) {
	const wide = `● A variable is put into an SQL query
  Possible problem 1 of 2
  src/a.js:9
  ►  9 │     query(a + b)
       │           ‾‾‾‾‾
    10 │     end()
  Risk   Somebody can read all of it, and they can change it too.
  Fix    1. Run npm ci. Then wait.
         2. Ask.
  More   https://example.com/a
         https://example.com/b
  Enter look through them   Q close
`
	text, codes := onScreen(80, true, allPieces)
	if text != wide {
		t.Errorf("got\n%s\nwant\n%s", text, wide)
	}
	for _, want := range []string{"\x1b[31m● \x1b[0m\x1b[1mA variable", "\x1b[2mPossible", "\x1b[36msrc/a.js:9\x1b[0m", "\x1b[31ma + b\x1b[0m", "\x1b[1;31mRisk\x1b[0m", "\x1b[1;32mFix\x1b[0m", "\x1b[36mnpm ci\x1b[0m"} {
		if !strings.Contains(codes, want) {
			t.Errorf("%q is missing in %q", want, codes)
		}
	}

	// NO_COLOR: signs say the same as the colors, and only bold and faint text is left.
	text, codes = onScreen(80, false, allPieces)
	if want := strings.NewReplacer("‾", "^", "npm ci", "`npm ci`").Replace(wide); text != want {
		t.Errorf("without colors:\n%s\nwant\n%s", text, want)
	}
	if color := regexp.MustCompile("\x1b\\[[0-9;]*[34][0-9]").FindString(codes); color != "" {
		t.Errorf("there is a color: %q", codes)
	}

	// In a pipe there are no codes, and every name has a colon.
	var out strings.Builder
	allPieces(&out)
	const piped = `● A variable is put into an SQL query
  Possible problem 1 of 2
  src/a.js:9
  >  9 |     query(a + b)
       |           ^^^^^
    10 |     end()
  Risk:  Somebody can read all of it, and they can change it too.
  Fix:   1. Run ` + "`npm ci`" + `.
            Then wait.
         2. Ask.
  More:  https://example.com/a
         https://example.com/b
`
	if out.String() != piped {
		t.Errorf("in a pipe:\n%s\nwant\n%s", out.String(), piped)
	}
}

// In a narrow window, the name of a part is above its text, and nothing is wider than the window.
func TestPiecesNarrow(t *testing.T) {
	for columns := 30; columns <= 60; columns++ {
		text, _ := onScreen(columns, true, allPieces)
		for _, l := range strings.Split(text, "\n") {
			if width(l) >= columns && !strings.Contains(l, "https://") {
				t.Errorf("%d columns: %q is too wide", columns, l)
			}
		}
		if (columns < narrow) != strings.Contains(text, "\n  Risk\n    Somebody") {
			t.Errorf("%d columns:\n%s", columns, text)
		}
	}
	if text, _ := onScreen(300, true, func(w io.Writer) { Part(w, "Risk", strings.Repeat("word ", 90)) }); width(strings.Split(text, "\n")[0]) > maxText {
		t.Errorf("the lines are too long to read:\n%s", text)
	}
}

func TestCodeLines(t *testing.T) {
	code := func(l CodeLine) func(io.Writer) { return func(w io.Writer) { Code(w, []CodeLine{l}) } }
	for name, tt := range map[string]struct {
		columns int
		line    CodeLine
		want    string
	}{
		"tabs":                  {80, CodeLine{3, "\t\ta\tb", true, 4, 5}, "  ► 3 │         a b\n      │           ‾\n"},
		"wide characters":       {80, CodeLine{3, `a("支付", b)`, true, 3, 9}, "  ► 3 │ a(\"支付\", b)\n      │    ‾‾‾‾\n"},
		"a long line":           {40, CodeLine{3, "one two three four five six seven eight", true, 4, 7}, "  ► 3 │ one two three four five six\n      │ seven eight\n"},
		"a long one next to it": {40, CodeLine{3, "one two three four five six seven eight", false, 0, 0}, "    3 │ one two three four five six se…\n"},
		"a wrong place":         {80, CodeLine{3, "abc", true, 2, 9}, "  ► 3 │ abc\n"},
		"codes of a terminal":   {80, CodeLine{3, "a\x1b[2Jb\u202ec", true, 0, 0}, "  ► 3 │ a?[2Jbc\n"},
	} {
		if got, _ := onScreen(tt.columns, true, code(tt.line)); got != tt.want {
			t.Errorf("%s:\n%s\nwant\n%s", name, got, tt.want)
		}
	}
}

// A name that is too long for the column stands above its text, also in a wide window.
func TestLongPartName(t *testing.T) {
	text, _ := onScreen(80, true, func(w io.Writer) { Part(w, "What to do", "Ask.") })
	var out strings.Builder
	Part(&out, "What to do", "Ask.")
	if text != "  What to do\n    Ask.\n" || out.String() != "  What to do:\n         Ask.\n" {
		t.Errorf("got %q and %q", text, out.String())
	}
}
